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
	kyaml "sigs.k8s.io/yaml"
)

func TestPlanL2NexthopGroup(t *testing.T) {
	isL2NHG := func(a dozer.Action) bool { return a.(*Action).ASummary == "Update L2 nexthop group" }

	for _, tt := range []struct {
		name    string
		profile *bool
		enabled bool
		changed bool
	}{
		// also an upgrade: the new agent first applies the config saved by the old one, without the field
		{name: "unset", enabled: true},
		{name: "enable", profile: new(true), changed: true},
		{name: "already enabled", profile: new(true), enabled: true},
		{name: "disable", profile: new(false), enabled: true, changed: true},
		{name: "already disabled", profile: new(false)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			agData, err := os.ReadFile(filepath.Join(testdataDir, "reg-leaf-3.in.agent.yaml"))
			require.NoError(t, err)
			ag := &agentapi.Agent{}
			require.NoError(t, kyaml.Unmarshal(agData, ag))
			ag.Spec.SwitchProfile.Config.L2NexthopGroup = tt.profile

			bp := &BroadcomProcessor{client: newGNMIMock(), skipCustomFuncs: true}
			if tt.enabled {
				actions, err := bp.CalculateActions(t.Context(), &dozer.Spec{L2NexthopGroup: new(false)}, &dozer.Spec{L2NexthopGroup: new(true)})
				require.NoError(t, err)
				_, err = bp.ApplyActions(t.Context(), actions)
				require.NoError(t, err)
			}

			desired, err := bp.PlanDesiredState(t.Context(), ag)
			require.NoError(t, err)
			require.Equal(t, tt.profile, desired.L2NexthopGroup)

			// a fresh mock can't serve a full LoadActualState until the first apply
			actual := &dozer.Spec{}
			if tt.profile != nil {
				require.NoError(t, loadActualL2NexthopGroup(t.Context(), bp.client, actual))
			}
			actions, err := bp.CalculateActions(t.Context(), actual, desired)
			require.NoError(t, err)
			require.Equal(t, tt.changed, slices.ContainsFunc(actions, isL2NHG))

			_, err = bp.ApplyActions(t.Context(), actions)
			require.NoError(t, err)

			onSwitch := tt.enabled
			if tt.profile != nil {
				onSwitch = *tt.profile
			}
			read := &dozer.Spec{}
			require.NoError(t, loadActualL2NexthopGroup(t.Context(), bp.client, read))
			require.Equal(t, new(onSwitch), read.L2NexthopGroup)

			loaded, err := bp.LoadActualState(t.Context(), ag)
			require.NoError(t, err)
			require.Equal(t, tt.profile, loaded.L2NexthopGroup)

			actions, err = bp.CalculateActions(t.Context(), loaded, desired)
			require.NoError(t, err)
			require.False(t, slices.ContainsFunc(actions, isL2NHG), "applied again on the next pass")
		})
	}
}
