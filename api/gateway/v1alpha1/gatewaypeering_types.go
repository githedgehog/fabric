// Copyright 2025 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"context"
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.githedgehog.com/fabric/api/meta"
	"go.githedgehog.com/fabric/api/vpc/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	"go.githedgehog.com/fabric/pkg/util/iputil"
	kapierrors "k8s.io/apimachinery/pkg/api/errors"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ktypes "k8s.io/apimachinery/pkg/types"
	kvalidation "k8s.io/apimachinery/pkg/util/validation"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	DefaultMasqueradeIdleTimeout  = 2 * time.Minute
	DefaultPortForwardIdleTimeout = 2 * time.Minute
)

// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// GatewayPeeringTopology is where a GatewayPeering sits in the fabric topology
type GatewayPeeringTopology struct {
	// Fabric is the name of the Fabric this GatewayPeering belongs to (if not specified, "default" is used)
	Fabric string `json:"fabric,omitempty"`
}

// PeeringSpec defines the desired state of Peering.
type PeeringSpec struct {
	// Topology is where the GatewayPeering sits in the fabric topology
	Topology GatewayPeeringTopology `json:"topology,omitempty"`
	// GatewayGroup is the name of the gateway group that should process the peering
	GatewayGroup string `json:"gatewayGroup,omitempty"`
	// Peerings is a map of peering entries for each VPC participating in the peering (keyed by VPC name)
	Peering map[string]*PeeringEntry `json:"peering,omitempty"`
	// ACL is an optional, peering-scoped ACL
	ACL *PeeringACL `json:"acl,omitempty"`
	// NoMultiPath is an optional flag to disable multi-path for stateless peerings (handling by all gateways in a group)
	NoMultiPath bool `json:"noMultiPath,omitempty"`
}

type PeeringNATMasquerade struct {
	// Time since the last packet after which flows are removed from the connection state table
	IdleTimeout kmetav1.Duration `json:"idleTimeout,omitempty"`
}

// +kubebuilder:validation:Enum=tcp;udp;""
type PeeringNATProtocol string

const (
	// Any protocol by default
	PeeringNATProtocolAny PeeringNATProtocol = ""
	// TCP only
	PeeringNATProtocolTCP PeeringNATProtocol = "tcp"
	// UDP only
	PeeringNATProtocolUDP PeeringNATProtocol = "udp"
)

var PeeringNATProtocols = []PeeringNATProtocol{
	PeeringNATProtocolAny,
	PeeringNATProtocolTCP,
	PeeringNATProtocolUDP,
}

type ACLMatchProtocol string

// +kubebuilder:validation:Enum=deny;deny-unless-exposed;""
type ACLDefaultAction string

// +kubebuilder:validation:Enum=deny;allow
type ACLAction string

// +kubebuilder:validation:Enum=flow;packet;""
type ACLScope string

const (
	ACLMatchProtocolTCP         ACLMatchProtocol = "tcp"
	ACLMatchProtocolUDP         ACLMatchProtocol = "udp"
	ACLMatchProtocolAny         ACLMatchProtocol = ""
	ACLDefaultDenyUnlessExposed ACLDefaultAction = "deny-unless-exposed"
	ACLDefaultDeny              ACLDefaultAction = "deny"
	ACLActionDeny               ACLAction        = "deny"
	ACLActionAllow              ACLAction        = "allow"
	ACLScopeFlow                ACLScope         = "flow"
	ACLScopePacket              ACLScope         = "packet"
)

var ACLMatchProtocols = []ACLMatchProtocol{
	ACLMatchProtocolTCP,
	ACLMatchProtocolUDP,
	ACLMatchProtocolAny,
}

var ACLDefaultActions = []ACLDefaultAction{
	ACLDefaultDeny,
	ACLDefaultDenyUnlessExposed,
}

var ACLActions = []ACLAction{
	ACLActionAllow,
	ACLActionDeny,
}

var ACLScopes = []ACLScope{
	ACLScopeFlow,
	ACLScopePacket,
}

