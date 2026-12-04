package docker

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/docker/docker/api/types/container"

	"github.com/pterodactyl/wings/config"
	"github.com/pterodactyl/wings/environment"
)

// This fixture accepts only resource policy, never a full production config or
// inspect response. It can run from a CGO-disabled test binary with no Docker
// socket, production mounts, credentials, or network. AsContainerResources keeps
// its normal read-only local cgroup IO-capability probe.
type resourceProjectionFixture struct {
	Schema                       string                         `json:"schema"`
	CgroupVersion                string                         `json:"cgroupVersion"`
	ExpectedBlkioWeightSupported *bool                          `json:"expectedBlkioWeightSupported,omitempty"`
	DockerPolicy                 resourceProjectionDockerPolicy `json:"dockerPolicy"`
	Servers                      []resourceProjectionServer     `json:"servers"`
}

type resourceProjectionDockerPolicy struct {
	ContainerPidLimit int64           `json:"container_pid_limit"`
	CPUPeriod         int64           `json:"cpu_period"`
	CPUShares         int64           `json:"cpu_shares"`
	Overhead          config.Overhead `json:"overhead"`
}

type resourceProjectionServer struct {
	Limits  environment.Limits          `json:"limits"`
	Current resourceProjectionResources `json:"current"`
}

type resourceProjectionResources struct {
	Memory            int64  `json:"Memory"`
	MemoryReservation int64  `json:"MemoryReservation"`
	MemorySwap        int64  `json:"MemorySwap"`
	OomKillDisable    *bool  `json:"OomKillDisable"`
	PidsLimit         *int64 `json:"PidsLimit"`
	BlkioWeight       uint16 `json:"BlkioWeight"`
	CPUPeriod         int64  `json:"CpuPeriod"`
	CPUQuota          int64  `json:"CpuQuota"`
	CPUShares         int64  `json:"CpuShares"`
	CpusetCpus        string `json:"CpusetCpus"`
}

func (r resourceProjectionResources) resources() container.Resources {
	return container.Resources{
		Memory: r.Memory, MemoryReservation: r.MemoryReservation, MemorySwap: r.MemorySwap,
		OomKillDisable: r.OomKillDisable, PidsLimit: r.PidsLimit, BlkioWeight: r.BlkioWeight,
		CPUPeriod: r.CPUPeriod, CPUQuota: r.CPUQuota, CPUShares: r.CPUShares, CpusetCpus: r.CpusetCpus,
	}
}

// Diagnostic names are fixed constants; resource values, IDs and input paths
// never enter the report. This is diagnostic projection only: the actual verdict
// below always calls the production containerResourcesNeedUpdate function.
func resourceProjectionDifferenceNames(current, desired container.Resources) []string {
	var names []string
	for _, field := range []struct {
		name             string
		current, desired int64
	}{
		{"Memory", current.Memory, desired.Memory},
		{"MemoryReservation", current.MemoryReservation, desired.MemoryReservation},
		{"MemorySwap", current.MemorySwap, desired.MemorySwap},
		{"BlkioWeight", int64(current.BlkioWeight), int64(desired.BlkioWeight)},
		{"CpuPeriod", current.CPUPeriod, desired.CPUPeriod},
		{"CpuQuota", current.CPUQuota, desired.CPUQuota},
		{"CpuShares", current.CPUShares, desired.CPUShares},
	} {
		if field.desired != 0 && field.current != field.desired {
			names = append(names, field.name)
		}
	}
	if desired.CpusetCpus != "" && desired.CpusetCpus != current.CpusetCpus {
		names = append(names, "CpusetCpus")
	}
	if desired.PidsLimit != nil && (current.PidsLimit == nil ||
		(*desired.PidsLimit != *current.PidsLimit && !(*desired.PidsLimit <= 0 && *current.PidsLimit <= 0))) {
		names = append(names, "PidsLimit")
	}
	if desired.OomKillDisable != nil && *desired.OomKillDisable != (current.OomKillDisable != nil && *current.OomKillDisable) {
		names = append(names, "OomKillDisable")
	}
	return names
}

func TestReadOnlyResourceProjection(t *testing.T) {
	path := os.Getenv("DMS_RESOURCE_PROJECTION_FIXTURE")
	if path == "" {
		t.Skip("read-only resource projection fixture not supplied")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal("resource projection fixture unavailable")
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 512*1024 {
		t.Fatal("resource projection fixture is not a bounded regular file")
	}
	decoder := json.NewDecoder(io.LimitReader(f, 512*1024+1))
	decoder.DisallowUnknownFields()
	var fixture resourceProjectionFixture
	if decoder.Decode(&fixture) != nil || decoder.Decode(new(any)) != io.EOF {
		t.Fatal("resource projection fixture schema invalid")
	}
	if fixture.Schema != "DMS_WINGS_RESOURCE_PROJECTION_V1" ||
		(fixture.CgroupVersion != "1" && fixture.CgroupVersion != "2") ||
		len(fixture.Servers) == 0 || len(fixture.Servers) > 128 {
		t.Fatal("resource projection fixture scope invalid")
	}
	cfg := &config.Configuration{AuthenticationToken: "resource-projection-fixture-only"}
	cfg.Docker.ContainerPidLimit = fixture.DockerPolicy.ContainerPidLimit
	cfg.Docker.CpuPeriod = fixture.DockerPolicy.CPUPeriod
	cfg.Docker.CpuShares = fixture.DockerPolicy.CPUShares
	cfg.Docker.Overhead = fixture.DockerPolicy.Overhead
	config.Set(cfg)
	ioProbe := (environment.Limits{IoWeight: 500}).AsContainerResources().BlkioWeight != 0
	if fixture.ExpectedBlkioWeightSupported != nil && ioProbe != *fixture.ExpectedBlkioWeightSupported {
		t.Fatal("resource projection local capability differs: BlkioWeightProbe")
	}
	updates := 0
	differenceNames := make(map[string]bool)
	for _, server := range fixture.Servers {
		current := server.Current.resources()
		desired := server.Limits.AsContainerResources()
		for _, name := range resourceProjectionDifferenceNames(current, desired) {
			differenceNames[name] = true
		}
		if containerResourcesNeedUpdate(current, desired, fixture.CgroupVersion == "2") {
			updates++
		}
	}
	names := make([]string, 0, len(differenceNames))
	for name := range differenceNames {
		names = append(names, name)
	}
	sort.Strings(names)
	report, err := json.Marshal(struct {
		ReadOnly             bool     `json:"readOnly"`
		CheckedServers       int      `json:"checkedServers"`
		RequestedUpdates     int      `json:"requestedUpdates"`
		DockerCalls          int      `json:"dockerCalls"`
		BlkioWeightSupported bool     `json:"blkioWeightSupported"`
		DifferenceFields     []string `json:"differenceFields"`
	}{true, len(fixture.Servers), updates, 0, ioProbe, names})
	if err != nil {
		t.Fatal("resource projection report failed")
	}
	fmt.Printf("DMS_RESOURCE_PROJECTION %s\n", report)
	if updates != 0 {
		t.Errorf("unchanged resource projection requested updates; differing fields=%s", strings.Join(names, ","))
	}
}
