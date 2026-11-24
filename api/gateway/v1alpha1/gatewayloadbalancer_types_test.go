// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	vpcapi "go.githedgehog.com/fabric/api/vpc/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// lbGen builds a defaulted load balancer with one tcp listener and one backend, then applies mods
func lbGen(mods ...func(*GatewayLoadBalancer)) *GatewayLoadBalancer {
	lb := &GatewayLoadBalancer{
		Name: "web",
		Spec: GatewayLoadBalancerSpec{
			VIP: "144.100.0.5",
			Listeners: []LoadBalancerListener{
				{
					Name:     "http",
					Port:     8080,
					Protocol: LoadBalancerProtocol{TCP: &LoadBalancerTCP{}},
					Backends: []LoadBalancerBackend{
						{VPC: "vpc-b", IP: "10.0.2.5", Port: 8080},
					},
				},
			},
		},
	}
	lb.Default()
	for _, mod := range mods {
		mod(lb)
	}

	return lb
}

func TestGatewayLoadBalancerDefault(t *testing.T) {
	lb := lbGen(func(lb *GatewayLoadBalancer) {
		lb.Spec.Listeners[0].Backends = append(lb.Spec.Listeners[0].Backends,
			LoadBalancerBackend{VPC: "vpc-c", IP: "10.0.3.5", Port: 8080})
		lb.Default()
	})

	assert.Equal(t, kmetav1.NamespaceDefault, lb.Namespace)
	assert.Equal(t, wiringapi.DefaultFabric, lb.Spec.Topology.Fabric)
	assert.Equal(t, DefaultGatewayGroup, lb.Spec.GatewayGroup)
	assert.Equal(t, vpcapi.DefaultIPv4Namespace, lb.Spec.IPv4Namespace)
	assert.Equal(t, 2*time.Minute, lb.Spec.Listeners[0].Protocol.TCP.IdleTimeout.Duration)
	assert.NotNil(t, lb.Spec.Type.Packet)
	assert.NotNil(t, lb.Spec.Method.RoundRobin)
	require.NotNil(t, lb.Spec.Probe)
	assert.NotNil(t, lb.Spec.Probe.TCP)
	assert.Equal(t, uint32(5), lb.Spec.Probe.PeriodSeconds)
	assert.Equal(t, uint32(2), lb.Spec.Probe.TimeoutSeconds)
	assert.Equal(t, uint32(1), lb.Spec.Probe.SuccessThreshold)
	assert.Equal(t, uint32(3), lb.Spec.Probe.FailureThreshold)

	assert.Equal(t, ListLabelValue, lb.Labels[wiringapi.ListLabelFabric(wiringapi.DefaultFabric)])
	assert.Equal(t, vpcapi.DefaultIPv4Namespace, lb.Labels[vpcapi.LabelIPv4NS])
	assert.Equal(t, ListLabelValue, lb.Labels[ListLabelVPC("vpc-b")])
	assert.Equal(t, ListLabelValue, lb.Labels[ListLabelVPC("vpc-c")])
}

func TestGatewayLoadBalancerDefaultKeepsUserChoices(t *testing.T) {
	lb := lbGen(func(lb *GatewayLoadBalancer) {
		lb.Spec.Probe = &LoadBalancerProbe{ICMP: &LoadBalancerICMPProbe{}, PeriodSeconds: 10}
		lb.Spec.Listeners[0].Protocol.TCP.IdleTimeout.Duration = 5 * time.Minute
		lb.Default()
	})

	assert.Nil(t, lb.Spec.Probe.TCP, "an explicit probe kind is kept")
	assert.NotNil(t, lb.Spec.Probe.ICMP)
	assert.Equal(t, uint32(10), lb.Spec.Probe.PeriodSeconds)
	assert.Equal(t, 5*time.Minute, lb.Spec.Listeners[0].Protocol.TCP.IdleTimeout.Duration)
}

func TestGatewayLoadBalancerDefaultDropsStaleVPCLabels(t *testing.T) {
	lb := lbGen(func(lb *GatewayLoadBalancer) {
		lb.Spec.Listeners[0].Backends[0].VPC = "vpc-x"
		lb.Default()
	})

	assert.NotContains(t, lb.Labels, ListLabelVPC("vpc-b"))
	assert.Equal(t, ListLabelValue, lb.Labels[ListLabelVPC("vpc-x")])
}

