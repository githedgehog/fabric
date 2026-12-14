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
	"maps"
	"net/netip"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"go.githedgehog.com/fabric/api/meta"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	kapierrors "k8s.io/apimachinery/pkg/api/errors"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ktypes "k8s.io/apimachinery/pkg/types"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

const (
	AnnotationVPCAttachmentP2PLink = "fabric.githedgehog.com/p2p-link"
)

// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// VPCAttachmentTopology is where a VPCAttachment sits in the fabric topology
type VPCAttachmentTopology struct {
	// Fabric is the name of the Fabric this VPCAttachment belongs to (if not specified, "default" is used)
	Fabric string `json:"fabric,omitempty"`
}

// VPCAttachmentSpec defines the desired state of VPCAttachment
type VPCAttachmentSpec struct {
	// Topology is where the VPCAttachment sits in the fabric topology
	Topology VPCAttachmentTopology `json:"topology,omitempty"`
	// Subnet is the full name of the VPC subnet to attach to, such as "vpc-1/default"
	Subnet string `json:"subnet,omitempty"`
	// Connection is the name of the connection to attach to the VPC
	Connection string `json:"connection,omitempty"`
	// NativeVLAN is the flag to indicate if the native VLAN should be used for attaching the VPC subnet
	NativeVLAN bool `json:"nativeVLAN,omitempty"`
}

// VPCAttachmentStatus defines the observed state of VPCAttachment
type VPCAttachmentStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=hedgehog;hh;hhfc,shortName=vpcattach
// +kubebuilder:printcolumn:name="Topo",type=string,JSONPath=`.metadata.annotations.fabric\.githedgehog\.com/topology`,priority=0
// +kubebuilder:printcolumn:name="VPCSUBNET",type=string,JSONPath=`.spec.subnet`,priority=0
// +kubebuilder:printcolumn:name="Connection",type=string,JSONPath=`.spec.connection`,priority=0
// +kubebuilder:printcolumn:name="NativeVLAN",type=string,JSONPath=`.spec.nativeVLAN`,priority=0
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`,priority=10
// VPCAttachment is the Schema for the vpcattachments API
type VPCAttachment struct {
	kmetav1.TypeMeta   `json:",inline"`
	kmetav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the desired state of the VPCAttachment
	Spec VPCAttachmentSpec `json:"spec,omitempty"`
	// Status is the observed state of the VPCAttachment
	Status VPCAttachmentStatus `json:"status,omitempty"`
}

const KindVPCAttachment = "VPCAttachment"

// +kubebuilder:object:root=true

// VPCAttachmentList contains a list of VPCAttachment
type VPCAttachmentList struct {
	kmetav1.TypeMeta `json:",inline"`
	kmetav1.ListMeta `json:"metadata,omitempty"`
	Items            []VPCAttachment `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &VPCAttachment{}, &VPCAttachmentList{})

		return nil
	})
}

var (
	_ meta.Object     = (*VPCAttachment)(nil)
	_ meta.ObjectList = (*VPCAttachmentList)(nil)
)

func (attachList *VPCAttachmentList) GetItems() []meta.Object {
	items := make([]meta.Object, len(attachList.Items))
	for i := range attachList.Items {
		items[i] = &attachList.Items[i]
	}

	return items
}

func (s *VPCAttachmentSpec) VPCName() string {
	return strings.SplitN(s.Subnet, "/", 2)[0]
}

func (s *VPCAttachmentSpec) SubnetName() string {
	parts := strings.SplitN(s.Subnet, "/", 2)
	if len(parts) == 1 {
		return DefaultSubnetName
	}
	if parts[1] == "" {
		return DefaultSubnetName
	}

	return parts[1]
}

func (s *VPCAttachmentSpec) Labels() map[string]string {
	labels := map[string]string{
		LabelVPC:                  s.VPCName(),
		LabelSubnet:               s.SubnetName(),
		wiringapi.LabelConnection: s.Connection,
	}

	if s.NativeVLAN {
		labels[LabelNativeVLAN] = LabelNativeVLANValue
	}

	return labels
}

func (attach *VPCAttachment) Default() {
	meta.DefaultObjectMetadata(attach)

	if attach.Spec.Topology.Fabric == "" {
		attach.Spec.Topology.Fabric = wiringapi.DefaultFabric
	}

	parts := strings.SplitN(attach.Spec.Subnet, "/", 2)
	if len(parts[0]) == 0 {
		return // it'll be handled in validation stage
	}
	if len(parts) == 1 {
		attach.Spec.Subnet = parts[0] + "/" + DefaultSubnetName
	}

	if attach.Labels == nil {
		attach.Labels = map[string]string{}
	}

	wiringapi.CleanupFabricLabels(attach.Labels)

	maps.Copy(attach.Labels, attach.Spec.Labels())

	attach.Labels[wiringapi.ListLabelFabric(attach.Spec.Topology.Fabric)] = ListLabelValue
	wiringapi.SetTopologyAnnotation(attach, attach.Spec.Topology.Fabric)
}

