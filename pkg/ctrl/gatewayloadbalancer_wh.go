// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package ctrl

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	ktypes "k8s.io/apimachinery/pkg/types"
	kctrl "sigs.k8s.io/controller-runtime"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	gwapi "go.githedgehog.com/fabric/api/gateway/v1alpha1"
	"go.githedgehog.com/fabric/api/meta"
	vpcapi "go.githedgehog.com/fabric/api/vpc/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
)

// +kubebuilder:webhook:path=/mutate-gateway-githedgehog-com-v1alpha1-gatewayloadbalancer,mutating=true,failurePolicy=fail,sideEffects=None,groups=gateway.githedgehog.com,resources=gatewayloadbalancers,verbs=create;update;delete,versions=v1alpha1,name=mgatewayloadbalancer.kb.io,admissionReviewVersions=v1
// +kubebuilder:webhook:path=/validate-gateway-githedgehog-com-v1alpha1-gatewayloadbalancer,mutating=false,failurePolicy=fail,sideEffects=None,groups=gateway.githedgehog.com,resources=gatewayloadbalancers,verbs=create;update;delete,versions=v1alpha1,name=vgatewayloadbalancer.kb.io,admissionReviewVersions=v1

type GatewayLoadBalancerWebhook struct {
	kclient.Reader
	cfg *meta.FabricConfig
}

func SetupGatewayLoadBalancerWebhookWith(mgr kctrl.Manager, cfg *meta.FabricConfig, lock *Lock) error {
	w := &GatewayLoadBalancerWebhook{
		Reader: mgr.GetClient(),
		cfg:    cfg,
	}

	if err := kctrl.NewWebhookManagedBy(mgr, &gwapi.GatewayLoadBalancer{}).
		WithDefaulter(w).
		WithValidator(newLockedValidator[*gwapi.GatewayLoadBalancer](w, lock)).
		Complete(); err != nil {
		return fmt.Errorf("creating webhook: %w", err)
	}

	return nil
}

func (w *GatewayLoadBalancerWebhook) Default(_ context.Context, lb *gwapi.GatewayLoadBalancer) error {
	lb.Default()

	return nil
}

func (w *GatewayLoadBalancerWebhook) ValidateCreate(ctx context.Context, lb *gwapi.GatewayLoadBalancer) (admission.Warnings, error) {
	return nil, lb.Validate(ctx, w.Reader, w.cfg) //nolint:wrapcheck
}

func (w *GatewayLoadBalancerWebhook) ValidateUpdate(ctx context.Context, oldLB *gwapi.GatewayLoadBalancer, newLB *gwapi.GatewayLoadBalancer) (admission.Warnings, error) {
	// the peerings and the flows of a load balancer are tied to where it is and what it listens on
	if oldLB.Spec.Topology.Fabric != newLB.Spec.Topology.Fabric {
		return nil, fmt.Errorf("topology.fabric is immutable") //nolint:err113
	}
	if oldLB.Spec.GatewayGroup != newLB.Spec.GatewayGroup {
		return nil, fmt.Errorf("gatewayGroup is immutable") //nolint:err113
	}
	if oldLB.Spec.IPv4Namespace != newLB.Spec.IPv4Namespace {
		return nil, fmt.Errorf("ipv4Namespace is immutable") //nolint:err113
	}
	if oldLB.Spec.VIP != newLB.Spec.VIP {
		return nil, fmt.Errorf("vip is immutable") //nolint:err113
	}

	if err := newLB.Validate(ctx, w.Reader, w.cfg); err != nil {
		return nil, err //nolint:wrapcheck
	}

	peerings, err := w.peerings(ctx, newLB)
	if err != nil {
		return nil, err
	}
	listeners := map[string]bool{}
	for _, listener := range newLB.Spec.Listeners {
		listeners[listener.Name] = true
	}
	for _, peering := range peerings {
		entry := peering.Spec.Peering[gwapi.LoadBalancerPeerPrefix+newLB.Name]
		if entry == nil {
			continue
		}
		for _, name := range entry.Listeners {
			if !listeners[name] {
				return nil, fmt.Errorf("listener %s is used by peering %s", name, peering.Name) //nolint:err113
			}
		}
	}

	return nil, nil
}

