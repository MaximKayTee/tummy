package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"tummy/internal/tui"
)

func tuiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Interactive view (the default)",
		Args:  cobra.NoArgs,
		RunE:  runTUI,
	}
}

func runTUI(cmd *cobra.Command, _ []string) error {
	st, err := openState(cmd.Context())
	if err != nil {
		return err
	}
	defer st.Close()
	// the TUI appends to tui.log next to the state database; a new one is 0600
	logPath := filepath.Join(filepath.Dir(st.Path), "tui.log")
	if _, err := os.Stat(logPath); errors.Is(err, fs.ErrNotExist) {
		if f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			f.Close()
		}
	}
	opts := tui.Options{Home: flagHome, Connections: flagConnections, State: st, Settings: tui.SettingsPath()}
	if exe, err := os.Executable(); err == nil {
		opts.RunCommand = []string{exe, "--home", flagHome, "--connections", flagConnections, "--state", flagState, "--quiet", "run"}
		opts.ServeCommand = []string{exe, "--home", absPath(flagHome), "--state", absPath(flagState)}
		if flagConnections != "" {
			opts.ServeCommand = append(opts.ServeCommand, "--connections", absPath(flagConnections))
		}
		opts.ServeCommand = append(opts.ServeCommand, "serve")
	}
	return tui.Run(opts)
}
