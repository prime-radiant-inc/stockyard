package daemon

import (
	"context"
	"strings"
	"testing"

	"github.com/obra/stockyard/pkg/network"
	"github.com/obra/stockyard/pkg/vmbackend"
)

func TestTaskManager_CreateTaskPassesMountsToBackend(t *testing.T) {
	pool, err := network.NewIPPool("10.0.100.0/24", "10.0.100.1")
	if err != nil {
		t.Fatalf("NewIPPool: %v", err)
	}
	backend := &taskCreateTestBackend{}
	manager, state := newTaskCreateTestManager(t, pool, backend)
	defer state.Close()

	want := []vmbackend.Mount{
		{Source: "/Users/jesse/.local/share/stockyard/state", Target: "/state"},
		{Source: "/Users/jesse/.local/run", Target: "/run", Readonly: true},
	}
	task, err := manager.CreateTask(context.Background(), &CreateTaskRequest{
		Name:        "mounts-plumbing",
		NoTailscale: true,
		Mounts:      want,
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if backend.createCalls != 1 {
		t.Fatalf("CreateVM calls = %d, want 1", backend.createCalls)
	}
	if task == nil || task.ID == "" {
		t.Fatal("expected a created task")
	}
	got := backend.createdCfg.Mounts
	if len(got) != len(want) {
		t.Fatalf("backend mount count = %d, want %d", len(got), len(want))
	}
	for i, m := range want {
		if got[i] != m {
			t.Errorf("backend mount[%d] = %+v, want %+v", i, got[i], m)
		}
	}
}

func TestTaskManager_CreateTaskRejectsNonAbsoluteMounts(t *testing.T) {
	tests := []struct {
		name   string
		mounts []vmbackend.Mount
	}{
		{
			name:   "relative source",
			mounts: []vmbackend.Mount{{Source: "relative/path", Target: "/state"}},
		},
		{
			name:   "relative target",
			mounts: []vmbackend.Mount{{Source: "/host/state", Target: "state"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool, err := network.NewIPPool("10.0.100.0/24", "10.0.100.1")
			if err != nil {
				t.Fatalf("NewIPPool: %v", err)
			}
			backend := &taskCreateTestBackend{}
			manager, state := newTaskCreateTestManager(t, pool, backend)
			defer state.Close()

			_, err = manager.CreateTask(context.Background(), &CreateTaskRequest{
				Name:        "mounts-bad-path",
				NoTailscale: true,
				Mounts:      tt.mounts,
			})
			if err == nil {
				t.Fatal("CreateTask succeeded with a non-absolute mount path")
			}
			if !strings.Contains(err.Error(), "absolute") {
				t.Errorf("error should say absolute, got: %v", err)
			}
			if backend.createCalls != 0 {
				t.Errorf("CreateVM calls = %d, want 0 (fail closed before the backend)", backend.createCalls)
			}
		})
	}
}
