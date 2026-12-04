package docker

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pterodactyl/wings/config"
	"github.com/pterodactyl/wings/environment"
)

func resourcePointer[T any](value T) *T { return &value }

func TestContainerResourcesNeedUpdate(t *testing.T) {
	base := container.Resources{Memory: 2469606195, MemoryReservation: 2147483648, MemorySwap: 2469606195, CPUPeriod: 100000, CPUQuota: 200000, CPUShares: 1024, CpusetCpus: "0-1", BlkioWeight: 500, PidsLimit: resourcePointer(int64(512)), OomKillDisable: resourcePointer(false)}
	assert.False(t, containerResourcesNeedUpdate(base, base, true))
	for name, change := range map[string]func(*container.Resources){
		"memory":      func(r *container.Resources) { r.Memory++ },
		"reservation": func(r *container.Resources) { r.MemoryReservation++ },
		"swap":        func(r *container.Resources) { r.MemorySwap = -1 },
		"cpu period":  func(r *container.Resources) { r.CPUPeriod = 50000 },
		"cpu quota":   func(r *container.Resources) { r.CPUQuota = -1 },
		"shares":      func(r *container.Resources) { r.CPUShares = 2048 },
		"pinning":     func(r *container.Resources) { r.CpusetCpus = "2-3" },
		"io":          func(r *container.Resources) { r.BlkioWeight = 750 },
		"pids":        func(r *container.Resources) { r.PidsLimit = resourcePointer(int64(1024)) },
	} {
		t.Run(name, func(t *testing.T) {
			desired := base
			change(&desired)
			assert.True(t, containerResourcesNeedUpdate(base, desired, true))
		})
	}
	t.Run("v1 OOM metadata is not authoritative", func(t *testing.T) {
		for _, disabled := range []bool{false, true} {
			current, desired := base, base
			current.OomKillDisable = resourcePointer(disabled)
			desired.OomKillDisable = resourcePointer(disabled)
			assert.True(t, containerResourcesNeedUpdate(current, desired, false))
		}
	})
	t.Run("v2 discards every OOM flag value", func(t *testing.T) {
		for _, currentFlag := range []*bool{nil, resourcePointer(false), resourcePointer(true)} {
			for _, desiredFlag := range []*bool{nil, resourcePointer(false), resourcePointer(true)} {
				current, desired := base, base
				current.OomKillDisable, desired.OomKillDisable = currentFlag, desiredFlag
				assert.False(t, containerResourcesNeedUpdate(current, desired, true))
				assert.Equal(t, desiredFlag != nil, containerResourcesNeedUpdate(current, desired, false))
			}
		}
	})
	t.Run("v2 OOM discard does not suppress a real resource change", func(t *testing.T) {
		for _, change := range []func(*container.Resources){func(r *container.Resources) { r.Memory++ }, func(r *container.Resources) { r.CPUQuota++ }} {
			current, desired := base, base
			current.OomKillDisable, desired.OomKillDisable = nil, resourcePointer(true)
			change(&desired)
			assert.True(t, containerResourcesNeedUpdate(current, desired, true))
		}
	})
	t.Run("unspecified does not reset host defaults", func(t *testing.T) {
		assert.False(t, containerResourcesNeedUpdate(base, container.Resources{}, true))
	})
	t.Run("nil default oom is false", func(t *testing.T) {
		current := base
		current.OomKillDisable = nil
		assert.False(t, containerResourcesNeedUpdate(current, base, true))
	})
	t.Run("explicit unlimited pids is not unspecified", func(t *testing.T) {
		current, desired := base, base
		current.PidsLimit = nil
		desired.PidsLimit = resourcePointer(int64(-1))
		assert.True(t, containerResourcesNeedUpdate(current, desired, true))
		current.PidsLimit = resourcePointer(int64(0))
		assert.False(t, containerResourcesNeedUpdate(current, desired, true))
	})
	t.Run("unowned gpu and resource fields do not force replay", func(t *testing.T) {
		current := base
		current.DeviceRequests = []container.DeviceRequest{{Driver: "nvidia", DeviceIDs: []string{"GPU-existing"}}}
		current.CpusetMems = "0"
		current.MemorySwappiness = resourcePointer(int64(25))
		assert.False(t, containerResourcesNeedUpdate(current, base, true))
	})
}

