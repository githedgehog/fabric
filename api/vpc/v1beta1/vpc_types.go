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

package v1beta1

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"go.githedgehog.com/fabric/api/meta"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	"go.githedgehog.com/fabric/pkg/util/iputil"
	kapierrors "k8s.io/apimachinery/pkg/api/errors"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ktypes "k8s.io/apimachinery/pkg/types"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// TODO specify gateway explicitly?
// TODO rename VPCSubnet.Subnet to CIDR? or CIDRBlock like in AWS?

// VPCTopology is where a VPC sits in the fabric topology
type VPCTopology struct {
	// Fabric is the name of the Fabric this VPC belongs to (if not specified, "default" is used)
	Fabric string `json:"fabric,omitempty"`
	// Domains are the Fabric domains the VPC is in (if not specified, "default" is used). It can only
	// be attached to switches that are in all of them, and they are immutable
	Domains []string `json:"domains,omitempty"`
}

// VPCSpec defines the desired state of VPC.
// At least one subnet is required.
type VPCSpec struct {
	// Mode is the VPC mode that defines how the VPCs are configured on the switches
	Mode VPCMode `json:"mode,omitempty"`
	// Subnets is the list of VPC subnets to configure
	Subnets map[string]*VPCSubnet `json:"subnets,omitempty"`
	// Topology is where the VPC sits in the fabric topology
	Topology VPCTopology `json:"topology,omitempty"`
	// IPv4Namespace is the name of the IPv4Namespace this VPC belongs to (if not specified, "default" is used)
	IPv4Namespace string `json:"ipv4Namespace,omitempty"`
	// VLANNamespace is the name of the VLANNamespace this VPC belongs to (if not specified, "default" is used)
	VLANNamespace string `json:"vlanNamespace,omitempty"`
	// DefaultIsolated sets default behavior for isolated mode for the subnets (disabled by default)
	DefaultIsolated bool `json:"defaultIsolated,omitempty"`
	// DefaultRestricted sets default behavior for restricted mode for the subnets (disabled by default)
	DefaultRestricted bool `json:"defaultRestricted,omitempty"`
	// Permit defines a list of the access policies between the subnets within the VPC - each policy is a list of subnets that have access to each other.
	// It's applied on top of the subnet isolation flag and if subnet isn't isolated it's not required to have it in a permit list while if vpc is marked
	// as isolated it's required to have it in a permit list to have access to other subnets.
	Permit [][]string `json:"permit,omitempty"`
	// StaticRoutes is the list of additional static routes for the VPC
	StaticRoutes []VPCStaticRoute `json:"staticRoutes,omitempty"`
}

// VPCMode defines how VPCs are implemented on the switches
type VPCMode string

const (
	// L2VNI: L2VPN EVPN with VRF per VPC and L2VNI per VPC subnet
	VPCModeL2VNI VPCMode = ""
	// L3VNI: L2VPN EVPN with VRF per VPC and only L3VNI per VPC, hosts should have /32 IP addresses in the VPC subnets
	VPCModeL3VNI VPCMode = "l3vni"
	// (EXPERIMENTAL) L3Flat: All VPCs are configured within default VRF and ACLs are used for isolation and VPC peerings, hosts should have /32 IP addresses in the VPC subnets
	VPCModeL3Flat VPCMode = "l3flat"
)

var VPCModes = []VPCMode{
	VPCModeL2VNI,
	VPCModeL3VNI,
	VPCModeL3Flat,
}

const (
	// DefaultHostBGPPrefixLen is the only prefix length accepted from hostBGP speakers unless configured otherwise
	DefaultHostBGPPrefixLen uint8 = 32
	// MaxHostBGPExtraPrefixes is the maximum number of extra prefixes allowed on a single hostBGP subnet
	MaxHostBGPExtraPrefixes = 100
)

// VPCSubnet defines the VPC subnet configuration
type VPCSubnet struct {
	// Subnet is the subnet CIDR block, such as "10.0.0.0/24", should belong to the IPv4Namespace and be unique within the namespace
	Subnet string `json:"subnet,omitempty"`
	// Gateway (optional) for the subnet, if not specified, the first IP (e.g. 10.0.0.1) in the subnet is used as the gateway
	Gateway string `json:"gateway,omitempty"`
	// DHCP is the on-demand DHCP configuration for the subnet
	DHCP VPCDHCP `json:"dhcp,omitempty"`
	// VLAN is the VLAN ID for the subnet, should belong to the VLANNamespace and be unique within the namespace
	VLAN uint16 `json:"vlan,omitempty"`
	// Isolated is the flag to enable isolated mode for the subnet which means no access to and from the other subnets within the VPC
	Isolated *bool `json:"isolated,omitempty"`
	// Restricted is the flag to enable restricted mode for the subnet which means no access between hosts within the subnet itself
	Restricted *bool `json:"restricted,omitempty"`
	// HostBGP is the flag to set this Subnet as dedicated to BGP speaking hosts advertising their VIPs within the subnet's IP range
	HostBGP bool `json:"hostBGP,omitempty"`
	// HostBGPMinPrefixLen is the shortest prefix length accepted from the host within the subnet's IP range, 32 by default
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=32
	HostBGPMinPrefixLen uint8 `json:"hostBGPMinPrefixLen,omitempty"`
	// HostBGPMaxPrefixLen is the longest prefix length accepted from the host within the subnet's IP range, 32 by default
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=32
	HostBGPMaxPrefixLen uint8 `json:"hostBGPMaxPrefixLen,omitempty"`
	// HostBGPExtraPrefixes is the set of extra IP prefixes, on top of the subnet's own IP range, to accept from the
	// host over its BGP sessions, keyed by prefix
	HostBGPExtraPrefixes map[string]VPCSubnetHostBGPPrefix `json:"hostBGPExtraPrefixes,omitempty"`
}