// ValidateDelete refuses deleting a load balancer that a peering still names
func (w *GatewayLoadBalancerWebhook) ValidateDelete(ctx context.Context, lb *gwapi.GatewayLoadBalancer) (admission.Warnings, error) {
	peerings, err := w.peerings(ctx, lb)
	if err != nil {
		return nil, err
	}
	if len(peerings) > 0 {
		return nil, fmt.Errorf("load balancer is used by peering %s", peerings[0].Name) //nolint:err113
	}

	return nil, nil
}

// peerings returns the peerings with the load balancer as a member, sorted by name
func (w *GatewayLoadBalancerWebhook) peerings(ctx context.Context, lb *gwapi.GatewayLoadBalancer) ([]gwapi.GatewayPeering, error) {
	list := &gwapi.GatewayPeeringList{}
	if err := w.List(ctx, list, kclient.MatchingLabels{
		gwapi.ListLabelVPC(gwapi.LoadBalancerPeerPrefix + lb.Name): gwapi.ListLabelValue,
	}); err != nil {
		return nil, fmt.Errorf("listing peerings: %w", err)
	}
	slices.SortFunc(list.Items, func(a, b gwapi.GatewayPeering) int {
		return strings.Compare(a.Name, b.Name)
	})

	return list.Items, nil
}

// listLoadBalancers lists the load balancers matching opts
func listLoadBalancers(ctx context.Context, kube kclient.Reader, opts ...kclient.ListOption) ([]gwapi.GatewayLoadBalancer, error) {
	list := &gwapi.GatewayLoadBalancerList{}
	if err := kube.List(ctx, list, opts...); err != nil {
		return nil, fmt.Errorf("listing load balancers: %w", err)
	}

	return list.Items, nil
}

// checkVPCForLoadBalancers checks a created or updated VPC against the load balancers: its subnets can't cover a VIP
// of its namespace, and the backends in it have to stay inside its subnets, in the load balancer's namespace and
// outside the probe CIDRs of the load balancer's group
func checkVPCForLoadBalancers(ctx context.Context, kube kclient.Reader, vpc *vpcapi.VPC) error {
	prefixes, err := gwapi.VPCPrefixes(vpc)
	if err != nil {
		return err //nolint:wrapcheck
	}

	inNamespace, err := listLoadBalancers(ctx, kube, kclient.MatchingLabels{vpcapi.LabelIPv4NS: vpc.Spec.IPv4Namespace})
	if err != nil {
		return err
	}
	for _, lb := range inNamespace {
		vip, err := netip.ParseAddr(lb.Spec.VIP)
		if err != nil {
			continue // checked when the load balancer was admitted
		}
		for _, prefix := range prefixes {
			if prefix.Contains(vip) {
				return fmt.Errorf("%s covers vip %s of load balancer %s", prefix, vip, lb.Name) //nolint:err113
			}
		}
	}

	withBackends, err := listLoadBalancers(ctx, kube, kclient.MatchingLabels{gwapi.ListLabelVPC(vpc.Name): gwapi.ListLabelValue})
	if err != nil {
		return err
	}
	for _, lb := range withBackends {
		if lb.Spec.IPv4Namespace != vpc.Spec.IPv4Namespace {
			return fmt.Errorf("VPC has backends of load balancer %s in IPv4Namespace %s", lb.Name, lb.Spec.IPv4Namespace) //nolint:err113
		}
		for _, listener := range lb.Spec.Listeners {
			for _, backend := range listener.Backends {
				if backend.VPC != vpc.Name {
					continue
				}
				if err := gwapi.CheckBackendAddress(vpc, backend.IP); err != nil {
					return fmt.Errorf("backend of load balancer %s: %w", lb.Name, err)
				}
				if backend.Probe != nil && backend.Probe.IP != "" {
					if err := gwapi.CheckBackendAddress(vpc, backend.Probe.IP); err != nil {
						return fmt.Errorf("probe of load balancer %s: %w", lb.Name, err)
					}
				}
			}
		}

		group := &gwapi.GatewayGroup{}
		if err := kube.Get(ctx, ktypes.NamespacedName{Name: lb.Spec.GatewayGroup, Namespace: lb.Namespace}, group); err != nil {
			return fmt.Errorf("getting gateway group %s of load balancer %s: %w", lb.Spec.GatewayGroup, lb.Name, err)
		}
		if err := gwapi.CheckProbeCIDRsOutsideVPC(group, vpc); err != nil {
			return err //nolint:wrapcheck
		}
	}

	return nil
}

