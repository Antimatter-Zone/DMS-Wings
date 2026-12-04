package environment

// Stats defines the current resource usage for a given server instance.
type Stats struct {
	// The total amount of memory, in bytes, that this server instance is consuming. This is
	// calculated slightly differently than just using the raw Memory field that the stats
	// return from the container, so please check the code setting this value for how that
	// is calculated.
	Memory uint64 `json:"memory_bytes"`

	// The total amount of memory this container or resource can use. Inside Docker this is
	// going to be higher than you'd expect because we're automatically allocating overhead
	// abilities for the container, so it's not going to be a perfect match.
	MemoryLimit uint64 `json:"memory_limit_bytes"`

	// The absolute CPU usage is the amount of CPU used in relation to the entire system and
	// does not take into account any limits on the server process itself.
	CpuAbsolute float64 `json:"cpu_absolute"`

	// Current network transmit in & out for a container.
	Network NetworkStats `json:"network"`

	// The current uptime of the container, in milliseconds.
	Uptime int64 `json:"uptime"`

	// GPU contains shared physical-device telemetry. Device-wide values are
	// always labelled as shared; server values are nullable unless Docker PID
	// attribution was verified for this sample.
	GPU *GPUStats `json:"gpu,omitempty"`
}

type GPUStats struct {
	SharedDevice               bool     `json:"shared_device"`
	DeviceMemoryTotalBytes     uint64   `json:"device_memory_total_bytes"`
	DeviceMemoryUsedBytes      uint64   `json:"device_memory_used_bytes"`
	DeviceUtilizationPercent   float64  `json:"device_utilization_percent"`
	DeviceTemperatureC         float64  `json:"device_temperature_c"`
	ServerMemoryUsedBytes      *uint64  `json:"server_memory_used_bytes"`
	ServerSMUtilizationPercent *float64 `json:"server_sm_utilization_percent"`
	Attribution                string   `json:"attribution"`
	SampleAgeMilliseconds      int64    `json:"sample_age_ms"`
}

type NetworkStats struct {
	RxBytes uint64 `json:"rx_bytes"`
	TxBytes uint64 `json:"tx_bytes"`
}
