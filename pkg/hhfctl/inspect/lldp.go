// Copyright 2024 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package inspect

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	"go.githedgehog.com/fabric/pkg/util/apiutil"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type LLDPIn struct {
	Switches []string
	// Fabric and Domain select the switches instead of the names
	Fabric string
	Domain string

	// Which neighbors to include by the type of connection they're wired with
	FabricConns   bool
	ServerConns   bool
	ExternalConns bool
	GatewayConns  bool

	Strict      bool
	ShowAll     bool
	Description bool
	TTL         bool

	// Unset means nothing is ignored, see the apiutil.DefaultLLDPIgnore* for the usual ones
	IgnorePrefixes []string
	IgnoreSuffixes []string
}

type LLDPOut struct {
	Neighbors        map[string]map[string]apiutil.LLDPNeighborStatus `json:"neighbors"`
	GatewayNeighbors map[string]map[string]apiutil.LLDPNeighborStatus `json:"gatewayNeighbors,omitempty"`
	Collected        map[string]apiutil.Collected                     `json:"collected,omitempty"`
	GatewayCollected map[string]apiutil.Collected                     `json:"gatewayCollected,omitempty"`
	Errs             []error                                          `json:"errors"`
}

const lldpExtraNeighbor = "<extra>"

// extra means another neighbor on the same port is the wired one.
type lldpNeighborRow struct {
	neighbor apiutil.LLDPNeighbor
	extra    bool
}

// lldpMatchingNeighborIdx returns the index of the neighbor that's exactly what the wiring expects, or -1. It's the
// index and not the neighbor itself so that the caller can tell two identically reported neighbors apart.
func lldpMatchingNeighborIdx(n apiutil.LLDPNeighborStatus) int {
	// nothing is expected on the external connections and on the ports not in the wiring
	if n.Expected.Name == "" {
		return -1
	}

	for i, actual := range n.Actual {
		if actual.Matches(n.Expected) {
			return i
		}
	}

	return -1
}

// lldpMatchingNeighbor returns the neighbor of the port that's exactly what the wiring expects, if there is one.
func lldpMatchingNeighbor(n apiutil.LLDPNeighborStatus) (apiutil.LLDPNeighbor, bool) {
	if idx := lldpMatchingNeighborIdx(n); idx >= 0 {
		return n.Actual[idx], true
	}

	return apiutil.LLDPNeighbor{}, false
}

// lldpNeighborRows orders the neighbors of a port for rendering and reports how many are left out: the wired one wins
// and the rest are only rendered with showAll, without a match they're all candidates.
func lldpNeighborRows(n apiutil.LLDPNeighborStatus, showAll bool) ([]lldpNeighborRow, int) {
	rows := make([]lldpNeighborRow, 0, len(n.Actual))

	match := lldpMatchingNeighborIdx(n)
	if match < 0 {
		for _, actual := range n.Actual {
			rows = append(rows, lldpNeighborRow{neighbor: actual})
		}

		return rows, 0
	}

	rows = append(rows, lldpNeighborRow{neighbor: n.Actual[match]})

	if !showAll {
		return rows, len(n.Actual) - 1
	}

	for idx, actual := range n.Actual {
		if idx != match {
			rows = append(rows, lldpNeighborRow{neighbor: actual, extra: true})
		}
	}

	return rows, 0
}

// lldpStrictErrs reports what doesn't match the wiring on a port. A port that has the neighbor it's wired to is fine
// no matter what else shows up on it, and one with nothing expected has nothing to be wrong about.
func lldpStrictErrs(device, port string, n apiutil.LLDPNeighborStatus) []error {
	if n.Type == apiutil.LLDPNeighborTypeExternal || n.Expected.Name == "" {
		return nil
	}

	if _, ok := lldpMatchingNeighbor(n); ok {
		return nil
	}

	var errs []error
	found := false
	unexpected := []string{}

	for _, actual := range n.Actual {
		if !strings.EqualFold(actual.MatchedName(), n.Expected.Name) {
			// a neighbor that doesn't advertise a name is only identifiable by its MAC or port
			unexpected = append(unexpected, cmp.Or(actual.Name, actual.MAC, actual.Port))

			continue
		}

		found = true

		if !strings.EqualFold(n.Expected.Port, actual.Port) {
			errs = append(errs, fmt.Errorf("%s: %s: expected neighbor port %q, got %q", device, port, n.Expected.Port, actual.Port)) //nolint:err113
		}

		if n.Expected.Description != "" && !strings.EqualFold(n.Expected.Description, actual.Description) {
			errs = append(errs, fmt.Errorf("%s: %s: expected neighbor description %q, got %q", device, port, n.Expected.Description, actual.Description)) //nolint:err113
		}
	}

	if !found {
		if len(unexpected) == 0 {
			errs = append(errs, fmt.Errorf("%s: %s: expected neighbor %q not found", device, port, n.Expected.Name)) //nolint:err113
		} else {
			errs = append(errs, fmt.Errorf("%s: %s: expected neighbor %q not found, but found: %v", device, port, n.Expected.Name, unexpected)) //nolint:err113
		}
	}

	return errs
}

