package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/berquerant/emacs-straight-stride/internal/emacs"
	"github.com/berquerant/emacs-straight-stride/internal/logx"
	"github.com/spf13/cobra"
	"mvdan.cc/sh/v3/shell"
)

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "stride",
		Short: `Help manage updates for Emacs packages installed via straight.el`,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			debug, _ := cmd.Flags().GetBool("debug")
			logx.Setup(os.Stderr, debug)
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	rootCmd.PersistentFlags().Bool("debug", false, "enable debug log")
	rootCmd.PersistentFlags().StringP("emacs", "e", "emacs", "emacs command")
	rootCmd.PersistentFlags().StringP("init-el", "i", "", "init.el; default: $EMACSD/init.el")
	rootCmd.PersistentFlags().StringP("emacsd", "d", "", "override $EMACSD")

	rootCmd.AddCommand(
		newCommitCmd(),
		newGetCmd(),
		newInfoCmd(),
		newPruneCmd(),
		newRollbackCmd(),
		newScoreCmd(),
		newUpdateCmd(),
	)
	return rootCmd
}

func defaultEmacsd(cmd *cobra.Command) string {
	if emacsd, _ := cmd.Flags().GetString("emacsd"); emacsd != "" {
		return emacsd
	}
	return os.Getenv("EMACSD")
}

func resolveInitEl(cmd *cobra.Command, emacsd string) string {
	if initEl, _ := cmd.Flags().GetString("init-el"); initEl != "" {
		return initEl
	}
	return filepath.Join(emacsd, "init.el")
}

func newEmacsClient(cmd *cobra.Command) (*emacs.Client, error) {
	command, _ := cmd.Flags().GetString("emacs")
	args, err := shell.Fields(command, os.Getenv)
	if err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, errors.New("no emacs command")
	}
	emacsd := defaultEmacsd(cmd)
	initEl := resolveInitEl(cmd, emacsd)
	args = append(args, "--init-directory", emacsd, "--load", initEl)
	return emacs.NewClient(args[0], args[1:]...), nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := newRootCmd().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}