type PeeringACLMatchEndpoint struct {
	// CIDR to match, at most one of cidr and vpcSubnet can be set
	CIDR string `json:"cidr,omitempty"`
	// VPC subnet to match, at most one of cidr and vpcSubnet can be set
	VPCSubnet string `json:"vpcSubnet,omitempty"`
	// List of ports or port ranges to match, omit to match all ports
	Ports []string `json:"ports,omitempty"`
}

// TCP flags to match. For each flag, true requires the flag to be set, false requires it to be
// clear, omit to accept both
type PeeringACLMatchTCPFlags struct {
	// FIN flag
	FIN *bool `json:"fin,omitempty"`
	// SYN flag
	SYN *bool `json:"syn,omitempty"`
	// RST flag
	RST *bool `json:"rst,omitempty"`
	// PSH flag
	PSH *bool `json:"psh,omitempty"`
	// ACK flag
	ACK *bool `json:"ack,omitempty"`
	// URG flag
	URG *bool `json:"urg,omitempty"`
	// ECE flag
	ECE *bool `json:"ece,omitempty"`
	// CWR flag
	CWR *bool `json:"cwr,omitempty"`
}

// TCP-specific match filters
type PeeringACLMatchTCPFilters struct {
	// TCP flags to match, omit to match all segments
	Flags *PeeringACLMatchTCPFlags `json:"flags,omitempty"`
}

type PeeringACLMatch struct {
	// From-side native addresses and/or source ports
	Source []PeeringACLMatchEndpoint `json:"src,omitempty"`
	// To-side advertised addresses and/or destination ports
	Destination []PeeringACLMatchEndpoint `json:"dst,omitempty"`
	// Protocol to match ("tcp", "udp", or numeric), omit to match any protocol
	Protocol ACLMatchProtocol `json:"proto,omitempty"`
	// TCP-specific filters, only valid with protocol "tcp" and scope "packet"
	TCPFilters *PeeringACLMatchTCPFilters `json:"tcpFilters,omitempty"`
}

type PeeringACLRule struct {
	// Optional name for logs and diagnostics
	Name string `json:"name,omitempty"`
	// From has to match one of the peering's two VPCs if present, implicit from the "to" field otherwise
	From string `json:"from,omitempty"`
	// To has to match one of the peering's two VPCs if present, implicit from the "from" field otherwise
	To string `json:"to,omitempty"`
	// Action to execute if the rule matches, can be either "deny" or "allow"
	Action ACLAction `json:"action"`
	// What the rule should match against, omit to match everything in the rule's direction
	Match PeeringACLMatch `json:"match,omitempty"`
	// Scope of the rule, can be either "flow" (default if empty) or "packet"
	Scope ACLScope `json:"scope,omitempty"`
	Log   bool     `json:"log,omitempty"`
}

type PeeringACL struct {
	// Default action to execute if no rules matches, can be either "deny-unless-exposed" (default if empty) or "deny"
	Default ACLDefaultAction `json:"default"`
	// List of rules for this particular ACL
	Rules []PeeringACLRule `json:"rules,omitempty"`
}

type PeeringNATPortForwardEntry struct {
	Protocol PeeringNATProtocol `json:"proto,omitempty"`
	Port     string             `json:"port,omitempty"`
	As       string             `json:"as,omitempty"`
}

type PeeringNATPortForward struct {
	// Time since the last packet after which flows are removed from the connection state table
	IdleTimeout kmetav1.Duration             `json:"idleTimeout,omitempty"`
	Ports       []PeeringNATPortForwardEntry `json:"ports,omitempty"`
}

type PeeringNATStatic struct{}

type PeeringNAT struct {
	Masquerade  *PeeringNATMasquerade  `json:"masquerade,omitempty"`
	PortForward *PeeringNATPortForward `json:"portForward,omitempty"`
	Static      *PeeringNATStatic      `json:"static,omitempty"`
}

