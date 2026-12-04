package system

import (
	"testing"

	"github.com/docker/docker/api/types/network"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSentinelManagedNetworkContract(t *testing.T) {
	profile, ok := ManagedNetworkProfileByName(SentinelPrivateProfile)
	require.True(t, ok)
	resource := network.Inspect{
		Name:     "dms-sentinel-private",
		Driver:   "bridge",
		Internal: true,
		Labels: map[string]string{
			"com.darkmatterservers.owner":           "dms",
			"com.darkmatterservers.network-profile": "sentinel-private-v1",
		},
		IPAM: network.IPAM{
			Config: []network.IPAMConfig{{
				Subnet:  "172.31.250.0/24",
				IPRange: "172.31.250.128/25",
			}},
		},
	}
	require.NoError(t, ValidateManagedNetwork(profile, resource))

	resource.Internal = false
	assert.ErrorContains(t, ValidateManagedNetwork(profile, resource), "internal")
}

func TestUnknownManagedNetworkProfileIsRejected(t *testing.T) {
	_, ok := ManagedNetworkProfileByName("arbitrary-network")
	assert.False(t, ok)
}
