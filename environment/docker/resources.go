package docker

import "github.com/docker/docker/api/types/container"

// containerResourcesNeedUpdate compares only the mutable fields owned by
// environment.Limits.AsContainerResources. Zero scalars and an empty cpuset
// are unspecified in Docker's update API, not requests to reset existing limits.
// Unrelated host settings (GPU requests, devices, ulimits, etc.) are not compared.
func containerResourcesNeedUpdate(current, desired container.Resources, unified bool) bool {
	// On v1 a live OOM-disable update is not reliably reflected in HostConfig.
	// Retain the old update path there rather than suppress a policy reversal.
	// On v2 Docker discards the flag regardless of its requested value, so it
	// must never cause an otherwise identical resource update there.
	if !unified && desired.OomKillDisable != nil {
		return true
	}
	if desired.Memory != 0 && desired.Memory != current.Memory ||
		desired.MemoryReservation != 0 && desired.MemoryReservation != current.MemoryReservation ||
		desired.MemorySwap != 0 && desired.MemorySwap != current.MemorySwap ||
		desired.BlkioWeight != 0 && desired.BlkioWeight != current.BlkioWeight ||
		desired.CPUPeriod != 0 && desired.CPUPeriod != current.CPUPeriod ||
		desired.CPUQuota != 0 && desired.CPUQuota != current.CPUQuota ||
		desired.CPUShares != 0 && desired.CPUShares != current.CPUShares ||
		desired.CpusetCpus != "" && desired.CpusetCpus != current.CpusetCpus {
		return true
	}
	if desired.PidsLimit != nil {
		// nil is unspecified and can inherit a daemon limit; it is not the same
		// as an explicit unlimited request. Both 0 and -1 mean unlimited.
		if current.PidsLimit == nil {
			return true
		}
		if *desired.PidsLimit != *current.PidsLimit && !(*desired.PidsLimit <= 0 && *current.PidsLimit <= 0) {
			return true
		}
	}
	return false
}
