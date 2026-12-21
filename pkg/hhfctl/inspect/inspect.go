// Copyright 2023 Hedgehog
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package inspect

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/pkg/errors"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
	dhcpapi "go.githedgehog.com/fabric/api/dhcp/v1beta1"
	fcintapi "go.githedgehog.com/fabric/api/fcint/v1alpha1"
	gwapi "go.githedgehog.com/fabric/api/gateway/v1alpha1"
	gwintapi "go.githedgehog.com/fabric/api/gwint/v1alpha1"
	vpcapi "go.githedgehog.com/fabric/api/vpc/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	"go.githedgehog.com/fabric/pkg/util/apiutil"
	"go.githedgehog.com/fabric/pkg/util/kubeutil"
	coreapi "k8s.io/api/core/v1"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	kyaml "sigs.k8s.io/yaml"
)

type Args struct {
	Verbose bool
	Output  OutputType
}

type OutputType string

const (
	OutputTypeUndefined OutputType = ""
	OutputTypeText      OutputType = "text"
	OutputTypeJSON      OutputType = "json"
	OutputTypeYAML      OutputType = "yaml"
)

var OutputTypes = []OutputType{OutputTypeText, OutputTypeJSON, OutputTypeYAML}

type In any

type Out[TIn In] interface {
	MarshalText(in TIn, now time.Time) (string, error)
}

type WithErrors interface {
	Errors() []error
}

type Func[TIn In, TOut Out[TIn]] func(ctx context.Context, kube kclient.Reader, in TIn) (TOut, error)

func Run[TIn In, TOut Out[TIn]](ctx context.Context, f Func[TIn, TOut], args Args, in TIn, w io.Writer) error {
	outType := OutputTypeText
	if args.Output != OutputTypeUndefined {
		outType = args.Output
	}

	if !slices.Contains(OutputTypes, outType) {
		return errors.Errorf("invalid output type: %s", outType)
	}

	kube, err := kubeutil.NewClient(ctx, "",
		wiringapi.AddToScheme,
		vpcapi.AddToScheme,
		agentapi.AddToScheme,
		dhcpapi.AddToScheme,
		gwapi.AddToScheme,
		gwintapi.AddToScheme,
		fcintapi.AddToScheme,
		coreapi.AddToScheme,
	)
	if err != nil {
		return errors.Wrapf(err, "cannot create kube client")
	}

	out, err := f(ctx, kube, in)
	if err != nil {
		return errors.Wrapf(err, "failed to run inspect function")
	}

	return Render(time.Now(), args.Output, w, in, out)
}

func Render[TIn In, TOut Out[TIn]](now time.Time, output OutputType, w io.Writer, in TIn, out TOut) error {
	var data []byte
	var err error
	switch output {
	case OutputTypeText:
		dataS, err := out.MarshalText(in, now)
		if err != nil {
			return errors.Wrapf(err, "failed to get marshal output as text")
		}

		data = []byte(dataS)
	case OutputTypeYAML:
		data, err = kyaml.Marshal(out)
		if err != nil {
			return errors.Wrapf(err, "failed to marshal inspect output as yaml")
		}
	case OutputTypeJSON:
		data, err = json.MarshalIndent(out, "", "  ")
		if err != nil {
			return errors.Wrapf(err, "failed to marshal inspect output as json")
		}
	case OutputTypeUndefined:
		return errors.Errorf("output type %s is not defined", output)
	default:
		return errors.Errorf("output type %s is not implemented", output)
	}

	_, err = w.Write(data)
	if err != nil {
		return errors.Wrapf(err, "failed to write inspect output")
	}

	var o Out[TIn] = out
	if we, ok := o.(WithErrors); ok {
		errs := we.Errors()

		if len(errs) > 0 {
			slog.Error("Inspect function reported errors", "count", len(errs))
		}

		for _, err := range errs {
			slog.Error("Reported ", "err", err)
		}

		if len(errs) > 0 {
			return fmt.Errorf("inspect function reported %d errors", len(errs)) //nolint:err113
		}
	}

	return nil
}

func RenderTable(headers []string, data [][]string) string {
	str := &strings.Builder{}

	cfg := tablewriter.Config{
		Row: tw.CellConfig{
			Formatting: tw.CellFormatting{
				AutoWrap: tw.WrapNormal,
			},
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			Padding:   tw.CellPadding{Global: tw.Padding{Right: "    "}},
		},
		Header: tw.CellConfig{
			Formatting: tw.CellFormatting{
				AutoWrap: tw.WrapNormal,
			},
			Alignment: tw.CellAlignment{Global: tw.AlignLeft},
			Padding:   tw.CellPadding{Global: tw.Padding{Right: "    "}},
		},
	}
	rendition := tw.Rendition{
		Borders: tw.BorderNone,
		Settings: tw.Settings{
			Lines:      tw.LinesNone,
			Separators: tw.SeparatorsNone,
		},
	}

	table := tablewriter.NewTable(str,
		tablewriter.WithRenderer(renderer.NewBlueprint(rendition)),
		tablewriter.WithConfig(cfg),
	)
	table.Header(headers)
	err := table.Bulk(data)
	if err != nil {
		slog.Error("Error in adding bulk data to table", "error", err)

		return "Error"
	}
	err = table.Render()
	if err != nil {
		slog.Error("Error in table rendering", "error", err)

		return "Error"
	}

	return str.String()
}

// color leaves the text alone if stdout isn't a terminal or NO_COLOR is set
var (
	red    = color.New(color.FgRed).SprintFunc()
	yellow = color.New(color.FgYellow).SprintFunc()
	dim    = color.New(color.Faint).SprintFunc()
)

// shown instead of the time of a heartbeat that never happened
const neverHeartbeat = "never"

// deviceHeader starts the section of a device with when its state was collected, so that stale data stands out
func deviceHeader(kind, name string, collected apiutil.Collected, now time.Time) string {
	header := kind + ": " + name + " (never collected"
	if !collected.Time.IsZero() {
		header = kind + ": " + name + " (collected " + HumanizeTime(now, collected.Time.Time)
	}

	if collected.Stale {
		return red(header+", STALE: the agent missed heartbeats)") + "\n"
	}

	return header + ")\n"
}

// checkStale returns an error for stale switch state with strict, so that the inspect fails, and only warns otherwise
func checkStale(swName string, collected apiutil.Collected, strict bool) error {
	if !collected.Stale {
		return nil
	}

	last := neverHeartbeat
	if !collected.Time.IsZero() {
		last = collected.Time.Format(time.RFC3339)
	}

	if strict {
		return fmt.Errorf("switch %s: state is stale, the agent missed heartbeats (last: %s)", swName, last) //nolint:err113
	}
	slog.Warn("Switch state is stale, the agent missed heartbeats", "switch", swName, "last", last)

	return nil
}

func HumanizeTime(now, then time.Time) string {
	return humanize.RelTime(then, now, "ago", "from now")
}

// comparePortNames is a safe wrapper around wiringapi.ComparePortNames that
// handles empty port names (e.g. BGP neighbors without an associated port),
// sorting empty names last.
func comparePortNames(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}

	return wiringapi.ComparePortNames(a, b)
}