// checkVPCDeleteForLoadBalancers refuses deleting a VPC with backends of a load balancer
func checkVPCDeleteForLoadBalancers(ctx context.Context, kube kclient.Reader, vpc *vpcapi.VPC) error {
	lbs, err := listLoadBalancers(ctx, kube, kclient.MatchingLabels{gwapi.ListLabelVPC(vpc.Name): gwapi.ListLabelValue})
	if err != nil {
		return err
	}
	if len(lbs) > 0 {
		return fmt.Errorf("VPC has backends of load balancer %s", lbs[0].Name) //nolint:err113
	}

	return nil
}

// checkIPv4NamespaceForLoadBalancers checks that the VIPs of a namespace stay inside its subnets
func checkIPv4NamespaceForLoadBalancers(ctx context.Context, kube kclient.Reader, ns *vpcapi.IPv4Namespace) error {
	lbs, err := listLoadBalancers(ctx, kube, kclient.MatchingLabels{vpcapi.LabelIPv4NS: ns.Name})
	if err != nil {
		return err
	}
	for _, lb := range lbs {
		vip, err := netip.ParseAddr(lb.Spec.VIP)
		if err != nil {
			continue // checked when the load balancer was admitted
		}
		inside, err := gwapi.IsInIPv4Namespace(vip, ns)
		if err != nil {
			return err //nolint:wrapcheck
		}
		if !inside {
			return fmt.Errorf("vip %s of load balancer %s would be outside the IPv4Namespace", vip, lb.Name) //nolint:err113
		}
	}

	return nil
}

// checkIPv4NamespaceDeleteForLoadBalancers refuses deleting a namespace with load balancers
func checkIPv4NamespaceDeleteForLoadBalancers(ctx context.Context, kube kclient.Reader, ns *vpcapi.IPv4Namespace) error {
	lbs, err := listLoadBalancers(ctx, kube, kclient.MatchingLabels{vpcapi.LabelIPv4NS: ns.Name})
	if err != nil {
		return err
	}
	if len(lbs) > 0 {
		return fmt.Errorf("IPv4Namespace has load balancer %s", lbs[0].Name) //nolint:err113
	}

	return nil
}

// groupLoadBalancers returns the load balancers served by the group
func groupLoadBalancers(ctx context.Context, kube kclient.Reader, group *gwapi.GatewayGroup) ([]gwapi.GatewayLoadBalancer, error) {
	lbs, err := listLoadBalancers(ctx, kube, kclient.MatchingLabels{
		wiringapi.ListLabelFabric(group.Spec.Topology.Fabric): gwapi.ListLabelValue,
	})
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(lbs, func(lb gwapi.GatewayLoadBalancer) bool {
		return lb.Spec.GatewayGroup != group.Name
	}), nil
}

// checkGatewayGroupForLoadBalancers checks an updated group against its load balancers: it keeps its load balancer
// settings, and its probe CIDRs stay clear of their VIPs and backend VPCs
func checkGatewayGroupForLoadBalancers(ctx context.Context, kube kclient.Reader, group *gwapi.GatewayGroup) error {
	lbs, err := groupLoadBalancers(ctx, kube, group)
	if err != nil {
		return err
	}
	if len(lbs) == 0 {
		return nil
	}
	if group.Spec.LoadBalancer == nil {
		return fmt.Errorf("loadBalancer settings are needed by load balancer %s", lbs[0].Name) //nolint:err113
	}

	for _, lb := range lbs {
		vip, err := netip.ParseAddr(lb.Spec.VIP)
		if err == nil {
			for _, cidr := range group.Spec.LoadBalancer.ProbeCIDRs {
				if prefix, err := netip.ParsePrefix(cidr); err == nil && prefix.Contains(vip) {
					return fmt.Errorf("probe CIDR %s covers vip %s of load balancer %s", cidr, vip, lb.Name) //nolint:err113
				}
			}
		}
		for _, name := range lb.BackendVPCs() {
			vpc := &vpcapi.VPC{}
			if err := kube.Get(ctx, ktypes.NamespacedName{Name: name, Namespace: lb.Namespace}, vpc); err != nil {
				return fmt.Errorf("getting backend VPC %s of load balancer %s: %w", name, lb.Name, err)
			}
			if err := gwapi.CheckProbeCIDRsOutsideVPC(group, vpc); err != nil {
				return err //nolint:wrapcheck
			}
		}
	}

	return nil
}
