package main

import (
	"errors"

	"github.com/spf13/cobra"
)

func newPruneCmd() *cobra.Command {
	pruneCmd := &cobra.Command{
		Use:   "prune",
		Short: `Prune resources`,
	}

	pruneCacheCmd := &cobra.Command{
		Use:   "cache",
		Short: `Prune caches`,
		Long:  `Prune straight build caches`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newStraight(cmd)
			if err != nil {
				return err
			}
			defer s.Close()

			return s.PruneCache(cmd.Context())
		},
	}

	pruneRepoCmd := &cobra.Command{
		Use:   "repo [PATTERN]",
		Short: `Prune repos`,
		Long:  `Prune straight repositories`,
		RunE: func(cmd *cobra.Command, args []string) error {
			all, _ := cmd.Flags().GetBool("all")
			if !all && len(args) == 0 {
				return errors.New("--all or PATTERN is required")
			}

			s, err := newStraight(cmd)
			if err != nil {
				return err
			}
			defer s.Close()

			if all {
				return s.PruneRepo(cmd.Context(), "")
			}
			return s.PruneRepo(cmd.Context(), args[0])
		},
	}
	pruneRepoCmd.Flags().Bool("all", false, "prune all repos")

	pruneCmd.AddCommand(pruneCacheCmd, pruneRepoCmd)
	return pruneCmd
}
