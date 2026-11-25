// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package ctrl

import (
	"testing"

	"github.com/stretchr/testify/require"
	gwapi "go.githedgehog.com/fabric/api/gateway/v1alpha1"
	"go.githedgehog.com/fabric/api/meta"
	vpcapi "go.githedgehog.com/fabric/api/vpc/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// lbTestOther names a group, namespace or domain that the test world doesn't have
const lbTestOther = "other"

// lbWorld is a fabric with a namespace, two VPCs, a gateway group with probe CIDRs and, optionally, a load balancer
type lbWorld struct {
	cfg    *meta.FabricConfig
	fabric *wiringapi.Fabric
	ns     *vpcapi.IPv4Namespace
	vpcB   *vpcapi.VPC
	vpcC   *vpcapi.VPC
	group  *gwapi.GatewayGroup
}

func newLBWorld(t *testing.T) *lbWorld {
	t.Helper()

	cfg := &meta.FabricConfig{EnableGateway: true, ReservedSubnets: []string{"172.30.0.0/16"}}
	require.NoError(t, cfg.WithReservedSubnets())

	w := &lbWorld{
		cfg: cfg,
		fabric: &wiringapi.Fabric{
			Name: wiringapi.DefaultFabric, Namespace: kmetav1.NamespaceDefault,
			Spec: wiringapi.FabricSpec{Domains: map[string]wiringapi.FabricDomainSpec{wiringapi.DefaultFabricDomain: {}}},
		},
		ns: &vpcapi.IPv4Namespace{
			Name: vpcapi.DefaultIPv4Namespace, Namespace: kmetav1.NamespaceDefault,
			Spec: vpcapi.IPv4NamespaceSpec{Subnets: []string{"10.0.0.0/16", "144.100.0.0/24"}},
		},
		vpcB:  lbTestVPC("vpc-b", "10.0.2.0/24", 1002),
		vpcC:  lbTestVPC("vpc-c", "10.0.3.0/24", 1003),
		group: &gwapi.GatewayGroup{Name: gwapi.DefaultGatewayGroup, Namespace: kmetav1.NamespaceDefault},
	}
	w.group.Spec.LoadBalancer = &gwapi.GatewayGroupLoadBalancer{ProbeCIDRs: []string{"10.200.1.0/27"}}
	for _, obj := range []interface{ Default() }{w.ns, w.vpcB, w.vpcC, w.group} {
		obj.Default()
	}

	return w
}

func lbTestVPC(name, subnet string, vlan uint16) *vpcapi.VPC {
	prefix := subnet[:len(subnet)-len("0/24")]

	return &vpcapi.VPC{
		Name: name, Namespace: kmetav1.NamespaceDefault,
		Spec: vpcapi.VPCSpec{
			Subnets: map[string]*vpcapi.VPCSubnet{"backends": {Subnet: subnet, Gateway: prefix + "1", VLAN: vlan}},
		},
	}
}

func lbTestLB(mods ...func(*gwapi.GatewayLoadBalancer)) *gwapi.GatewayLoadBalancer {
	lb := &gwapi.GatewayLoadBalancer{Name: "web", Namespace: kmetav1.NamespaceDefault}
	lb.Spec.VIP = "144.100.0.5"
	lb.Spec.Listeners = []gwapi.LoadBalancerListener{
		{
			Name: "http", Port: 8080, Protocol: gwapi.LoadBalancerProtocol{TCP: &gwapi.LoadBalancerTCP{}},
			Backends: []gwapi.LoadBalancerBackend{
				{VPC: "vpc-b", IP: "10.0.2.5", Port: 8080},
				{VPC: "vpc-c", IP: "10.0.3.5", Port: 8080},
			},
		},
	}
	for _, mod := range mods {
		mod(lb)
	}
	lb.Default()

	return lb
}

func (w *lbWorld) kube(t *testing.T, objs ...kclient.Object) kclient.Client {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, wiringapi.AddToScheme(scheme))
	require.NoError(t, vpcapi.AddToScheme(scheme))
	require.NoError(t, gwapi.AddToScheme(scheme))

	vlanNs := &wiringapi.VLANNamespace{
		Name: wiringapi.DefaultVLANNamespace, Namespace: kmetav1.NamespaceDefault,
		Spec: wiringapi.VLANNamespaceSpec{Ranges: []meta.VLANRange{{From: 1000, To: 1999}}},
	}
	all := make([]kclient.Object, 0, 6+len(objs))
	all = append(all, w.fabric, vlanNs, w.ns, w.vpcB, w.vpcC, w.group)
	all = append(all, objs...)

	return fake.NewClientBuilder().WithScheme(scheme).WithObjects(all...).Build()
}