// VPCSubnetHostBGPPrefix defines the prefix lengths accepted from the host within an extra hostBGP prefix
type VPCSubnetHostBGPPrefix struct {
	// MinPrefixLen is the shortest prefix length accepted within the prefix, defaults to the subnet's hostBGPMinPrefixLen
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=32
	MinPrefixLen uint8 `json:"minPrefixLen,omitempty"`
	// MaxPrefixLen is the longest prefix length accepted within the prefix, defaults to the subnet's hostBGPMaxPrefixLen
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=32
	MaxPrefixLen uint8 `json:"maxPrefixLen,omitempty"`
}

// HostBGPPrefixLens returns the shortest and longest prefix length accepted from the host within
// the subnet's own IP range
func (subnet *VPCSubnet) HostBGPPrefixLens() (uint8, uint8) {
	minLen, maxLen := subnet.HostBGPMinPrefixLen, subnet.HostBGPMaxPrefixLen
	if minLen == 0 {
		minLen = DefaultHostBGPPrefixLen
	}
	if maxLen == 0 {
		maxLen = DefaultHostBGPPrefixLen
	}

	return minLen, maxLen
}

// HostBGPExtraPrefixLens returns the shortest and longest prefix length accepted from the host within
// the given extra prefix, falling back to the subnet-level configuration when unset
func (subnet *VPCSubnet) HostBGPExtraPrefixLens(prefixCfg VPCSubnetHostBGPPrefix) (uint8, uint8) {
	minLen, maxLen := subnet.HostBGPPrefixLens()
	if prefixCfg.MinPrefixLen != 0 {
		minLen = prefixCfg.MinPrefixLen
	}
	if prefixCfg.MaxPrefixLen != 0 {
		maxLen = prefixCfg.MaxPrefixLen
	}

	return minLen, maxLen
}

// VPCDHCP defines the on-demand DHCP configuration for the subnet
type VPCDHCP struct {
	// Relay is the DHCP relay IP address, if specified, DHCP server will be disabled
	Relay string `json:"relay,omitempty"`
	// RelayVPC (optional) is the name of the VPC where the selected DHCP relay lives, requires Relay. It has to be a VPC
	// this one could peer with: same fabric, at least one shared domain, same IPv4 and VLAN namespaces.
	RelayVPC string `json:"relayVPC,omitempty"`
	// Enable enables DHCP server for the subnet
	Enable bool `json:"enable,omitempty"`
	// Range (optional) is the DHCP range for the subnet if DHCP server is enabled. The gateway, subnet and broadcast
	// addresses are never handed out, even if the range includes them (all addresses of a /31 or /32 are usable).
	Range *VPCDHCPRange `json:"range,omitempty"`
	// Options (optional) is the DHCP options for the subnet if DHCP server is enabled
	Options *VPCDHCPOptions `json:"options,omitempty"`
	// Static is a map of static IP assignments for MAC addresses
	Static map[string]VPCDHCPStatic `json:"static,omitempty"`
}

// VPCDHCPStatic represents static IP assignment
type VPCDHCPStatic struct {
	// IP is the assigned static IP address
	IP string `json:"ip"`
}

// VPCDHCPRange defines the DHCP range for the subnet if DHCP server is enabled
type VPCDHCPRange struct {
	// Start is the start IP address of the DHCP range
	Start string `json:"start,omitempty"`
	// End is the end IP address of the DHCP range
	End string `json:"end,omitempty"`
}

type VPCDHCPRoute struct {
	// Destination is the destination prefix for the route
	Destination string `json:"destination,omitempty"`
	// Gateway is the gateway IP address for the route
	Gateway string `json:"gateway,omitempty"`
}

// sorting function for VPCDHCPRoute
func VPCDHCPRouteCompare(a, b VPCDHCPRoute) int {
	if a.Destination < b.Destination {
		return -1
	} else if a.Destination > b.Destination {
		return 1
	}
	if a.Gateway < b.Gateway {
		return -1
	} else if a.Gateway > b.Gateway {
		return 1
	}

	return 0
}

// VPCDHCPOptions defines the DHCP options for the subnet if DHCP server is enabled
type VPCDHCPOptions struct {
	// PXEURL (optional) to identify the pxe server to use to boot hosts connected to this segment such as http://10.10.10.99/bootfilename or tftp://10.10.10.99/bootfilename, http query strings are not supported
	PXEURL string `json:"pxeURL,omitempty"`
	// +kubebuilder:validation:Optional
	// DNSservers (optional) to configure Domain Name Servers for this particular segment such as: 10.10.10.1, 10.10.10.2
	DNSServers []string `json:"dnsServers"`
	// +kubebuilder:validation:Optional
	// TimeServers (optional) NTP server addresses to configure for time servers for this particular segment such as: 10.10.10.1, 10.10.10.2
	TimeServers []string `json:"timeServers"`
	// InterfaceMTU (optional) is the MTU setting that the dhcp server will send to the clients. It is dependent on the client to honor this option.
	InterfaceMTU uint16 `json:"interfaceMTU"`
	// Lease time in seconds, such as 3600
	LeaseTimeSeconds uint32 `json:"leaseTimeSeconds"`
	// Disable default route advertisement. For L3VNI VPCs, a classless static route to the VPC subnet
	// will be advertised if this option is enabled.
	DisableDefaultRoute bool `json:"disableDefaultRoute,omitempty"`
	// Advertise custom routes to the clients via the classless static route option. If non-empty,
	// and unless the disable default route flag is enabled, a default route via the VPC gateway
	// will be added automatically.
	// +kubebuilder:validation:Optional
	AdvertisedRoutes []VPCDHCPRoute `json:"advertisedRoutes,omitempty"`
}

// VPCStaticRoute defines the static route for the VPC
type VPCStaticRoute struct {
	// Prefix for the static route (mandatory), e.g. 10.42.0.0/24
	Prefix string `json:"prefix,omitempty"`
	// NextHops for the static route (at least one is required), e.g. 10.99.0.0
	NextHops []string `json:"nextHops,omitempty"`
}