type PeeringEntryExpose struct {
	IPs                []PeeringEntryIP `json:"ips,omitempty"`
	As                 []PeeringEntryAs `json:"as,omitempty"`
	NAT                *PeeringNAT      `json:"nat,omitempty"`
	DefaultDestination bool             `json:"default,omitempty"`
}

type PeeringEntry struct {
	Expose []PeeringEntryExpose `json:"expose,omitempty"`
	// Listeners of a load-balancer member ("lb.<name>") the peer may reach, all of them if empty;
	// only valid on a load-balancer member
	Listeners []string `json:"listeners,omitempty"`
}

type PeeringEntryIP struct {
	// CIDR to include, only one of cidr, not, vpcSubnet can be set
	CIDR string `json:"cidr,omitempty"`
	// CIDR to exclude, only one of cidr, not, vpcSubnet can be set
	Not string `json:"not,omitempty"`
	// CIDR by VPC subnet name to include, only one of cidr, not, vpcSubnet can be set
	VPCSubnet string `json:"vpcSubnet,omitempty"`
}

type PeeringEntryAs struct {
	// CIDR to include, only one of cidr, not can be set
	CIDR string `json:"cidr,omitempty"`
	// CIDR to exclude, only one of cidr, not can be set
	Not string `json:"not,omitempty"`
}

// PeeringStatus defines the observed state of Peering.
type PeeringStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=hedgehog;hh;hhgw,shortName=gwpeer
// +kubebuilder:printcolumn:name="Topo",type=string,JSONPath=`.metadata.annotations.fabric\.githedgehog\.com/topology`,priority=0
// +kubebuilder:printcolumn:name="Group",type=string,JSONPath=`.spec.gatewayGroup`,priority=0
// +kubebuilder:printcolumn:name="VPCs",type=string,JSONPath=`.metadata.annotations.gateway\.githedgehog\.com/vpcs`,priority=0
// +kubebuilder:printcolumn:name="NAT",type=string,JSONPath=`.metadata.annotations.gateway\.githedgehog\.com/nat`,priority=0
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`,priority=10
// GatewayPeering is the Schema for the peerings API.
type GatewayPeering struct {
	kmetav1.TypeMeta   `json:",inline"`
	kmetav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PeeringSpec   `json:"spec,omitempty"`
	Status PeeringStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GatewayPeeringList contains a list of Peering.
type GatewayPeeringList struct {
	kmetav1.TypeMeta `json:",inline"`
	kmetav1.ListMeta `json:"metadata,omitempty"`
	Items            []GatewayPeering `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &GatewayPeering{}, &GatewayPeeringList{})

		return nil
	})
}

func (p *GatewayPeering) Default() {
	if p.Namespace == "" {
		p.Namespace = kmetav1.NamespaceDefault
	}
	if p.Labels == nil {
		p.Labels = map[string]string{}
	}
	if p.Annotations == nil {
		p.Annotations = map[string]string{}
	}

	if p.Spec.Topology.Fabric == "" {
		p.Spec.Topology.Fabric = wiringapi.DefaultFabric
	}

	wiringapi.CleanupFabricLabels(p.Labels)

	p.Labels[wiringapi.ListLabelFabric(p.Spec.Topology.Fabric)] = ListLabelValue
	wiringapi.SetTopologyAnnotation(p, p.Spec.Topology.Fabric)

	vpcs := slices.Sorted(maps.Keys(p.Spec.Peering))
	if len(vpcs) != 2 {
		return
	}

	p.Labels[ListLabelVPC(vpcs[0])] = ListLabelValue
	p.Labels[ListLabelVPC(vpcs[1])] = ListLabelValue
	p.Annotations[LabelVPCs] = strings.Join(vpcs, ",")

	nats := []string{}
	for _, peering := range p.Spec.Peering {
		if peering == nil {
			continue
		}
		for idx := range peering.Expose {
			expose := &peering.Expose[idx]
			nat := expose.NAT
			if nat != nil {
				if nat.Masquerade != nil {
					if nat.Masquerade.IdleTimeout.Duration == 0 {
						nat.Masquerade.IdleTimeout.Duration = DefaultMasqueradeIdleTimeout
					}
					nats = append(nats, "masquerade")
				}

				if nat.PortForward != nil {
					if nat.PortForward.IdleTimeout.Duration == 0 {
						nat.PortForward.IdleTimeout.Duration = DefaultPortForwardIdleTimeout
					}

					nats = append(nats, "port-forward")
				}

				if nat.Static != nil {
					nats = append(nats, "static")
				}
			}
		}
	}
	slices.Sort(nats)
	if len(nats) > 0 {
		p.Annotations[LabelNAT] = strings.Join(slices.Compact(nats), ",")
	} else {
		delete(p.Annotations, LabelNAT)
	}

	if p.Spec.GatewayGroup == "" {
		p.Spec.GatewayGroup = DefaultGatewayGroup
	}

	if acl := p.Spec.ACL; acl != nil {
		if acl.Default == "" {
			acl.Default = ACLDefaultDenyUnlessExposed
		}
		for i := range acl.Rules {
			if acl.Rules[i].Scope == "" {
				acl.Rules[i].Scope = ACLScopeFlow
			}
		}
	}
}

