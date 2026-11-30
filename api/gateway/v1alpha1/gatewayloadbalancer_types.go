// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"time"

	"go.githedgehog.com/fabric/api/meta"
	"go.githedgehog.com/fabric/api/vpc/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	kapierrors "k8s.io/apimachinery/pkg/api/errors"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ktypes "k8s.io/apimachinery/pkg/types"
	kvalidation "k8s.io/apimachinery/pkg/util/validation"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// LoadBalancerPeerPrefix marks a load balancer as a GatewayPeering member, as "ext." marks an External
	LoadBalancerPeerPrefix = v1beta1.LoadBalancerPeerPrefix
	// MaxLoadBalancerNameLength keeps "lb.<name>" within the 63 characters of a label name
	MaxLoadBalancerNameLength = 60

	DefaultLoadBalancerTCPIdleTimeout     = 2 * time.Minute
	DefaultLoadBalancerProbePeriodSeconds = 5
	DefaultLoadBalancerProbeTimeoutSecs   = 2
	DefaultLoadBalancerProbeSuccessThresh = 1
	DefaultLoadBalancerProbeFailureThresh = 3
)

// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// GatewayLoadBalancerTopology is where a GatewayLoadBalancer sits in the fabric topology
type GatewayLoadBalancerTopology struct {
	// Fabric is the name of the Fabric this load balancer belongs to (if not specified, "default" is used)
	Fabric string `json:"fabric,omitempty"`
}

// GatewayLoadBalancerSpec defines the desired state of GatewayLoadBalancer
type GatewayLoadBalancerSpec struct {
	// Topology is where the load balancer sits in the fabric topology
	Topology GatewayLoadBalancerTopology `json:"topology,omitempty"`
	// GatewayGroup is the group that serves this load balancer (if not specified, "default" is used)
	GatewayGroup string `json:"gatewayGroup,omitempty"`
	// IPv4Namespace the load balancer and its backend VPCs belong to; the VIP is unique in it
	// (if not specified, "default" is used)
	IPv4Namespace string `json:"ipv4Namespace,omitempty"`
	// VIP is the address the load balancer listens on
	VIP string `json:"vip,omitempty"`
	// Listeners are the ports on the VIP
	Listeners []LoadBalancerListener `json:"listeners,omitempty"`
	// Type selects the forwarding kind, exactly one member is set (packet if none is)
	Type LoadBalancerType `json:"type,omitempty"`
	// Method selects the balancing method, exactly one member is set (roundRobin if none is)
	Method LoadBalancerMethod `json:"method,omitempty"`
	// Probe configures health probing of every backend of every listener
	Probe *LoadBalancerProbe `json:"probe,omitempty"`
}

// LoadBalancerListener is one port on the VIP and the backends it balances across
type LoadBalancerListener struct {
	// Name identifies the listener in GatewayPeering members, unique within the load balancer
	Name string `json:"name,omitempty"`
	// Port on the VIP, (protocol, port) is unique within the load balancer
	Port uint16 `json:"port,omitempty"`
	// Protocol selects the L4 protocol, exactly one member is set
	Protocol LoadBalancerProtocol `json:"protocol,omitempty"`
	// Backends are the real servers
	Backends []LoadBalancerBackend `json:"backends,omitempty"`
}

// LoadBalancerProtocol selects the L4 protocol of a listener
type LoadBalancerProtocol struct {
	TCP *LoadBalancerTCP `json:"tcp,omitempty"`
	// UDP is reserved and not supported yet
	UDP *LoadBalancerUDP `json:"udp,omitempty"`
}

type LoadBalancerTCP struct {
	// IdleTimeout after which established connections are removed from the connection table (2m if not specified)
	IdleTimeout kmetav1.Duration `json:"idleTimeout,omitempty"`
}

// LoadBalancerUDP is reserved
type LoadBalancerUDP struct{}

