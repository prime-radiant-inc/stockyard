// cmd/stockyard/run.go
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	pb "github.com/obra/stockyard/pkg/api/v1"
	"github.com/obra/stockyard/pkg/vmbackend"
	"github.com/spf13/cobra"
)

var (
	runName             string
	runCPUs             int32
	runMemory           string
	runNoTailscale      bool
	runTailscaleAuthKey string
	runEnv              []string
	runEnvFile          string
	runImage            string
	runMounts           []string
)

var runCmd = &cobra.Command{
	Use:   "run [flags]",
	Short: "Create a new VM task",
	Long: `Create a new VM task.

The backend (Firecracker on Linux, apple-container on macOS) is
selected by the daemon's configured backend.

Use 'stockyard attach' to get an interactive shell.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient()
		if err != nil {
			return err
		}
		defer c.Close()

		// Parse environment variables
		env := make(map[string]string)
		for _, e := range runEnv {
			parts := strings.SplitN(e, "=", 2)
			if len(parts) == 2 {
				env[parts[0]] = parts[1]
			}
		}

		// Read env file if specified
		var dotenv []byte
		if runEnvFile != "" {
			dotenv, err = os.ReadFile(runEnvFile)
			if err != nil {
				return fmt.Errorf("failed to read env file: %w", err)
			}
		}

		// Read SSH public keys from ~/.ssh/
		sshKeys := readSSHPublicKeys()

		// Parse mounts (host-path:container-path[:ro], repeatable)
		var mounts []*pb.TaskMount
		for _, spec := range runMounts {
			m, err := parseRunMount(spec)
			if err != nil {
				return err
			}
			mounts = append(mounts, &pb.TaskMount{
				Source:   m.Source,
				Target:   m.Target,
				Readonly: m.Readonly,
			})
		}

		req := &pb.CreateTaskRequest{
			Name:              runName,
			VmEnv:             env,
			Cpus:              runCPUs,
			Memory:            runMemory,
			NoTailscale:       runNoTailscale,
			TailscaleAuthKey:  runTailscaleAuthKey,
			SshAuthorizedKeys: sshKeys,
			Dotenv:            dotenv,
			Image:             runImage,
			Mounts:            mounts,
		}

		fmt.Printf("Creating task...\n")

		resp, err := c.CreateTask(context.Background(), req)
		if err != nil {
			return fmt.Errorf("failed to create task: %w", err)
		}

		fmt.Printf("Task created: %s\n", resp.TaskId)
		if resp.TailscaleHostname != "" {
			fmt.Printf("Tailscale hostname: %s\n", resp.TailscaleHostname)
		}
		fmt.Printf("\nTo attach: stockyard attach %s\n", resp.TaskId)

		return nil
	},
}

// readSSHPublicKeys reads SSH public keys from ~/.ssh/*.pub
func readSSHPublicKeys() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	sshDir := filepath.Join(home, ".ssh")
	patterns := []string{"id_*.pub", "*.pub"}

	var keys []string
	seen := make(map[string]bool)

	for _, pattern := range patterns {
		matches, err := filepath.Glob(filepath.Join(sshDir, pattern))
		if err != nil {
			continue
		}
		for _, path := range matches {
			if seen[path] {
				continue
			}
			seen[path] = true

			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			key := strings.TrimSpace(string(data))
			if key != "" && strings.HasPrefix(key, "ssh-") {
				keys = append(keys, key)
			}
		}
	}

	return keys
}

// parseRunMount parses a --mount flag value of the form
// host-path:container-path[:ro]. Both paths must be absolute; "ro" is the
// only accepted mode.
func parseRunMount(spec string) (vmbackend.Mount, error) {
	parts := strings.Split(spec, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return vmbackend.Mount{}, fmt.Errorf("invalid --mount %q: want host-path:container-path[:ro]", spec)
	}
	m := vmbackend.Mount{Source: parts[0], Target: parts[1]}
	if len(parts) == 3 {
		if parts[2] != "ro" {
			return vmbackend.Mount{}, fmt.Errorf("invalid --mount %q: mode must be ro", spec)
		}
		m.Readonly = true
	}
	if !strings.HasPrefix(m.Source, "/") {
		return vmbackend.Mount{}, fmt.Errorf("invalid --mount %q: host path must be absolute", spec)
	}
	if !strings.HasPrefix(m.Target, "/") {
		return vmbackend.Mount{}, fmt.Errorf("invalid --mount %q: container path must be absolute", spec)
	}
	return m, nil
}

func init() {
	runCmd.Flags().StringVar(&runName, "name", "", "Human-readable task name")
	runCmd.Flags().Int32Var(&runCPUs, "cpus", 2, "Number of CPU cores")
	runCmd.Flags().StringVar(&runMemory, "memory", "4G", "Memory allocation")
	runCmd.Flags().BoolVar(&runNoTailscale, "no-tailscale", false, "Skip Tailscale")
	runCmd.Flags().StringVar(&runTailscaleAuthKey, "tailscale-auth-key", "", "Tailscale auth key (overrides 1Password)")
	runCmd.Flags().StringArrayVar(&runEnv, "env", nil, "Environment variables (KEY=value)")
	runCmd.Flags().StringVar(&runEnvFile, "env-file", "", "Path to .env file to include in the VM")
	runCmd.Flags().StringVar(&runImage, "image", "", "OCI image ref for the task (default: daemon-configured image)")
	runCmd.Flags().StringArrayVar(&runMounts, "mount", nil, "Host→VM bind mount (host-path:container-path[:ro]; repeatable)")
	rootCmd.AddCommand(runCmd)
}
