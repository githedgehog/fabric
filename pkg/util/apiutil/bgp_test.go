// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package apiutil_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
	"go.githedgehog.com/fabric/api/meta"
	vpcapi "go.githedgehog.com/fabric/api/vpc/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	"go.githedgehog.com/fabric/pkg/ctrl/switchprofile"
	"go.githedgehog.com/fabric/pkg/util/apiutil"
	kmetav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// Unnumbered sessions are keyed by the port they run over, so the expected neighbors have to line
// up with what the agent reports for them: one entry per link, rather than every unnumbered link
// on the switch sharing a single key that matches nothing.
func TestGetBGPNeighborsUnnumbered(t *testing.T) {
	const (
		self     = "leaf-01"
		spine    = "spine-01"
		spineASN = uint32(65100)
		wVLAN    = uint16(3123)
	)

	sw := &wiringapi.Switch{
		Name: self, Namespace: kmetav1.NamespaceDefault,
		Spec: wiringapi.SwitchSpec{Role: wiringapi.SwitchRoleServerLeaf, Profile: switchprofile.DellS5248FON.Name},
	}

	// not one of the inspected switches, so it's fetched as a peer
	spineSw := &wiringapi.Switch{
		Name: spine, Namespace: kmetav1.NamespaceDefault,
		Spec: wiringapi.SwitchSpec{Role: wiringapi.SwitchRoleSpine, ASN: spineASN, ProtocolIP: "172.30.11.2/32"},
	}

	fabricConn := &wiringapi.Connection{
		Name: self + "--fabric--" + spine, Namespace: kmetav1.NamespaceDefault,
		Spec: wiringapi.ConnectionSpec{
			Fabric: &wiringapi.ConnFabric{
				Links: []wiringapi.FabricLink{
					{
						Spine: wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(spine + "/E1/1")},
						Leaf:  wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(self + "/E1/1")},
					},
					{
						Spine: wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(spine + "/E1/2")},
						Leaf:  wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(self + "/E1/2")},
					},
					// a breakout-capable port, which the agent reports as E1/53/1
					{
						Spine: wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(spine + "/E1/53")},
						Leaf:  wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(self + "/E1/53")},
					},
				},
			},
		},
	}

	// E1/1 and E1/2 are plain SFP28 ports on the S5248F, E1/53 a breakout-capable QSFP28
	newProfile := func(silicon string, nosType meta.NOSType) *wiringapi.SwitchProfile {
		sp := switchprofile.DellS5248FON.DeepCopy()
		sp.Namespace = kmetav1.NamespaceDefault
		sp.Spec.SwitchSilicon = silicon
		sp.Spec.NOSType = nosType

		return sp
	}

	newAgent := func() *agentapi.Agent {
		ag := &agentapi.Agent{Name: self, Namespace: kmetav1.NamespaceDefault}
		ag.Spec.Catalog.TH5WorkaroundVLANs = map[string]uint16{"E1/1": wVLAN, "E1/2": wVLAN + 1, "E1/53": wVLAN + 2}

		return ag
	}

	// what the agent reports once the NOS interface names are translated back to API ports
	reported := func(keys ...string) map[string]map[string]agentapi.SwitchStateBGPNeighbor {
		neighs := map[string]agentapi.SwitchStateBGPNeighbor{}
		for _, key := range keys {
			neighs[key] = agentapi.SwitchStateBGPNeighbor{SessionState: agentapi.BGPNeighborSessionStateEstablished}
		}

		return map[string]map[string]agentapi.SwitchStateBGPNeighbor{"default": neighs}
	}

	type neighbor struct {
		conn string
		port string
	}

	for _, tt := range []struct {
		name       string
		silicon    string
		nosType    meta.NOSType
		reported   []string
		expected   map[string]neighbor // neighbor key -> connection and port it belongs to
		overlayBFD bool
	}{
		{
			name:     "fabric links",
			silicon:  switchprofile.SiliconVS,
			nosType:  meta.NOSTypeSONiCBCMVS,
			reported: []string{"E1/1", "E1/2", "E1/53/1", "172.30.11.2"},
			expected: map[string]neighbor{
				"E1/1":        {conn: fabricConn.Name, port: "E1/1"},
				"E1/2":        {conn: fabricConn.Name, port: "E1/2"},
				"E1/53/1":     {conn: fabricConn.Name, port: "E1/53/1"},
				"172.30.11.2": {port: "Lo"},
			},
		},
		{
			// Cumulus runs BFD on the overlay sessions between the loopbacks too
			name:     "on Cumulus",
			silicon:  switchprofile.SiliconVS,
			nosType:  meta.NOSTypeCumulusVX,
			reported: []string{"E1/1", "E1/2", "E1/53/1", "172.30.11.2"},
			expected: map[string]neighbor{
				"E1/1":        {conn: fabricConn.Name, port: "E1/1"},
				"E1/2":        {conn: fabricConn.Name, port: "E1/2"},
				"E1/53/1":     {conn: fabricConn.Name, port: "E1/53/1"},
				"172.30.11.2": {port: "Lo"},
			},
			overlayBFD: true,
		},
		{
			// the peering runs over the workaround SVI, one per link, named after the port the
			// VLAN was allocated for
			name:     "on TH5",
			silicon:  switchprofile.SiliconBroadcomTH5,
			nosType:  meta.NOSTypeSONiCBCMBase,
			reported: []string{"E1/1.3123", "E1/2.3124", "E1/53.3125", "172.30.11.2"},
			expected: map[string]neighbor{
				"E1/1.3123":   {conn: fabricConn.Name, port: "E1/1"},
				"E1/2.3124":   {conn: fabricConn.Name, port: "E1/2"},
				"E1/53.3125":  {conn: fabricConn.Name, port: "E1/53/1"},
				"172.30.11.2": {port: "Lo"},
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			require.NoError(t, wiringapi.AddToScheme(scheme))
			require.NoError(t, vpcapi.AddToScheme(scheme))
			require.NoError(t, agentapi.AddToScheme(scheme))

			ag := newAgent()
			ag.Status.State.BGPNeighbors = reported(tt.reported...)

			objs := []kclient.Object{sw, spineSw, newProfile(tt.silicon, tt.nosType), ag} //nolint:prealloc
			for _, conn := range []*wiringapi.Connection{fabricConn} {
				conn := conn.DeepCopy()
				conn.Default()
				objs = append(objs, conn)
			}

			kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).
				WithStatusSubresource(ag).Build()
			require.NoError(t, kube.Status().Update(t.Context(), ag))

			status, err := apiutil.GetBGPStatus(t.Context(), kube, &meta.FabricConfig{}, apiutil.SwitchFilter{Names: []string{self}})
			require.NoError(t, err)
			require.Contains(t, status, self)
			neighs := status[self].Neighbors

			// an expected key that does not match what the agent reports shows up as an extra
			// entry, which is what keying every unnumbered session by "unnum" used to do
			require.Len(t, neighs["default"], len(tt.expected))

			for key, want := range tt.expected {
				neigh, ok := neighs["default"][key]
				require.True(t, ok, "neighbor %s must be present", key)
				require.True(t, neigh.Expected, "neighbor %s must be expected", key)
				require.Equal(t, want.conn, neigh.ConnectionName)
				require.Equal(t, want.port, neigh.Port)
				require.Equal(t, agentapi.BGPNeighborSessionStateEstablished, neigh.SessionState,
					"neighbor %s must join the state the agent reports", key)

				// BFD runs on the link sessions, which are expected even without a BFD session reported
				peer, ok := status[self].BFDPeers["default"][key]
				if want.port == "Lo" && !tt.overlayBFD {
					require.False(t, ok, "loopback neighbor %s must not be a BFD peer", key)

					continue
				}
				require.True(t, ok, "BFD peer %s must be present", key)
				require.True(t, peer.Expected, "BFD peer %s must be expected", key)
				require.Equal(t, want.conn, peer.ConnectionName)
				require.Equal(t, want.port, peer.Port)
			}
		})
	}
}

