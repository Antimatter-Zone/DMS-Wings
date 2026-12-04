package system

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
)

const (
	SentinelPrivateProfile = "sentinel-private-v1"
	sentinelPrivateNetwork = "dms-sentinel-private"
)

var managedNetworkProfiles = map[string]ManagedNetworkProfile{
	SentinelPrivateProfile: {
		Name:        SentinelPrivateProfile,
		NetworkName: sentinelPrivateNetwork,
		Driver:      "bridge",
		Internal:    true,
		Subnet:      "172.31.250.0/24",
		IPRange:     "172.31.250.128/25",
		Labels: map[string]string{
			"com.darkmatterservers.owner":           "dms",
			"com.darkmatterservers.network-profile": SentinelPrivateProfile,
		},
	},
}

type ManagedNetworkProfile struct {
	Name        string
	NetworkName string
	Driver      string
	Internal    bool
	Subnet      string
	IPRange     string
	Labels      map[string]string
}

type ManagedNetworkProfileInformation struct {
	Profile     string `json:"profile"`
	NetworkName string `json:"network_name"`
	Status      string `json:"status"`
	Internal    bool   `json:"internal"`
	Subnet      string `json:"subnet"`
	IPRange     string `json:"ip_range"`
	ErrorCode   string `json:"error_code,omitempty"`
}

type ManagedNetworkInformation struct {
	Status   string                             `json:"status"`
	Profiles []ManagedNetworkProfileInformation `json:"profiles"`
}

func ManagedNetworkProfileByName(name string) (ManagedNetworkProfile, bool) {
	profile, ok := managedNetworkProfiles[name]
	return profile, ok
}

func ValidateManagedNetwork(
	profile ManagedNetworkProfile,
	resource network.Inspect,
) error {
	if resource.Name != profile.NetworkName {
		return errors.New("network name mismatch")
	}
	if resource.Driver != profile.Driver {
		return errors.New("network driver mismatch")
	}
	if resource.Internal != profile.Internal {
		return errors.New("network internal flag mismatch")
	}
	for key, expected := range profile.Labels {
		if resource.Labels[key] != expected {
			return fmt.Errorf("required label %q is missing or incorrect", key)
		}
	}
	for _, item := range resource.IPAM.Config {
		if item.Subnet == profile.Subnet && item.IPRange == profile.IPRange {
			return nil
		}
	}
	return errors.New("network IPAM subnet or dynamic range mismatch")
}

func GetManagedNetworkInformation(ctx context.Context) ManagedNetworkInformation {
	names := make([]string, 0, len(managedNetworkProfiles))
	for name := range managedNetworkProfiles {
		names = append(names, name)
	}
	sort.Strings(names)

	result := ManagedNetworkInformation{
		Status:   "ready",
		Profiles: make([]ManagedNetworkProfileInformation, 0, len(names)),
	}
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		result.Status = "unavailable"
		for _, name := range names {
			profile := managedNetworkProfiles[name]
			result.Profiles = append(result.Profiles, managedNetworkProfileResult(
				profile,
				"unavailable",
				"docker_client_unavailable",
			))
		}
		return result
	}
	defer cli.Close()

	for _, name := range names {
		profile := managedNetworkProfiles[name]
		resource, inspectErr := cli.NetworkInspect(ctx, profile.NetworkName, network.InspectOptions{})
		if inspectErr != nil {
			result.Status = "degraded"
			code := "network_inspect_failed"
			if client.IsErrNotFound(inspectErr) {
				code = "network_missing"
			}
			result.Profiles = append(
				result.Profiles,
				managedNetworkProfileResult(profile, "unavailable", code),
			)
			continue
		}
		if validateErr := ValidateManagedNetwork(profile, resource); validateErr != nil {
			result.Status = "degraded"
			result.Profiles = append(
				result.Profiles,
				managedNetworkProfileResult(profile, "invalid", "network_contract_mismatch"),
			)
			continue
		}
		result.Profiles = append(
			result.Profiles,
			managedNetworkProfileResult(profile, "ready", ""),
		)
	}
	return result
}

func managedNetworkProfileResult(
	profile ManagedNetworkProfile,
	status string,
	errorCode string,
) ManagedNetworkProfileInformation {
	return ManagedNetworkProfileInformation{
		Profile:     profile.Name,
		NetworkName: profile.NetworkName,
		Status:      status,
		Internal:    profile.Internal,
		Subnet:      profile.Subnet,
		IPRange:     profile.IPRange,
		ErrorCode:   errorCode,
	}
}
