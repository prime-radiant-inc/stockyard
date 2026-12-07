// pkg/vmbackend/backend.go
package vmbackend

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Backend abstracts VM lifecycle management across different hypervisors.
type Backend interface {
	// CreateVM provisions and starts a new VM. Returns info needed to reach it.
	CreateVM(ctx context.Context, cfg *VMConfig) (*VMInfo, error)

	// StartVM restarts a previously stopped VM using its existing rootfs.
	StartVM(ctx context.Context, cfg *VMConfig) (*VMInfo, error)

	// StopVM gracefully stops a running VM.
	StopVM(ctx context.Context, id string) error

	// DeleteVM stops and removes the exact VM's process, state directory, TAP,
	// and rootfs clone. Nil means each resource was verified absent.
	DeleteVM(ctx context.Context, id string) error

	// GetVM returns the current state of a VM.
	GetVM(ctx context.Context, id string) (*VMState, error)

	// ListVMs returns all known VMs.
	ListVMs(ctx context.Context) ([]*VMState, error)

	// Close releases any resources held by the backend.
	Close() error
}

// Mount attaches a host path inside the VM. Apple-container only in v1;
// the Firecracker backend rejects tasks that request mounts.
type Mount struct {
	Source   string // Host path; must be absolute
	Target   string // In-VM path; must be absolute
	Readonly bool
}

// VMConfig specifies what the daemon needs to create a VM.
// Backend-specific concerns (TAP devices, MMDS, CID allocation) are internal
// to each implementation — they do not appear here.
type VMConfig struct {
	ID                string
	VCPU              int32
	MemoryMB          int32
	KernelPath        string
	RootfsPath        string // Path to this VM's writable rootfs image
	Image             string // Per-task OCI image ref; empty = backend's configured default (PRI-2150)
	RootfsSnapshot    string // Full ZFS snapshot to clone (PRI-2150 phase 2); empty = backend default
	SSHAuthorizedKeys []string
	CloudInitData     string // Base64-encoded cloud-init user-data
	DotEnv            []byte
	Env               map[string]string
	Metadata          map[string]string // Labels (task-id, task-name, etc.)
	Mounts            []Mount            // Host→VM bind mounts (apple-container only)
}

// VMInfo is returned after a VM is created or started.
type VMInfo struct {
	ID        string
	PID       int    // OS process ID of the hypervisor
	IP        string // VM's IP address (may be empty if not yet known)
	CID       uint32 // vsock Context ID (Firecracker-specific, 0 if unused)
	VsockPath string // Path to vsock UDS (Firecracker-specific, empty if unused)
	StateDir  string // Directory containing VM state files
	State     string
	CreatedAt time.Time
}

// VMState is a lightweight status check for an existing VM.
type VMState struct {
	ID     string
	PID    int
	Status string // "running", "stopped", "unknown"
}

// GenerateVMID creates a unique 8-character identifier for a new VM.
func GenerateVMID() string {
	return uuid.New().String()[:8]
}

// LogFollowerEnsurer is implemented by backends that stream container/VM logs
// via an external follower process (e.g. `container logs -f`). Callers can
// type-assert a Backend to this interface and call EnsureLogFollower after a
// daemon restart to re-attach the log stream for any task that is still running.
//
// This interface is intentionally platform-neutral: it lives in a non-build-
// tagged file so that daemon reconciliation code can reference it on all
// platforms without triggering darwin-only compilation errors.
type LogFollowerEnsurer interface {
	// EnsureLogFollower starts a log follower for vmID if one is not already
	// running. It is a no-op (returns nil) if a follower is already tracked.
	EnsureLogFollower(vmID string) error
}

// ImageValidator is implemented by backends that support per-task image
// selection (VMConfig.Image). The daemon type-asserts a Backend to this
// interface when a task requests a specific image; backends that do not
// implement it cause the request to be rejected before any resources are
// allocated. Like LogFollowerEnsurer above, it lives in this non-build-
// tagged file so daemon code can reference it on all platforms.
type ImageValidator interface {
	// ValidateImage returns nil if ref is present in the backend's local
	// image store, or an error naming the ref and the available images.
	ValidateImage(ctx context.Context, ref string) error
}

// ImageInfo describes one image in a backend's local store, for display.
// Size is a human-readable string (e.g. "4 MB") — backends format it;
// CreatedAt is best-effort and may be empty.
type ImageInfo struct {
	Reference string
	Digest    string
	Size      string
	CreatedAt string
}

// ImageLister is implemented by backends that can enumerate their local
// image store (apple-container today; the Firecracker registry in PRI-2150
// phase 2). Like ImageValidator above, it lives in this non-build-tagged
// file so daemon code can reference it on all platforms.
type ImageLister interface {
	// ListImages returns the images available on this host.
	ListImages(ctx context.Context) ([]ImageInfo, error)
}
