package vmbackend

import (
	"context"
	"strings"
	"testing"
)

func TestFirecrackerBackend_CreateVMRejectsMounts(t *testing.T) {
	// Mounts are apple-container-only (v1): the Firecracker backend must fail
	// closed rather than silently ignore them. The check runs before any
	// backend setup, so a zero backend suffices.
	b := &FirecrackerBackend{}
	_, err := b.CreateVM(context.Background(), &VMConfig{
		ID:     "mounts01",
		Mounts: []Mount{{Source: "/host", Target: "/target"}},
	})
	if err == nil {
		t.Fatal("expected error for mounts on the firecracker backend")
	}
	if !strings.Contains(err.Error(), "mounts") {
		t.Errorf("error should name mounts, got: %v", err)
	}
}
