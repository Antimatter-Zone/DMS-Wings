package docker

import (
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pterodactyl/wings/environment"
	"github.com/pterodactyl/wings/system"
)

func TestApplyGPUConfigurationUsesExactSharedDevice(t *testing.T) {
	gpu := environment.GPUConfiguration{DeviceUUID: "GPU-exact", SharingMode: "shared"}

	for range 2 {
		conf := &container.Config{Env: []string{"EXISTING=value"}}
		host := &container.HostConfig{}
		applyGPUConfiguration(conf, host, gpu)

		assert.Equal(t, "nvidia", host.Runtime)
		require.Len(t, host.Resources.DeviceRequests, 1)
		assert.Equal(t, []string{"GPU-exact"}, host.Resources.DeviceRequests[0].DeviceIDs)
		assert.NotContains(t, conf.Env, "NVIDIA_VISIBLE_DEVICES=all")
		assert.Contains(t, conf.Env, "NVIDIA_VISIBLE_DEVICES=GPU-exact")
		assert.Contains(t, conf.Env, "NVIDIA_DRIVER_CAPABILITIES=compute,utility")
	}
}

func TestUnassignedContainerKeepsDefaultRuntime(t *testing.T) {
	conf := &container.Config{Env: []string{"EXISTING=value"}}
	host := &container.HostConfig{}
	assert.Empty(t, host.Runtime)
	assert.Empty(t, host.Resources.DeviceRequests)
	assert.Equal(t, []string{"EXISTING=value"}, conf.Env)
}

func TestAttributeGPUProcessesRequiresVerifiedDockerPIDs(t *testing.T) {
	sm := 35.0
	processes := []system.GPUProcess{
		{DeviceUUID: "GPU-exact", PID: 100, MemoryUsedBytes: 1024, SMUtilizationPercent: &sm},
		{DeviceUUID: "GPU-exact", PID: 200, MemoryUsedBytes: 2048, SMUtilizationPercent: &sm},
		{DeviceUUID: "GPU-other", PID: 100, MemoryUsedBytes: 4096, SMUtilizationPercent: &sm},
	}

	memory, utilization := attributeGPUProcesses(processes, "GPU-exact", map[int]struct{}{100: {}}, true)
	require.NotNil(t, memory)
	require.NotNil(t, utilization)
	assert.Equal(t, uint64(1024), *memory)
	assert.Equal(t, 35.0, *utilization)

	memory, utilization = attributeGPUProcesses(processes, "GPU-exact", nil, false)
	assert.Nil(t, memory)
	assert.Nil(t, utilization)
}
