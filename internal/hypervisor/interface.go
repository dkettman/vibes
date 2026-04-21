package hypervisor

import (
	"context"
	"gonum.org/v1/gonum/mat"
)

// Hypervisor defines the interface that all hypervisor managers (Incus, KVM, etc.) must implement.
type Hypervisor interface {
	// Init connects the manager to the hypervisor backend.
	// It should handle authentication or resource initialization.
	Init(ctx context.Context) error 

	// ListAllResources retrieves a list of all running and stopped resources (VMs, Containers).
	// It returns a slice of descriptive resource objects.
	ListAllResources(ctx context.Context) ([]Resource, error)

	// GetResourceDetails fetches detailed information for a specific resource ID.
	GetResourceDetails(ctx context.Context, resourceID string) (ResourceDetails, error)

	// Control performs a generic operational action on a resource.
	// action should be a string like "start", "stop", "delete", "replicate", etc.
	Control(ctx context.Context, resourceID string, action string, args ...string) (string, error)
}

// Resource represents a basic summary of a found resource.
type Resource struct {
	ID         string
	Type       string // e.g., "VM", "Container"
	Name       string
	Status     string // e.g., "Running", "Stopped"
	Owner      string
}

// ResourceDetails holds extended metadata about a specific resource.
type ResourceDetails struct {
	Resource
	CPUUsage    float64
	MemoryUsage float64
	DiskSize    string
	// Add other common fields as needed
}

// Note: Using interface{} for complex structures might be necessary later, 
// but for now, we stick to defined types to enforce structure.

// Add a method to the interface if 'executing' state needs to be tracked globally.
// IsRunning(ctx context.Context, resourceID string) (bool, error) 