// LoadBalancerType selects how traffic is forwarded to backends
type LoadBalancerType struct {
	// Packet translates the destination only
	Packet *LoadBalancerPacket `json:"packet,omitempty"`
	// Proxy is reserved and not supported yet
	Proxy *LoadBalancerProxy `json:"proxy,omitempty"`
}

// LoadBalancerPacket has no parameters yet
type LoadBalancerPacket struct{}

// LoadBalancerProxy is reserved
type LoadBalancerProxy struct{}

// LoadBalancerMethod selects how a backend is picked for a new connection
type LoadBalancerMethod struct {
	RoundRobin *LoadBalancerRoundRobin `json:"roundRobin,omitempty"`
	// Weighted is reserved and not supported yet
	Weighted *LoadBalancerWeighted `json:"weighted,omitempty"`
}

type LoadBalancerRoundRobin struct{}

// LoadBalancerWeighted is reserved
type LoadBalancerWeighted struct{}

// LoadBalancerProbe is the health probing of backends: a probe kind, at most one member set (tcp if none is), and timing
type LoadBalancerProbe struct {
	TCP  *LoadBalancerTCPProbe  `json:"tcp,omitempty"`
	ICMP *LoadBalancerICMPProbe `json:"icmp,omitempty"`
	// HTTP is reserved and not supported yet
	HTTP *LoadBalancerHTTPProbe `json:"http,omitempty"`

	// InitialDelaySeconds before the first probe (0 if not specified)
	InitialDelaySeconds uint32 `json:"initialDelaySeconds,omitempty"`
	// PeriodSeconds between probes (5 if not specified)
	PeriodSeconds uint32 `json:"periodSeconds,omitempty"`
	// TimeoutSeconds after which a probe fails (2 if not specified)
	TimeoutSeconds uint32 `json:"timeoutSeconds,omitempty"`
	// SuccessThreshold is the number of passed probes after which a backend is healthy (1 if not specified)
	SuccessThreshold uint32 `json:"successThreshold,omitempty"`
	// FailureThreshold is the number of failed probes after which a backend is unhealthy (3 if not specified)
	FailureThreshold uint32 `json:"failureThreshold,omitempty"`
}

// LoadBalancerTCPProbe is healthy when a connection opens
type LoadBalancerTCPProbe struct {
	// Port to connect to (the backend's port if not specified)
	Port uint16 `json:"port,omitempty"`
}

// LoadBalancerICMPProbe is healthy when an echo request is answered, it proves the host is up, not the service
type LoadBalancerICMPProbe struct{}

// LoadBalancerHTTPProbe is healthy when a GET is answered with an expected status
type LoadBalancerHTTPProbe struct {
	// Port to connect to (the backend's port if not specified)
	Port uint16 `json:"port,omitempty"`
	// Path to request ("/" if not specified)
	Path string `json:"path,omitempty"`
	// Host header (the probed address if not specified)
	Host string `json:"host,omitempty"`
	// ExpectStatus lists the healthy status codes (any 2xx or 3xx if not specified)
	ExpectStatus []uint16 `json:"expectStatus,omitempty"`
}

// LoadBalancerBackend is one real server of a listener
type LoadBalancerBackend struct {
	// VPC the backend lives in, it has to be in the load balancer's IPv4Namespace
	VPC string `json:"vpc,omitempty"`
	// IP of the backend, in one of the VPC's subnets
	IP string `json:"ip,omitempty"`
	// Port of the backend
	Port uint16 `json:"port,omitempty"`
	// Probe overrides where this backend is probed, for a service with a separate health endpoint
	Probe *LoadBalancerBackendProbe `json:"probe,omitempty"`
	// Weight is reserved for the weighted method
	Weight uint32 `json:"weight,omitempty"`
	// Params is reserved for per-backend parameters
	Params *LoadBalancerBackendParams `json:"params,omitempty"`
}

