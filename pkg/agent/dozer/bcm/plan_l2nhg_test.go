// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package bcm

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
	"go.githedgehog.com/fabric/pkg/agent/dozer"
	"go.githedgehog.com/fabric/pkg/ctrl/switchprofile"
	kyaml "sigs.k8s.io/yaml"
)

func TestPlanL2NexthopGroup(t *testing.T) {
	isL2NHG := func(a dozer.Action) bool { return a.(*Action).ASummary == "Update L2 nexthop group" }

	for _, tt := range []struct {
		silicon string
		want    *bool
	}{
		{silicon: switchprofile.SiliconBroadcomTD4_X11, want: new(true)},
		{silicon: switchprofile.SiliconVS},
	} {
		t.Run(tt.silicon, func(t *testing.T) {
			agData, err := os.ReadFile(filepath.Join(testdataDir, "reg-leaf-3.in.agent.yaml"))
			require.NoError(t, err)
			ag := &agentapi.Agent{}
			require.NoError(t, kyaml.Unmarshal(agData, ag))
			ag.Spec.SwitchProfile.SwitchSilicon = tt.silicon

			bp := &BroadcomProcessor{client: newGNMIMock(), skipCustomFuncs: true}
			desired, err := bp.PlanDesiredState(t.Context(), ag)
			require.NoError(t, err)
			require.Equal(t, tt.want, desired.L2NexthopGroup)

			// a fresh TD4 switch has no L2_NEXTHOP_GROUP entry at all
			actual := &dozer.Spec{}
			if tt.want != nil {
				require.NoError(t, loadActualL2NexthopGroup(t.Context(), bp.client, actual))
				require.Equal(t, new(false), actual.L2NexthopGroup)
			}

			actions, err := bp.CalculateActions(t.Context(), actual, desired)
			require.NoError(t, err)
			require.Equal(t, tt.want != nil, slices.ContainsFunc(actions, isL2NHG))

			_, err = bp.ApplyActions(t.Context(), actions)
			require.NoError(t, err)

			loaded, err := bp.LoadActualState(t.Context(), ag)
			require.NoError(t, err)
			require.Equal(t, tt.want, loaded.L2NexthopGroup)

			actions, err = bp.CalculateActions(t.Context(), loaded, desired)
			require.NoError(t, err)
			require.False(t, slices.ContainsFunc(actions, isL2NHG), "applied again on the next pass")
		})
	}
}
