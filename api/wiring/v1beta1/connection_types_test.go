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

package v1beta1_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"go.githedgehog.com/fabric/api/meta"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	"go.githedgehog.com/fabric/pkg/ctrl/switchprofile"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	runtime "k8s.io/apimachinery/pkg/runtime"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

const (
	AltIP40 string = "172.30.128.40/31"
	AltIP41 string = "172.30.128.41/31"
)

func withObjs(base []kclient.Object, objs ...kclient.Object) []kclient.Object {
	return append(slices.Clone(base), objs...)
}

func fabricConnGen(name string, f ...func(conn *wiringapi.Connection)) *wiringapi.Connection {
	conn := withName(name, &wiringapi.Connection{
		Spec: wiringapi.ConnectionSpec{
			Fabric: &wiringapi.ConnFabric{
				Links: []wiringapi.FabricLink{
					{
						Spine: wiringapi.ConnFabricLinkSwitch{
							BasePortName: wiringapi.BasePortName{
								Port: "spine-01/E1/1",
							},
							IP: "172.30.128.0/31",
						},
						Leaf: wiringapi.ConnFabricLinkSwitch{
							BasePortName: wiringapi.BasePortName{
								Port: "leaf-01/E1/1",
							},
							IP: "172.30.128.1/31",
						},
					},
				},
			},
		},
	})

	for _, fn := range f {
		fn(conn)
	}

	return conn
}

func meshConnGen(name string, f ...func(conn *wiringapi.Connection)) *wiringapi.Connection {
	conn := withName(name, &wiringapi.Connection{
		Spec: wiringapi.ConnectionSpec{
			Mesh: &wiringapi.ConnMesh{
				Links: []wiringapi.MeshLink{
					{
						Leaf1: wiringapi.ConnFabricLinkSwitch{
							BasePortName: wiringapi.BasePortName{
								Port: "leaf-01/E1/1",
							},
							IP: "172.30.128.0/31",
						},
						Leaf2: wiringapi.ConnFabricLinkSwitch{
							BasePortName: wiringapi.BasePortName{
								Port: "leaf-02/E1/1",
							},
							IP: "172.30.128.1/31",
						},
					},
				},
			},
		},
	})

	for _, fn := range f {
		fn(conn)
	}

	return conn
}

func gwConnGen(name string, f ...func(conn *wiringapi.Connection)) *wiringapi.Connection {
	conn := withName(name, &wiringapi.Connection{
		Spec: wiringapi.ConnectionSpec{
			Gateway: &wiringapi.ConnGateway{
				Links: []wiringapi.GatewayLink{
					{
						Switch: wiringapi.ConnFabricLinkSwitch{
							BasePortName: wiringapi.BasePortName{
								Port: "spine-01/E1/1",
							},
							IP: "172.30.128.0/31",
						},
						Gateway: wiringapi.ConnGatewayLinkGateway{
							BasePortName: wiringapi.BasePortName{
								Port: "gateway-1/enp2s1",
							},
							IP: "172.30.128.1/31",
						},
					},
				},
			},
		},
	})

	for _, fn := range f {
		fn(conn)
	}

	return conn
}