// VPCStatus defines the observed state of VPC
type VPCStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=hedgehog;hh;hhfc
// +kubebuilder:printcolumn:name="Topo",type=string,JSONPath=`.metadata.annotations.fabric\.githedgehog\.com/topology`,priority=0
// +kubebuilder:printcolumn:name="IPv4NS",type=string,JSONPath=`.spec.ipv4Namespace`,priority=0
// +kubebuilder:printcolumn:name="VLANNS",type=string,JSONPath=`.spec.vlanNamespace`,priority=0
// +kubebuilder:printcolumn:name="Subnets",type=string,JSONPath=`.spec.subnets`,priority=1
// +kubebuilder:printcolumn:name="VNI",type=string,JSONPath=`.status.vni`,priority=1
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`,priority=10
// VPC is Virtual Private Cloud, similar to the public cloud VPC it provides an isolated private network for the
// resources with support for multiple subnets each with user-provided VLANs and on-demand DHCP.
type VPC struct {
	kmetav1.TypeMeta   `json:",inline"`
	kmetav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the desired state of the VPC
	Spec VPCSpec `json:"spec,omitempty"`
	// Status is the observed state of the VPC
	Status VPCStatus `json:"status,omitempty"`
}

const KindVPC = "VPC"

// +kubebuilder:object:root=true

// VPCList contains a list of VPC
type VPCList struct {
	kmetav1.TypeMeta `json:",inline"`
	kmetav1.ListMeta `json:"metadata,omitempty"`
	Items            []VPC `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &VPC{}, &VPCList{})

		return nil
	})
}

var (
	_ meta.Object     = (*VPC)(nil)
	_ meta.ObjectList = (*VPCList)(nil)
)

func (vpcList *VPCList) GetItems() []meta.Object {
	items := make([]meta.Object, len(vpcList.Items))
	for i := range vpcList.Items {
		items[i] = &vpcList.Items[i]
	}

	return items
}

func (vpc *VPCSpec) IsSubnetIsolated(subnetName string) bool {
	if subnet, ok := vpc.Subnets[subnetName]; ok && subnet.Isolated != nil {
		return *subnet.Isolated
	}

	return vpc.DefaultIsolated
}

func (vpc *VPCSpec) IsSubnetRestricted(subnetName string) bool {
	if subnet, ok := vpc.Subnets[subnetName]; ok && subnet.Restricted != nil {
		return *subnet.Restricted
	}

	return vpc.DefaultRestricted
}

func (vpc *VPC) Default() {
	meta.DefaultObjectMetadata(vpc)

	if vpc.Spec.Topology.Fabric == "" {
		vpc.Spec.Topology.Fabric = wiringapi.DefaultFabric
	}
	if len(vpc.Spec.Topology.Domains) == 0 {
		vpc.Spec.Topology.Domains = []string{wiringapi.DefaultFabricDomain}
	}
	slices.Sort(vpc.Spec.Topology.Domains)
	if vpc.Spec.IPv4Namespace == "" {
		vpc.Spec.IPv4Namespace = DefaultIPv4Namespace
	}
	if vpc.Spec.VLANNamespace == "" {
		vpc.Spec.VLANNamespace = wiringapi.DefaultVLANNamespace
	}

	if vpc.Labels == nil {
		vpc.Labels = map[string]string{}
	}

	wiringapi.CleanupFabricLabels(vpc.Labels)

	vpc.Labels[LabelIPv4NS] = vpc.Spec.IPv4Namespace
	vpc.Labels[LabelVLANNS] = vpc.Spec.VLANNamespace
	vpc.Labels[wiringapi.ListLabelFabric(vpc.Spec.Topology.Fabric)] = ListLabelValue
	for _, domain := range vpc.Spec.Topology.Domains {
		// validation rejects an empty name, but as a label key it would be refused first with a vaguer error
		if domain != "" {
			vpc.Labels[wiringapi.ListLabelDomain(domain)] = ListLabelValue
		}
	}
	wiringapi.SetTopologyAnnotation(vpc, vpc.Spec.Topology.Fabric, vpc.Spec.Topology.Domains...)

	for _, subnet := range vpc.Spec.Subnets {
		cidr, err := iputil.ParseCIDR(subnet.Subnet)
		if err != nil {
			continue
		}

		if subnet.Gateway == "" && !subnet.HostBGP {
			subnet.Gateway = cidr.Gateway.String()
		}

		if prefixLen := cidr.Subnet.Bits(); prefixLen > 30 {
			continue
		}

		if !subnet.DHCP.Enable {
			subnet.DHCP.Range = nil
			subnet.DHCP.Options = nil

			continue
		}

		if subnet.DHCP.Range == nil {
			subnet.DHCP.Range = &VPCDHCPRange{}
		}

		start := cidr.DHCPRangeStart.String()
		if subnet.DHCP.Range.Start == "" {
			subnet.DHCP.Range.Start = start
		}

		end := cidr.DHCPRangeEnd.String()
		if subnet.DHCP.Range.End == "" {
			subnet.DHCP.Range.End = end
		}

		if subnet.DHCP.Options != nil {
			if subnet.DHCP.Options.PXEURL == "" && subnet.DHCP.Options.DNSServers == nil &&
				subnet.DHCP.Options.TimeServers == nil && subnet.DHCP.Options.InterfaceMTU == 0 &&
				subnet.DHCP.Options.LeaseTimeSeconds == 0 && !subnet.DHCP.Options.DisableDefaultRoute &&
				subnet.DHCP.Options.AdvertisedRoutes == nil {
				subnet.DHCP.Options = nil

				continue
			}

			if subnet.DHCP.Options.InterfaceMTU == 0 {
				subnet.DHCP.Options.InterfaceMTU = DefaultDHCPMTU
			}

			if subnet.DHCP.Options.DNSServers == nil {
				subnet.DHCP.Options.DNSServers = []string{}
			}
			slices.Sort(subnet.DHCP.Options.DNSServers)

			if subnet.DHCP.Options.TimeServers == nil {
				subnet.DHCP.Options.TimeServers = []string{}
			}
			slices.Sort(subnet.DHCP.Options.TimeServers)

			if subnet.DHCP.Options.LeaseTimeSeconds == 0 {
				subnet.DHCP.Options.LeaseTimeSeconds = DefaultDHCPLeaseTimeSeconds
			}

			if subnet.DHCP.Options.AdvertisedRoutes == nil {
				subnet.DHCP.Options.AdvertisedRoutes = []VPCDHCPRoute{}
			}
			slices.SortStableFunc(subnet.DHCP.Options.AdvertisedRoutes, VPCDHCPRouteCompare)
		}

		// normalize MAC addresses
		for mac, static := range subnet.DHCP.Static {
			prMAC, err := net.ParseMAC(mac)
			if err != nil {
				continue
			}

			if prMAC.String() != mac {
				delete(subnet.DHCP.Static, mac)
				subnet.DHCP.Static[prMAC.String()] = static
			}
		}
	}
}

