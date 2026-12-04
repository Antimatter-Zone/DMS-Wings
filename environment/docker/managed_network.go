package docker

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/network"

	"github.com/pterodactyl/wings/environment"
	"github.com/pterodactyl/wings/system"
)

// validateManagedNetworkProfile resolves a compiled DMS profile and proves the
// live Docker network still matches it. A server can never supply a raw network
// name or weaken the internal-network contract.
func (e *Environment) validateManagedNetworkProfile(
	ctx context.Context,
	assignment environment.ManagedNetworkConfiguration,
) (string, error) {
	profile, ok := system.ManagedNetworkProfileByName(assignment.Profile)
	if !ok {
		return "", fmt.Errorf(
			"environment/docker: unsupported managed network profile %q",
			assignment.Profile,
		)
	}

	resource, err := e.client.NetworkInspect(ctx, profile.NetworkName, network.InspectOptions{})
	if err != nil {
		return "", fmt.Errorf(
			"environment/docker: managed network profile %q is unavailable: %w",
			assignment.Profile,
			err,
		)
	}
	if err := system.ValidateManagedNetwork(profile, resource); err != nil {
		return "", fmt.Errorf(
			"environment/docker: managed network profile %q is not ready: %w",
			assignment.Profile,
			err,
		)
	}

	return profile.NetworkName, nil
}
