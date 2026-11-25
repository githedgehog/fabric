// Copyright 2025 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"context"
	"fmt"
	"net/netip"

	"go.githedgehog.com/fabric/api/meta"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	DefaultGatewayGroup = "default"
)

// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// GatewayGroupTopology is where a GatewayGroup sits in the fabric topology
type GatewayGroupTopology struct {
	// Fabric is the name of the Fabric this GatewayGroup belongs to (if not specified, "default" is used)
	Fabric string `json:"fabric,omitempty"`
	// Domain is the Fabric domain of the gateways in this group (if not specified, "default" is used).
	// Only gateways in that domain can join it, and it is immutable
	Domain string `json:"domain,omitempty"`
}

// GatewayGroupSpec defines the desired state of GatewayGroup
type GatewayGroupSpec struct {
	// Topology is where the GatewayGroup sits in the fabric topology
	Topology GatewayGroupTopology `json:"topology,omitempty"`
	// LoadBalancer holds the settings of the group's load balancers, required before one can use the group
	LoadBalancer *GatewayGroupLoadBalancer `json:"loadBalancer,omitempty"`
}

// GatewayGroupLoadBalancer holds the settings of the group's load balancers
type GatewayGroupLoadBalancer struct {
	// ProbeCIDRs are the blocks health-probe sources are allocated from, one per (gateway, backend VPC)
	ProbeCIDRs []string `json:"probeCIDRs,omitempty"`
}

// GatewayGroupStatus defines the observed state of GatewayGroup.
type GatewayGroupStatus struct {
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	// Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=hedgehog;hh;hhgw,shortName=gwgr
// +kubebuilder:printcolumn:name="Topo",type=string,JSONPath=`.metadata.annotations.fabric\.githedgehog\.com/topology`,priority=0
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`,priority=10
// GatewayGroup is the Schema for the gatewaygroups API
type GatewayGroup struct {
	kmetav1.TypeMeta   `json:",inline"`
	kmetav1.ObjectMeta `json:"metadata,omitzero"`

	// +optional
	Spec GatewayGroupSpec `json:"spec"`
	// +optional
	Status GatewayGroupStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// GatewayGroupList contains a list of GatewayGroup
type GatewayGroupList struct {
	kmetav1.TypeMeta `json:",inline"`
	kmetav1.ListMeta `json:"metadata,omitzero"`
	Items            []GatewayGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &GatewayGroup{}, &GatewayGroupList{})

		return nil
	})
}

func (gg *GatewayGroup) Default() {
	if gg.Namespace == "" {
		gg.Namespace = kmetav1.NamespaceDefault
	}

	if gg.Spec.Topology.Fabric == "" {
		gg.Spec.Topology.Fabric = wiringapi.DefaultFabric
	}
	if gg.Spec.Topology.Domain == "" {
		gg.Spec.Topology.Domain = wiringapi.DefaultFabricDomain
	}

	if gg.Labels == nil {
		gg.Labels = map[string]string{}
	}

	wiringapi.CleanupFabricLabels(gg.Labels)

	gg.Labels[wiringapi.ListLabelFabric(gg.Spec.Topology.Fabric)] = ListLabelValue
	gg.Labels[wiringapi.ListLabelDomain(gg.Spec.Topology.Domain)] = ListLabelValue
	wiringapi.SetTopologyAnnotation(gg, gg.Spec.Topology.Fabric, gg.Spec.Topology.Domain)
}

// validateLoadBalancer checks the probe CIDRs on their own; the checks against VPCs and VIPs are done by the webhook
func (gg *GatewayGroup) validateLoadBalancer(fabricCfg *meta.FabricConfig) error {
	lb := gg.Spec.LoadBalancer
	if lb == nil {
		return nil
	}
	if len(lb.ProbeCIDRs) == 0 {
		return fmt.Errorf("loadBalancer.probeCIDRs must not be empty") //nolint:err113
	}

	prefixes := []netip.Prefix{}
	for _, cidr := range lb.ProbeCIDRs {
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil {
			return fmt.Errorf("invalid loadBalancer probe CIDR %s: %w", cidr, err)
		}
		if !prefix.Addr().Is4() {
			return fmt.Errorf("loadBalancer probe CIDR %s is not IPv4", cidr) //nolint:err113
		}
		if prefix.Masked() != prefix {
			return fmt.Errorf("loadBalancer probe CIDR %s has host bits set", cidr) //nolint:err113
		}
		for _, other := range prefixes {
			if other.Overlaps(prefix) {
				return fmt.Errorf("loadBalancer probe CIDRs %s and %s overlap", other, prefix) //nolint:err113
			}
		}
		if fabricCfg != nil {
			for _, reserved := range fabricCfg.ParsedReservedSubnets() {
				if reserved.Overlaps(prefix) {
					return fmt.Errorf("loadBalancer probe CIDR %s overlaps reserved subnet %s", prefix, reserved) //nolint:err113
				}
			}
		}
		prefixes = append(prefixes, prefix)
	}

	return nil
}

func (gg *GatewayGroup) Validate(ctx context.Context, kube kclient.Reader, fabricCfg *meta.FabricConfig) error {
	if fabricCfg != nil && !fabricCfg.EnableGateway {
		return fmt.Errorf("gateway support is not enabled") //nolint:err113
	}
	if err := meta.ValidateObjectMetadata(gg); err != nil {
		return fmt.Errorf("invalid gatewaygroup: %w", err)
	}

	if err := wiringapi.CheckFabricExists(ctx, kube, gg.Namespace, gg.Spec.Topology.Fabric); err != nil {
		return fmt.Errorf("invalid gateway group: %w", err)
	}
	if gg.Spec.Topology.Domain == "" {
		return fmt.Errorf("invalid gateway group: topology.domain is required") //nolint:err113
	}
	if err := gg.validateLoadBalancer(fabricCfg); err != nil {
		return fmt.Errorf("invalid gateway group: %w", err)
	}

	if fabricCfg != nil && kube != nil {
		fabric, err := wiringapi.GetFabricSpec(ctx, kube, gg.Namespace, gg.Spec.Topology.Fabric)
		if err != nil {
			return fmt.Errorf("getting fabric: %w", err)
		}
		domainName := gg.Spec.Topology.Domain
		if _, exists := fabric.Domains[domainName]; !exists {
			return fmt.Errorf("domain %s not found in fabric %s", domainName, gg.Spec.Topology.Fabric) //nolint:err113
		}
	}

	return nil
}