// lldpNeighborAge renders how long ago the neighbor was updated and optionally its TTL, both in seconds so that they
// are comparable. A negative age means the switch clock is ahead of ours and is reported as is.
func lldpNeighborAge(now time.Time, neighbor apiutil.LLDPNeighbor, withTTL bool) string {
	age := "-"
	if neighbor.LastUpdate != nil && !neighbor.LastUpdate.IsZero() {
		age = fmt.Sprintf("%d", int(now.Sub(neighbor.LastUpdate.Time).Seconds()))
	}

	// both are seconds, so one unit suffix covers the pair
	if withTTL && neighbor.TTL > 0 {
		return fmt.Sprintf("%s/%ds", age, neighbor.TTL)
	}

	if age == "-" {
		return age
	}

	return age + "s"
}

func (out *LLDPOut) MarshalText(in LLDPIn, now time.Time) (string, error) {
	str := &strings.Builder{}

	age := "Age"
	if in.TTL {
		age = "Age/TTL"
	}

	headers := []string{"Port", "Connection", "Type", "Neighbor", "Port", "MAC", age}

	// descriptions are long enough to make the table unreadable
	if in.Description {
		headers = append(headers, "Description")
	}

	// appendRow adds the optional description cell
	appendRow := func(data [][]string, row []string, descr string) [][]string {
		if in.Description {
			row = append(row, descr)
		}

		return append(data, row)
	}

	for _, group := range []struct {
		kind      string
		devices   map[string]map[string]apiutil.LLDPNeighborStatus
		collected map[string]apiutil.Collected
	}{{"Switch", out.Neighbors, out.Collected}, {"Gateway", out.GatewayNeighbors, out.GatewayCollected}} {
		kind, devices := group.kind, group.devices

		for _, name := range slices.Sorted(maps.Keys(devices)) {
			str.WriteString(deviceHeader(kind, name, group.collected[name], now))

			data := [][]string{}
			anyHidden := false

			ports := slices.Collect(maps.Keys(devices[name]))
			wiringapi.SortPortNames(ports)

			for _, port := range ports {
				// gateway interface names are free-form, only switches have management ports
				if kind == "Switch" && strings.HasPrefix(port, wiringapi.ManagementPortPrefix) {
					continue
				}

				n := devices[name][port]

				// values the wiring doesn't define are reported as is, there is nothing to compare them to
				diff := func(actual, expected string) string {
					if expected == "" || strings.EqualFold(expected, actual) {
						return actual
					}

					want := "(want " + expected + ")"
					external := n.Type == apiutil.LLDPNeighborTypeExternal

					// nothing is reported, so the expectation carries the highlight
					if actual == "" {
						if external {
							return want
						}

						return red(want)
					}

					// the expectation isn't what's wrong, only the actual value
					if !external {
						actual = red(actual)
					}

					return actual + " " + want
				}

				// nothing on the port, but the wiring still says what should have been
				if len(n.Actual) == 0 {
					data = appendRow(data, []string{
						port, n.ConnectionName, n.ConnectionType,
						diff("", n.Expected.Name), diff("", n.Expected.Port), "", "",
					}, diff("", n.Expected.Description))

					continue
				}

				// a port can have more than one neighbor, each rendered one gets its own row
				rows, hidden := lldpNeighborRows(n, in.ShowAll)

				for _, row := range rows {
					actual := row.neighbor

					// extras aren't the wired neighbor, nothing to compare them to
					if row.extra {
						data = appendRow(data, []string{
							port, n.ConnectionName, lldpExtraNeighbor,
							actual.Name, actual.Port, actual.MAC, lldpNeighborAge(now, actual, in.TTL),
						}, actual.Description)

						continue
					}

					// reported as advertised, with the ignored parts dimmed so it's visible why it still matches
					sn := actual.Name
					if !strings.EqualFold(actual.MatchedName(), n.Expected.Name) {
						sn = diff(actual.Name, n.Expected.Name)
					} else if actual.IgnoredPrefix != "" || actual.IgnoredSuffix != "" {
						sn = dim(actual.IgnoredPrefix) + actual.MatchedName() + dim(actual.IgnoredSuffix)
					}

					sp := diff(actual.Port, n.Expected.Port)
					sd := diff(actual.Description, n.Expected.Description)

					// only happens on a full match, so sn is never a red diff here
					if hidden > 0 {
						sn += fmt.Sprintf(" +%d", hidden)
						anyHidden = true
					}

					// MAC and age are only reported by the neighbor, nothing to compare them to
					data = appendRow(data, []string{port, n.ConnectionName, n.ConnectionType, sn, sp, actual.MAC, lldpNeighborAge(now, actual, in.TTL)}, sd)
				}
			}

			str.WriteString(RenderTable(headers, data))

			if anyHidden {
				str.WriteString("Note: +N means N more neighbors on the port, use --show-all to see them\n")
			}
		}
	}

	return str.String(), nil
}

