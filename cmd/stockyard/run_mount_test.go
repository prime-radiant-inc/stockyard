package main

import (
	"testing"

	"github.com/obra/stockyard/pkg/vmbackend"
)

func TestParseRunMount(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		want    vmbackend.Mount
		wantErr bool
	}{
		{
			name: "bind mount",
			spec: "/Users/jesse/git:/repo",
			want: vmbackend.Mount{Source: "/Users/jesse/git", Target: "/repo"},
		},
		{
			name: "readonly mount",
			spec: "/Users/jesse/.local/run:/run:ro",
			want: vmbackend.Mount{Source: "/Users/jesse/.local/run", Target: "/run", Readonly: true},
		},
		{
			name:    "relative source rejected",
			spec:    "relative/path:/repo",
			wantErr: true,
		},
		{
			name:    "relative target rejected",
			spec:    "/Users/jesse/git:repo",
			wantErr: true,
		},
		{
			name:    "missing separator rejected",
			spec:    "/Users/jesse/git",
			wantErr: true,
		},
		{
			name:    "unknown mode rejected",
			spec:    "/Users/jesse/git:/repo:rw",
			wantErr: true,
		},
		{
			name:    "extra segments rejected",
			spec:    "/a:/b:ro:extra",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRunMount(tt.spec)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseRunMount(%q) = %+v, want error", tt.spec, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseRunMount(%q): %v", tt.spec, err)
			}
			if got != tt.want {
				t.Errorf("parseRunMount(%q) = %+v, want %+v", tt.spec, got, tt.want)
			}
		})
	}
}