// an unnumbered external session is reported under the subinterface it runs over
func TestGetBGPNeighborsUnnumberedExternal(t *testing.T) {
	const self = "leaf-01"

	scheme := runtime.NewScheme()
	require.NoError(t, wiringapi.AddToScheme(scheme))
	require.NoError(t, vpcapi.AddToScheme(scheme))
	require.NoError(t, agentapi.AddToScheme(scheme))

	sp := switchprofile.DellS5248FON.DeepCopy()
	sp.Namespace = kmetav1.NamespaceDefault

	conn := &wiringapi.Connection{
		Name: self + "--external", Namespace: kmetav1.NamespaceDefault,
		Spec: wiringapi.ConnectionSpec{
			External: &wiringapi.ConnExternal{Link: wiringapi.ConnExternalLink{Switch: wiringapi.NewBasePortName(self + "/E1/3")}},
		},
	}
	conn.Default()

	ext := &vpcapi.External{
		Name: "ext", Namespace: kmetav1.NamespaceDefault,
		Spec: vpcapi.ExternalSpec{IPv4Namespace: "default"},
	}
	attach := func(name string, vlan uint16, switchIP, neighIP string) *vpcapi.ExternalAttachment {
		att := &vpcapi.ExternalAttachment{
			Name: name, Namespace: kmetav1.NamespaceDefault,
			Spec: vpcapi.ExternalAttachmentSpec{
				External:   ext.Name,
				Connection: conn.Name,
				Switch:     vpcapi.ExternalAttachmentSwitch{VLAN: vlan, IP: switchIP},
				Neighbor:   vpcapi.ExternalAttachmentNeighbor{ASN: 64000, IP: neighIP},
			},
		}
		att.Default()

		return att
	}

	sw := &wiringapi.Switch{
		Name: self, Namespace: kmetav1.NamespaceDefault,
		Spec: wiringapi.SwitchSpec{Role: wiringapi.SwitchRoleServerLeaf, Profile: switchprofile.DellS5248FON.Name},
	}

	// the VRF of the external is named by the agent of the switch NOS
	for _, tt := range []struct {
		nosType meta.NOSType
		vrf     string
	}{
		{nosType: meta.NOSTypeSONiCBCMBase, vrf: "VrfEext"},
		{nosType: meta.NOSTypeCumulusMlx, vrf: "ext-ext"},
	} {
		vrf := tt.vrf
		t.Run(string(tt.nosType), func(t *testing.T) {
			sp := sp.DeepCopy()
			sp.Spec.NOSType = tt.nosType

			ag := &agentapi.Agent{Name: self, Namespace: kmetav1.NamespaceDefault}
			heartbeat := kmetav1.Time{Time: time.Now().Truncate(time.Second)}
			ag.Status.LastHeartbeat = heartbeat
			ag.Status.State.BGPNeighbors = map[string]map[string]agentapi.SwitchStateBGPNeighbor{
				vrf: {
					"E1/3.101": {SessionState: agentapi.BGPNeighborSessionStateEstablished},
					"10.0.0.2": {SessionState: agentapi.BGPNeighborSessionStateEstablished},
				},
			}

			kube := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(sw, sp, ag, conn, ext, attach("unnum", 101, "", ""), attach("num", 102, "10.0.0.1/30", "10.0.0.2")).
				WithStatusSubresource(ag).Build()
			require.NoError(t, kube.Status().Update(t.Context(), ag))

			status, err := apiutil.GetBGPStatus(t.Context(), kube, &meta.FabricConfig{}, apiutil.SwitchFilter{Names: []string{self}})
			require.NoError(t, err)
			require.True(t, heartbeat.Equal(&status[self].Collected.Time))
			require.False(t, status[self].Collected.Stale)
			require.Len(t, status[self].Neighbors, 2, "only the default VRF and the one of the external")
			neighs := status[self].Neighbors[vrf]
			require.Len(t, neighs, 2)

			for key, unnumbered := range map[string]bool{"E1/3.101": true, "10.0.0.2": false} {
				neigh, ok := neighs[key]
				require.True(t, ok, "neighbor %s must be present", key)
				require.True(t, neigh.Expected, "neighbor %s must be expected", key)
				require.Equal(t, unnumbered, neigh.Unnumbered, "neighbor %s", key)
				require.Equal(t, "E1/3", neigh.Port)
				require.Equal(t, agentapi.BGPNeighborSessionStateEstablished, neigh.SessionState)
			}
		})
	}
}
