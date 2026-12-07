// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package bcm

import (
	"context"

	"github.com/openconfig/gnmic/pkg/api"
	"github.com/openconfig/ygot/ygot"
	"github.com/pkg/errors"
	"go.githedgehog.com/fabric-bcm-ygot/pkg/oc"
	"go.githedgehog.com/fabric/pkg/agent/dozer"
)

var specL2NexthopGroupEnforcer = &DefaultValueEnforcer[string, *dozer.Spec]{
	Summary: "L2 nexthop group",
	Path:    "/system/swresource/resource[name=L2_NEXTHOP_GROUP]",
	Getter:  func(_ string, value *dozer.Spec) any { return value.L2NexthopGroup },
	Weight:  ActionWeightL2NexthopGroup,
	Marshal: func(_ string, value *dozer.Spec) (ygot.ValidatedGoStruct, error) {
		mode := oc.OpenconfigSwitchResource_L2NexthopGroupType_DISABLED
		if value.L2NexthopGroup != nil && *value.L2NexthopGroup {
			mode = oc.OpenconfigSwitchResource_L2NexthopGroupType_ENABLED
		}

		return &oc.OpenconfigSystem_System_Swresource{
			Resource: map[oc.E_OpenconfigSwitchResource_SwitchResourceType]*oc.OpenconfigSystem_System_Swresource_Resource{ //nolint:exhaustive
				oc.OpenconfigSwitchResource_SwitchResourceType_L2_NEXTHOP_GROUP: {
					Name: oc.OpenconfigSwitchResource_SwitchResourceType_L2_NEXTHOP_GROUP,
					Config: &oc.OpenconfigSystem_System_Swresource_Resource_Config{
						Name:           oc.OpenconfigSwitchResource_SwitchResourceType_L2_NEXTHOP_GROUP,
						L2NexthopGroup: mode,
					},
				},
			},
		}, nil
	},
}

func loadActualL2NexthopGroup(ctx context.Context, client GNMICClient, spec *dozer.Spec) error {
	ocSystem := &oc.OpenconfigSystem_System{}
	if err := client.Get(ctx, "/system/swresource", ocSystem, api.DataTypeCONFIG()); err != nil {
		return errors.Wrapf(err, "failed to read switch resources")
	}

	enabled := false
	if ocSystem.Swresource != nil {
		res := ocSystem.Swresource.Resource[oc.OpenconfigSwitchResource_SwitchResourceType_L2_NEXTHOP_GROUP]
		enabled = res != nil && res.Config != nil && res.Config.L2NexthopGroup == oc.OpenconfigSwitchResource_L2NexthopGroupType_ENABLED
	}
	spec.L2NexthopGroup = new(enabled)

	return nil
}
