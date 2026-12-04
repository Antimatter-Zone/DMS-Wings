package docker

import (
	"errors"
	"testing"

	"github.com/pterodactyl/wings/config"
	"github.com/pterodactyl/wings/environment"
)

func TestReconcileCpuBurstOnlyWritesChangedPolicy(t *testing.T) {
	for _, test := range []struct {
		name             string
		pid              int
		current, desired int64
		readError        bool
		writes           int
	}{
		{"disabled baseline stays zero", 42, 0, 0, false, 0},
		{"enabled baseline stays unchanged", 42, 10000, 10000, false, 0},
		{"enable burst only", 42, 0, 10000, false, 1},
		{"change percent only", 42, 10000, 20000, false, 1},
		{"disable burst only", 42, 10000, 0, false, 1},
		{"unreadable keeps best effort write", 42, 0, 10000, true, 1},
		{"stopped container", 0, 0, 10000, false, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			writes := 0
			err := reconcileCpuBurstValue(test.pid, test.desired, func(pid int) (int64, error) {
				if test.readError {
					return 0, errors.New("fixture unavailable")
				}
				return test.current, nil
			}, func(pid int, value int64) error {
				if pid != test.pid || value != test.desired {
					t.Fatal("incorrect burst policy write")
				}
				writes++
				return nil
			})
			if err != nil || writes != test.writes {
				t.Fatalf("unexpected result: writes=%d error=%v", writes, err)
			}
		})
	}
}

func TestConfiguredCpuBurstFollowsGlobalPolicyOnlyChanges(t *testing.T) {
	cfg := &config.Configuration{AuthenticationToken: "resource-regression-fixture-only"}
	cfg.Docker.CpuPeriod = 100000
	config.Set(cfg)
	e := &Environment{Configuration: environment.NewConfiguration(environment.Settings{Limits: environment.Limits{CpuLimit: 200}}, nil)}
	if got := e.configuredCpuBurst(); got != 0 {
		t.Fatalf("disabled policy got %d", got)
	}
	config.Update(func(c *config.Configuration) { c.Docker.CpuBurst.Enabled = true; c.Docker.CpuBurst.Percent = 25 })
	if got := e.configuredCpuBurst(); got != 50000 {
		t.Fatalf("enabled policy got %d", got)
	}
	config.Update(func(c *config.Configuration) { c.Docker.CpuBurst.Percent = 50 })
	if got := e.configuredCpuBurst(); got != 100000 {
		t.Fatalf("changed policy got %d", got)
	}
	config.Update(func(c *config.Configuration) { c.Docker.CpuBurst.Enabled = false })
	if got := e.configuredCpuBurst(); got != 0 {
		t.Fatalf("disabled again got %d", got)
	}
}

func TestCpuBurstMicroseconds(t *testing.T) {
	tests := []struct {
		name     string
		quota    int64
		percent  int64
		expected int64
	}{
		{name: "full quota", quota: 200_000, percent: 100, expected: 200_000},
		{name: "half quota", quota: 200_000, percent: 50, expected: 100_000},
		{name: "zero percent", quota: 200_000, percent: 0, expected: 0},
		{name: "percent above kernel cap", quota: 200_000, percent: 150, expected: 200_000},
		{name: "negative percent", quota: 200_000, percent: -50, expected: 0},
		{name: "no quota", quota: 0, percent: 100, expected: 0},
		{name: "negative quota", quota: -1, percent: 100, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if v := cpuBurstMicroseconds(tt.quota, tt.percent); v != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, v)
			}
		})
	}
}

func TestResolveCgroupCpuFile(t *testing.T) {
	tests := []struct {
		name       string
		procCgroup string
		v2         bool
		expected   string
		wantErr    bool
	}{
		{
			name:       "v2 systemd scope",
			procCgroup: "0::/system.slice/docker-abc123.scope\n",
			v2:         true,
			expected:   "/sys/fs/cgroup/system.slice/docker-abc123.scope/cpu.max.burst",
		},
		{
			name:       "v2 rootless",
			procCgroup: "0::/user.slice/user-1000.slice/user@1000.service/user.slice/docker-abc123.scope\n",
			v2:         true,
			expected:   "/sys/fs/cgroup/user.slice/user-1000.slice/user@1000.service/user.slice/docker-abc123.scope/cpu.max.burst",
		},
		{
			name:       "v1 combined cpu controller",
			procCgroup: "12:pids:/docker/abc123\n4:cpu,cpuacct:/docker/abc123\n1:name=systemd:/docker/abc123\n",
			v2:         false,
			expected:   "/sys/fs/cgroup/cpu/docker/abc123/cpu.cfs_burst_us",
		},
		{
			name:       "v1 bare cpu controller",
			procCgroup: "4:cpu:/docker/abc123\n",
			v2:         false,
			expected:   "/sys/fs/cgroup/cpu/docker/abc123/cpu.cfs_burst_us",
		},
		{
			name:       "v1 cpuset and cpuacct do not match",
			procCgroup: "5:cpuset:/docker/abc123\n4:cpuacct:/docker/abc123\n",
			v2:         false,
			wantErr:    true,
		},
		{
			name:       "v1 host ignores the unified hierarchy line",
			procCgroup: "0::/docker/abc123\n",
			v2:         false,
			wantErr:    true,
		},
		{
			name:       "namespaced relative path",
			procCgroup: "0::/../../system.slice\n",
			v2:         true,
			wantErr:    true,
		},
		{
			name:       "empty content",
			procCgroup: "",
			v2:         true,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := resolveCgroupCpuFile(tt.procCgroup, tt.v2)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected an error, got %q", f)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if f != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, f)
			}
		})
	}
}
