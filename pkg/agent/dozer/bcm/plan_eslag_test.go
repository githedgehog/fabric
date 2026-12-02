// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package bcm

import (
	"testing"

	"github.com/stretchr/testify/require"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
	wiringapi "go.githedgehog.com/fabric/api/wiring/v1beta1"
	"go.githedgehog.com/fabric/pkg/agent/dozer"
)

func TestPlanESLAGLinkStateTracking(t *testing.T) {
	mesh := func(links ...[2]string) wiringapi.ConnectionSpec {
		conn := &wiringapi.ConnMesh{}
		for _, link := range links {
			conn.Links = append(conn.Links, wiringapi.MeshLink{
				Leaf1: wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(link[0])},
				Leaf2: wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName(link[1])},
			})
		}

		return wiringapi.ConnectionSpec{Mesh: conn}
	}

	for _, tt := range []struct {
		name        string
		peers       []string
		connections map[string]wiringapi.ConnectionSpec
		tracked     []string
	}{
		{
			name:  "two-leaf mesh, ES peer is the only upstream",
			peers: []string{"leaf-02"},
			connections: map[string]wiringapi.ConnectionSpec{
				"leaf-01--mesh--leaf-02": mesh([2]string{"leaf-01/E1/1", "leaf-02/E1/1"}, [2]string{"leaf-01/E1/2", "leaf-02/E1/2"}),
			},
		},
		{
			name:  "chain end, ES peer is the only upstream",
			peers: []string{"leaf-02"},
			connections: map[string]wiringapi.ConnectionSpec{
				"leaf-01--mesh--leaf-02": mesh([2]string{"leaf-01/E1/1", "leaf-02/E1/1"}),
				"leaf-02--mesh--leaf-03": mesh([2]string{"leaf-02/E1/2", "leaf-03/E1/2"}),
			},
		},
		{
			name:  "chain middle, ES peer and another leaf",
			peers: []string{"leaf-02"},
			connections: map[string]wiringapi.ConnectionSpec{
				"leaf-01--mesh--leaf-02": mesh([2]string{"leaf-01/E1/1", "leaf-02/E1/1"}),
				"leaf-01--mesh--leaf-03": mesh([2]string{"leaf-03/E1/2", "leaf-01/E1/2"}),
			},
			tracked: []string{"E1/1", "E1/2"},
		},
		{
			name:  "chain end, ES peer at the other end",
			peers: []string{"leaf-03"},
			connections: map[string]wiringapi.ConnectionSpec{
				"leaf-01--mesh--leaf-02": mesh([2]string{"leaf-01/E1/1", "leaf-02/E1/1"}),
				"leaf-02--mesh--leaf-03": mesh([2]string{"leaf-02/E1/2", "leaf-03/E1/2"}),
			},
			tracked: []string{"E1/1"},
		},
		{
			name:  "three-leaf full mesh",
			peers: []string{"leaf-02", "leaf-03"},
			connections: map[string]wiringapi.ConnectionSpec{
				"leaf-01--mesh--leaf-02": mesh([2]string{"leaf-01/E1/1", "leaf-02/E1/1"}),
				"leaf-01--mesh--leaf-03": mesh([2]string{"leaf-01/E1/2", "leaf-03/E1/1"}),
				"leaf-02--mesh--leaf-03": mesh([2]string{"leaf-02/E1/2", "leaf-03/E1/2"}),
			},
			tracked: []string{"E1/1", "E1/2"},
		},
		{
			name:  "single spine",
			peers: []string{"leaf-02"},
			connections: map[string]wiringapi.ConnectionSpec{
				"spine-01--fabric--leaf-01": {Fabric: &wiringapi.ConnFabric{Links: []wiringapi.FabricLink{{
					Spine: wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName("spine-01/E1/1")},
					Leaf:  wiringapi.ConnFabricLinkSwitch{BasePortName: wiringapi.NewBasePortName("leaf-01/E1/1")},
				}}}},
			},
			tracked: []string{"E1/1"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ag := &agentapi.Agent{}
			ag.Name = firstLeaf
			ag.Spec.Role = wiringapi.SwitchRoleServerLeaf
			ag.Spec.RedundancyGroupPeers = tt.peers
			ag.Spec.Connections = tt.connections

			spec := &dozer.Spec{
				VRFs:          map[string]*dozer.SpecVRF{VRFDefault: {}},
				LSTGroups:     map[string]*dozer.SpecLSTGroup{},
				LSTInterfaces: map[string]*dozer.SpecLSTInterface{},
			}
			require.NoError(t, planESLAG(ag, spec))

			if len(tt.tracked) == 0 {
				require.Empty(t, spec.LSTGroups)
				require.Empty(t, spec.LSTInterfaces)

				return
			}

			require.Equal(t, map[string]*dozer.SpecLSTGroup{
				LSTGroupSpineLink: {AllEVPNESDownstream: new(true), Timeout: new(uint16(60))},
			}, spec.LSTGroups)
			want := map[string]*dozer.SpecLSTInterface{}
			for _, port := range tt.tracked {
				want[port] = &dozer.SpecLSTInterface{Groups: []string{LSTGroupSpineLink}}
			}
			require.Equal(t, want, spec.LSTInterfaces)
		})
	}
}
