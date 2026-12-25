package gitinfo

import (
	"context"
	"errors"
	"iter"
	"log/slog"
	"sync"
)

const defaultBufferSize = 100

// Worker fetches repository Log entries concurrently.
type Worker struct {
	workerNum  int
	bufferSize int
	fetch      func(context.Context, string) (*Log, error)
}

// NewWorker returns a Worker with at least 1 goroutine and buffer slot.
func NewWorker(workerNum, bufferSize int) *Worker {
	if workerNum < 1 {
		workerNum = 1
	}
	if bufferSize < 1 {
		bufferSize = 1
	}
	return &Worker{
		workerNum:  workerNum,
		bufferSize: bufferSize,
		fetch: func(ctx context.Context, repoDir string) (*Log, error) {
			return NewLogger(NewGit(repoDir)).Get(ctx)
		},
	}
}

// Fetcher runs gitinfo collection across repository directories.
type Fetcher struct {
	workerNum int
}

// NewFetcher returns a Fetcher with the given worker count.
func NewFetcher(workerNum int) *Fetcher {
	if workerNum < 1 {
		workerNum = 1
	}
	return &Fetcher{
		workerNum: workerNum,
	}
}

// Fetch collects gitinfo results for each directory in dirs.
func (f *Fetcher) Fetch(ctx context.Context, dirs iter.Seq[string]) iter.Seq[*Result] {
	return NewWorker(f.workerNum, defaultBufferSize).All(ctx, dirs)
}

// Result holds either a fetched Log or an error for a single repository.
type Result struct {
	Err error
	Log *Log
}

// All processes repoDirs concurrently and yields each Result as it completes.
// Breaking out of the returned iterator cancels in-flight workers without leaking goroutines.
func (w *Worker) All(ctx context.Context, repoDirs iter.Seq[string]) iter.Seq[*Result] {
	ctx, cancel := context.WithCancel(ctx)
	inC := make(chan string, w.bufferSize)
	resultC := make(chan *Result, w.bufferSize)

	var wg sync.WaitGroup
	for range w.workerNum {
		wg.Go(func() {
			for repoDir := range inC {
				if ctx.Err() != nil {
					return
				}
				sl := slog.With(slog.String("dir", repoDir))
				sl.Debug("start process")

				r, err := w.fetch(ctx, repoDir)
				if err != nil && errors.Is(err, context.Canceled) {
					sl.Debug("cancel process")
					return
				}

				sl.Debug("end process")
				select {
				case resultC <- &Result{Err: err, Log: r}:
				case <-ctx.Done():
					return
				}
			}
		})
	}

	go func() {
		defer cancel()
	feed:
		for dir := range repoDirs {
			select {
			case inC <- dir:
			case <-ctx.Done():
				break feed
			}
		}
		close(inC)

		wg.Wait()
		close(resultC)
	}()

	return func(yield func(*Result) bool) {
		defer cancel()

		for r := range resultC {
			if !yield(r) {
				return
			}
		}
	}
}