// LoadBalancerBackendProbe is the probe target of one backend, every field defaults to the load balancer's probe and
// the backend's own address
type LoadBalancerBackendProbe struct {
	// IP to probe, in the backend's VPC (the backend's IP if not specified)
	IP string `json:"ip,omitempty"`
	// Port to probe (the probe kind's port, then the backend's port, if not specified), not used by icmp
	Port uint16 `json:"port,omitempty"`
	// HTTP overrides the path and host of an http probe for this backend
	HTTP *LoadBalancerHTTPProbeTarget `json:"http,omitempty"`
}

type LoadBalancerHTTPProbeTarget struct {
	Path string `json:"path,omitempty"`
	Host string `json:"host,omitempty"`
}

// LoadBalancerBackendParams is reserved
type LoadBalancerBackendParams struct{}

// GatewayLoadBalancerStatus defines the observed state of GatewayLoadBalancer
type GatewayLoadBalancerStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=hedgehog;hh;hhgw,shortName=gwlb
// +kubebuilder:printcolumn:name="VIP",type=string,JSONPath=`.spec.vip`,priority=0
// +kubebuilder:printcolumn:name="IPv4NS",type=string,JSONPath=`.spec.ipv4Namespace`,priority=0
// +kubebuilder:printcolumn:name="Group",type=string,JSONPath=`.spec.gatewayGroup`,priority=0
// +kubebuilder:printcolumn:name="Topo",type=string,JSONPath=`.metadata.annotations.fabric\.githedgehog\.com/topology`,priority=0
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`,priority=10
// GatewayLoadBalancer is a VIP balanced by the gateways across backends in VPCs, reached through a GatewayPeering with
// it as a "lb.<name>" member
type GatewayLoadBalancer struct {
	kmetav1.TypeMeta   `json:",inline"`
	kmetav1.ObjectMeta `json:"metadata,omitzero"`

	// +optional
	Spec GatewayLoadBalancerSpec `json:"spec"`
	// +optional
	Status GatewayLoadBalancerStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// GatewayLoadBalancerList contains a list of GatewayLoadBalancer
type GatewayLoadBalancerList struct {
	kmetav1.TypeMeta `json:",inline"`
	kmetav1.ListMeta `json:"metadata,omitzero"`
	Items            []GatewayLoadBalancer `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &GatewayLoadBalancer{}, &GatewayLoadBalancerList{})

		return nil
	})
}

// BackendVPCs returns the sorted VPCs of all backends of all listeners
func (lb *GatewayLoadBalancer) BackendVPCs() []string {
	vpcs := []string{}
	for _, listener := range lb.Spec.Listeners {
		for _, backend := range listener.Backends {
			vpcs = append(vpcs, backend.VPC)
		}
	}
	slices.Sort(vpcs)

	return slices.Compact(vpcs)
}