func requireErr(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
	} else {
		require.ErrorContains(t, err, want)
	}
}

func TestGatewayLoadBalancerCreate(t *testing.T) {
	for _, tt := range []struct {
		name  string
		world func(*lbWorld)
		lb    *gwapi.GatewayLoadBalancer
		other *gwapi.GatewayLoadBalancer
		err   string
	}{
		{name: "valid", lb: lbTestLB()},
		{
			name: "with backend probe target",
			lb: lbTestLB(func(lb *gwapi.GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Backends[0].Probe = &gwapi.LoadBalancerBackendProbe{IP: "10.0.2.50", Port: 9000}
			}),
		},
		{
			name: "group not found",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.GatewayGroup = lbTestOther }),
			err:  "gateway group other not found",
		},
		{
			name:  "group without load balancer settings",
			world: func(w *lbWorld) { w.group.Spec.LoadBalancer = nil },
			lb:    lbTestLB(),
			err:   "has no loadBalancer.probeCIDRs",
		},
		{
			name: "namespace not found",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.IPv4Namespace = lbTestOther }),
			err:  "IPv4Namespace other not found",
		},
		{
			name: "vip outside the namespace",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.VIP = "144.101.0.5" }),
			err:  "not inside the subnets of IPv4Namespace",
		},
		{
			name:  "vip in a reserved subnet",
			world: func(w *lbWorld) { w.ns.Spec.Subnets = append(w.ns.Spec.Subnets, "172.30.0.0/24") },
			lb:    lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.VIP = "172.30.0.5" }),
			err:   "reserved subnet",
		},
		{
			name: "vip inside a VPC subnet",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.VIP = "10.0.2.200" }),
			err:  "is inside 10.0.2.0/24 of VPC vpc-b",
		},
		{
			name:  "vip inside the group's probe CIDRs",
			world: func(w *lbWorld) { w.group.Spec.LoadBalancer.ProbeCIDRs = []string{"144.100.0.0/29"} },
			lb:    lbTestLB(),
			err:   "inside probe CIDR",
		},
		{
			name:  "vip used by another load balancer",
			lb:    lbTestLB(),
			other: lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Name = "web2" }),
			err:   "used by load balancer web2",
		},
		{
			name: "backend VPC not found",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends[1].VPC = "vpc-x" }),
			err:  "backend VPC vpc-x not found",
		},
		{
			name:  "backend VPC in another namespace",
			world: func(w *lbWorld) { w.vpcC.Spec.IPv4Namespace = "tenant-x" },
			lb:    lbTestLB(),
			err:   "backend VPC vpc-c is in IPv4Namespace tenant-x",
		},
		{
			name:  "backend VPC outside the group's domain",
			world: func(w *lbWorld) { w.vpcC.Spec.Topology.Domains = []string{lbTestOther} },
			lb:    lbTestLB(),
			err:   "not in domain",
		},
		{
			name:  "backend VPC overlapping the probe CIDRs",
			world: func(w *lbWorld) { w.group.Spec.LoadBalancer.ProbeCIDRs = []string{"10.0.3.0/27"} },
			lb:    lbTestLB(),
			err:   "overlaps 10.0.3.0/24 of VPC vpc-c",
		},
		{
			name: "backend outside its VPC",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends[0].IP = "10.0.3.6" }),
			err:  "not inside any subnet of VPC vpc-b",
		},
		{
			name: "backend on the subnet gateway",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends[0].IP = "10.0.2.1" }),
			err:  "is the gateway",
		},
		{
			name: "backend on the broadcast address",
			lb:   lbTestLB(func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends[0].IP = "10.0.2.255" }),
			err:  "network or broadcast",
		},
		{
			name: "probe target outside the backend's VPC",
			lb: lbTestLB(func(lb *gwapi.GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Backends[0].Probe = &gwapi.LoadBalancerBackendProbe{IP: "10.0.3.50"}
			}),
			err: "probe: 10.0.3.50 is not inside any subnet of VPC vpc-b",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := newLBWorld(t)
			if tt.world != nil {
				tt.world(w)
				for _, obj := range []interface{ Default() }{w.ns, w.vpcB, w.vpcC, w.group} {
					obj.Default()
				}
			}
			objs := []kclient.Object{}
			if tt.other != nil {
				objs = append(objs, tt.other)
			}
			wh := &GatewayLoadBalancerWebhook{Reader: w.kube(t, objs...), cfg: w.cfg}

			_, err := wh.ValidateCreate(t.Context(), tt.lb)
			requireErr(t, err, tt.err)
		})
	}
}

