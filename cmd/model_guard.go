// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm/modelguard"
)

// newModelGuardCmd is the process that owns one local model server. kdeps
// starts it; a user does not run it.
func newModelGuardCmd() *cobra.Command {
	cfg := modelguard.Config{}
	cmd := &cobra.Command{
		Use:    "model-guard [flags] -- server-command [args...]",
		Short:  "Run a local model server that stops when no kdeps process uses it",
		Hidden: true,
		Args:   cobra.MinimumNArgs(1),
		// No assets, no config: the guard only runs the server.
		PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
		RunE: func(c *cobra.Command, args []string) error {
			cfg.Command = args
			reason, err := modelguard.Run(c.Context(), cfg)
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				// kdeps reads the server's exit code to explain a crash.
				os.Exit(exitErr.ExitCode())
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(c.ErrOrStderr(), "model guard: stopped the model server: %s\n", reason)
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&cfg.Listen, "listen", "", "public address (127.0.0.1:PORT)")
	f.StringVar(&cfg.Target, "target", "", "the server's private address")
	f.DurationVar(&cfg.Linger, "linger", 0, "stop this long after the last lease ends")
	f.DurationVar(&cfg.Idle, "idle", 0, "stop this long after the last request; 0 = never")
	f.StringVar(&cfg.PortFile, "port-file", "", "removed on exit while it names the public port")
	_ = cmd.MarkFlagRequired("listen")
	_ = cmd.MarkFlagRequired("target")
	return cmd
}
