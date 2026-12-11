package main

import (
	"io"

	"github.com/michaelquigley/zodiac/internal/constellation"
	"github.com/spf13/cobra"
)

func newBootstrapCommand(opts *options) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "bootstrap <entry>",
		Short: "assemble what an entry point loads",
		Long: "Return the conventions note, the entry point, each \"Load now\" note, and the\n" +
			"\"Load when\" list. A defect under \"Load now\" stops the bootstrap and exits 1.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := opts.open()
			if err != nil {
				return err
			}
			defer c.Close()

			b, err := c.Bootstrap(args[0])
			if err != nil {
				return err
			}
			if asJSON {
				err = writeJSON(cmd.OutOrStdout(), bootstrapOutput(args[0], b))
			} else {
				err = printAnswer(cmd.OutOrStdout(), func(out io.Writer) { printBootstrap(out, args[0], b) })
			}
			if err != nil {
				return err
			}
			if len(b.Defects) > 0 {
				opts.status = exitDefect
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}

func newFollowCommand(opts *options) *cobra.Command {
	var asJSON bool
	var from string
	cmd := &cobra.Command{
		Use:   "follow <entry> <link> [--from <file>]",
		Short: "return the note or section a link lands on, or its defect",
		Long: "Resolve a link inside the entry point's scope. The link is taken as written in\n" +
			"--from, a file's path from the root, or in the entry point when --from is left out.\n" +
			"A defect exits 1.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := opts.open()
			if err != nil {
				return err
			}
			defer c.Close()

			res, err := c.Follow(args[0], args[1], from)
			if err != nil {
				return err
			}
			if asJSON {
				err = writeJSON(cmd.OutOrStdout(), followOutput(args[0], args[1], res))
			} else {
				err = printAnswer(cmd.OutOrStdout(), func(out io.Writer) { printFollow(out, res) })
			}
			if err != nil {
				return err
			}
			if res.Defect != nil {
				opts.status = exitDefect
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "the file the link is written in (default: the entry point's bootstrap.md)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}

func newCheckCommand(opts *options) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "check [<entry>...]",
		Short: "report every defect under each entry point",
		Long: "Resolve every link in each named entry point and in every note of the modules\n" +
			"it uses. With no entry point named, check every bootstrap.md under the root that\n" +
			"declares uses. Exits 1 when a completed check finds a defect, and 2 when any\n" +
			"entry point could not be checked completely.",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := opts.open()
			if err != nil {
				return err
			}
			defer c.Close()

			var checks []constellation.EntryCheck
			if len(args) == 0 {
				if checks, err = c.CheckAll(); err != nil {
					return err
				}
			} else {
				for _, dir := range args {
					checks = append(checks, c.Check(dir))
				}
			}
			if asJSON {
				err = writeJSON(cmd.OutOrStdout(), checkOutput(checks))
			} else {
				err = printAnswer(cmd.OutOrStdout(), func(out io.Writer) { printCheck(out, checks) })
			}
			if err != nil {
				return err
			}
			opts.status = checkStatus(checks)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}

// checkStatus is 2 when any entry point could not be checked completely, even
// with defects found, then 1 for a defect, then 0.
func checkStatus(checks []constellation.EntryCheck) int {
	status := exitClean
	for _, check := range checks {
		if check.Err != nil {
			return exitFailure
		}
		if len(check.Defects) > 0 {
			status = exitDefect
		}
	}
	return status
}