func (attach *VPCAttachment) Validate(ctx context.Context, kube kclient.Reader, _ *meta.FabricConfig) (admission.Warnings, error) {
	if err := meta.ValidateObjectMetadata(attach); err != nil {
		return nil, errors.Wrapf(err, "failed to validate metadata")
	}

	if err := wiringapi.CheckFabricExists(ctx, kube, attach.Namespace, attach.Spec.Topology.Fabric); err != nil {
		return nil, fmt.Errorf("failed to validate fabric: %w", err)
	}

	if attach.Spec.Subnet == "" {
		return nil, errors.Errorf("subnet is required")
	}
	parts := strings.SplitN(attach.Spec.Subnet, "/", 2)
	if len(parts[0]) == 0 {
		return nil, errors.Errorf("subnet should be in <vpc>/<subnet> format, vpc is missing")
	}
	if len(parts) == 1 {
		return nil, errors.Errorf("subnet should be in <vpc>/<subnet> format, subnet is missing")
	}
	vpcName, subnet := parts[0], parts[1]

	if attach.Spec.Connection == "" {
		return nil, errors.Errorf("connection is required")
	}

	if attach.Annotations != nil {
		if p2pStr, ok := attach.Annotations[AnnotationVPCAttachmentP2PLink]; ok {
			if p2pStr == "" {
				return nil, fmt.Errorf("empty p2p link annotation subnet") //nolint:err113
			}
			p2p, err := netip.ParsePrefix(p2pStr)
			if err != nil {
				return nil, fmt.Errorf("p2p link annotation subnet should be a valid prefix, got: %q: %w", p2pStr, err)
			}
			if !p2p.IsValid() || !p2p.Addr().Is4() || p2p.Bits() != 31 {
				return nil, fmt.Errorf("p2p link annotation subnet must be a valid IPv4 /31 prefix, got: %q", p2pStr) //nolint:err113
			}
		}
	}

	if kube != nil {
		vpc := &VPC{}
		err := kube.Get(ctx, ktypes.NamespacedName{Name: vpcName, Namespace: attach.Namespace}, vpc)
		if kapierrors.IsNotFound(err) {
			return nil, errors.Errorf("vpc %s not found", vpcName)
		}
		if err != nil {
			return nil, errors.Wrapf(err, "failed to get vpc %s", vpcName) // TODO replace with some internal error to not expose to the user
		}
		// a stored VPC the refresh on fabric-ctrl initialization had to leave alone may have none, and the switch
		// domains check below would pass when there's nothing to compare
		if len(vpc.Spec.Topology.Domains) == 0 {
			return nil, fmt.Errorf("vpc %s has no domains", vpcName) //nolint:err113
		}
		if vpc.Spec.Subnets == nil || vpc.Spec.Subnets[subnet] == nil {
			return nil, errors.Errorf("subnet %s not found in vpc %s", subnet, vpcName)
		}
		subnetSpec := vpc.Spec.Subnets[subnet]

		conn := &wiringapi.Connection{}
		err = kube.Get(ctx, ktypes.NamespacedName{Name: attach.Spec.Connection, Namespace: attach.Namespace}, conn)
		if kapierrors.IsNotFound(err) {
			return nil, errors.Errorf("connection %s not found", attach.Spec.Connection)
		}
		if err != nil {
			return nil, errors.Wrapf(err, "failed to get connection %s", attach.Spec.Connection) // TODO replace with some internal error to not expose to the user
		}

		attachFabric := attach.Spec.Topology.Fabric
		if vpcFabric := vpc.Spec.Topology.Fabric; vpcFabric != attachFabric {
			return nil, fmt.Errorf("attachment is in fabric %s but vpc %s is in fabric %s", attachFabric, vpcName, vpcFabric) //nolint:err113
		}
		if connFabric := conn.Spec.Topology.Fabric; connFabric != attachFabric {
			return nil, fmt.Errorf("attachment is in fabric %s but connection %s is in fabric %s", attachFabric, attach.Spec.Connection, connFabric) //nolint:err113
		}

		if conn.Spec.ESLAG != nil && vpc.Spec.Mode != VPCModeL2VNI {
			return nil, errors.Errorf("vpc mode %s is not supported for ESLAG connections", vpc.Spec.Mode)
		}
		if subnetSpec.HostBGP {
			if conn.Spec.Unbundled == nil {
				return nil, errors.Errorf("only unbundled links can be used to attach to a hostBGP subnet")
			}
			if attach.Spec.NativeVLAN {
				return nil, errors.Errorf("native VLAN is not supported for hostBGP subnets, use vlan=0 in the VPC subnet spec instead")
			}
		}

		var switchNames []string
		if conn.Spec.Unbundled != nil || conn.Spec.Bundled != nil || conn.Spec.ESLAG != nil {
			switchNames, _, _, _, err = conn.Spec.Endpoints()
			if err != nil {
				return nil, errors.Wrapf(err, "failed to get endpoints for connection %s", attach.Spec.Connection) // TODO replace with some internal error to not expose to the user
			}
		} else {
			return nil, errors.Errorf("vpc can be attached only to Unbundled, Bundled or ESLAG connections")
		}

		if len(switchNames) == 0 {
			return nil, errors.Errorf("connection %s has no switch endpoints", attach.Spec.Connection)
		}

		for _, switchName := range switchNames {
			sw := &wiringapi.Switch{}
			err = kube.Get(ctx, ktypes.NamespacedName{Name: switchName, Namespace: attach.Namespace}, sw)
			if kapierrors.IsNotFound(err) {
				return nil, errors.Errorf("switch %s used in connection not found", switchName)
			}
			if err != nil {
				return nil, errors.Wrapf(err, "failed to get switch %s used in connection", switchName) // TODO replace with some internal error to not expose to the user
			}

			if !slices.Contains(sw.Spec.VLANNamespaces, vpc.Spec.VLANNamespace) {
				return nil, errors.Errorf("switch %s used in connection doesn't have vlan namespace %s", switchName, vpc.Spec.VLANNamespace)
			}
			// a VPC is reachable from each of its domains only if every switch it is attached to is in all of them
			vpcDomains, swDomains := vpc.Spec.Topology.Domains, sw.Spec.Topology.Domains
			if slices.ContainsFunc(vpcDomains, func(domain string) bool { return !slices.Contains(swDomains, domain) }) {
				return nil, fmt.Errorf("vpc %s is in domains %v but switch %s is in domains %v", vpcName, vpcDomains, switchName, swDomains) //nolint:err113
			}

			sp := &wiringapi.SwitchProfile{}
			err = kube.Get(ctx, ktypes.NamespacedName{Name: sw.Spec.Profile, Namespace: attach.Namespace}, sp)
			if kapierrors.IsNotFound(err) {
				return nil, errors.Errorf("switch profile %s used in switch %s not found", sw.Spec.Profile, switchName)
			}
			if err != nil {
				return nil, errors.Wrapf(err, "failed to get switch profile %s used in switch %s", sw.Spec.Profile, switchName) // TODO replace with some internal error to not expose to the user
			}
			spf := sp.Spec.Features

			switch vpc.Spec.Mode {
			case VPCModeL2VNI:
				if !spf.L2VNI || !spf.L3VNI {
					return nil, errors.Errorf("vpc mode %s is not supported on switch profile %s", vpc.Spec.Mode, sw.Spec.Profile)
				}
			case VPCModeL3VNI, VPCModeL3Flat:
				if !spf.L3VNI {
					return nil, errors.Errorf("vpc mode %s is not supported on switch profile %s", vpc.Spec.Mode, sw.Spec.Profile)
				}
			}

			nos, err := meta.GetNOSFeatures(sp.Spec.NOSType)
			if err != nil {
				return nil, fmt.Errorf("switch profile %s: %w", sp.Name, err)
			}
			if vpc.Spec.Mode == VPCModeL3VNI && !nos.VPCModeL3VNI {
				return nil, fmt.Errorf("vpc mode %s isn't supported on switch %s with NOS %s", vpc.Spec.Mode, switchName, sp.Spec.NOSType) //nolint:err113
			}
			// the subnets of the attached VPCs are all configured on the switch, not only the attached one
			if !nos.VPCDHCPRelay {
				for _, name := range slices.Sorted(maps.Keys(vpc.Spec.Subnets)) {
					if subnet := vpc.Spec.Subnets[name]; subnet != nil && subnet.DHCP.Relay != "" {
						return nil, fmt.Errorf("vpc %s subnet %s DHCP relay isn't supported on switch %s with NOS %s", vpcName, name, switchName, sp.Spec.NOSType) //nolint:err113
					}
				}
			}
		}

		attaches := &VPCAttachmentList{}
		err = kube.List(ctx, attaches, kclient.MatchingLabels{
			wiringapi.LabelConnection: attach.Spec.Connection,
		})
		if err != nil {
			return nil, errors.Wrapf(err, "failed to list vpc attachments for connection %s", attach.Spec.Connection) // TODO replace with some internal error to not expose to the user
		}

		for _, other := range attaches.Items {
			if other.Name == attach.Name || other.Spec.Connection != attach.Spec.Connection {
				continue
			}

			if other.Spec.Subnet == attach.Spec.Subnet {
				return nil, errors.Errorf("connection %s already attached to vpc subnet %s", attach.Spec.Connection, attach.Spec.Subnet)
			}

			if attach.Spec.NativeVLAN && other.Spec.NativeVLAN {
				return nil, errors.Errorf("connection %s already attached with native VLAN", attach.Spec.Connection)
			}
		}
	}

	return nil, nil
}