func TestGatewayLoadBalancerValidate(t *testing.T) {
	for _, tt := range []struct {
		name string
		lb   *GatewayLoadBalancer
		err  string
	}{
		{name: "minimal", lb: lbGen()},
		{
			name: "two listeners, backend probe target",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Backends[0].Probe = &LoadBalancerBackendProbe{IP: "10.0.2.50", Port: 9000}
				lb.Spec.Listeners = append(lb.Spec.Listeners, LoadBalancerListener{
					Name: "ssh", Port: 22, Protocol: LoadBalancerProtocol{TCP: &LoadBalancerTCP{}},
					Backends: []LoadBalancerBackend{{VPC: "vpc-b", IP: "10.0.2.5", Port: 22}},
				})
			}),
		},
		{
			name: "icmp probe",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Probe.TCP = nil
				lb.Spec.Probe.ICMP = &LoadBalancerICMPProbe{}
			}),
		},
		{
			name: "name too long for the lb. member label",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Name = strings.Repeat("a", 61) }),
			err:  "too long",
		},
		{name: "no vip", lb: lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.VIP = "" }), err: "vip"},
		{name: "ipv6 vip", lb: lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.VIP = "2001:db8::1" }), err: "vip"},
		{name: "multicast vip", lb: lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.VIP = "224.0.0.5" }), err: "vip"},
		{name: "no listeners", lb: lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners = nil }), err: "listener"},
		{
			name: "bad listener name",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners[0].Name = "Not_A_Label" }),
			err:  "listener name",
		},
		{
			name: "duplicate listener name",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				other := lb.Spec.Listeners[0]
				other.Port = 9090
				lb.Spec.Listeners = append(lb.Spec.Listeners, other)
			}),
			err: "duplicate listener name",
		},
		{
			name: "duplicate listener port",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				other := lb.Spec.Listeners[0]
				other.Name = "other"
				lb.Spec.Listeners = append(lb.Spec.Listeners, other)
			}),
			err: "used by another listener",
		},
		{name: "no port", lb: lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners[0].Port = 0 }), err: "port"},
		{
			name: "no protocol",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners[0].Protocol = LoadBalancerProtocol{} }),
			err:  "exactly one of tcp or udp",
		},
		{
			name: "udp is reserved",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Protocol = LoadBalancerProtocol{UDP: &LoadBalancerUDP{}}
			}),
			err: "udp is not supported",
		},
		{
			name: "no backends",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends = nil }),
			err:  "backend",
		},
		{
			name: "backend without vpc",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends[0].VPC = "" }),
			err:  "vpc is required",
		},
		{
			name: "backend with bad ip",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends[0].IP = "10.0.2" }),
			err:  "invalid ip",
		},
		{
			name: "duplicate backend",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Backends = append(lb.Spec.Listeners[0].Backends, lb.Spec.Listeners[0].Backends[0])
			}),
			err: "duplicate backend",
		},
		{
			name: "weight is reserved",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Listeners[0].Backends[0].Weight = 2 }),
			err:  "weight",
		},
		{
			name: "params are reserved",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Backends[0].Params = &LoadBalancerBackendParams{}
			}),
			err: "params",
		},
		{
			name: "proxy is reserved",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Type = LoadBalancerType{Proxy: &LoadBalancerProxy{}} }),
			err:  "proxy",
		},
		{
			name: "weighted is reserved",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Method = LoadBalancerMethod{Weighted: &LoadBalancerWeighted{}}
			}),
			err: "weighted",
		},
		{
			name: "two probe kinds",
			lb:   lbGen(func(lb *GatewayLoadBalancer) { lb.Spec.Probe.ICMP = &LoadBalancerICMPProbe{} }),
			err:  "exactly one of tcp, icmp or http",
		},
		{
			name: "http probe is reserved",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Probe.TCP = nil
				lb.Spec.Probe.HTTP = &LoadBalancerHTTPProbe{Path: "/health"}
			}),
			err: "http probe is not supported",
		},
		{
			name: "probe port with icmp",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Probe.TCP = nil
				lb.Spec.Probe.ICMP = &LoadBalancerICMPProbe{}
				lb.Spec.Listeners[0].Backends[0].Probe = &LoadBalancerBackendProbe{Port: 9000}
			}),
			err: "icmp",
		},
		{
			name: "backend probe http without an http probe",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Backends[0].Probe = &LoadBalancerBackendProbe{
					HTTP: &LoadBalancerHTTPProbeTarget{Path: "/health"},
				}
			}),
			err: "only allowed with an http probe",
		},
		{
			name: "bad backend probe ip",
			lb: lbGen(func(lb *GatewayLoadBalancer) {
				lb.Spec.Listeners[0].Backends[0].Probe = &LoadBalancerBackendProbe{IP: "127.0.0.1"}
			}),
			err: "probe ip",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.lb.Validate(context.Background(), nil, nil)
			if tt.err == "" {
				require.NoError(t, err)

				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.err)
		})
	}
}