func (p *GatewayPeering) Validate(ctx context.Context, kube kclient.Reader, fabricCfg *meta.FabricConfig) error {
	if fabricCfg != nil && !fabricCfg.EnableGateway {
		return fmt.Errorf("gateway support is not enabled") //nolint:err113
	}
	if err := meta.ValidateObjectMetadata(p); err != nil {
		return fmt.Errorf("invalid gatewaypeering: %w", err)
	}
	if p.Spec.GatewayGroup == "" {
		return fmt.Errorf("gateway group must be specified %s", p.Name) //nolint:err113
	}

	if err := wiringapi.CheckFabricExists(ctx, kube, p.Namespace, p.Spec.Topology.Fabric); err != nil {
		return fmt.Errorf("invalid gateway peering: %w", err)
	}

	vpcs := slices.Collect(maps.Keys(p.Spec.Peering))
	if len(vpcs) != 2 {
		return fmt.Errorf("peering must have exactly 2 VPCs, got %d", len(vpcs)) //nolint:err113
	}
	for name, vpc := range p.Spec.Peering {
		// TODO remove once load-balancer members are supported by the webhook and the gateway agent
		if strings.HasPrefix(name, LoadBalancerPeerPrefix) {
			return fmt.Errorf("load-balancer peering member %s is not supported yet", name) //nolint:err113
		}
		if vpc == nil {
			continue
		}
		if len(vpc.Listeners) > 0 {
			return fmt.Errorf("listeners are only allowed on a load-balancer member, not on %s", name) //nolint:err113
		}
		for _, expose := range vpc.Expose {
			if expose.DefaultDestination && (len(expose.IPs) > 0 || len(expose.As) > 0 || expose.NAT != nil) {
				return fmt.Errorf("default flag should be the only thing set in expose of VPC %s", name) //nolint:err113
			}
			for _, ip := range expose.IPs {
				nonnil := 0
				if ip.CIDR != "" {
					if _, err := netip.ParsePrefix(ip.CIDR); err != nil {
						return fmt.Errorf("invalid CIDR %s in peering expose IPs of VPC %s: %w", ip.CIDR, name, err)
					}
					nonnil++
				}
				if ip.Not != "" {
					if _, err := netip.ParsePrefix(ip.Not); err != nil {
						return fmt.Errorf("invalid Not CIDR %s in peering expose IPs of VPC %s: %w", ip.Not, name, err)
					}
					nonnil++
				}
				if ip.VPCSubnet != "" {
					if extName, isExternal := strings.CutPrefix(name, v1beta1.VPCInfoExtPrefix); isExternal {
						return fmt.Errorf("external %s cannot have an IP block with VPC Subnets specified", extName) //nolint:err113
					}
					nonnil++
				}
				if nonnil != 1 {
					return fmt.Errorf("exactly one of cidr, not or vpcSubnet must be set in peering expose IPs of VPC %s", name) //nolint:err113
				}
			}
			for _, as := range expose.As {
				nonnil := 0
				if as.CIDR != "" {
					if _, err := netip.ParsePrefix(as.CIDR); err != nil {
						return fmt.Errorf("invalid CIDR %s in peering expose AS of VPC %s: %w", as.CIDR, name, err)
					}
					nonnil++
				}
				if as.Not != "" {
					if _, err := netip.ParsePrefix(as.Not); err != nil {
						return fmt.Errorf("invalid Not CIDR %s in peering expose AS of VPC %s: %w", as.Not, name, err)
					}
					nonnil++
				}
				if nonnil != 1 {
					return fmt.Errorf("exactly one of cidr or not must be set in peering expose AS of VPC %s", name) //nolint:err113
				}
			}

			if (len(expose.As) == 0) != (expose.NAT == nil) {
				return fmt.Errorf("expose.As and expose.NAT must both be set or both be empty in peering expose of VPC %s", name) //nolint:err113
			}

			if expose.NAT != nil {
				nonNils := 0
				if expose.NAT.Static != nil {
					nonNils++
				}
				if expose.NAT.Masquerade != nil {
					nonNils++
				}
				if expose.NAT.PortForward != nil {
					nonNils++
				}

				if nonNils != 1 {
					return fmt.Errorf("exactly one of masquerade, static, or portForward must be set in NAT section for peering expose of VPC %s", name) //nolint:err113
				}

				if expose.NAT.PortForward != nil {
					if len(expose.NAT.PortForward.Ports) == 0 {
						return fmt.Errorf("at least one port forwarding rule must be set in NAT section for peering expose of VPC %s", name) //nolint:err113
					}

					for idx, entry := range expose.NAT.PortForward.Ports {
						if err := validatePort(entry.Port); err != nil {
							return fmt.Errorf("invalid port %q in port forwarding rule %d in NAT section for peering expose of VPC %s: %w", entry.Port, idx, name, err)
						}

						if err := validatePort(entry.As); err != nil {
							return fmt.Errorf("invalid as %q in port forwarding rule %d in NAT section for peering expose of VPC %s: %w", entry.As, idx, name, err)
						}

						if !slices.Contains(PeeringNATProtocols, entry.Protocol) {
							return fmt.Errorf("invalid protocol %q in port forwarding rule %d in NAT section for peering expose of VPC %s", entry.Protocol, idx, name) //nolint:err113
						}
					}
				}
			}
		}
	}

	if acl := p.Spec.ACL; acl != nil {
		if !slices.Contains(ACLDefaultActions, acl.Default) {
			return fmt.Errorf("invalid default action %q in ACL", acl.Default) //nolint:err113
		}
		for i, rule := range acl.Rules {
			ruleBlob := ""
			if rule.Name != "" {
				if len(kvalidation.IsDNS1123Subdomain(rule.Name)) > 0 {
					return fmt.Errorf("invalid rule name %q in ACL rule %d", rule.Name, i) //nolint:err113
				}
				if len(rule.Name) > 64 {
					return fmt.Errorf("rule name %q in ACL rule %d is too long, must be 64 characters or less", rule.Name, i) //nolint:err113
				}
				ruleBlob = fmt.Sprintf(" (%s)", rule.Name)
			}
			if !slices.Contains(ACLActions, rule.Action) {
				return fmt.Errorf("invalid action %q in ACL rule %d%s", rule.Action, i, ruleBlob) //nolint:err113
			}
			if !slices.Contains(ACLScopes, rule.Scope) {
				return fmt.Errorf("invalid scope %q in ACL rule %d%s", rule.Scope, i, ruleBlob) //nolint:err113
			}
			if rule.From == "" && rule.To == "" {
				return fmt.Errorf("at least one of from and to must be specified in ACL rule %d%s", i, ruleBlob) //nolint:err113
			}
			if rule.From != "" && !slices.Contains(vpcs, rule.From) {
				return fmt.Errorf("invalid from %q in ACL rule %d%s, it has to match one of the two VPCs of the peering: %q", rule.From, i, ruleBlob, vpcs) //nolint:err113
			}
			if rule.To != "" && !slices.Contains(vpcs, rule.To) {
				return fmt.Errorf("invalid to %q in ACL rule %d%s, it has to match one of the two VPCs of the peering: %q", rule.To, i, ruleBlob, vpcs) //nolint:err113
			}
			for _, src := range rule.Match.Source {
				if src.CIDR != "" && src.VPCSubnet != "" {
					return fmt.Errorf("at most one of cidr and vpcSubnet can be specified in source match for rule %d%s", i, ruleBlob) //nolint:err113
				}
				if src.CIDR != "" {
					if _, err := netip.ParsePrefix(src.CIDR); err != nil {
						return fmt.Errorf("invalid source CIDR %q in ACL rule %d%s: %w", src.CIDR, i, ruleBlob, err)
					}
				}
				for _, port := range src.Ports {
					if err := validatePort(port); err != nil {
						return fmt.Errorf("invalid source port %q in ACL rule %d%s: %w", port, i, ruleBlob, err)
					}
				}
			}
			for _, dst := range rule.Match.Destination {
				if dst.CIDR != "" && dst.VPCSubnet != "" {
					return fmt.Errorf("at most one of cidr and vpcSubnet can be specified in destination match for rule %d%s", i, ruleBlob) //nolint:err113
				}
				if dst.CIDR != "" {
					if _, err := netip.ParsePrefix(dst.CIDR); err != nil {
						return fmt.Errorf("invalid destination CIDR %q in ACL rule %d%s: %w", dst.CIDR, i, ruleBlob, err)
					}
				}
				for _, port := range dst.Ports {
					if err := validatePort(port); err != nil {
						return fmt.Errorf("invalid destination port %q in ACL rule %d%s: %w", port, i, ruleBlob, err)
					}
				}
			}
			if !slices.Contains(ACLMatchProtocols, rule.Match.Protocol) {
				if _, err := strconv.Atoi(string(rule.Match.Protocol)); err != nil {
					return fmt.Errorf("invalid protocol %q in ACL rule %d%s: %w", rule.Match.Protocol, i, ruleBlob, err)
				}
			}
			// "6" is the protocol number for TCP
			if rule.Match.TCPFilters != nil && rule.Match.Protocol != ACLMatchProtocolTCP && rule.Match.Protocol != "6" {
				return fmt.Errorf("TCP filters require protocol %q in ACL rule %d%s", ACLMatchProtocolTCP, i, ruleBlob) //nolint:err113
			}
		}
	}
	if kube != nil {
		gwGroup := &GatewayGroup{}
		if err := kube.Get(ctx, kclient.ObjectKey{Name: p.Spec.GatewayGroup, Namespace: p.Namespace}, gwGroup); err != nil {
			if kapierrors.IsNotFound(err) {
				return fmt.Errorf("gateway group %s not found", p.Spec.GatewayGroup) //nolint:err113
			}

			return fmt.Errorf("failed to get gateway group %s: %w", p.Spec.GatewayGroup, err)
		}

		peeringFabric := p.Spec.Topology.Fabric
		if groupFabric := gwGroup.Spec.Topology.Fabric; groupFabric != peeringFabric {
			return fmt.Errorf("peering is in fabric %s but gateway group %s is in fabric %s", peeringFabric, p.Spec.GatewayGroup, groupFabric) //nolint:err113
		}
		// the gateways handling the peering are reachable only from leaves in their domain
		groupDomain := gwGroup.Spec.Topology.Domain
		// a stored gateway group the refresh on fabric-ctrl initialization had to leave alone may have none, and an
		// external without one too would then look like it's in the same domain
		if groupDomain == "" {
			return fmt.Errorf("gateway group %s has no domain", p.Spec.GatewayGroup) //nolint:err113
		}

		if fabricCfg != nil {
			if fabricCfg.ExtraValidators.Peering == nil {
				return fmt.Errorf("peering extra validator is not set") //nolint:err113
			}
			if err := fabricCfg.ExtraValidators.Peering(ctx, kube, p); err != nil {
				return err //nolint:wrapcheck
			}
		}

		peeringVPCs := make(map[string]*v1beta1.VPC, len(p.Spec.Peering))
		// check that the exposed CIDRs actually belong to the VPCs the peering is for
		for vpcName, peering := range p.Spec.Peering {
			// A GatewayPeering could be with an external too; in this case, the name will start with
			// the VPCInfoExtPrefix prefix (currently "ext.")
			if extName, isExt := strings.CutPrefix(vpcName, v1beta1.VPCInfoExtPrefix); isExt {
				var external v1beta1.External
				if err := kube.Get(ctx, ktypes.NamespacedName{Name: extName, Namespace: kmetav1.NamespaceDefault}, &external); err != nil {
					if kapierrors.IsNotFound(err) {
						return fmt.Errorf("external %s not found", extName) //nolint:err113
					}

					return fmt.Errorf("failed to get External %s: %w", extName, err)
				}

				if extFabric := external.Spec.Topology.Fabric; extFabric != peeringFabric {
					return fmt.Errorf("peering is in fabric %s but external %s is in fabric %s", peeringFabric, extName, extFabric) //nolint:err113
				}
				if extDomain := external.Spec.Topology.Domain; extDomain != groupDomain {
					return fmt.Errorf("gateway group %s is in domain %s but external %s is in domain %s", p.Spec.GatewayGroup, groupDomain, extName, extDomain) //nolint:err113
				}

				// checking whether the prefix is part of the external is possible only if the external
				// is static, as we know exactly which prefixes are reachable in that case. For BGP speaking
				// externals there is no way to know that. For simplicity, I'm just skipping the check for both.
				continue
			}
			var vpc v1beta1.VPC
			if err := kube.Get(ctx, ktypes.NamespacedName{Name: vpcName, Namespace: kmetav1.NamespaceDefault}, &vpc); err != nil {
				if kapierrors.IsNotFound(err) {
					return fmt.Errorf("VPC %s not found", vpcName) //nolint:err113
				}

				return fmt.Errorf("failed to get VPC %s: %w", vpcName, err)
			}
			if vpcFabric := vpc.Spec.Topology.Fabric; vpcFabric != peeringFabric {
				return fmt.Errorf("peering is in fabric %s but vpc %s is in fabric %s", peeringFabric, vpcName, vpcFabric) //nolint:err113
			}
			if vpcDomains := vpc.Spec.Topology.Domains; !slices.Contains(vpcDomains, groupDomain) {
				return fmt.Errorf("gateway group %s is in domain %s but vpc %s is in domains %v", p.Spec.GatewayGroup, groupDomain, vpcName, vpcDomains) //nolint:err113
			}

			peeringVPCs[vpcName] = &vpc
			// only the exposes are optional: a nil entry still names a VPC, which must be in this fabric
			if peering == nil {
				continue
			}
			for _, expose := range peering.Expose {
				if expose.DefaultDestination {
					continue
				}
				for _, ip := range expose.IPs {
					if ip.CIDR != "" {
						exposePrefix, err := netip.ParsePrefix(ip.CIDR)
						if err != nil {
							return fmt.Errorf("failed to parse prefix of exposed CIDR %s for VPC %s: %w", ip.CIDR, vpcName, err)
						}
						found := false
						for subnetName, subnet := range vpc.Spec.Subnets {
							subnetPrefix, err := netip.ParsePrefix(subnet.Subnet)
							if err != nil {
								return fmt.Errorf("failed to parse prefix of subnet %s of VPC %s: %w", subnetName, vpcName, err)
							}
							if iputil.IsSubset(exposePrefix, subnetPrefix) {
								found = true

								break
							}
						}
						if !found {
							return fmt.Errorf("CIDR %s is not part of VPC %s", ip.CIDR, vpcName) //nolint:err113
						}
					}
					if ip.VPCSubnet != "" {
						if _, ok := vpc.Spec.Subnets[ip.VPCSubnet]; !ok {
							return fmt.Errorf("VPC subnet %s referenced in peering expose does not exist in VPC %s", ip.VPCSubnet, vpcName) //nolint:err113
						}
					}
				}
			}
		}
		if acl := p.Spec.ACL; acl != nil {
			for i, rule := range acl.Rules {
				from := rule.From
				to := rule.To
				if from == "" {
					if vpcs[0] == to {
						from = vpcs[1]
					} else {
						from = vpcs[0]
					}
				} else if to == "" {
					if vpcs[0] == from {
						to = vpcs[1]
					} else {
						to = vpcs[0]
					}
				}

				for _, src := range rule.Match.Source {
					if src.VPCSubnet != "" {
						if peeringVPCs[from] == nil {
							return fmt.Errorf("source VPC subnet %s referenced in ACL rule %d but the corresponding peering entry %q is not a VPC", src.VPCSubnet, i, from) //nolint:err113
						}
						if _, ok := peeringVPCs[from].Spec.Subnets[src.VPCSubnet]; !ok {
							return fmt.Errorf("source VPC subnet %s referenced in ACL rule %d does not exist in VPC %s", src.VPCSubnet, i, from) //nolint:err113
						}
					}
				}
				for _, dst := range rule.Match.Destination {
					if dst.VPCSubnet != "" {
						if peeringVPCs[to] == nil {
							return fmt.Errorf("destination VPC subnet %s referenced in ACL rule %d but the corresponding peering entry %q is not a VPC", dst.VPCSubnet, i, to) //nolint:err113
						}
						if _, ok := peeringVPCs[to].Spec.Subnets[dst.VPCSubnet]; !ok {
							return fmt.Errorf("destination VPC subnet %s referenced in ACL rule %d does not exist in VPC %s", dst.VPCSubnet, i, to) //nolint:err113
						}
					}
				}
			}
		}
	}

	return nil
}