func (lb *GatewayLoadBalancer) Default() {
	if lb.Namespace == "" {
		lb.Namespace = kmetav1.NamespaceDefault
	}
	if lb.Labels == nil {
		lb.Labels = map[string]string{}
	}

	if lb.Spec.Topology.Fabric == "" {
		lb.Spec.Topology.Fabric = wiringapi.DefaultFabric
	}
	if lb.Spec.GatewayGroup == "" {
		lb.Spec.GatewayGroup = DefaultGatewayGroup
	}
	if lb.Spec.IPv4Namespace == "" {
		lb.Spec.IPv4Namespace = v1beta1.DefaultIPv4Namespace
	}

	for idx := range lb.Spec.Listeners {
		if tcp := lb.Spec.Listeners[idx].Protocol.TCP; tcp != nil && tcp.IdleTimeout.Duration == 0 {
			tcp.IdleTimeout.Duration = DefaultLoadBalancerTCPIdleTimeout
		}
	}
	if lb.Spec.Type.Packet == nil && lb.Spec.Type.Proxy == nil {
		lb.Spec.Type.Packet = &LoadBalancerPacket{}
	}
	if lb.Spec.Method.RoundRobin == nil && lb.Spec.Method.Weighted == nil {
		lb.Spec.Method.RoundRobin = &LoadBalancerRoundRobin{}
	}

	if lb.Spec.Probe == nil {
		lb.Spec.Probe = &LoadBalancerProbe{}
	}
	probe := lb.Spec.Probe
	if probe.TCP == nil && probe.ICMP == nil && probe.HTTP == nil {
		probe.TCP = &LoadBalancerTCPProbe{}
	}
	if probe.PeriodSeconds == 0 {
		probe.PeriodSeconds = DefaultLoadBalancerProbePeriodSeconds
	}
	if probe.TimeoutSeconds == 0 {
		probe.TimeoutSeconds = DefaultLoadBalancerProbeTimeoutSecs
	}
	if probe.SuccessThreshold == 0 {
		probe.SuccessThreshold = DefaultLoadBalancerProbeSuccessThresh
	}
	if probe.FailureThreshold == 0 {
		probe.FailureThreshold = DefaultLoadBalancerProbeFailureThresh
	}

	wiringapi.CleanupFabricLabels(lb.Labels)
	for key := range lb.Labels {
		if strings.HasPrefix(key, ListLabelPrefix("vpc")) || strings.HasPrefix(key, v1beta1.LabelIPv4NS) {
			delete(lb.Labels, key)
		}
	}

	lb.Labels[wiringapi.ListLabelFabric(lb.Spec.Topology.Fabric)] = ListLabelValue
	wiringapi.SetTopologyAnnotation(lb, lb.Spec.Topology.Fabric)
	lb.Labels[v1beta1.LabelIPv4NS] = lb.Spec.IPv4Namespace
	// so that a VPC can find the load balancers with backends in it
	for _, vpc := range lb.BackendVPCs() {
		lb.Labels[ListLabelVPC(vpc)] = ListLabelValue
	}
}

// Validate checks the load balancer on its own; the checks against other objects are done by the webhook
func (lb *GatewayLoadBalancer) Validate(ctx context.Context, kube kclient.Reader, fabricCfg *meta.FabricConfig) error {
	if fabricCfg != nil && !fabricCfg.EnableGateway {
		return fmt.Errorf("gateway support is not enabled") //nolint:err113
	}
	if err := meta.ValidateObjectMetadata(lb); err != nil {
		return fmt.Errorf("invalid gateway load balancer: %w", err)
	}
	if len(lb.Name) > MaxLoadBalancerNameLength {
		return fmt.Errorf("name %s is too long, must be <= %d characters", lb.Name, MaxLoadBalancerNameLength) //nolint:err113
	}
	if err := wiringapi.CheckFabricExists(ctx, kube, lb.Namespace, lb.Spec.Topology.Fabric); err != nil {
		return fmt.Errorf("invalid gateway load balancer: %w", err)
	}
	if lb.Spec.GatewayGroup == "" {
		return fmt.Errorf("gatewayGroup is required") //nolint:err113
	}
	if lb.Spec.IPv4Namespace == "" {
		return fmt.Errorf("ipv4Namespace is required") //nolint:err113
	}

	if err := validateHostIPv4(lb.Spec.VIP); err != nil {
		return fmt.Errorf("invalid vip: %w", err)
	}

	if err := lb.validateListeners(); err != nil {
		return err
	}

	if lb.Spec.Type.Packet == nil || lb.Spec.Type.Proxy != nil {
		return fmt.Errorf("type must be packet, proxy is not supported yet") //nolint:err113
	}
	if lb.Spec.Method.RoundRobin == nil || lb.Spec.Method.Weighted != nil {
		return fmt.Errorf("method must be roundRobin, weighted is not supported yet") //nolint:err113
	}

	if err := lb.validateProbe(); err != nil {
		return err
	}

	if kube != nil {
		return lb.validateAgainst(ctx, kube, fabricCfg)
	}

	return nil
}

