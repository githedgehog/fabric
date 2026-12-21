// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package bcm

import (
	"context"
	"fmt"
	"testing"

	"github.com/openconfig/gnmic/pkg/api"
	"github.com/openconfig/ygot/ygot"
	"github.com/stretchr/testify/require"
	"go.githedgehog.com/fabric-bcm-ygot/pkg/oc"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
	"go.githedgehog.com/fabric/pkg/agent/switchstate"
)

// notFoundClient fails the Get of one path the way the switch does when there is nothing there
type notFoundClient struct {
	*gnmiMockClient
	path string
}

func (c notFoundClient) Get(ctx context.Context, path string, dest ygot.ValidatedGoStruct, opts ...api.GNMIOption) error {
	if path == c.path {
		return fmt.Errorf("%s desc = no data", errGRPCNotFound) //nolint:err113
	}

	return c.gnmiMockClient.Get(ctx, path, dest, opts...)
}

// With GTSM the BFD session of a numbered link is multihop: it's reported like the single-hop ones, and only read
// with GTSM on.
func TestUpdateBFDPeerMetricsMultihop(t *testing.T) {
	t.Parallel()

	mock := newGNMIMock()
	mock.root.Bfd = &oc.OpenconfigBfd_Bfd{
		BfdShopSessions: &oc.OpenconfigBfd_Bfd_BfdShopSessions{},
		BfdMhopSessions: &oc.OpenconfigBfd_Bfd_BfdMhopSessions{},
	}

	shop, err := mock.root.Bfd.BfdShopSessions.NewSingleHop("fe80::1", "Ethernet0", VRFDefault, "fe80::2")
	require.NoError(t, err)
	shop.State = &oc.OpenconfigBfd_Bfd_BfdShopSessions_SingleHop_State{
		SessionState:  oc.OpenconfigBfd_BfdSessionState_UP,
		ActiveProfile: new(FabricBFDProfile),
	}

	mhop, err := mock.root.Bfd.BfdMhopSessions.NewMultiHop("172.30.128.21", "", VRFDefault, "172.30.128.20")
	require.NoError(t, err)
	mhop.State = &oc.OpenconfigBfd_Bfd_BfdMhopSessions_MultiHop_State{
		SessionState:       oc.OpenconfigBfd_BfdSessionState_DOWN,
		ActiveProfile:      new(FabricBFDProfile),
		FailureTransitions: new(uint64(3)),
	}

	unnumbered := agentapi.SwitchStateBFDPeer{SessionState: agentapi.BFDSessionStateUp, Profile: FabricBFDProfile}
	numbered := agentapi.SwitchStateBFDPeer{
		SessionState:       agentapi.BFDSessionStateDown,
		Profile:            FabricBFDProfile,
		FailureTransitions: 3,
	}

	for _, tt := range []struct {
		name       string
		gtsm       bool
		noSingle   bool
		want       map[string]agentapi.SwitchStateBFDPeer
		wantStates map[string]float64
		wantFails  map[string]float64
	}{
		{
			name:       "GTSM off",
			want:       map[string]agentapi.SwitchStateBFDPeer{"E1/1": unnumbered},
			wantStates: map[string]float64{"peer=E1/1,vrf=default": 1},
			wantFails:  map[string]float64{},
		},
		{
			name:       "GTSM on",
			gtsm:       true,
			want:       map[string]agentapi.SwitchStateBFDPeer{"E1/1": unnumbered, "172.30.128.21": numbered},
			wantStates: map[string]float64{"peer=E1/1,vrf=default": 1, "peer=172.30.128.21,vrf=default": 2},
			wantFails:  map[string]float64{"peer=172.30.128.21,vrf=default": 3},
		},
		{
			name:       "GTSM on, no single-hop sessions",
			gtsm:       true,
			noSingle:   true,
			want:       map[string]agentapi.SwitchStateBFDPeer{"172.30.128.21": numbered},
			wantStates: map[string]float64{"peer=172.30.128.21,vrf=default": 2},
			wantFails:  map[string]float64{"peer=172.30.128.21,vrf=default": 3},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var client GNMICClient = mock
			if tt.noSingle {
				client = notFoundClient{gnmiMockClient: mock, path: "/openconfig-bfd:bfd/openconfig-bfd-ext:bfd-shop-sessions"}
			}

			ag := &agentapi.Agent{}
			ag.Spec.Config.EnableGTSM = tt.gtsm
			reg := switchstate.NewRegistry()
			swState := &agentapi.SwitchState{BFDPeers: map[string]map[string]agentapi.SwitchStateBFDPeer{}}
			p := &BroadcomProcessor{client: client}

			require.NoError(t, p.updateBFDPeerMetrics(t.Context(), reg, swState, ag, map[string]string{"Ethernet0": "E1/1"}))

			require.Equal(t, map[string]map[string]agentapi.SwitchStateBFDPeer{VRFDefault: tt.want}, swState.BFDPeers)
			require.Equal(t, tt.wantStates, metricSeries(t, reg, "bfd_peer_session_state"))
			require.Equal(t, tt.wantFails, metricSeries(t, reg, "bfd_peer_failure_transitions"))
		})
	}
}