func (vpc *VPC) Validate(ctx context.Context, kube kclient.Reader, fabricCfg *meta.FabricConfig) (admission.Warnings, error) {
	if err := meta.ValidateObjectMetadata(vpc); err != nil {
		return nil, errors.Wrapf(err, "failed to validate metadata")
	}

	if err := wiringapi.CheckFabricExists(ctx, kube, vpc.Namespace, vpc.Spec.Topology.Fabric); err != nil {
		return nil, fmt.Errorf("failed to validate fabric: %w", err)
	}

	domains := slices.Sorted(slices.Values(vpc.Spec.Topology.Domains))
	if len(domains) == 0 {
		return nil, fmt.Errorf("at least one domain is required") //nolint:err113
	}
	if slices.Contains(domains, "") {
		return nil, fmt.Errorf("domain name cannot be empty") //nolint:err113
	}
	if len(slices.Compact(slices.Clone(domains))) != len(domains) {
		return nil, fmt.Errorf("domains must be unique") //nolint:err113
	}

	if len(vpc.Name) > 11 {
		return nil, errors.Errorf("name %s is too long, must be <= 11 characters", vpc.Name)
	}
	if err := meta.ValidateSwitchConfigName("name", vpc.Name); err != nil {
		return nil, err //nolint:wrapcheck
	}
	if strings.HasPrefix(vpc.Name, VPCInfoExtPrefix) {
		return nil, errors.Errorf("vpc name cannot start with '%s': %s", VPCInfoExtPrefix, vpc.Name)
	}
	if vpc.Spec.IPv4Namespace == "" {
		return nil, errors.Errorf("ipv4Namespace is required")
	}
	if vpc.Spec.VLANNamespace == "" {
		return nil, errors.Errorf("vlanNamespace is required")
	}
	if len(vpc.Spec.Subnets) == 0 {
		return nil, errors.Errorf("at least one subnet is required")
	}
	if len(vpc.Spec.Subnets) > 20 {
		return nil, errors.Errorf("too many subnets, max is 20")
	}
	if !slices.Contains(VPCModes, vpc.Spec.Mode) {
		return nil, errors.Errorf("invalid mode %s, must be one of %v", vpc.Spec.Mode, VPCModes)
	}
	// TODO remove L3Flat mode or make experimental flag for it
	if vpc.Spec.Mode == VPCModeL3Flat {
		return nil, errors.Errorf("L3Flat mode is not supported yet")
	}

	subnets := []netip.Prefix{}
	vlans := map[uint16]bool{}
	hostBGPSubnets := 0
	for subnetName, subnetCfg := range vpc.Spec.Subnets {
		// the name is used in labels and in the name of the subnet's DHCPSubnet, as <vpc>--<subnet>
		if err := meta.ValidateName("subnet name", subnetName); err != nil {
			return nil, err //nolint:wrapcheck
		}
		if err := meta.ValidateSwitchConfigName("subnet name", subnetName); err != nil {
			return nil, err //nolint:wrapcheck
		}
		// leaves room for the switch config names built from it, such as vpc-filtering--<vpc>--<subnet>
		if len(subnetName) > 32 {
			return nil, fmt.Errorf("subnet name %s is too long, must be <= 32 characters", subnetName) //nolint:err113
		}
		if subnetCfg.Subnet == "" {
			return nil, errors.Errorf("subnet %s: missing subnet", subnetName)
		}

		ipNet, err := netip.ParsePrefix(subnetCfg.Subnet)
		if err != nil {
			return nil, errors.Wrapf(err, "subnet %s: failed to parse subnet %s", subnetName, subnetCfg.Subnet)
		}

		if prefixLen := ipNet.Bits(); prefixLen > 30 {
			return nil, errors.Errorf("subnet %s: prefix length %d is too large, must be <= 30", subnetName, prefixLen)
		}

		if fabricCfg != nil {
			for _, reserved := range fabricCfg.ParsedReservedSubnets() {
				if reserved.Overlaps(ipNet) {
					return nil, errors.Errorf("subnet %s: subnet %s is reserved", subnetName, subnetCfg.Subnet)
				}
			}
		}

		var gateway netip.Addr
		if subnetCfg.HostBGP {
			hostBGPSubnets++
			if subnetCfg.DHCP.Enable {
				return nil, errors.Errorf("subnet %s: dhcp should not be enabled for hostBGP subnets", subnetName)
			}
			minLen, maxLen := subnetCfg.HostBGPPrefixLens()
			if err := validateHostBGPPrefixLens(ipNet, minLen, maxLen); err != nil {
				return nil, errors.Wrapf(err, "subnet %s", subnetName)
			}

			if len(subnetCfg.HostBGPExtraPrefixes) > MaxHostBGPExtraPrefixes {
				return nil, errors.Errorf("subnet %s: too many hostBGP extra prefixes (%d), maximum is %d", subnetName, len(subnetCfg.HostBGPExtraPrefixes), MaxHostBGPExtraPrefixes)
			}
			for prefixStr, prefixCfg := range subnetCfg.HostBGPExtraPrefixes {
				p, err := netip.ParsePrefix(prefixStr)
				if err != nil {
					return nil, errors.Wrapf(err, "subnet %s: invalid hostBGP extra prefix %s", subnetName, prefixStr)
				}
				if !p.Addr().Is4() {
					return nil, errors.Errorf("subnet %s: invalid hostBGP extra prefix %s: prefix is not a valid IPv4 prefix", subnetName, prefixStr)
				}
				if p.Addr() != p.Masked().Addr() {
					return nil, errors.Errorf("subnet %s: invalid hostBGP extra prefix %s: prefix is not in canonical form", subnetName, prefixStr)
				}

				extraMinLen, extraMaxLen := subnetCfg.HostBGPExtraPrefixLens(prefixCfg)
				if err := validateHostBGPPrefixLens(p, extraMinLen, extraMaxLen); err != nil {
					return nil, errors.Wrapf(err, "subnet %s: hostBGP extra prefix %s", subnetName, prefixStr)
				}

				if fabricCfg != nil {
					for _, reserved := range fabricCfg.ParsedReservedSubnets() {
						if reserved.Overlaps(p) {
							return nil, errors.Errorf("subnet %s: hostBGP extra prefix %s is reserved", subnetName, prefixStr)
						}
					}
				}

				subnets = append(subnets, p)
			}
		} else {
			if len(subnetCfg.HostBGPExtraPrefixes) > 0 {
				return nil, errors.Errorf("subnet %s: cannot specify hostBGP extra prefixes on non-hostBGP subnet", subnetName)
			}
			if subnetCfg.HostBGPMinPrefixLen != 0 || subnetCfg.HostBGPMaxPrefixLen != 0 {
				return nil, errors.Errorf("subnet %s: cannot specify hostBGP prefix lengths on non-hostBGP subnet", subnetName)
			}
			if subnetCfg.Gateway == "" {
				return nil, errors.Errorf("subnet %s: gateway is required", subnetName)
			}

			gateway, err = netip.ParseAddr(subnetCfg.Gateway)
			if err != nil {
				return nil, errors.Errorf("subnet %s: gateway %s is not a valid IP address", subnetName, subnetCfg.Gateway)
			}
			if !ipNet.Contains(gateway) {
				return nil, errors.Errorf("subnet %s: gateway %s is not in the subnet", subnetName, subnetCfg.Gateway)
			}

			if subnetCfg.VLAN == 0 {
				return nil, errors.Errorf("subnet %s: vlan is required", subnetName)
			}
			vlans[subnetCfg.VLAN] = true
		}

		subnets = append(subnets, ipNet)

		if subnetCfg.DHCP.Relay != "" && subnetCfg.DHCP.Enable {
			return nil, errors.Errorf("subnet %s: dhcp relay and dhcp server cannot be enabled at the same time", subnetName)
		}

		if subnetCfg.DHCP.Relay != "" {
			_, err := netip.ParsePrefix(subnetCfg.DHCP.Relay)
			if err != nil {
				return nil, errors.Wrapf(err, "subnet %s: failed to parse dhcp relay %s", subnetName, subnetCfg.DHCP.Relay)
			}
		} else if subnetCfg.DHCP.RelayVPC != "" {
			return nil, errors.Errorf("subnet %s: dhcp relay VPC specified but dhcp relay is not enabled", subnetName)
		}

		if subnetCfg.DHCP.Options != nil && !subnetCfg.DHCP.Enable {
			if subnetCfg.DHCP.Options.PXEURL != "" {
				return nil, errors.Errorf("subnet %s: pxeURL is set but dhcp is disabled", subnetName)
			}

			if len(subnetCfg.DHCP.Options.DNSServers) > 0 {
				return nil, errors.Errorf("subnet %s: DNSServer is set but dhcp is disabled", subnetName)
			}

			if len(subnetCfg.DHCP.Options.TimeServers) > 0 {
				return nil, errors.Errorf("subnet %s: TimeServer is set but dhcp is disabled", subnetName)
			}

			if subnetCfg.DHCP.Options.InterfaceMTU > 0 {
				return nil, errors.Errorf("subnet %s: InterfaceMTU is set but dhcp is disabled", subnetName)
			}

			if subnetCfg.DHCP.Options.LeaseTimeSeconds > 0 {
				return nil, errors.Errorf("subnet %s: LeaseTimeSeconds is set but dhcp is disabled", subnetName)
			}

			if subnetCfg.DHCP.Options.DisableDefaultRoute {
				return nil, errors.Errorf("subnet %s: DisableDefaultRoute is set but dhcp is disabled", subnetName)
			}

			if len(subnetCfg.DHCP.Options.AdvertisedRoutes) > 0 {
				return nil, errors.Errorf("subnet %s: AdvertisedRoutes is set but dhcp is disabled", subnetName)
			}
		}

		if subnetCfg.DHCP.Enable {
			if subnetCfg.DHCP.Range == nil {
				return nil, errors.Errorf("subnet %s: dhcp range is required", subnetName)
			}
			if subnetCfg.DHCP.Range.Start == "" {
				return nil, errors.Errorf("subnet %s: dhcp range start is required", subnetName)
			}

			start, err := netip.ParseAddr(subnetCfg.DHCP.Range.Start)
			if err != nil {
				return nil, errors.Errorf("subnet %s: invalid dhcp range start %s", subnetName, subnetCfg.DHCP.Range.Start)
			}
			if start == ipNet.Masked().Addr() {
				return nil, errors.Errorf("subnet %s: dhcp range start %s is equal to subnet", subnetName, subnetCfg.DHCP.Range.Start)
			}
			if start == gateway {
				return nil, errors.Errorf("subnet %s: dhcp range start %s is equal to gateway", subnetName, subnetCfg.DHCP.Range.Start)
			}
			if !ipNet.Contains(start) {
				return nil, errors.Errorf("subnet %s: dhcp range start %s is not in the subnet", subnetName, subnetCfg.DHCP.Range.Start)
			}

			if subnetCfg.DHCP.Range.End == "" {
				return nil, errors.Errorf("subnet %s: dhcp range end is required", subnetName)
			}

			end, err := netip.ParseAddr(subnetCfg.DHCP.Range.End)
			if err != nil {
				return nil, errors.Errorf("subnet %s: invalid dhcp range end %s", subnetName, subnetCfg.DHCP.Range.End)
			}
			if end == ipNet.Masked().Addr() {
				return nil, errors.Errorf("subnet %s: dhcp range end %s is equal to subnet", subnetName, subnetCfg.DHCP.Range.End)
			}
			if end == gateway {
				return nil, errors.Errorf("subnet %s: dhcp range end %s is equal to gateway", subnetName, subnetCfg.DHCP.Range.End)
			}
			if !ipNet.Contains(end) {
				return nil, errors.Errorf("subnet %s: dhcp range end %s is not in the subnet", subnetName, subnetCfg.DHCP.Range.End)
			}

			if !start.Less(end) {
				return nil, errors.Errorf("subnet %s: dhcp range start %s does not come before dhcp range end %s", subnetName, subnetCfg.DHCP.Range.Start, subnetCfg.DHCP.Range.End)
			}

			if subnetCfg.DHCP.Options != nil {
				if subnetCfg.DHCP.Options.InterfaceMTU < 96 {
					return nil, errors.Errorf("subnet %s: MTU cannot be set smaller than 96", subnetName)
				}
				if subnetCfg.DHCP.Options.InterfaceMTU > 9036 {
					return nil, errors.Errorf("subnet %s: MTU cannot be set greater than 9036", subnetName)
				}
				if subnetCfg.DHCP.Options.LeaseTimeSeconds < 1 {
					return nil, errors.Errorf("subnet %s: LeaseTimeSeconds cannot be set smaller than 1", subnetName)
				}
				// TODO: max lease time?
			}

			// same checks as the DHCP server does on the DHCPSubnet, so an accepted VPC is always served
			dhcpSpec := vpc.DHCPSubnetSpec(subnetName, subnetCfg)
			if err := dhcpSpec.Validate(); err != nil {
				return nil, fmt.Errorf("subnet %s: dhcp: %w", subnetName, err)
			}
		}

		if !subnetCfg.DHCP.Enable {
			if subnetCfg.DHCP.Range != nil && (subnetCfg.DHCP.Range.Start != "" || subnetCfg.DHCP.Range.End != "") {
				return nil, errors.Errorf("subnet %s: dhcp range start or end is set but dhcp is disabled", subnetName)
			}

			if len(subnetCfg.DHCP.Static) > 0 {
				return nil, errors.Errorf("subnet %s: static IPs are not supported when DHCP is disabled", subnetName)
			}
		}
	}

	if len(vlans) != len(vpc.Spec.Subnets)-hostBGPSubnets {
		return nil, errors.Errorf("duplicate subnet VLANs")
	}

	if err := iputil.VerifyNoOverlapNetip(subnets); err != nil {
		return nil, errors.Wrapf(err, "failed to verify no overlap subnets")
	}

	for permitIdx, permit := range vpc.Spec.Permit {
		if len(permit) < 2 {
			return nil, errors.Errorf("each permit policy must have at least 2 subnets in it")
		}

		subnets := map[string]bool{}
		for _, subnetName := range permit {
			if _, ok := vpc.Spec.Subnets[subnetName]; !ok {
				return nil, errors.Errorf("permit policy #%d: subnet %s not found", permitIdx, subnetName)
			}

			subnets[subnetName] = true
		}

		if len(subnets) != len(permit) {
			return nil, errors.Errorf("permit policy #%d: duplicate subnets", permitIdx)
		}
	}

	staticPrefixes := map[netip.Prefix]bool{}
	for idx, staticRoute := range vpc.Spec.StaticRoutes {
		if staticRoute.Prefix == "" {
			return nil, errors.Errorf("static route #%d: prefix is required", idx)
		}

		staticNet, err := netip.ParsePrefix(staticRoute.Prefix)
		if err != nil {
			return nil, errors.Wrapf(err, "static route #%d: failed to parse prefix %s", idx, staticRoute.Prefix)
		}
		if !staticNet.Addr().Is4() {
			return nil, fmt.Errorf("static route #%d: prefix %s is not IPv4", idx, staticRoute.Prefix) //nolint:err113
		}

		if staticNet.Addr() != staticNet.Masked().Addr() {
			return nil, errors.Errorf("static route #%d: prefix %s is invalid: inconsistent IP address and mask", idx, staticRoute.Prefix)
		}
		if staticPrefixes[staticNet] {
			return nil, fmt.Errorf("static route #%d: duplicate prefix %s", idx, staticRoute.Prefix) //nolint:err113
		}
		staticPrefixes[staticNet] = true

		if len(staticRoute.NextHops) == 0 {
			return nil, errors.Errorf("static route #%d: at least one next hop is required", idx)
		}
		nextHops := map[netip.Addr]bool{}
		for _, nextHop := range staticRoute.NextHops {
			addr, err := netip.ParseAddr(nextHop)
			if err != nil || !addr.Is4() {
				return nil, fmt.Errorf("static route #%d: next hop %s is not a valid IPv4 address", idx, nextHop) //nolint:err113
			}
			if nextHops[addr] {
				return nil, fmt.Errorf("static route #%d: duplicate next hop %s", idx, nextHop) //nolint:err113
			}
			nextHops[addr] = true
		}
	}

	if kube != nil {
		// TODO Can we rely on Validation webhook for cross VPC subnet? if not - main VPC subnet validation should happen in the VPC controller

		ipNs := &IPv4Namespace{}
		err := kube.Get(ctx, ktypes.NamespacedName{Name: vpc.Spec.IPv4Namespace, Namespace: vpc.Namespace}, ipNs)
		if err != nil {
			if kapierrors.IsNotFound(err) {
				return nil, errors.Errorf("IPv4Namespace %s not found", vpc.Spec.IPv4Namespace)
			}

			return nil, errors.Wrapf(err, "failed to get IPv4Namespace %s", vpc.Spec.IPv4Namespace) // TODO replace with some internal error to not expose to the user
		}

		vpcFabric := vpc.Spec.Topology.Fabric
		if nsFabric := ipNs.Spec.Topology.Fabric; nsFabric != vpcFabric {
			return nil, fmt.Errorf("vpc is in fabric %s but its IPv4Namespace %s is in fabric %s", vpcFabric, ipNs.Name, nsFabric) //nolint:err113
		}

		fabric, err := wiringapi.GetFabricSpec(ctx, kube, vpc.Namespace, vpc.Spec.Topology.Fabric)
		if err != nil {
			return nil, fmt.Errorf("failed to get fabric: %w", err)
		}
		for _, domain := range domains {
			if _, exists := fabric.Domains[domain]; !exists {
				return nil, fmt.Errorf("domain %s not found in fabric %s, topology.domains must name its domains", domain, vpcFabric) //nolint:err113
			}
		}

		// the VPC could be built on any leaf in its domains, through an attachment, a peering or an external
		if vpc.Spec.Mode == VPCModeL3VNI {
			profiles := &wiringapi.SwitchProfileList{}
			if err := kube.List(ctx, profiles, kclient.InNamespace(vpc.Namespace)); err != nil {
				return nil, fmt.Errorf("failed to list switch profiles: %w", err) // TODO replace with some internal error to not expose to the user
			}
			unsupported := map[string]meta.NOSType{}
			for _, sp := range profiles.Items {
				nos, err := meta.GetNOSFeatures(sp.Spec.NOSType)
				if err != nil {
					return nil, fmt.Errorf("switch profile %s: %w", sp.Name, err)
				}
				if !nos.VPCModeL3VNI {
					unsupported[sp.Name] = sp.Spec.NOSType
				}
			}

			if len(unsupported) > 0 {
				for _, domain := range domains {
					switches := &wiringapi.SwitchList{}
					if err := kube.List(ctx, switches, kclient.InNamespace(vpc.Namespace), kclient.MatchingLabels{
						wiringapi.ListLabelFabric(vpcFabric): wiringapi.ListLabelValue,
						wiringapi.ListLabelDomain(domain):    wiringapi.ListLabelValue,
					}); err != nil {
						return nil, fmt.Errorf("failed to list switches: %w", err) // TODO replace with some internal error to not expose to the user
					}
					for _, sw := range switches.Items {
						if nosType, ok := unsupported[sw.Spec.Profile]; ok && sw.Spec.Role.IsLeaf() {
							return nil, fmt.Errorf("vpc mode %s isn't supported on switch %s with NOS %s in domain %s", vpc.Spec.Mode, sw.Name, nosType, domain) //nolint:err113
						}
					}
				}
			}
		}

		vlanNs := &wiringapi.VLANNamespace{}
		err = kube.Get(ctx, ktypes.NamespacedName{Name: vpc.Spec.VLANNamespace, Namespace: vpc.Namespace}, vlanNs)
		if err != nil {
			if kapierrors.IsNotFound(err) {
				return nil, errors.Errorf("VLANNamespace %s not found", vpc.Spec.VLANNamespace)
			}

			return nil, errors.Wrapf(err, "failed to get VLANNamespace %s", vpc.Spec.VLANNamespace) // TODO replace with some internal error to not expose to the user
		}

		for subnetName, subnetCfg := range vpc.Spec.Subnets {
			vpcSubnet, err := netip.ParsePrefix(subnetCfg.Subnet)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to parse vpc subnet %s", subnetCfg.Subnet)
			}

			ok, err := isInIPv4Namespace(vpcSubnet, ipNs)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to check if vpc subnet %s (%s) belongs to IPv4Namespace %s", subnetName, subnetCfg.Subnet, vpc.Spec.IPv4Namespace)
			}
			if !ok {
				return nil, errors.Errorf("vpc subnet %s (%s) doesn't belong to IPv4Namespace %s", subnetName, subnetCfg.Subnet, vpc.Spec.IPv4Namespace)
			}

			for hbgpPrefixStr := range subnetCfg.HostBGPExtraPrefixes {
				hbgpPrefix, err := netip.ParsePrefix(hbgpPrefixStr)
				if err != nil {
					return nil, errors.Wrapf(err, "failed to parse hostBGP extra prefix %s in vpc subnet %s (%s)", hbgpPrefixStr, subnetName, subnetCfg.Subnet)
				}
				ok, err := isInIPv4Namespace(hbgpPrefix, ipNs)
				if err != nil {
					return nil, errors.Wrapf(err, "failed to check if hostBGP extra prefix %s in vpc subnet %s (%s) belongs to IPv4Namespace %s", hbgpPrefixStr, subnetName, subnetCfg.Subnet, ipNs.Name)
				}
				if !ok {
					return nil, errors.Errorf("hostBGP extra prefix %s in vpc subnet %s (%s) doesn't belong to IPv4Namespace %s", hbgpPrefixStr, subnetName, subnetCfg.Subnet, ipNs.Name)
				}
			}

			if !subnetCfg.HostBGP && !vlanNs.Spec.Contains(subnetCfg.VLAN) {
				return nil, errors.Errorf("vpc subnet %s (%s) vlan %d doesn't belong to the VLANNamespace %s", subnetName, subnetCfg.Subnet, subnetCfg.VLAN, vpc.Spec.VLANNamespace)
			}

			if subnetCfg.DHCP.RelayVPC != "" {
				relayVPC := &VPC{}
				err := kube.Get(ctx, ktypes.NamespacedName{Name: subnetCfg.DHCP.RelayVPC, Namespace: vpc.Namespace}, relayVPC)
				if err != nil {
					if kapierrors.IsNotFound(err) {
						return nil, fmt.Errorf("subnet %s: dhcp relay VPC %s not found", subnetName, subnetCfg.DHCP.RelayVPC) //nolint:err113
					}

					return nil, fmt.Errorf("subnet %s: failed to get dhcp relay VPC %s: %w", subnetName, subnetCfg.DHCP.RelayVPC, err) // TODO replace with some internal error to not expose to the user
				}

				// the relay VPC is built on the switches the subnet is attached to, so it has to be one the VPC could
				// peer with
				if relayFabric := relayVPC.Spec.Topology.Fabric; relayFabric != vpcFabric {
					return nil, fmt.Errorf("subnet %s: vpc is in fabric %s but dhcp relay vpc %s is in fabric %s", subnetName, vpcFabric, relayVPC.Name, relayFabric) //nolint:err113
				}
				vpcDomains, relayDomains := vpc.Spec.Topology.Domains, relayVPC.Spec.Topology.Domains
				if !slices.ContainsFunc(vpcDomains, func(domain string) bool { return slices.Contains(relayDomains, domain) }) {
					return nil, fmt.Errorf("subnet %s: vpc is in domains %v and dhcp relay vpc %s in domains %v, they must share one", subnetName, vpcDomains, relayVPC.Name, relayDomains) //nolint:err113
				}
				if relayNs := relayVPC.Spec.IPv4Namespace; relayNs != vpc.Spec.IPv4Namespace {
					return nil, fmt.Errorf("subnet %s: vpc is in IPv4 namespace %s but dhcp relay vpc %s is in %s", subnetName, vpc.Spec.IPv4Namespace, relayVPC.Name, relayNs) //nolint:err113
				}
				if relayNs := relayVPC.Spec.VLANNamespace; relayNs != vpc.Spec.VLANNamespace {
					return nil, fmt.Errorf("subnet %s: vpc is in VLAN namespace %s but dhcp relay vpc %s is in %s", subnetName, vpc.Spec.VLANNamespace, relayVPC.Name, relayNs) //nolint:err113
				}
			}
		}

		vpcs := &VPCList{}
		err = kube.List(ctx, vpcs, kclient.MatchingLabels{
			LabelIPv4NS: vpc.Spec.IPv4Namespace,
		})
		if err != nil {
			return nil, errors.Wrapf(err, "failed to list VPCs") // TODO replace with some internal error to not expose to the user
		}

		for _, other := range vpcs.Items {
			if other.Name == vpc.Name {
				continue
			}
			if other.Spec.IPv4Namespace != vpc.Spec.IPv4Namespace {
				continue
			}

			for _, otherSubnet := range other.Spec.Subnets {
				otherNet, err := netip.ParsePrefix(otherSubnet.Subnet)
				if err != nil {
					return nil, errors.Wrapf(err, "failed to parse subnet %s", otherSubnet.Subnet)
				}

				for _, subnet := range subnets {
					if subnet.Overlaps(otherNet) {
						return nil, errors.Errorf("subnet %s overlaps with subnet %s of VPC %s", subnet.String(), otherSubnet.Subnet, other.Name)
					}
					for otherHBGPPrefixStr := range otherSubnet.HostBGPExtraPrefixes {
						op, err := netip.ParsePrefix(otherHBGPPrefixStr)
						if err != nil {
							return nil, errors.Wrapf(err, "failed to parse hostBGP extra prefix %s", otherHBGPPrefixStr)
						}
						if subnet.Overlaps(op) {
							return nil, errors.Errorf("subnet %s overlaps with hostBGP extra prefix %s of VPC %s", subnet.String(), otherHBGPPrefixStr, other.Name)
						}
					}
				}
			}
		}

		vpcs = &VPCList{}
		err = kube.List(ctx, vpcs, kclient.MatchingLabels{
			LabelVLANNS: vpc.Spec.VLANNamespace,
		})
		if err != nil {
			return nil, errors.Wrapf(err, "failed to list VPCs") // TODO replace with some internal error to not expose to the user
		}

		for _, other := range vpcs.Items {
			if other.Name == vpc.Name {
				continue
			}
			if other.Spec.VLANNamespace != vpc.Spec.VLANNamespace {
				continue
			}

			for _, otherSubnet := range other.Spec.Subnets {
				for _, subnet := range vpc.Spec.Subnets {
					if subnet.VLAN == otherSubnet.VLAN {
						// HostBGP subnets have VLAN 0 and we can have multiple of those
						if subnet.VLAN == 0 && (subnet.HostBGP || otherSubnet.HostBGP) {
							continue
						}

						return nil, errors.Errorf("vlan %d is already used by other VPC", subnet.VLAN)
					}
				}
			}
		}
	}

	return nil, nil
}