func validatePort(in string) error {
	if strings.TrimSpace(in) != in {
		return fmt.Errorf("invalid port %q: should not contain leading or trailing whitespace", in) //nolint:err113
	}

	if strings.Contains(in, ",") {
		return fmt.Errorf("invalid port %q: should be a single port or range", in) //nolint:err113
	}

	switch {
	case in == "":
		return fmt.Errorf("port entry should not be empty") //nolint:err113
	case !strings.Contains(in, "-"):
		if port, err := strconv.Atoi(in); err != nil {
			return fmt.Errorf("invalid port %q: %w", in, err)
		} else if port < 1 || port > 65535 {
			return fmt.Errorf("invalid port %d: port should be between 1 and 65535", port) //nolint:err113
		}
	default:
		parts := strings.Split(in, "-")
		if len(parts) != 2 {
			return fmt.Errorf("invalid port range %s: should be in format start-end", in) //nolint:err113
		}

		parts[0] = strings.TrimSpace(parts[0])
		parts[1] = strings.TrimSpace(parts[1])
		if parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("invalid port range %s: both start and end should not be empty", in) //nolint:err113
		}

		start, err := strconv.Atoi(parts[0])
		if err != nil {
			return fmt.Errorf("invalid start port %s: %w", parts[0], err)
		} else if start < 1 || start > 65535 {
			return fmt.Errorf("invalid start port %d: port should be between 1 and 65535", start) //nolint:err113
		}

		end, err := strconv.Atoi(parts[1])
		if err != nil {
			return fmt.Errorf("invalid end port %s: %w", parts[1], err)
		} else if end < 1 || end > 65535 {
			return fmt.Errorf("invalid end port %d: port should be between 1 and 65535", end) //nolint:err113
		}

		if start > end {
			return fmt.Errorf("invalid port range %s: start port %d is greater than end port %d", in, start, end) //nolint:err113
		}
	}

	return nil
}
