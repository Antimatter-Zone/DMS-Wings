package docker

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"

	"github.com/pterodactyl/wings/environment"
	"github.com/pterodactyl/wings/system"
)

const gpuAttributionUnavailable = "unavailable"
const gpuAttributionVerified = "verified"

func (e *Environment) validateGPUAssignment(ctx context.Context, gpu environment.GPUConfiguration) error {
	if gpu.SharingMode != "shared" {
		return fmt.Errorf("environment/docker: unsupported GPU sharing mode %q", gpu.SharingMode)
	}
	if !strings.HasPrefix(gpu.DeviceUUID, "GPU-") || strings.TrimSpace(gpu.DeviceUUID) != gpu.DeviceUUID {
		return fmt.Errorf("environment/docker: invalid GPU UUID")
	}

	info, err := e.client.Info(ctx)
	if err != nil {
		return fmt.Errorf("environment/docker: could not inspect Docker runtimes: %w", err)
	}
	if _, ok := info.Runtimes["nvidia"]; !ok {
		return fmt.Errorf("environment/docker: NVIDIA runtime is unavailable")
	}

	snapshot := system.GetGPUInformation(ctx)
	if snapshot.Status != system.GPUStatusReady || time.Since(snapshot.SampledAt) > 5*time.Second {
		return fmt.Errorf("environment/docker: NVIDIA telemetry is not current (status %s)", snapshot.Status)
	}
	for _, device := range snapshot.Devices {
		if device.UUID == gpu.DeviceUUID {
			return nil
		}
	}
	return fmt.Errorf("environment/docker: configured GPU UUID is unavailable")
}

func applyGPUConfiguration(conf *container.Config, hostConf *container.HostConfig, gpu environment.GPUConfiguration) {
	conf.Env = append(conf.Env,
		"NVIDIA_VISIBLE_DEVICES="+gpu.DeviceUUID,
		"NVIDIA_DRIVER_CAPABILITIES=compute,utility",
	)
	hostConf.Runtime = "nvidia"
	hostConf.Resources.DeviceRequests = []container.DeviceRequest{
		{
			Driver:       "nvidia",
			DeviceIDs:    []string{gpu.DeviceUUID},
			Capabilities: [][]string{{"gpu"}},
		},
	}
}

func (e *Environment) collectGPUStats(ctx context.Context, deviceUUID string) *environment.GPUStats {
	snapshot := system.GetGPUInformation(ctx)
	stats := &environment.GPUStats{
		SharedDevice:          true,
		Attribution:           gpuAttributionUnavailable,
		SampleAgeMilliseconds: max(time.Since(snapshot.SampledAt).Milliseconds(), 0),
	}

	if snapshot.Status != system.GPUStatusReady || time.Since(snapshot.SampledAt) > 5*time.Second {
		return stats
	}

	deviceFound := false
	for _, device := range snapshot.Devices {
		if device.UUID != deviceUUID {
			continue
		}
		deviceFound = true
		stats.DeviceMemoryTotalBytes = device.MemoryTotalBytes
		stats.DeviceMemoryUsedBytes = device.MemoryUsedBytes
		stats.DeviceUtilizationPercent = device.UtilizationPercent
		stats.DeviceTemperatureC = device.TemperatureC
		break
	}
	if !deviceFound {
		return stats
	}

	pids, verified := e.containerHostPIDs(ctx)
	verified = verified && snapshot.ProcessAttributionReady
	memory, sm := attributeGPUProcesses(snapshot.Processes, deviceUUID, pids, verified)
	if !verified {
		return stats
	}
	stats.Attribution = gpuAttributionVerified
	stats.ServerMemoryUsedBytes = memory
	stats.ServerSMUtilizationPercent = sm
	return stats
}

func (e *Environment) containerHostPIDs(ctx context.Context) (map[int]struct{}, bool) {
	top, err := e.client.ContainerTop(ctx, e.Id, nil)
	if err != nil {
		return nil, false
	}

	pidIndex := -1
	for i, title := range top.Titles {
		if strings.EqualFold(strings.TrimSpace(title), "PID") {
			pidIndex = i
			break
		}
	}
	if pidIndex < 0 {
		return nil, false
	}

	pids := make(map[int]struct{}, len(top.Processes))
	for _, process := range top.Processes {
		if pidIndex >= len(process) {
			return nil, false
		}
		pid, err := strconv.Atoi(strings.TrimSpace(process[pidIndex]))
		if err != nil || pid <= 0 {
			return nil, false
		}
		pids[pid] = struct{}{}
	}
	return pids, true
}

func attributeGPUProcesses(
	processes []system.GPUProcess,
	deviceUUID string,
	pids map[int]struct{},
	verified bool,
) (*uint64, *float64) {
	if !verified {
		return nil, nil
	}

	var memory uint64
	var sm float64
	smAvailable := true
	matched := 0
	for _, process := range processes {
		if process.DeviceUUID != deviceUUID {
			continue
		}
		if _, ok := pids[process.PID]; !ok {
			continue
		}
		matched++
		memory += process.MemoryUsedBytes
		if process.SMUtilizationPercent == nil {
			smAvailable = false
		} else {
			sm += *process.SMUtilizationPercent
		}
	}

	if matched == 0 {
		zeroSM := float64(0)
		return &memory, &zeroSM
	}
	if !smAvailable {
		return &memory, nil
	}
	return &memory, &sm
}