func isInIPv4Namespace(vpcSubnet netip.Prefix, ipNs *IPv4Namespace) (bool, error) {
	for _, ipNsSubnetCfg := range ipNs.Spec.Subnets {
		ipNsSubnet, err := netip.ParsePrefix(ipNsSubnetCfg)
		if err != nil {
			return false, errors.Wrapf(err, "failed to parse IPv4Namespace %s subnet %s", ipNs.Name, ipNsSubnetCfg)
		}

		if iputil.IsSubset(vpcSubnet, ipNsSubnet) {
			return true, nil
		}
	}

	return false, nil
}

// validateHostBGPPrefixLens checks that the range of prefix lengths accepted from the host is
// consistent and that it falls within the prefix the host is expected to advertise from
func validateHostBGPPrefixLens(prefix netip.Prefix, minLen, maxLen uint8) error {
	if minLen > maxLen {
		return errors.Errorf("hostBGP min prefix length %d is greater than max prefix length %d", minLen, maxLen)
	}
	if maxLen > DefaultHostBGPPrefixLen {
		return errors.Errorf("hostBGP max prefix length %d is greater than %d", maxLen, DefaultHostBGPPrefixLen)
	}
	if int(minLen) < prefix.Bits() {
		return errors.Errorf("hostBGP min prefix length %d is shorter than the prefix length of %s", minLen, prefix)
	}

	return nil
}