func testResourceEnvironment(t *testing.T, alter func(*container.Resources), status int) (*Environment, *atomic.Int32, chan container.UpdateConfig) {
	t.Helper()
	cfg := &config.Configuration{AuthenticationToken: "resource-regression-fixture-only"}
	cfg.Docker.CpuPeriod = 100000
	cfg.Docker.CpuShares = 1024
	cfg.Docker.ContainerPidLimit = 512
	config.Set(cfg)
	limits := environment.Limits{MemoryLimit: 2048, Swap: 0, CpuLimit: 200, Threads: "0-1", IoWeight: 500}
	current := limits.AsContainerResources()
	if alter != nil {
		alter(&current)
	}
	var updates atomic.Int32
	payloads := make(chan container.UpdateConfig, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/containers/unit-server/json") {
			if status != http.StatusOK {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"message":"fixture inspect failure"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"Id": "unit-server", "HostConfig": &container.HostConfig{Resources: current}, "State": &container.State{Running: true, Pid: 0}})
			return
		}
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/unit-server/update") {
			var payload container.UpdateConfig
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			updates.Add(1)
			payloads <- payload
			_, _ = w.Write([]byte(`{"Warnings":[]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)
	cli, err := client.NewClientWithOpts(client.WithHost(server.URL), client.WithVersion("1.51"), client.WithHTTPClient(server.Client()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = cli.Close() })
	e := &Environment{Id: "unit-server", client: cli, Configuration: environment.NewConfiguration(environment.Settings{Limits: limits}, nil)}
	return e, &updates, payloads
}

func TestInSituUpdateDoesNotReplayIdenticalDockerResources(t *testing.T) {
	e, updates, _ := testResourceEnvironment(t, func(r *container.Resources) {
		r.OomKillDisable = nil
		r.DeviceRequests = []container.DeviceRequest{{Driver: "nvidia", DeviceIDs: []string{"GPU-existing"}}}
	}, http.StatusOK)
	require.NoError(t, e.InSituUpdate())
	if cgroupV2() {
		assert.Zero(t, updates.Load(), "unchanged HostConfig must not reapply effective kernel swap limits")
	} else {
		assert.EqualValues(t, 1, updates.Load(), "v1 OOM state cannot be proven from HostConfig")
	}
}

func TestInSituUpdateAppliesGenuineResourceChanges(t *testing.T) {
	for name, change := range map[string]func(*container.Resources){
		"memory":      func(r *container.Resources) { r.Memory++ },
		"reservation": func(r *container.Resources) { r.MemoryReservation++ },
		"swap":        func(r *container.Resources) { r.MemorySwap = -1 },
		"cpu":         func(r *container.Resources) { r.CPUQuota++ },
		"period":      func(r *container.Resources) { r.CPUPeriod++ },
		"shares":      func(r *container.Resources) { r.CPUShares++ },
		"pinning":     func(r *container.Resources) { r.CpusetCpus = "2-3" },
		"io":          func(r *container.Resources) { r.BlkioWeight++ },
		"pids":        func(r *container.Resources) { r.PidsLimit = resourcePointer(int64(1024)) },
	} {
		t.Run(name, func(t *testing.T) {
			e, updates, payloads := testResourceEnvironment(t, change, http.StatusOK)
			if name == "io" && e.Configuration.Limits().AsContainerResources().BlkioWeight == 0 {
				t.Skip("host cannot apply an IO weight; a zero update is intentionally unspecified")
			}
			require.NoError(t, e.InSituUpdate())
			require.EqualValues(t, 1, updates.Load())
			assert.Equal(t, e.Configuration.Limits().AsContainerResources(), (<-payloads).Resources)
		})
	}
}

func TestInSituUpdateDoesNotReplayUnsupportedTrueOomOnV2(t *testing.T) {
	if !cgroupV2() {
		t.Skip("this HTTP integration regression requires cgroup v2; the pure matrix also covers v1")
	}
	for _, currentFlag := range []*bool{nil, resourcePointer(false), resourcePointer(true)} {
		e, updates, _ := testResourceEnvironment(t, func(r *container.Resources) { r.OomKillDisable = currentFlag }, http.StatusOK)
		limits := e.Configuration.Limits()
		limits.OOMDisabled = true
		e.Configuration.SetSettings(environment.Settings{Limits: limits})
		require.NoError(t, e.InSituUpdate())
		assert.Zero(t, updates.Load(), "unsupported OOM=true must not replay memory/swap on v2")
	}
}

func TestInSituUpdatePreservesInspectFailureBehavior(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusInternalServerError} {
		e, updates, _ := testResourceEnvironment(t, nil, status)
		err := e.InSituUpdate()
		if status == http.StatusNotFound {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
		assert.Zero(t, updates.Load())
	}
}
