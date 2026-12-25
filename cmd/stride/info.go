package main

import (
	"encoding/json"
	"fmt"
	"iter"
	"log/slog"
	"slices"

	"github.com/berquerant/emacs-straight-stride/internal/gitinfo"
	"github.com/berquerant/emacs-straight-stride/internal/logx"
	"github.com/spf13/cobra"
)

func addFetchInfoFlags(cmd *cobra.Command) {
	cmd.Flags().IntP("worker", "w", 8, "worker num")
}

func fetchInfo(cmd *cobra.Command) (iter.Seq[*gitinfo.Result], error) {
	workerNum, _ := cmd.Flags().GetInt("worker")
	info, err := readInfo(cmd)
	if err != nil {
		return nil, err
	}
	slog.Info("FetchInfo")
	return gitinfo.NewFetcher(workerNum).Fetch(cmd.Context(), slices.Values(info.Directories)), nil
}

func newInfoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info",
		Short: `Display git info`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			logs, err := fetchInfo(cmd)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for x := range logs {
				if err := x.Err; err != nil {
					slog.Warn("failed to fetch git info", logx.Err(err))
					continue
				}
				b, err := json.Marshal(x)
				if err != nil {
					slog.Warn("failed to marshal git info", logx.Err(err))
					continue
				}
				if _, err := fmt.Fprintf(out, "%s\n", b); err != nil {
					return err
				}
			}
			return nil
		},
	}
	addFetchInfoFlags(cmd)
	return cmd
}