// validateAgainst checks the load balancer against its group, namespace, VPCs and the other load balancers
func (lb *GatewayLoadBalancer) validateAgainst(ctx context.Context, kube kclient.Reader, fabricCfg *meta.FabricConfig) error {
	vip := netip.MustParseAddr(lb.Spec.VIP) // checked by Validate

	group := &GatewayGroup{}
	if err := kube.Get(ctx, ktypes.NamespacedName{Name: lb.Spec.GatewayGroup, Namespace: lb.Namespace}, group); err != nil {
		if kapierrors.IsNotFound(err) {
			return fmt.Errorf("gateway group %s not found", lb.Spec.GatewayGroup) //nolint:err113
		}

		return fmt.Errorf("getting gateway group %s: %w", lb.Spec.GatewayGroup, err)
	}
	if group.Spec.Topology.Fabric != lb.Spec.Topology.Fabric {
		return fmt.Errorf("load balancer is in fabric %s but gateway group %s is in fabric %s", lb.Spec.Topology.Fabric, group.Name, group.Spec.Topology.Fabric) //nolint:err113
	}
	if group.Spec.LoadBalancer == nil {
		return fmt.Errorf("gateway group %s has no loadBalancer.probeCIDRs", group.Name) //nolint:err113
	}
	for _, cidr := range group.Spec.LoadBalancer.ProbeCIDRs {
		if prefix, err := netip.ParsePrefix(cidr); err == nil && prefix.Contains(vip) {
			return fmt.Errorf("vip %s is inside probe CIDR %s of gateway group %s", vip, cidr, group.Name) //nolint:err113
		}
	}

	ns := &v1beta1.IPv4Namespace{}
	if err := kube.Get(ctx, ktypes.NamespacedName{Name: lb.Spec.IPv4Namespace, Namespace: lb.Namespace}, ns); err != nil {
		if kapierrors.IsNotFound(err) {
			return fmt.Errorf("IPv4Namespace %s not found", lb.Spec.IPv4Namespace) //nolint:err113
		}

		return fmt.Errorf("getting IPv4Namespace %s: %w", lb.Spec.IPv4Namespace, err)
	}
	if ns.Spec.Topology.Fabric != lb.Spec.Topology.Fabric {
		return fmt.Errorf("load balancer is in fabric %s but IPv4Namespace %s is in fabric %s", lb.Spec.Topology.Fabric, ns.Name, ns.Spec.Topology.Fabric) //nolint:err113
	}
	inside, err := IsInIPv4Namespace(vip, ns)
	if err != nil {
		return err
	}
	if !inside {
		return fmt.Errorf("vip %s is not inside the subnets of IPv4Namespace %s", vip, ns.Name) //nolint:err113
	}
	if fabricCfg != nil {
		for _, reserved := range fabricCfg.ParsedReservedSubnets() {
			if reserved.Contains(vip) {
				return fmt.Errorf("vip %s is inside reserved subnet %s", vip, reserved) //nolint:err113
			}
		}
	}

	inNamespace := kclient.MatchingLabels{v1beta1.LabelIPv4NS: ns.Name}

	vpcs := &v1beta1.VPCList{}
	if err := kube.List(ctx, vpcs, inNamespace); err != nil {
		return fmt.Errorf("listing VPCs: %w", err)
	}
	for _, vpc := range vpcs.Items {
		prefixes, err := VPCPrefixes(&vpc)
		if err != nil {
			return err
		}
		for _, prefix := range prefixes {
			if prefix.Contains(vip) {
				return fmt.Errorf("vip %s is inside %s of VPC %s", vip, prefix, vpc.Name) //nolint:err113
			}
		}
	}

	others := &GatewayLoadBalancerList{}
	if err := kube.List(ctx, others, inNamespace); err != nil {
		return fmt.Errorf("listing load balancers: %w", err)
	}
	for _, other := range others.Items {
		if other.Name != lb.Name && other.Spec.VIP == lb.Spec.VIP {
			return fmt.Errorf("vip %s is used by load balancer %s", vip, other.Name) //nolint:err113
		}
	}

	return lb.validateBackendsAgainst(ctx, kube, group, ns)
}