func (out *LLDPOut) Errors() []error {
	return out.Errs
}

var (
	_ Func[LLDPIn, *LLDPOut] = LLDP
	_ WithErrors             = (*LLDPOut)(nil)
)

func LLDP(ctx context.Context, kube kclient.Reader, in LLDPIn) (*LLDPOut, error) {
	out := &LLDPOut{
		Neighbors: map[string]map[string]apiutil.LLDPNeighborStatus{},
		Collected: map[string]apiutil.Collected{},
	}

	filter := apiutil.SwitchFilter{Names: in.Switches, Fabric: in.Fabric, Domain: in.Domain}
	if err := filter.Validate(); err != nil {
		return nil, fmt.Errorf("invalid switch filter: %w", err)
	}

	opts := apiutil.LLDPNeighborsOpts{
		IgnorePrefixes: in.IgnorePrefixes,
		IgnoreSuffixes: in.IgnoreSuffixes,
	}

	neighbors, err := apiutil.GetLLDPNeighbors(ctx, kube, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("getting lldp neighbors: %w", err)
	}

	for _, swName := range slices.Sorted(maps.Keys(neighbors)) {
		out.Neighbors[swName] = map[string]apiutil.LLDPNeighborStatus{}
		out.Collected[swName] = neighbors[swName].Collected
		if err := checkStale(swName, neighbors[swName].Collected, in.Strict); err != nil {
			out.Errs = append(out.Errs, err)
		}

		for name, n := range neighbors[swName].Neighbors {
			if !in.FabricConns && n.Type == apiutil.LLDPNeighborTypeFabric {
				continue
			}

			if !in.ServerConns && n.Type == apiutil.LLDPNeighborTypeServer {
				continue
			}

			if !in.ExternalConns && n.Type == apiutil.LLDPNeighborTypeExternal {
				continue
			}

			if !in.GatewayConns && n.Type == apiutil.LLDPNeighborTypeGateway {
				continue
			}

			out.Neighbors[swName][name] = n

			if in.Strict {
				out.Errs = append(out.Errs, lldpStrictErrs("switch "+swName, name, n)...)
			}
		}
	}

	if !in.GatewayConns {
		return out, nil
	}

	gwNeighbors, err := apiutil.GetGatewayLLDPNeighbors(ctx, kube, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("getting gateway lldp neighbors: %w", err)
	}

	out.GatewayNeighbors = map[string]map[string]apiutil.LLDPNeighborStatus{}
	out.GatewayCollected = map[string]apiutil.Collected{}
	for _, gwName := range slices.Sorted(maps.Keys(gwNeighbors)) {
		out.GatewayNeighbors[gwName] = gwNeighbors[gwName].Neighbors
		out.GatewayCollected[gwName] = gwNeighbors[gwName].Collected

		if in.Strict {
			for _, port := range slices.Sorted(maps.Keys(gwNeighbors[gwName].Neighbors)) {
				out.Errs = append(out.Errs, lldpStrictErrs("gateway "+gwName, port, gwNeighbors[gwName].Neighbors[port])...)
			}
		}
	}

	return out, nil
}
