// Copyright 2026 Hedgehog
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadBalancerBackendKey(t *testing.T) {
	require.Equal(t, "vpc-b/10.0.2.5:8080", LoadBalancerBackendKey("vpc-b", "10.0.2.5", 8080))
}
