# ☁️ Vibes: Hypervisor Management Framework

**Homepage:** `[TBD]`
**License:** MIT
**Version:** 0.1.0-alpha

---

## 🚀 Overview

**Vibes** (Virtualization Infrastructure Backend Environment Service) is a modular, command-line interface (CLI) designed to provide a unified management layer for multiple underlying hypervisors (e.g., Incus, KVM, Hyper-V).

Its primary objective is to abstract away the complexities and native APIs of individual virtualization tools, allowing users to interact with VMs and Containers consistently, regardless of the platform they run on. The architecture is built on a highly modular contract, making it effortless to integrate new backends rapidly.

## 🏗️ Architecture & Design Philosophy

Vibes employs the **Driver/Adapter** pattern.

### Core Components

1.  **`Hypervisor` Interface:** This is the core contract defined in Go (`internal/hypervisor/interface.go`). All hypervisor backends *must* adhere to this interface.
2.  **`HypervisorManager`:** The centralized manager (in `cmd/vibes/main.go`) is responsible for discovering and loading all available implementations (e.g., `IncusManager`, `KVMManager`). It handles service initialization, dependency management, and aggregateizing results.
3.  **Modularity:** To add support for a new hypervisor (e.g., KVM), the process is straightforward:
    a. Create a new package (e.g., `internal/hypervisor/kvm`).
    b. Implement the `hypervisor.Hypervisor` interface within that package.
    c. Register the new manager in `cmd/vibes/main.go`.

## ⚙️ Getting Started

### Prerequisites

You must have a working Go environment (Go 1.20+) and local access to the target hypervisors (e.g., Incus must be installed and running and have its API socket accessible).

### Installation

1.  **Clone the repository:**
    ```bash
    git clone <repository-url> vibes
    cd vibes
    ```
2.  **Initialize and Build:**
    ```bash
    go mod tidy
    go build -o vibes ./cmd/vibes
    ```

### Usage

Run the compiled binary from your terminal:

```bash
# Display help instructions
./vibes help

# List resources across all connected providers
./vibes list

# Execute a command on a specific resource
# Syntax: vibes control <resource_id> <action>
# Example: Stop the web server VM
./vibes control vm-web-01 stop
```

## ✨ Features (Current v0.1.0-alpha)

### `vibes list`
Scans all registered hypervisors and aggregates a summary list of all discovered entities (VMs, Containers), showing their type, name, ID, status, and owner.

### `vibes control <id> <action>`
Executes common control functions across all connected managers. Currently supports:
*   `start`
*   `stop`
*   `delete`

## 🗺️ Current Status: Incus Integration

The framework currently implements the `IncusManager`, successfully connecting to and validating the Incus API via the local UNIX socket (`/var/lib/incus/unix.socket`).

## 🧠 To Do & Roadmap

| Milestone | Status | Description |
| :--- | :--- | :--- |
| **Detailed Status View** | Pending | Implement a dedicated command (e.g., `vibes details <id>`) to fetch and beautifully display full resource metadata using `GetResourceDetails`. |
| **KVM Integration** | Pending | Implement the `KVMManager` module, connecting to Libvirt/KVM APIs. |
| **Hyper-V Integration** | Pending | Implement the `HyperVManager` module (requires specific Windows/WSL context). |
| **TUI Upgrade** | Pending | Refactor the CLI logic to utilize a proper TUI library (e.g., BubbleTea) for a rich user experience. |
***