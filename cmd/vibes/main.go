package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"github.com/user/vibes/internal/hypervisor"
	"github.com/user/vibes/internal/hypervisor/incus"
)

// HypervisorManager holds references to all active hypervisor implementations.
type HypervisorManager struct {
	Managers map[string]hypervisor.Hypervisor
}

// NewHypervisorManager initializes and returns a manager structure.
func NewHypervisorManager() *HypervisorManager {
	return &HypervisorManager{
		Managers: make(map[string]hypervisor.Hypervisor),
	}
}

// Register adds a new hypervisor implementation.
func (h *HypervisorManager) Register(name string, manager hypervisor.Hypervisor) {
	h.Managers[name] = manager
	fmt.Printf("✅ Successfully registered hypervisor: %s\n", name)
}

// InitializeServices iterates through all registered managers and calls Init().
func (h *HypervisorManager) InitializeServices(ctx context.Context) error {
	fmt.Println("\n--- Initializing Hypervisor Connections ---")
	var firstError error
	
	for name, manager := range h.Managers {
		if err := manager.Init(ctx); err != nil {
			// Keep track of the first error, but continue initialization attempts
			if firstError == nil {
				firstError = fmt.Errorf("failed to initialize %s: %w", name, err)
			}
			fmt.Printf("❌ Error initializing %s: %v\n", name, err)
		} else {
			fmt.Printf("✅ Successfully connected to %s.\n", name)
		}
	}
	
	return firstError
}

// listAndReport demonstrates how to aggregate data from all registered hypervisors.
func listAndReport(manager *HypervisorManager) {
	fmt.Println("\n=====================================================")
	fmt.Println("  ✨ Resource Directory Overview Across All Providers ✨")
	fmt.Println("=====================================================")

	for name, manager := range manager.Managers {
		fmt.Printf("\n[SYSTEM] Querying [%s]...\n", name)
		
		// Use a context with a timeout for safety
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		resources, err := manager.ListAllResources(ctx)
		if err != nil {
			fmt.Printf("  ⚠️ Could not list resources for %s: %v\n", name, err)
			continue
		}

		if len(resources) == 0 {
			fmt.Printf("  😴 No resources found managed by %s.\n", name)
			continue
		}

		fmt.Printf("  🔍 Found %d resources:\n", len(resources))
		for _, r := range resources {
			fmt.Printf("    - [%s] %s (%s) - Status: %s (Owner: %s)\n", 
				r.Type, r.Name, r.ID, r.Status, r.Owner)
		}
	}
	fmt.Println("=====================================================")
}

// handleControlCommand demonstrates executing an action on a resource.
func handleControlCommand(manager *HypervisorManager, resourceID string, action string) {
	fmt.Printf("\n--> Attempting to execute '%s' on resource %s...\n", action, resourceID)
	
	for name, mgr := range manager.Managers {
		// For simplicity, we only attempt control on the first registered provider
		if name == "incus" {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			result, err := mgr.Control(ctx, resourceID, action)
			if err != nil {
				fmt.Printf("  ❌ Failure on %s: %v\n", name, err)
			} else {
				fmt.Printf("  ✅ Success on %s: %s\n", name, result)
			}
		}
	}
}

// handleDetailsCommand fetches and displays deep metadata for a resource.
func handleDetailsCommand(manager *HypervisorManager, resourceID string) {
	fmt.Printf("\n--> Fetching comprehensive details for resource ID: %s\n", resourceID)
	
	// Use a context with a timeout for safety
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	for name, mgr := range manager.Managers {
		if name == "incus" {
			// Attempt to fetch details, simulating a dedicated command call
			details, err := mgr.GetResourceDetails(ctx, resourceID)
			if err != nil {
				fmt.Printf("  ⚠️ Could not fetch details for %s on %s: %v\n", resourceID, name, err)
				continue
			}

			// Display structured information
			fmt.Println("\n================================================")
			fmt.Printf("✨ Details from [%s] for %s ✨\n", name, details.Name)
			fmt.Println("================================================")
			fmt.Printf("  🆔 ID: %s\n", details.ID)
			fmt.Printf("  🏷️ Type: %s\n", details.Type)
			fmt.Printf("  🔑 Owner: %s\n", details.Owner)
			fmt.Printf("  🌐 Status: %s\n", details.Status)
			fmt.Printf("  💾 Size: %s\n", details.DiskSize)
			fmt.Printf("  📊 CPU Usage: %.2f%%\n", details.CPUUsage * 100)
			fmt.Printf("  🧠 Memory Usage: %.2f%%\n", details.MemoryUsage * 100)
			fmt.Println("------------------------------------------------")
		}
	}
}


func main() {
	// 1. Initialize the application core
	manager := NewHypervisorManager()

	// 2. Register all concrete hypervisor implementations
	manager.Register("incus", incus.NewIncusManager())

	// 3. Setup and validate connections
	ctx := context.Background()
	if err := manager.InitializeServices(ctx); err != nil {
		log.Fatalf("FATAL: Failed to initialize core services. Check API/Socket connectivity: %v", err)
	}

	// 4. CLI Dispatcher (Replacing the placeholder TUI)
	if len(os.Args) < 2 {
		fmt.Println("\nUsage: vibes <command> [args...]")
		fmt.Println("\nCommands:")
		fmt.Println("  list          : Lists all known resources across all hypervisors.")
		fmt.Println("  details <id>  : Fetches and displays comprehensive metadata for a specific resource ID.")
		fmt.Println("  control <id> <action> : Attempts to run an action (e.g., 'stop').")
		fmt.Println("  help           : Shows this help message.")
		return
	}

	command := os.Args[1]

	switch command {
	case "list":
		listAndReport(manager)
	case "details":
		if len(os.Args) != 3 {
			fmt.Println("Usage: vibes details <resourceID>")
			return
		}
		handleDetailsCommand(manager, os.Args[2])
	case "control":
		if len(os.Args) != 4 {
			fmt.Println("Usage: vibes control <resourceID> <action>")
			return
		}
		resourceID := os.Args[2]
		action := os.Args[3]
		handleControlCommand(manager, resourceID, action)
	case "help":
		fmt.Println("\nHypervisor Management Framework [Vibes] CLI.")
		fmt.Println("---------------------------------------")
		fmt.Println("A modular CLI tool for managing VMs and Containers across multiple hypervisors.")
		fmt.Println("Usage: vibes <command> [args...]")
		fmt.Println("\nCommands:")
		fmt.Println("  list          : Lists all known resources across all hypervisors.")
		fmt.Println("  details <id>  : Fetches and displays comprehensive metadata for a specific resource ID.")
		fmt.Println("  control <id> <action> : Attempts to perform a control action (e.g., stop).")
	default:
		fmt.Printf("Error: Unknown command '%s'. Use 'vibes help' for usage.\n", command)
	}
}