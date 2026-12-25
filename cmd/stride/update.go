package main

import (
	"errors"

	"github.com/spf13/cobra"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update [PACKAGE...]",
		Short: `Update packages`,
		RunE: func(cmd *cobra.Command, args []string) error {
			all, _ := cmd.Flags().GetBool("all")
			if !all && len(args) == 0 {
				return errors.New("--all or PACKAGE is required")
			}

			pkgs := []string{}
			if !all {
				pkgs = args
			}
			s, err := newStraight(cmd)
			if err != nil {
				return err
			}
			defer s.Close()

			if err := s.Update(cmd.Context(), pkgs...); err != nil {
				return err
			}
			if commit, _ := cmd.Flags().GetBool("commit"); commit {
				if err := s.Commit(cmd.Context()); err != nil {
					return err
				}
			}
			if invoke, _ := cmd.Flags().GetBool("exec"); invoke {
				e, err := newEmacsClient(cmd)
				if err != nil {
					return err
				}
				return e.Exec(cmd.Context())
			}
			return nil
		},
	}
	cmd.Flags().Bool("all", false, "update all packages")
	cmd.Flags().BoolP("commit", "c", false, "update packages and commit")
	cmd.Flags().BoolP("exec", "x", false, "invoke Emacs after updating")
	return cmd
}