func TestGatewayLoadBalancerUpdateAndDelete(t *testing.T) {
	w := newLBWorld(t)
	lb := lbTestLB(func(lb *gwapi.GatewayLoadBalancer) {
		lb.Spec.Listeners = append(lb.Spec.Listeners, gwapi.LoadBalancerListener{
			Name: "ssh", Port: 22, Protocol: gwapi.LoadBalancerProtocol{TCP: &gwapi.LoadBalancerTCP{}},
			Backends: []gwapi.LoadBalancerBackend{{VPC: "vpc-b", IP: "10.0.2.5", Port: 22}},
		})
	})
	// a peering naming the load balancer, as a later version will admit
	peering := &gwapi.GatewayPeering{Name: "vpc-a--web", Namespace: kmetav1.NamespaceDefault}
	peering.Spec.Peering = map[string]*gwapi.PeeringEntry{
		"vpc-a":  {Expose: []gwapi.PeeringEntryExpose{{IPs: []gwapi.PeeringEntryIP{{VPCSubnet: "frontend"}}}}},
		"lb.web": {Listeners: []string{"ssh"}},
	}
	peering.Default()
	wh := &GatewayLoadBalancerWebhook{Reader: w.kube(t, lb, peering), cfg: w.cfg}

	for _, tt := range []struct {
		name string
		mod  func(*gwapi.GatewayLoadBalancer)
		err  string
	}{
		{name: "backend added", mod: func(lb *gwapi.GatewayLoadBalancer) {
			lb.Spec.Listeners[0].Backends = append(lb.Spec.Listeners[0].Backends, gwapi.LoadBalancerBackend{VPC: "vpc-b", IP: "10.0.2.6", Port: 8080})
		}},
		{name: "vip", mod: func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.VIP = "144.100.0.6" }, err: "vip is immutable"},
		{name: "namespace", mod: func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.IPv4Namespace = lbTestOther }, err: "ipv4Namespace is immutable"},
		{name: "group", mod: func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.GatewayGroup = lbTestOther }, err: "gatewayGroup is immutable"},
		{name: "unused listener removed", mod: func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.Listeners = lb.Spec.Listeners[1:] }},
		{
			name: "listener used by a peering removed",
			mod:  func(lb *gwapi.GatewayLoadBalancer) { lb.Spec.Listeners = lb.Spec.Listeners[:1] },
			err:  "listener ssh is used by peering vpc-a--web",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			newLB := lb.DeepCopy()
			tt.mod(newLB)
			newLB.Default()
			_, err := wh.ValidateUpdate(t.Context(), lb, newLB)
			requireErr(t, err, tt.err)
		})
	}

	_, err := wh.ValidateDelete(t.Context(), lb)
	require.ErrorContains(t, err, "used by peering vpc-a--web")

	free := &GatewayLoadBalancerWebhook{Reader: w.kube(t, lb), cfg: w.cfg}
	_, err = free.ValidateDelete(t.Context(), lb)
	require.NoError(t, err)
}

