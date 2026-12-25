package emacs

import (
	"context"
	"os"
	"slices"

	"github.com/berquerant/emacs-straight-stride/internal/execx"
)

type Client struct {
	bin  string
	args []string
}

func NewClient(bin string, args ...string) *Client {
	return &Client{
		bin:  bin,
		args: args,
	}
}

func (e *Client) newCmd(ctx context.Context, args ...string) *execx.Cmd {
	xs := slices.Concat(e.args, []string{"--batch", "--quick"}, args)
	return execx.NewCmd(ctx, e.bin, xs...)
}

func (e *Client) Output(ctx context.Context, args ...string) (string, error) {
	return e.newCmd(ctx, args...).Output()
}

func (e *Client) Run(ctx context.Context, args ...string) error {
	return e.newCmd(ctx, args...).Run()
}

func (e *Client) Exec(ctx context.Context, args ...string) error {
	c := execx.NewCmd(ctx, e.bin, slices.Concat(e.args, args)...)
	c.Env = os.Environ()
	return c.Exec()
}
