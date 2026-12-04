package system

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseGPUDevicesAndProcesses(t *testing.T) {
	devices, driver, err := parseGPUDevices([]byte("0, GPU-test, NVIDIA RTX, 8192, 1024, 25, 55, 595.80\n"))
	require.NoError(t, err)
	require.Len(t, devices, 1)
	assert.Equal(t, "595.80", driver)
	assert.Equal(t, uint64(8192*1024*1024), devices[0].MemoryTotalBytes)
	assert.Equal(t, uint64(1024*1024*1024), devices[0].MemoryUsedBytes)

	processes, err := parseGPUProcesses([]byte("GPU-test, 4242, 768\n"))
	require.NoError(t, err)
	require.Len(t, processes, 1)
	applyProcessSMUtilization(processes, devices, []byte("0 4242 C 41 0 0 0 0 local-ai\n"))
	require.NotNil(t, processes[0].SMUtilizationPercent)
	assert.Equal(t, 41.0, *processes[0].SMUtilizationPercent)
}

func TestGPUCollectorCachesAndRejectsStaleSamples(t *testing.T) {
	now := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	deviceCalls := 0
	collector := NewGPUCollector(func(_ context.Context, args ...string) ([]byte, error) {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "--query-gpu") {
			deviceCalls++
			if deviceCalls > 1 {
				return nil, exec.ErrNotFound
			}
			return []byte("0, GPU-test, NVIDIA RTX, 8192, 1024, 25, 55, 595.80\n"), nil
		}
		return []byte{}, nil
	})
	collector.now = func() time.Time { return now }

	first := collector.Snapshot(context.Background())
	assert.Equal(t, GPUStatusReady, first.Status)
	require.Len(t, first.Devices, 1)

	now = now.Add(500 * time.Millisecond)
	cached := collector.Snapshot(context.Background())
	assert.Equal(t, GPUStatusReady, cached.Status)
	assert.Equal(t, 1, deviceCalls)

	now = now.Add(2 * time.Second)
	stale := collector.Snapshot(context.Background())
	assert.Equal(t, GPUStatusStale, stale.Status)
	require.Len(t, stale.Devices, 1)
	staleCached := collector.Snapshot(context.Background())
	assert.Equal(t, GPUStatusStale, staleCached.Status)
	assert.Equal(t, 2, deviceCalls)

	now = now.Add(6 * time.Second)
	rejected := collector.Snapshot(context.Background())
	assert.Equal(t, GPUStatusUnavailable, rejected.Status)
	assert.Empty(t, rejected.Devices)
}

func TestGPUCollectorNeverInventsProcessAttribution(t *testing.T) {
	now := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	collector := NewGPUCollector(func(_ context.Context, args ...string) ([]byte, error) {
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "--query-gpu"):
			return []byte("0, GPU-test, NVIDIA RTX, 8192, 1024, 25, 55, 595.80\n"), nil
		case strings.Contains(joined, "--query-compute-apps"):
			return []byte("malformed-process-row\n"), nil
		default:
			return []byte{}, nil
		}
	})
	collector.now = func() time.Time { return now }

	malformed := collector.Snapshot(context.Background())
	assert.Equal(t, GPUStatusReady, malformed.Status)
	assert.False(t, malformed.ProcessAttributionReady)
	assert.Empty(t, malformed.Processes)

	collector = NewGPUCollector(func(_ context.Context, args ...string) ([]byte, error) {
		if strings.Contains(strings.Join(args, " "), "--query-gpu") {
			return []byte("0, GPU-test, NVIDIA RTX, 8192, 1024, 25, 55, 595.80\n"), nil
		}
		return []byte{}, nil
	})
	collector.now = func() time.Time { return now }
	empty := collector.Snapshot(context.Background())
	assert.True(t, empty.ProcessAttributionReady)
	assert.Empty(t, empty.Processes)
}