// validateBackendsAgainst checks every backend against its VPC
func (lb *GatewayLoadBalancer) validateBackendsAgainst(ctx context.Context, kube kclient.Reader, group *GatewayGroup, ns *v1beta1.IPv4Namespace) error {
	vpcs := map[string]*v1beta1.VPC{}
	for _, name := range lb.BackendVPCs() {
		vpc := &v1beta1.VPC{}
		if err := kube.Get(ctx, ktypes.NamespacedName{Name: name, Namespace: lb.Namespace}, vpc); err != nil {
			if kapierrors.IsNotFound(err) {
				return fmt.Errorf("backend VPC %s not found", name) //nolint:err113
			}

			return fmt.Errorf("getting backend VPC %s: %w", name, err)
		}
		if vpc.Spec.Topology.Fabric != lb.Spec.Topology.Fabric {
			return fmt.Errorf("backend VPC %s is in fabric %s, not %s", name, vpc.Spec.Topology.Fabric, lb.Spec.Topology.Fabric) //nolint:err113
		}
		if vpc.Spec.IPv4Namespace != ns.Name {
			return fmt.Errorf("backend VPC %s is in IPv4Namespace %s, not %s", name, vpc.Spec.IPv4Namespace, ns.Name) //nolint:err113
		}
		if !slices.Contains(vpc.Spec.Topology.Domains, group.Spec.Topology.Domain) {
			return fmt.Errorf("backend VPC %s is not in domain %s of gateway group %s", name, group.Spec.Topology.Domain, group.Name) //nolint:err113
		}
		if err := CheckProbeCIDRsOutsideVPC(group, vpc); err != nil {
			return err
		}
		vpcs[name] = vpc
	}

	for _, listener := range lb.Spec.Listeners {
		for _, backend := range listener.Backends {
			vpc := vpcs[backend.VPC]
			if err := CheckBackendAddress(vpc, backend.IP); err != nil {
				return fmt.Errorf("listener %s backend %s: %w", listener.Name, backend.IP, err)
			}
			if backend.Probe != nil && backend.Probe.IP != "" {
				if err := CheckBackendAddress(vpc, backend.Probe.IP); err != nil {
					return fmt.Errorf("listener %s backend %s probe: %w", listener.Name, backend.IP, err)
				}
			}
		}
	}

	return nil
}

// CheckProbeCIDRsOutsideVPC checks that the probe sources of the group can't take an address of the VPC, as they are
// advertised into it
func CheckProbeCIDRsOutsideVPC(group *GatewayGroup, vpc *v1beta1.VPC) error {
	if group.Spec.LoadBalancer == nil {
		return nil
	}
	prefixes, err := VPCPrefixes(vpc)
	if err != nil {
		return err
	}
	for _, cidr := range group.Spec.LoadBalancer.ProbeCIDRs {
		probe, err := netip.ParsePrefix(cidr)
		if err != nil {
			return fmt.Errorf("parsing probe CIDR %s of gateway group %s: %w", cidr, group.Name, err)
		}
		for _, prefix := range prefixes {
			if prefix.Overlaps(probe) {
				return fmt.Errorf("probe CIDR %s of gateway group %s overlaps %s of VPC %s", cidr, group.Name, prefix, vpc.Name) //nolint:err113
			}
		}
	}

	return nil
}

// IsInIPv4Namespace tells if addr is inside one of the subnets of the IPv4Namespace
func IsInIPv4Namespace(addr netip.Addr, ns *v1beta1.IPv4Namespace) (bool, error) {
	for _, subnet := range ns.Spec.Subnets {
		prefix, err := netip.ParsePrefix(subnet)
		if err != nil {
			return false, fmt.Errorf("parsing subnet %s of IPv4Namespace %s: %w", subnet, ns.Name, err)
		}
		if prefix.Contains(addr) {
			return true, nil
		}
	}

	return false, nil
}

