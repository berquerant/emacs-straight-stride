package main

import "github.com/spf13/cobra"

func newCommitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "commit",
		Short: `Commit package versions`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newStraight(cmd)
			if err != nil {
				return err
			}
			defer s.Close()

			return s.Commit(cmd.Context())
		},
	}
}