func TestGatewayLoadBalancerBackendVPCs(t *testing.T) {
	lb := lbGen(func(lb *GatewayLoadBalancer) {
		lb.Spec.Listeners = append(lb.Spec.Listeners, LoadBalancerListener{
			Name: "ssh", Port: 22, Protocol: LoadBalancerProtocol{TCP: &LoadBalancerTCP{}},
			Backends: []LoadBalancerBackend{
				{VPC: "vpc-c", IP: "10.0.3.5", Port: 22},
				{VPC: "vpc-b", IP: "10.0.2.6", Port: 22},
			},
		})
	})

	assert.Equal(t, []string{"vpc-b", "vpc-c"}, lb.BackendVPCs())
}

func TestGatewayGroupProbeCIDRs(t *testing.T) {
	for _, tt := range []struct {
		name  string
		cidrs []string
		err   string
	}{
		{name: "valid", cidrs: []string{"10.200.1.0/27", "10.200.2.0/27"}},
		{name: "empty", cidrs: []string{}, err: "must not be empty"},
		{name: "unparsable", cidrs: []string{"10.200.1.0"}, err: "invalid"},
		{name: "ipv6", cidrs: []string{"2001:db8::/64"}, err: "not IPv4"},
		{name: "host bits", cidrs: []string{"10.200.1.1/27"}, err: "host bits"},
		{name: "overlap", cidrs: []string{"10.200.1.0/24", "10.200.1.0/27"}, err: "overlap"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gg := &GatewayGroup{Name: "gw-group-1"}
			gg.Default()
			gg.Spec.LoadBalancer = &GatewayGroupLoadBalancer{ProbeCIDRs: tt.cidrs}

			err := gg.Validate(context.Background(), nil, nil)
			if tt.err == "" {
				require.NoError(t, err)

				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.err)
		})
	}
}

func TestGatewayPeeringLoadBalancerMembersNotYetSupported(t *testing.T) {
	peering := &GatewayPeering{Name: "vpc-a--web"}
	peering.Spec.Peering = map[string]*PeeringEntry{
		"vpc-a":  {Expose: []PeeringEntryExpose{{IPs: []PeeringEntryIP{{VPCSubnet: "frontend"}}}}},
		"lb.web": {Listeners: []string{"http"}},
	}
	peering.Default()

	err := peering.Validate(context.Background(), nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not supported yet")
}

func TestGatewayPeeringListenersOnlyOnLoadBalancerMembers(t *testing.T) {
	peering := &GatewayPeering{Name: "vpc-a--vpc-b"}
	peering.Spec.Peering = map[string]*PeeringEntry{
		"vpc-a": {Expose: []PeeringEntryExpose{{IPs: []PeeringEntryIP{{VPCSubnet: "frontend"}}}}},
		"vpc-b": {
			Expose:    []PeeringEntryExpose{{IPs: []PeeringEntryIP{{VPCSubnet: "backends"}}}},
			Listeners: []string{"http"},
		},
	}
	peering.Default()

	err := peering.Validate(context.Background(), nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "only allowed on a load-balancer member")
}