func TestConnectionValidation(t *testing.T) {
	defaulted := func(sw *wiringapi.Switch) *wiringapi.Switch {
		sw.Default()

		return sw
	}
	base := []kclient.Object{
		defaulted(withName("spine-01",
			&wiringapi.Switch{
				Spec: wiringapi.SwitchSpec{
					Role:    wiringapi.SwitchRoleSpine,
					ASN:     65100,
					Profile: switchprofile.DellS5232FON.Name,
				},
			})),
		defaulted(withName("leaf-01",
			&wiringapi.Switch{
				Spec: wiringapi.SwitchSpec{
					Role:    wiringapi.SwitchRoleServerLeaf,
					ASN:     65101,
					Profile: switchprofile.DellS5232FON.Name,
				},
			})),
		defaulted(withName("leaf-02",
			&wiringapi.Switch{
				Spec: wiringapi.SwitchSpec{
					Role:    wiringapi.SwitchRoleServerLeaf,
					ASN:     65102,
					Profile: switchprofile.DellS5232FON.Name,
				},
			})),
	}

	// same switches, all of them in a fabric named "other" rather than in the default one
	otherFabric := []kclient.Object{} //nolint:prealloc
	for _, obj := range base {
		sw, ok := obj.DeepCopyObject().(*wiringapi.Switch)
		require.True(t, ok)
		sw.Spec.Topology.Fabric = "other"
		otherFabric = append(otherFabric, defaulted(sw))
	}
	otherFabric = append(otherFabric, withName("other", &wiringapi.Fabric{}))

	spine, leaf1, leaf2 := base[0], base[1], base[2]
	cumulusLeaf2, ok := leaf2.DeepCopyObject().(*wiringapi.Switch)
	require.True(t, ok)
	cumulusLeaf2.Spec.Profile = switchprofile.CumulusVX.Name
	inDomains := func(obj kclient.Object, domains ...string) kclient.Object {
		sw, ok := obj.DeepCopyObject().(*wiringapi.Switch)
		require.True(t, ok)
		sw.Spec.Topology.Domains = domains

		return defaulted(sw)
	}
	// as stored when the refresh on fabric-ctrl initialization had to leave it alone
	withoutDomains := func(obj kclient.Object) kclient.Object {
		sw, ok := obj.DeepCopyObject().(*wiringapi.Switch)
		require.True(t, ok)
		sw.Spec.Topology.Domains = nil

		return sw
	}
	onLeaf := func(conn *wiringapi.Connection) {
		conn.Spec.Gateway.Links[0].Switch.Port = "leaf-01/E1/1"
	}
	extConn := withName("leaf-01--external", &wiringapi.Connection{Spec: wiringapi.ConnectionSpec{
		External: &wiringapi.ConnExternal{Link: wiringapi.ConnExternalLink{Switch: wiringapi.NewBasePortName("leaf-01/E1/1")}},
	}})
	staticExtConn := withName("leaf-01--static-external", &wiringapi.Connection{Spec: wiringapi.ConnectionSpec{
		StaticExternal: &wiringapi.ConnStaticExternal{Link: wiringapi.ConnStaticExternalLink{Switch: wiringapi.ConnStaticExternalLinkSwitch{
			BasePortName: wiringapi.NewBasePortName("leaf-01/E1/1"),
			IP:           "192.168.1.2/24",
			NextHop:      "192.168.1.1",
			Subnets:      []string{"10.10.0.0/16"},
		}}},
	}})
	staticExtConnOnSpine, ok := staticExtConn.DeepCopyObject().(*wiringapi.Connection)
	require.True(t, ok)
	staticExtConnOnSpine.Spec.StaticExternal.Link.Switch.Port = "spine-01/E1/1"
	server := withName("server-01", &wiringapi.Server{})
	unbundledConn := func(name, switchPort, serverPort string) *wiringapi.Connection {
		return withName(name, &wiringapi.Connection{Spec: wiringapi.ConnectionSpec{
			Unbundled: &wiringapi.ConnUnbundled{Link: wiringapi.ServerToSwitchLink{
				Server: wiringapi.NewBasePortName(serverPort),
				Switch: wiringapi.NewBasePortName(switchPort),
			}},
		}})
	}

	for _, tt := range []struct {
		name       string
		conn       *wiringapi.Connection
		withClient bool
		objects    []kclient.Object
		err        bool
	}{
		{
			name:       "fabric-conn-crossing-fabrics",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects:    withObjs(otherFabric[:1], base[1:]...),
			err:        true,
		},
		{
			name: "fabric-conn-within-other-fabric",
			conn: fabricConnGen("fabric-1", func(conn *wiringapi.Connection) {
				conn.Spec.Topology.Fabric = "other"
			}),
			withClient: true,
			objects:    otherFabric,
		},
		{
			name: "fabric-conn-in-fabric-that-does-not-exist",
			conn: fabricConnGen("fabric-1", func(conn *wiringapi.Connection) {
				conn.Spec.Topology.Fabric = "nope"
			}),
			withClient: true,
			objects:    otherFabric,
			err:        true,
		},
		{
			name:       "fabric-conn-leaf-not-in-spine-domain",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects:    []kclient.Object{inDomains(spine, "plane-b"), leaf1, leaf2},
			err:        true,
		},
		{
			name:       "fabric-conn-shared-leaf",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects:    []kclient.Object{inDomains(spine, "plane-b"), inDomains(leaf1, "default", "plane-b"), leaf2},
		},
		{
			name:       "fabric-conn-spine-without-domains",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects:    []kclient.Object{withoutDomains(spine), inDomains(leaf1, "plane-b"), leaf2},
			err:        true,
		},
		{
			name:       "mesh-conn-same-domain",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "plane-b"), inDomains(leaf2, "plane-b")},
		},
		{
			name:       "mesh-conn-on-cumulus",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects:    []kclient.Object{spine, leaf1, cumulusLeaf2},
			err:        true,
		},
		{
			name:       "mesh-conn-across-domains",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects:    []kclient.Object{spine, leaf1, inDomains(leaf2, "plane-b")},
			err:        true,
		},
		{
			name:       "mesh-conn-shared-leaf",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "default", "plane-b"), leaf2},
			err:        true,
		},
		{
			name:       "gateway-conn-single-domain-leaf",
			conn:       gwConnGen("gw-1", onLeaf),
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "plane-b"), leaf2},
		},
		{
			name:       "gateway-conn-shared-leaf",
			conn:       gwConnGen("gw-1", onLeaf),
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "default", "plane-b"), leaf2},
			err:        true,
		},
		{
			name:       "external-conn-single-domain-leaf",
			conn:       extConn,
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "plane-b"), leaf2},
		},
		{
			name:       "external-conn-shared-leaf",
			conn:       extConn,
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "default", "plane-b"), leaf2},
			err:        true,
		},
		{
			name:       "static-external-conn-single-domain-leaf",
			conn:       staticExtConn,
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "plane-b"), leaf2},
		},
		{
			name:       "static-external-conn-shared-leaf",
			conn:       staticExtConn,
			withClient: true,
			objects:    []kclient.Object{spine, inDomains(leaf1, "default", "plane-b"), leaf2},
			err:        true,
		},
		{
			name:       "static-external-conn-on-spine",
			conn:       staticExtConnOnSpine,
			withClient: true,
			objects:    base,
			err:        true,
		},
		{
			name: "static-ext-default-route",
			conn: withName("static-ext-default-route", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"0.0.0.0/0",
								},
							},
						},
					},
				},
			}),
		},
		{
			name: "static-ext-default-route-and-not",
			conn: withName("static-ext-default-route-and-not", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"0.0.0.0/0",
									"0.0.0.0/0",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "static-ext-default-route-and-not-2",
			conn: withName("static-ext-default-route-and-not-2", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"0.0.0.0/0",
									"1.2.3.0/24",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "static-ext--not-default-route",
			conn: withName("static-ext--not-default-route", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"1.2.3.0/24",
								},
							},
						},
					},
				},
			}),
		},
		{
			name: "static-ext-ipv6",
			conn: withName("static-ext-ipv6", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "2001:db8::2/64",
								NextHop: "2001:db8::1",
								Subnets: []string{
									"1.2.3.0/24",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "static-ext-ipv4-mapped",
			conn: withName("static-ext-ipv4-mapped", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "::ffff:10.0.0.2/120",
								NextHop: "::ffff:10.0.0.1",
								Subnets: []string{
									"1.2.3.0/24",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "static-ext-ipv6-subnet",
			conn: withName("static-ext-ipv6-subnet", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"::/0",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "static-ext-overlap-route",
			conn: withName("static-ext-overlap-route", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"172.30.1.0/24",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "static-ext-overlap-route-2",
			conn: withName("static-ext-overlap-route-2", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"172.30.0.0/16",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "static-ext-overlap-route-3",
			conn: withName("static-ext-overlap-route-3", &wiringapi.Connection{
				Spec: wiringapi.ConnectionSpec{
					StaticExternal: &wiringapi.ConnStaticExternal{
						Link: wiringapi.ConnStaticExternalLink{
							Switch: wiringapi.ConnStaticExternalLinkSwitch{
								BasePortName: wiringapi.BasePortName{
									Port: "some/some",
								},
								IP:      "192.168.1.2/24",
								NextHop: "192.168.1.1",
								Subnets: []string{
									"172.30.1.42/32",
								},
							},
						},
					},
				},
			}),
			err: true,
		},
		{
			name:       "collision-fabric-with-fabric-IP",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Fabric.Links[0].Spine.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
			})),
			err: true,
		},
		{
			name:       "collision-fabric-with-fabric-port",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.IP = AltIP41
				conn.Spec.Fabric.Links[0].Spine.IP = AltIP40
			})),
			err: true,
		},
		{
			name:       "no-collision-fabric-with-fabric",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Fabric.Links[0].Spine.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
				conn.Spec.Fabric.Links[0].Leaf.IP = AltIP41
				conn.Spec.Fabric.Links[0].Spine.IP = AltIP40
			})),
		},
		{
			name:       "collision-fabric-with-mesh-IP",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, meshConnGen("mesh-2", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Mesh.Links[0].Leaf2.BasePortName = wiringapi.NewBasePortName("leaf-02/E1/3")
			})),
			err: true,
		},
		{
			name:       "collision-fabric-with-mesh-port",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, meshConnGen("mesh-2", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.IP = AltIP41
				conn.Spec.Mesh.Links[0].Leaf2.IP = AltIP40
			})),
			err: true,
		},
		{
			name:       "no-collision-fabric-with-mesh",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, meshConnGen("mesh-2", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Mesh.Links[0].Leaf2.BasePortName = wiringapi.NewBasePortName("leaf-02/E1/3")
				conn.Spec.Mesh.Links[0].Leaf1.IP = AltIP41
				conn.Spec.Mesh.Links[0].Leaf2.IP = AltIP40
			})),
		},
		{
			name:       "collision-fabric-with-gateway-IP",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.BasePortName = wiringapi.NewBasePortName("gateway-1/enp2s2")
				conn.Spec.Gateway.Links[0].Switch.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
			})),
			err: true,
		},
		{
			name:       "collision-fabric-with-gateway-port",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.IP = AltIP41
				conn.Spec.Gateway.Links[0].Switch.IP = AltIP40
			})),
			err: true,
		},
		{
			name:       "no-collision-fabric-with-gateway",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.BasePortName = wiringapi.NewBasePortName("gateway-1/enp2s2")
				conn.Spec.Gateway.Links[0].Switch.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
				conn.Spec.Gateway.Links[0].Gateway.IP = AltIP41
				conn.Spec.Gateway.Links[0].Switch.IP = AltIP40
			})),
		},
		{
			name:       "collision-mesh-with-fabric-IP",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Fabric.Links[0].Spine.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
			})),
			err: true,
		},
		{
			name:       "collision-mesh-with-fabric-port",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.IP = AltIP41
				conn.Spec.Fabric.Links[0].Spine.IP = AltIP40
			})),
			err: true,
		},
		{
			name:       "no-collision-mesh-with-fabric",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Fabric.Links[0].Spine.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
				conn.Spec.Fabric.Links[0].Leaf.IP = AltIP41
				conn.Spec.Fabric.Links[0].Spine.IP = AltIP40
			})),
		},
		{
			name:       "collision-mesh-with-mesh-IP",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects: withObjs(base, meshConnGen("mesh-2", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Mesh.Links[0].Leaf2.BasePortName = wiringapi.NewBasePortName("leaf-02/E1/3")
			})),
			err: true,
		},
		{
			name:       "collision-mesh-with-mesh-port",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects: withObjs(base, meshConnGen("mesh-2", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.IP = AltIP41
				conn.Spec.Mesh.Links[0].Leaf2.IP = AltIP40
			})),
			err: true,
		},
		{
			name:       "no-collision-mesh-with-mesh",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects: withObjs(base, meshConnGen("mesh-2", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Mesh.Links[0].Leaf2.BasePortName = wiringapi.NewBasePortName("leaf-02/E1/3")
				conn.Spec.Mesh.Links[0].Leaf1.IP = AltIP41
				conn.Spec.Mesh.Links[0].Leaf2.IP = AltIP40
			})),
		},
		{
			name:       "collision-mesh-with-gateway-IP",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects:    withObjs(base, gwConnGen("gw-2")), // mesh and gw conns have no ports in common
			err:        true,
		},
		{
			name:       "no-collision-mesh-with-gateway",
			conn:       meshConnGen("mesh-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.IP = AltIP41
				conn.Spec.Gateway.Links[0].Switch.IP = AltIP40
			})),
		},
		{
			// no IPs at all means BGP unnumbered
			name: "unnumbered-fabric",
			conn: fabricConnGen("fabric-1", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Spine.IP = ""
				conn.Spec.Fabric.Links[0].Leaf.IP = ""
			}),
			withClient: true,
			objects:    base,
		},
		{
			name: "unnumbered-mesh",
			conn: meshConnGen("mesh-1", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.IP = ""
				conn.Spec.Mesh.Links[0].Leaf2.IP = ""
			}),
			withClient: true,
			objects:    base,
		},
		{
			name: "half-numbered-fabric",
			conn: fabricConnGen("fabric-1", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.IP = ""
			}),
			withClient: true,
			objects:    base,
			err:        true,
		},
		{
			// the gateway can't do unnumbered yet, so both sides are required
			name: "unnumbered-gateway-rejected",
			conn: gwConnGen("gw-1", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Switch.IP = ""
				conn.Spec.Gateway.Links[0].Gateway.IP = ""
			}),
			withClient: true,
			objects:    base,
			err:        true,
		},
		{
			name: "gateway-conn-two-links",
			conn: gwConnGen("gw-1", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links = append(conn.Spec.Gateway.Links, wiringapi.GatewayLink{
					Switch:  wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName("spine-01/E1/2"), IP: "172.30.128.2/31"},
					Gateway: wiringapi.ConnGatewayLinkGateway{BasePortName: wiringapi.NewBasePortName("gateway-1/enp2s2"), IP: "172.30.128.3/31"},
				})
			}),
			withClient: true,
			objects:    base,
		},
		{
			name: "gateway-conn-two-gateways",
			conn: gwConnGen("gw-1", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links = append(conn.Spec.Gateway.Links, wiringapi.GatewayLink{
					Switch:  wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName("spine-01/E1/2"), IP: "172.30.128.2/31"},
					Gateway: wiringapi.ConnGatewayLinkGateway{BasePortName: wiringapi.NewBasePortName("gateway-2/enp2s1"), IP: "172.30.128.3/31"},
				})
			}),
			withClient: true,
			objects:    base,
			err:        true,
		},
		{
			name: "half-numbered-gateway",
			conn: gwConnGen("gw-1", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.IP = ""
			}),
			withClient: true,
			objects:    base,
			err:        true,
		},
		{
			name: "half-numbered-mesh",
			conn: meshConnGen("mesh-1", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.IP = ""
			}),
			withClient: true,
			objects:    base,
			err:        true,
		},
		{
			name:       "collision-gateway-with-fabric-IP",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Fabric.Links[0].Spine.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
			})),
			err: true,
		},
		{
			name:       "collision-gateway-with-fabric-port",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.IP = AltIP41
				conn.Spec.Fabric.Links[0].Spine.IP = AltIP40
			})),
			err: true,
		},
		{
			name:       "no-collision-gateway-with-fabric",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, fabricConnGen("fabric-2", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/2")
				conn.Spec.Fabric.Links[0].Spine.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
				conn.Spec.Fabric.Links[0].Leaf.IP = AltIP41
				conn.Spec.Fabric.Links[0].Spine.IP = AltIP40
			})),
		},
		{
			name:       "collision-gateway-with-mesh-IP",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects:    withObjs(base, meshConnGen("mesh-2")), // mesh and gw conns have no ports in common
			err:        true,
		},
		{
			name:       "no-collision-gateway-with-mesh",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, meshConnGen("mesh-2", func(conn *wiringapi.Connection) {
				conn.Spec.Mesh.Links[0].Leaf1.IP = AltIP41
				conn.Spec.Mesh.Links[0].Leaf2.IP = AltIP40
			})),
		},
		{
			name:       "collision-gateway-with-gateway-IP",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.BasePortName = wiringapi.NewBasePortName("gateway-1/enp2s2")
				conn.Spec.Gateway.Links[0].Switch.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
			})),
			err: true,
		},
		{
			name:       "collision-gateway-with-gateway-port",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.IP = AltIP41
				conn.Spec.Gateway.Links[0].Switch.IP = AltIP40
			})),
			err: true,
		},
		{
			name:       "no-collision-gateway-with-gateway",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Gateway.BasePortName = wiringapi.NewBasePortName("gateway-1/enp2s2")
				conn.Spec.Gateway.Links[0].Switch.BasePortName = wiringapi.NewBasePortName("spine-01/E1/3")
				conn.Spec.Gateway.Links[0].Gateway.IP = AltIP41
				conn.Spec.Gateway.Links[0].Switch.IP = AltIP40
			})),
		},
		{
			name:       "collision-with-port-other-breakout",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, &wiringapi.Connection{
				Name:      "existing",
				Namespace: kmetav1.NamespaceDefault,
				Spec: wiringapi.ConnectionSpec{
					Unbundled: &wiringapi.ConnUnbundled{
						Link: wiringapi.ServerToSwitchLink{
							Server: wiringapi.NewBasePortName("server-01/enp2s1"),
							Switch: wiringapi.NewBasePortName("leaf-01/E1/1/1"),
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "collision-with-port-our-breakout",
			conn: fabricConnGen("fabric-1", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/1/1")
			}),
			withClient: true,
			objects: withObjs(base, &wiringapi.Connection{
				Name:      "existing",
				Namespace: kmetav1.NamespaceDefault,
				Spec: wiringapi.ConnectionSpec{
					Unbundled: &wiringapi.ConnUnbundled{
						Link: wiringapi.ServerToSwitchLink{
							Server: wiringapi.NewBasePortName("server-01/enp2s1"),
							Switch: wiringapi.NewBasePortName("leaf-01/E1/1"),
						},
					},
				},
			}),
			err: true,
		},
		{
			name: "disjoint-breakouts-of-same-parent",
			conn: fabricConnGen("fabric-1", func(conn *wiringapi.Connection) {
				conn.Spec.Fabric.Links[0].Leaf.BasePortName = wiringapi.NewBasePortName("leaf-01/E1/1/1")
			}),
			withClient: true,
			objects: withObjs(base, &wiringapi.Connection{
				Name:      "existing",
				Namespace: kmetav1.NamespaceDefault,
				Spec: wiringapi.ConnectionSpec{
					Unbundled: &wiringapi.ConnUnbundled{
						Link: wiringapi.ServerToSwitchLink{
							Server: wiringapi.NewBasePortName("server-01/enp2s1"),
							Switch: wiringapi.NewBasePortName("leaf-01/E1/1/2"),
						},
					},
				},
			}),
		},
		{
			name:       "disjoint-breakouts-using-parent-alias",
			conn:       fabricConnGen("fabric-1"),
			withClient: true,
			objects: withObjs(base, &wiringapi.Connection{
				Name:      "existing",
				Namespace: kmetav1.NamespaceDefault,
				Spec: wiringapi.ConnectionSpec{
					Unbundled: &wiringapi.ConnUnbundled{
						Link: wiringapi.ServerToSwitchLink{
							Server: wiringapi.NewBasePortName("server-01/enp2s1"),
							Switch: wiringapi.NewBasePortName("leaf-01/E1/1/2"),
						},
					},
				},
			}),
		},
		{
			name:       "no-collision-server-ports-on-other-switch",
			conn:       unbundledConn("unbundled-1", "leaf-01/E1/2", "server-01/enp2s1"),
			withClient: true,
			objects:    withObjs(base, server, unbundledConn("unbundled-2", "leaf-02/E1/2", "server-01/enp2s2")),
		},
		{
			// only found by the server's connections, the switches differ
			name:       "collision-server-port-on-other-switch",
			conn:       unbundledConn("unbundled-1", "leaf-01/E1/2", "server-01/enp2s1"),
			withClient: true,
			objects:    withObjs(base, server, unbundledConn("unbundled-2", "leaf-02/E1/2", "server-01/enp2s1")),
			err:        true,
		},
		{
			// only found by the gateway connections, the switches differ
			name:       "collision-gateway-with-gateway-port-on-other-switch",
			conn:       gwConnGen("gw-1"),
			withClient: true,
			objects: withObjs(base, gwConnGen("gw-2", func(conn *wiringapi.Connection) {
				conn.Spec.Gateway.Links[0].Switch.BasePortName = wiringapi.NewBasePortName("leaf-02/E1/5")
				conn.Spec.Gateway.Links[0].Gateway.IP = AltIP41
				conn.Spec.Gateway.Links[0].Switch.IP = AltIP40
			})),
			err: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &meta.FabricConfig{
				ReservedSubnets: []string{"172.30.1.0/24"},
				FabricSubnet:    "172.30.128.0/24",
				FabricMode:      meta.FabricModeSpineLeaf,
				IncludeCumulus:  true,
				ExtraValidators: meta.ExtraValidators{
					Connection: func(context.Context, kclient.Reader, kclient.Object) error { return nil },
				},
			}
			err := cfg.WithReservedSubnets()
			require.NoError(t, err)
			ctx := t.Context()

			var kube kclient.Client
			if tt.withClient {
				scheme := runtime.NewScheme()
				require.NoError(t, wiringapi.AddToScheme(scheme))
				// the default fabric always exists
				defaultFabric := withName(wiringapi.DefaultFabric, &wiringapi.Fabric{Spec: wiringapi.FabricSpec{
					Domains: map[string]wiringapi.FabricDomainSpec{wiringapi.DefaultFabricDomain: {}},
				}})
				objs := withObjs(tt.objects, defaultFabric)
				for idx, obj := range objs {
					// stored connections carry the labels they are looked up by
					if conn, ok := obj.(*wiringapi.Connection); ok {
						conn = conn.DeepCopy()
						conn.Default()
						objs[idx] = conn
					}
				}
				kube = fake.NewClientBuilder().
					WithScheme(scheme).
					WithObjects(objs...).
					Build()
				profiles := switchprofile.NewDefaultSwitchProfiles()
				require.NoError(t, profiles.RegisterAll(ctx, kube, cfg))
				require.NoError(t, profiles.Enforce(ctx, kube, cfg, false))
			}

			// as the mutating webhook does before validation
			tt.conn.Default()
			_, err = tt.conn.Validate(ctx, kube, cfg)
			if tt.err {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
		})
	}
}

// without a client nothing that needs other objects is checked, but the fabric still has to be set
func TestConnectionValidationWithoutClient(t *testing.T) {
	conn := fabricConnGen("spine-01--fabric--leaf-01")
	_, err := conn.Validate(t.Context(), nil, nil)
	require.ErrorIs(t, err, wiringapi.ErrFabricNotSet)

	conn.Default()
	_, err = conn.Validate(t.Context(), nil, nil)
	require.NoError(t, err)
}

var errExtraValidator = errors.New("extra validator")

func TestConnectionValidationExtraValidator(t *testing.T) {
	ctx := t.Context()
	cfg := &meta.FabricConfig{
		ReservedSubnets: []string{"172.30.1.0/24"},
		FabricSubnet:    "172.30.128.0/24",
		FabricMode:      meta.FabricModeSpineLeaf,
	}
	require.NoError(t, cfg.WithReservedSubnets())

	scheme := runtime.NewScheme()
	require.NoError(t, wiringapi.AddToScheme(scheme))
	switchWithRole := func(name string, role wiringapi.SwitchRole) *wiringapi.Switch {
		sw := withName(name, &wiringapi.Switch{Spec: wiringapi.SwitchSpec{Role: role, Profile: switchprofile.DellS5232FON.Name}})
		sw.Default()

		return sw
	}
	kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		withName(wiringapi.DefaultFabric, &wiringapi.Fabric{Spec: wiringapi.FabricSpec{
			Domains: map[string]wiringapi.FabricDomainSpec{wiringapi.DefaultFabricDomain: {}},
		}}),
		switchWithRole("spine-01", wiringapi.SwitchRoleSpine),
		switchWithRole("leaf-01", wiringapi.SwitchRoleServerLeaf),
	).Build()
	profiles := switchprofile.NewDefaultSwitchProfiles()
	require.NoError(t, profiles.RegisterAll(ctx, kube, cfg))
	require.NoError(t, profiles.Enforce(ctx, kube, cfg, false))

	conn := fabricConnGen("spine-01--fabric--leaf-01")
	conn.Default()

	_, err := conn.Validate(ctx, kube, nil)
	require.ErrorContains(t, err, "fabric config is required")

	_, err = conn.Validate(ctx, kube, cfg)
	require.ErrorContains(t, err, "connection extra validator is not set")

	var validated []string
	cfg.ExtraValidators.Connection = func(_ context.Context, _ kclient.Reader, obj kclient.Object) error {
		validated = append(validated, obj.GetName())

		return errExtraValidator
	}
	_, err = conn.Validate(ctx, kube, cfg)
	require.ErrorIs(t, err, errExtraValidator)
	require.Equal(t, []string{conn.Name}, validated)
}
