package system

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	GPUStatusReady              = "ready"
	GPUStatusUnavailable        = "unavailable"
	GPUStatusRuntimeUnavailable = "runtime_unavailable"
	GPUStatusStale              = "stale"
	GPUStatusError              = "error"

	gpuCommandTimeout = 2 * time.Second
	gpuCacheDuration  = time.Second
	gpuStaleAfter     = 5 * time.Second
	gpuOutputLimit    = 256 * 1024
)

type GPUDevice struct {
	UUID               string  `json:"uuid"`
	Index              int     `json:"index"`
	Name               string  `json:"name"`
	MemoryTotalBytes   uint64  `json:"memory_total_bytes"`
	MemoryUsedBytes    uint64  `json:"memory_used_bytes"`
	UtilizationPercent float64 `json:"utilization_percent"`
	TemperatureC       float64 `json:"temperature_c"`
}

type GPUProcess struct {
	DeviceUUID           string   `json:"-"`
	PID                  int      `json:"-"`
	MemoryUsedBytes      uint64   `json:"-"`
	SMUtilizationPercent *float64 `json:"-"`
}

type GPUInformation struct {
	Status                  string       `json:"status"`
	RuntimeReady            bool         `json:"runtime_ready"`
	DriverVersion           string       `json:"driver_version,omitempty"`
	SampledAt               time.Time    `json:"sampled_at"`
	Devices                 []GPUDevice  `json:"devices"`
	Processes               []GPUProcess `json:"-"`
	ProcessAttributionReady bool         `json:"-"`
}

type gpuCommandRunner func(context.Context, ...string) ([]byte, error)

type GPUCollector struct {
	mu            sync.Mutex
	run           gpuCommandRunner
	now           func() time.Time
	cacheDuration time.Duration
	staleAfter    time.Duration
	cached        GPUInformation
	lastAttempt   time.Time
	lastResult    GPUInformation
}

var defaultGPUCollector = NewGPUCollector(runNvidiaSMI)

func NewGPUCollector(run gpuCommandRunner) *GPUCollector {
	return &GPUCollector{
		run:           run,
		now:           time.Now,
		cacheDuration: gpuCacheDuration,
		staleAfter:    gpuStaleAfter,
	}
}

// GetGPUInformation returns a node-wide cached NVIDIA sample. Failed refreshes
// never masquerade as current data: a recent prior sample is explicitly marked
// stale and older samples are discarded.
func GetGPUInformation(ctx context.Context) GPUInformation {
	return defaultGPUCollector.Snapshot(ctx)
}

func (c *GPUCollector) Snapshot(ctx context.Context) GPUInformation {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now().UTC()
	if !c.lastAttempt.IsZero() && now.Sub(c.lastAttempt) <= c.cacheDuration {
		return cloneGPUInformation(c.lastResult)
	}

	fresh, err := c.collect(ctx, now)
	if err == nil {
		c.cached = fresh
		c.lastAttempt = now
		c.lastResult = fresh
		return cloneGPUInformation(fresh)
	}

	if !c.cached.SampledAt.IsZero() && now.Sub(c.cached.SampledAt) <= c.staleAfter {
		stale := cloneGPUInformation(c.cached)
		stale.Status = GPUStatusStale
		c.lastAttempt = now
		c.lastResult = stale
		return stale
	}

	status := GPUStatusError
	if errors.Is(err, exec.ErrNotFound) {
		status = GPUStatusUnavailable
	}
	result := GPUInformation{Status: status, SampledAt: now, Devices: []GPUDevice{}}
	c.lastAttempt = now
	c.lastResult = result
	return result
}

func (c *GPUCollector) collect(ctx context.Context, sampledAt time.Time) (GPUInformation, error) {
	deviceOutput, err := c.run(ctx,
		"--query-gpu=index,uuid,name,memory.total,memory.used,utilization.gpu,temperature.gpu,driver_version",
		"--format=csv,noheader,nounits",
	)
	if err != nil {
		return GPUInformation{}, err
	}

	devices, driver, err := parseGPUDevices(deviceOutput)
	if err != nil {
		return GPUInformation{}, err
	}
	if len(devices) == 0 {
		return GPUInformation{}, exec.ErrNotFound
	}

	processes := make([]GPUProcess, 0)
	processAttributionReady := false
	if processOutput, processErr := c.run(ctx,
		"--query-compute-apps=gpu_uuid,pid,used_gpu_memory",
		"--format=csv,noheader,nounits",
	); processErr == nil {
		parsed, parseErr := parseGPUProcesses(processOutput)
		if parseErr == nil {
			processes = parsed
			processAttributionReady = true
		}
	}

	if processAttributionReady {
		if pmonOutput, pmonErr := c.run(ctx, "pmon", "-c", "1", "-s", "u"); pmonErr == nil {
			applyProcessSMUtilization(processes, devices, pmonOutput)
		}
	}

	return GPUInformation{
		Status:                  GPUStatusReady,
		DriverVersion:           driver,
		SampledAt:               sampledAt,
		Devices:                 devices,
		Processes:               processes,
		ProcessAttributionReady: processAttributionReady,
	}, nil
}

