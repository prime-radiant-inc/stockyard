//go:build darwin

package vmbackend

import (
	"context"
	"strings"
	"testing"
)

func TestAppleContainerBackend_CreateVM_PassesMountsToRunArgs(t *testing.T) {
	fr := newFakeRunner()
	// Provide inspect output so pollIP resolves on the first attempt (no delay).
	fr.outputs["inspect"] = `[{"status":"running","networks":[{"ipv4Address":"192.168.64.5/24"}],"configuration":{"id":"stockyard-mounts01"}}]`
	b := newAppleContainerBackendWithRunner(AppleContainerConfig{
		Image:    "stockyard-vm:container",
		StateDir: t.TempDir(),
	}, fr.run)
	// Avoid spawning a real log follower in unit tests.
	b.skipLogFollower = true

	_, err := b.CreateVM(context.Background(), &VMConfig{
		ID:       "mounts01",
		VCPU:     2,
		MemoryMB: 2048,
		Mounts: []Mount{
			{Source: "/Users/jesse/.local/share/stockyard/state", Target: "/state"},
			{Source: "/Users/jesse/.local/run", Target: "/run", Readonly: true},
		},
	})
	if err != nil {
		t.Fatalf("CreateVM: %v", err)
	}
	if len(fr.calls) == 0 {
		t.Fatal("expected at least one container call")
	}
	joined := strings.Join(fr.calls[0], " ")
	for _, want := range []string{
		"--mount type=bind,source=/Users/jesse/.local/share/stockyard/state,target=/state",
		"--mount type=bind,source=/Users/jesse/.local/run,target=/run,readonly",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("run args missing %q\ngot: %s", want, joined)
		}
	}
}