// VPCPrefixes returns the subnets of a VPC and the extra prefixes of its hostBGP subnets
func VPCPrefixes(vpc *v1beta1.VPC) ([]netip.Prefix, error) {
	prefixes := []netip.Prefix{}
	for name, subnet := range vpc.Spec.Subnets {
		if subnet == nil {
			continue
		}
		prefix, err := netip.ParsePrefix(subnet.Subnet)
		if err != nil {
			return nil, fmt.Errorf("parsing subnet %s of VPC %s: %w", name, vpc.Name, err)
		}
		prefixes = append(prefixes, prefix)
		for extra := range subnet.HostBGPExtraPrefixes {
			prefix, err := netip.ParsePrefix(extra)
			if err != nil {
				return nil, fmt.Errorf("parsing hostBGP extra prefix %s of VPC %s: %w", extra, vpc.Name, err)
			}
			prefixes = append(prefixes, prefix)
		}
	}

	return prefixes, nil
}

// CheckBackendAddress checks that ip is a host of one of the VPC's subnets: not its network, broadcast or gateway
// address
func CheckBackendAddress(vpc *v1beta1.VPC, ip string) error {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return fmt.Errorf("parsing %q: %w", ip, err)
	}
	for name, subnet := range vpc.Spec.Subnets {
		if subnet == nil {
			continue
		}
		prefix, err := netip.ParsePrefix(subnet.Subnet)
		if err != nil {
			return fmt.Errorf("parsing subnet %s of VPC %s: %w", name, vpc.Name, err)
		}
		if !prefix.Contains(addr) {
			continue
		}
		if subnet.Gateway == ip {
			return fmt.Errorf("%s is the gateway of subnet %s of VPC %s", ip, name, vpc.Name) //nolint:err113
		}
		// /31 and /32 have no network and broadcast addresses
		if prefix.Bits() <= 30 && (addr == prefix.Masked().Addr() || addr == lastAddr(prefix)) {
			return fmt.Errorf("%s is the network or broadcast address of subnet %s of VPC %s", ip, name, vpc.Name) //nolint:err113
		}

		return nil
	}

	return fmt.Errorf("%s is not inside any subnet of VPC %s", ip, vpc.Name) //nolint:err113
}

// lastAddr returns the last address of an IPv4 prefix
func lastAddr(prefix netip.Prefix) netip.Addr {
	addr := prefix.Masked().Addr().As4()
	binary.BigEndian.PutUint32(addr[:], binary.BigEndian.Uint32(addr[:])|^uint32(0)>>prefix.Bits())

	return netip.AddrFrom4(addr)
}

func (lb *GatewayLoadBalancer) validateListeners() error {
	if len(lb.Spec.Listeners) == 0 {
		return fmt.Errorf("at least one listener is required") //nolint:err113
	}

	names := map[string]bool{}
	ports := map[string]bool{}
	for _, listener := range lb.Spec.Listeners {
		if errs := kvalidation.IsDNS1123Label(listener.Name); len(errs) > 0 {
			return fmt.Errorf("invalid listener name %q: %s", listener.Name, strings.Join(errs, ", ")) //nolint:err113
		}
		if names[listener.Name] {
			return fmt.Errorf("duplicate listener name %q", listener.Name) //nolint:err113
		}
		names[listener.Name] = true

		if listener.Port == 0 {
			return fmt.Errorf("listener %s: port is required", listener.Name) //nolint:err113
		}

		proto := listener.Protocol
		if (proto.TCP != nil) == (proto.UDP != nil) {
			return fmt.Errorf("listener %s: exactly one of tcp or udp must be set in protocol", listener.Name) //nolint:err113
		}
		if proto.UDP != nil {
			return fmt.Errorf("listener %s: udp is not supported yet", listener.Name) //nolint:err113
		}
		if proto.TCP.IdleTimeout.Duration < 0 {
			return fmt.Errorf("listener %s: tcp idleTimeout must not be negative", listener.Name) //nolint:err113
		}
		key := fmt.Sprintf("tcp/%d", listener.Port)
		if ports[key] {
			return fmt.Errorf("listener %s: port %s is used by another listener", listener.Name, key) //nolint:err113
		}
		ports[key] = true

		if err := lb.validateBackends(listener); err != nil {
			return err
		}
	}

	return nil
}