func parseGPUDevices(data []byte) ([]GPUDevice, string, error) {
	records, err := readCSV(data)
	if err != nil {
		return nil, "", err
	}

	devices := make([]GPUDevice, 0, len(records))
	driver := ""
	for _, record := range records {
		if len(record) != 8 {
			return nil, "", fmt.Errorf("unexpected NVIDIA device field count: %d", len(record))
		}
		index, err := strconv.Atoi(cleanNvidiaValue(record[0]))
		if err != nil {
			return nil, "", fmt.Errorf("invalid NVIDIA device index: %w", err)
		}
		totalMiB, err := parseNvidiaUint(record[3])
		if err != nil {
			return nil, "", fmt.Errorf("invalid NVIDIA total memory: %w", err)
		}
		usedMiB, err := parseNvidiaUint(record[4])
		if err != nil {
			return nil, "", fmt.Errorf("invalid NVIDIA used memory: %w", err)
		}
		utilization, err := parseNvidiaFloat(record[5])
		if err != nil {
			return nil, "", fmt.Errorf("invalid NVIDIA utilization: %w", err)
		}
		temperature, err := parseNvidiaFloat(record[6])
		if err != nil {
			return nil, "", fmt.Errorf("invalid NVIDIA temperature: %w", err)
		}
		uuid := cleanNvidiaValue(record[1])
		if !strings.HasPrefix(uuid, "GPU-") {
			return nil, "", fmt.Errorf("invalid NVIDIA GPU UUID")
		}

		deviceDriver := cleanNvidiaValue(record[7])
		if driver == "" {
			driver = deviceDriver
		} else if driver != deviceDriver {
			return nil, "", fmt.Errorf("inconsistent NVIDIA driver versions")
		}

		devices = append(devices, GPUDevice{
			UUID:               uuid,
			Index:              index,
			Name:               cleanNvidiaValue(record[2]),
			MemoryTotalBytes:   totalMiB * 1024 * 1024,
			MemoryUsedBytes:    usedMiB * 1024 * 1024,
			UtilizationPercent: utilization,
			TemperatureC:       temperature,
		})
	}

	return devices, driver, nil
}

func parseGPUProcesses(data []byte) ([]GPUProcess, error) {
	records, err := readCSV(data)
	if err != nil {
		return nil, err
	}

	processes := make([]GPUProcess, 0, len(records))
	for _, record := range records {
		if len(record) == 1 && cleanNvidiaValue(record[0]) == "" {
			continue
		}
		if len(record) != 3 {
			return nil, fmt.Errorf("unexpected NVIDIA process field count: %d", len(record))
		}
		pid, err := strconv.Atoi(cleanNvidiaValue(record[1]))
		if err != nil || pid <= 0 {
			return nil, fmt.Errorf("invalid NVIDIA process PID")
		}
		usedMiB, err := parseNvidiaUint(record[2])
		if err != nil {
			return nil, fmt.Errorf("invalid NVIDIA process memory: %w", err)
		}
		processes = append(processes, GPUProcess{
			DeviceUUID:      cleanNvidiaValue(record[0]),
			PID:             pid,
			MemoryUsedBytes: usedMiB * 1024 * 1024,
		})
	}
	return processes, nil
}

func applyProcessSMUtilization(processes []GPUProcess, devices []GPUDevice, data []byte) {
	uuidByIndex := make(map[int]string, len(devices))
	for _, device := range devices {
		uuidByIndex[device.Index] = device.UUID
	}

	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[1] == "-" || fields[3] == "-" {
			continue
		}
		index, indexErr := strconv.Atoi(fields[0])
		pid, pidErr := strconv.Atoi(fields[1])
		sm, smErr := strconv.ParseFloat(fields[3], 64)
		if indexErr != nil || pidErr != nil || smErr != nil {
			continue
		}
		for i := range processes {
			if processes[i].PID == pid && processes[i].DeviceUUID == uuidByIndex[index] {
				value := sm
				processes[i].SMUtilizationPercent = &value
			}
		}
	}
}

func readCSV(data []byte) ([][]string, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.TrimLeadingSpace = true
	var records [][]string
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

func parseNvidiaUint(value string) (uint64, error) {
	return strconv.ParseUint(cleanNvidiaValue(value), 10, 64)
}

func parseNvidiaFloat(value string) (float64, error) {
	return strconv.ParseFloat(cleanNvidiaValue(value), 64)
}

func cleanNvidiaValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "[N/A]" || value == "N/A" || value == "-" {
		return ""
	}
	return value
}

func cloneGPUInformation(info GPUInformation) GPUInformation {
	clone := info
	clone.Devices = append([]GPUDevice(nil), info.Devices...)
	clone.Processes = append([]GPUProcess(nil), info.Processes...)
	return clone
}

type boundedBuffer struct {
	buffer bytes.Buffer
	limit  int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	remaining := b.limit - b.buffer.Len()
	if remaining <= 0 {
		return 0, fmt.Errorf("nvidia-smi output exceeded %d bytes", b.limit)
	}
	if len(p) > remaining {
		_, _ = b.buffer.Write(p[:remaining])
		return remaining, fmt.Errorf("nvidia-smi output exceeded %d bytes", b.limit)
	}
	return b.buffer.Write(p)
}

func runNvidiaSMI(parent context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, gpuCommandTimeout)
	defer cancel()

	stdout := &boundedBuffer{limit: gpuOutputLimit}
	stderr := &boundedBuffer{limit: 16 * 1024}
	cmd := exec.CommandContext(ctx, "nvidia-smi", args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		message := strings.TrimSpace(stderr.buffer.String())
		if message != "" {
			return nil, fmt.Errorf("nvidia-smi failed: %w: %s", err, message)
		}
		return nil, err
	}
	return append([]byte(nil), stdout.buffer.Bytes()...), nil
}
