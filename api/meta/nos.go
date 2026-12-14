// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package meta

import (
	"fmt"
)

// NOSFeatures are the fabric features that depend on what the agent can configure on the NOS, unlike the switch
// profile features, which depend on the hardware. They're only checked on the objects that already load the switch
// profile in their validation.
//
// TODO check the paths that would have to walk other objects, the agent still rejects them:
//   - VPCModeL3VNI for a VPC peered with one attached to a leaf in a domain it doesn't share
//   - VPCModeL3VNI when a leaf lacking it joins the domain of an l3vni VPC, or its profile changes to one lacking it
//   - VPC updates adding a DHCP relay to an attached VPC
//   - switch profile changes to a NOS lacking a feature already in use
//   - host BGP and VLAN attachments on the same port on Cumulus
type NOSFeatures struct {
	// switches in more than one domain
	MultiDomain bool
	// mesh links between leaves
	ConnectionMesh bool
	// VPCs in the l3vni mode
	VPCModeL3VNI bool
	// DHCP relay on the subnets of the attached VPCs
	VPCDHCPRelay bool
	// proxy-ARP on the static external attachments
	ExternalStaticProxyARP bool
	// prefix limit on the external attachment neighbors
	ExternalPrefixLimit bool
	// ICMP code in the external attachment inbound ACLs
	ExternalACLICMPCode bool
	// highest seq in the external attachment inbound ACLs
	ExternalACLMaxSeq uint16
	// most gateway communities, 0 for no limit
	GatewayMaxCommunities int
}

var allNOSFeatures = NOSFeatures{
	MultiDomain:            true,
	ConnectionMesh:         true,
	VPCModeL3VNI:           true,
	VPCDHCPRelay:           true,
	ExternalStaticProxyARP: true,
	ExternalPrefixLimit:    true,
	ExternalACLICMPCode:    true,
	ExternalACLMaxSeq:      65535,
}

// the agent uses the last ACL seq for the rule closing the user ones, and the route maps have room for 100 gateway
// communities
var cumulusNOSFeatures = NOSFeatures{
	ExternalACLMaxSeq:     65534,
	GatewayMaxCommunities: 100,
}

var nosFeatures = map[NOSType]NOSFeatures{
	NOSTypeSONiCBCMBase:         allNOSFeatures,
	NOSTypeSONiCBCMCampus:       allNOSFeatures,
	NOSTypeSONiCBCMVS:           allNOSFeatures,
	NOSTypeSONiCCLSPlusBroadcom: allNOSFeatures,
	NOSTypeSONiCCLSPlusMarvell:  allNOSFeatures,
	NOSTypeSONiCCLSPlusVS:       allNOSFeatures,
	NOSTypeCumulusVX:            cumulusNOSFeatures,
	NOSTypeCumulusMlx:           cumulusNOSFeatures,
}

func GetNOSFeatures(nosType NOSType) (NOSFeatures, error) {
	features, ok := nosFeatures[nosType]
	if !ok {
		return NOSFeatures{}, fmt.Errorf("unknown NOS type %q", nosType) //nolint:err113
	}

	return features, nil
}