func (lb *GatewayLoadBalancer) validateBackends(listener LoadBalancerListener) error {
	if len(listener.Backends) == 0 {
		return fmt.Errorf("listener %s: at least one backend is required", listener.Name) //nolint:err113
	}

	seen := map[string]bool{}
	for _, backend := range listener.Backends {
		where := fmt.Sprintf("listener %s backend %s/%s:%d", listener.Name, backend.VPC, backend.IP, backend.Port)

		if backend.VPC == "" {
			return fmt.Errorf("%s: vpc is required", where) //nolint:err113
		}
		if err := validateHostIPv4(backend.IP); err != nil {
			return fmt.Errorf("%s: invalid ip: %w", where, err)
		}
		if backend.Port == 0 {
			return fmt.Errorf("%s: port is required", where) //nolint:err113
		}
		key := fmt.Sprintf("%s/%s:%d", backend.VPC, backend.IP, backend.Port)
		if seen[key] {
			return fmt.Errorf("%s: duplicate backend", where) //nolint:err113
		}
		seen[key] = true

		if backend.Weight != 0 {
			return fmt.Errorf("%s: weight is not supported yet", where) //nolint:err113
		}
		if backend.Params != nil {
			return fmt.Errorf("%s: params are not supported yet", where) //nolint:err113
		}

		if probe := backend.Probe; probe != nil {
			if probe.IP != "" {
				if err := validateHostIPv4(probe.IP); err != nil {
					return fmt.Errorf("%s: invalid probe ip: %w", where, err)
				}
			}
			if probe.Port != 0 && lb.Spec.Probe != nil && lb.Spec.Probe.ICMP != nil {
				return fmt.Errorf("%s: probe port is not used by an icmp probe", where) //nolint:err113
			}
			if probe.HTTP != nil && (lb.Spec.Probe == nil || lb.Spec.Probe.HTTP == nil) {
				return fmt.Errorf("%s: probe http is only allowed with an http probe", where) //nolint:err113
			}
		}
	}

	return nil
}

func (lb *GatewayLoadBalancer) validateProbe() error {
	probe := lb.Spec.Probe
	if probe == nil {
		return fmt.Errorf("probe is required") //nolint:err113
	}

	kinds := 0
	for _, set := range []bool{probe.TCP != nil, probe.ICMP != nil, probe.HTTP != nil} {
		if set {
			kinds++
		}
	}
	if kinds != 1 {
		return fmt.Errorf("exactly one of tcp, icmp or http must be set in probe") //nolint:err113
	}
	if probe.HTTP != nil {
		return fmt.Errorf("http probe is not supported yet") //nolint:err113
	}

	if probe.PeriodSeconds == 0 || probe.TimeoutSeconds == 0 {
		return fmt.Errorf("probe periodSeconds and timeoutSeconds must be positive") //nolint:err113
	}
	if probe.SuccessThreshold == 0 || probe.FailureThreshold == 0 {
		return fmt.Errorf("probe successThreshold and failureThreshold must be positive") //nolint:err113
	}

	return nil
}

// validateHostIPv4 checks an address that can be a host: IPv4, not unspecified, loopback, multicast or link-local
func validateHostIPv4(s string) error {
	if s == "" {
		return fmt.Errorf("address is required") //nolint:err113
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return fmt.Errorf("parsing %q: %w", s, err)
	}
	if !addr.Is4() {
		return fmt.Errorf("%s is not an IPv4 address", s) //nolint:err113
	}
	if addr.IsUnspecified() || addr.IsLoopback() || addr.IsMulticast() || addr.IsLinkLocalUnicast() ||
		addr == netip.AddrFrom4([4]byte{255, 255, 255, 255}) {
		return fmt.Errorf("%s is not a usable host address", s) //nolint:err113
	}

	return nil
}
