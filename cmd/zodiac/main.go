// zodiac reads a constellation: it bootstraps an entry point, follows a link,
// and checks entry points for defects, on the command line and as an MCP
// server over stdio.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/michaelquigley/df/dl"
	"github.com/michaelquigley/push/build"
	"github.com/michaelquigley/zodiac/internal/config"
	"github.com/michaelquigley/zodiac/internal/constellation"
	"github.com/spf13/cobra"
)

// exit statuses. a defect is an answer about the constellation; a failure is a
// fault in the call or the host, or a check that could not be completed.
const (
	exitClean   = 0
	exitDefect  = 1
	exitFailure = 2
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, nil))
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, random io.Reader) int {
	configureLogging(stderr, false)
	opts := &options{random: random}
	root := newRootCommand(opts, stderr)
	root.SetArgs(args)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)

	// cobra's error return carries only faults. a command that printed an
	// answer returns nil and leaves the answer's status in opts.
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintf(stderr, "zodiac: %v\n", err)
		return exitFailure
	}
	return opts.status
}

// options belong to one invocation.
type options struct {
	root    string
	verbose bool
	random  io.Reader
	status  int // the exit status of a printed answer
}

func newRootCommand(opts *options, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "zodiac",
		Short:         "read a constellation of agent guidance",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			configureLogging(stderr, opts.verbose)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	root.PersistentFlags().StringVar(&opts.root, "root", "", "constellation root; overrides "+config.EnvRoot+" and "+config.UserConfigPath)
	root.PersistentFlags().BoolVar(&opts.verbose, "verbose", false, "enable verbose stderr logging")
	root.AddCommand(newBootstrapCommand(opts))
	root.AddCommand(newFollowCommand(opts))
	root.AddCommand(newCheckCommand(opts))
	root.AddCommand(newServeCommand(opts))
	root.AddCommand(build.NewVersionCmd("zodiac"))
	return root
}

// open finds the root in the specified order and opens it.
func (o *options) open() (*constellation.Constellation, error) {
	root, err := config.FindRoot(o.root)
	if err != nil {
		return nil, err
	}
	return o.openRoot(root)
}

func (o *options) openRoot(root config.Root) (*constellation.Constellation, error) {
	dl.Debugf("constellation root '%s' from %s", root.Path, root.Source)
	c, err := constellation.New(root.Path, o.random)
	if err != nil {
		return nil, fmt.Errorf("%w (root from %s)", err, root.Source)
	}
	return c, nil
}

func configureLogging(out io.Writer, verbose bool) {
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	dl.Init(dl.DefaultOptions().
		SetOutput(out).
		SetTrimPrefix("github.com/michaelquigley/zodiac/").
		SetLevel(level))
}