func TestGatewayLoadBalancerReverseChecks(t *testing.T) {
	w := newLBWorld(t)
	lb := lbTestLB(func(lb *gwapi.GatewayLoadBalancer) {
		lb.Spec.Listeners[0].Backends[0].Probe = &gwapi.LoadBalancerBackendProbe{IP: "10.0.2.50"}
	})
	kube := w.kube(t, lb)

	vpcs := &VPCWebhook{Client: kube, KubeClient: kube, Cfg: w.cfg}
	namespaces := &IPv4NamespaceWebhook{Client: kube, Cfg: w.cfg}
	groups := &GatewayGroupWebhook{Reader: kube, cfg: w.cfg}

	t.Run("VPC subnet covering the vip", func(t *testing.T) {
		vpc := lbTestVPC("vpc-d", "144.100.0.0/24", 1004)
		vpc.Default()
		_, err := vpcs.ValidateCreate(t.Context(), vpc)
		require.ErrorContains(t, err, "covers vip 144.100.0.5 of load balancer web")
	})
	t.Run("VPC subnet with a backend changed", func(t *testing.T) {
		vpc := w.vpcB.DeepCopy()
		vpc.Spec.Subnets["backends"] = &vpcapi.VPCSubnet{Subnet: "10.0.4.0/24", Gateway: "10.0.4.1", VLAN: 1002}
		_, err := vpcs.ValidateUpdate(t.Context(), w.vpcB, vpc)
		require.ErrorContains(t, err, "backend of load balancer web")
	})
	t.Run("VPC with backends deleted", func(t *testing.T) {
		_, err := vpcs.ValidateDelete(t.Context(), w.vpcB)
		require.ErrorContains(t, err, "VPC has backends of load balancer web")
	})
	t.Run("namespace shrunk away from the vip", func(t *testing.T) {
		ns := w.ns.DeepCopy()
		ns.Spec.Subnets = []string{"10.0.0.0/16"}
		_, err := namespaces.ValidateUpdate(t.Context(), w.ns, ns)
		require.ErrorContains(t, err, "vip 144.100.0.5 of load balancer web would be outside")
	})
	t.Run("namespace with load balancers deleted", func(t *testing.T) {
		// the webhook refuses it for its VPCs first, so check the load balancers on their own
		err := checkIPv4NamespaceDeleteForLoadBalancers(t.Context(), kube, w.ns)
		require.ErrorContains(t, err, "IPv4Namespace has load balancer web")
	})
	t.Run("group losing its load balancer settings", func(t *testing.T) {
		group := w.group.DeepCopy()
		group.Spec.LoadBalancer = nil
		_, err := groups.ValidateUpdate(t.Context(), w.group, group)
		require.ErrorContains(t, err, "needed by load balancer web")
	})
	t.Run("group probe CIDRs covering a backend VPC", func(t *testing.T) {
		group := w.group.DeepCopy()
		group.Spec.LoadBalancer.ProbeCIDRs = []string{"10.0.2.0/27"}
		_, err := groups.ValidateUpdate(t.Context(), w.group, group)
		require.ErrorContains(t, err, "overlaps 10.0.2.0/24 of VPC vpc-b")
	})
	t.Run("group with load balancers deleted", func(t *testing.T) {
		_, err := groups.ValidateDelete(t.Context(), w.group)
		require.ErrorContains(t, err, "used by load balancer web")
	})
	t.Run("unrelated VPC created", func(t *testing.T) {
		vpc := lbTestVPC("vpc-d", "10.0.5.0/24", 1005)
		vpc.Default()
		_, err := vpcs.ValidateCreate(t.Context(), vpc)
		require.NoError(t, err)
	})
}
