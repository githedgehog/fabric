// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package bcm

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	agentapi "go.githedgehog.com/fabric/api/agent/v1beta1"
	vpcapi "go.githedgehog.com/fabric/api/vpc/v1beta1"
	"go.githedgehog.com/fabric/pkg/agent/dozer"
)

func TestPlanHostBGPCommunityDelete(t *testing.T) {
	ag := &agentapi.Agent{}
	ag.Spec.Catalog.SubnetIDs = map[string]uint32{"10.0.1.0/24": 101}
	subnet := &vpcapi.VPCSubnet{Subnet: "10.0.1.0/24", HostBGP: true}
	vpc := vpcapi.VPCSpec{Subnets: map[string]*vpcapi.VPCSubnet{"default": subnet}}
	spec := &dozer.Spec{
		PrefixLists:    map[string]*dozer.SpecPrefixList{},
		CommunityLists: map[string]*dozer.SpecCommunityList{},
		RouteMaps:      map[string]*dozer.SpecRouteMap{},
		ACLs:           map[string]*dozer.SpecACL{},
	}
	require.NoError(t, planHostBGPSubnet(ag, spec, "vpc-01", vpc, "default", subnet, nil))

	rm := spec.RouteMaps[vpcSubnetVIPsOnlyRouteMapName("vpc-01", "default")]
	require.NotNil(t, rm)
	commList := rm.Statements["10"].DeleteCommunities
	require.NotNil(t, commList)
	require.Contains(t, spec.CommunityLists, *commList)
	members := spec.CommunityLists[*commList].Members
	require.Len(t, members, 1)
	re := regexp.MustCompilePOSIX(strings.TrimPrefix(members[0], "REGEX:"))

	// FRR matches each community as text, with the well-known ones by name (community_str_get in bgpd/bgp_clist.c)
	for _, comm := range []string{"50000:0", "50001:3", "12345:1", "65535:100", "0:1"} {
		require.True(t, re.MatchString(comm), "%s should be deleted", comm)
	}
	for _, comm := range []string{
		"internet", "graceful-shutdown", "accept-own", "route-filter-translated-v4", "route-filter-v4",
		"route-filter-translated-v6", "route-filter-v6", "llgr-stale", "no-llgr", "accept-own-nexthop",
		"blackhole", "no-export", "no-advertise", "local-AS", "no-peer",
	} {
		require.False(t, re.MatchString(comm), "%s should be kept", comm)
	}
}
