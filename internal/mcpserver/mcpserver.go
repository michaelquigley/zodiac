// package mcpserver serves the reading core's three tools over MCP. each call
// names its entry point, opens the root afresh, and keeps nothing afterwards.
package mcpserver

import (
	"context"

	"github.com/michaelquigley/push/build"
	"github.com/michaelquigley/zodiac/internal/answer"
	"github.com/michaelquigley/zodiac/internal/constellation"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// BootstrapInput is the dd-bound input for bootstrap.
type BootstrapInput struct {
	Entry string
	Named bool
}

// FollowInput is the dd-bound input for follow. an empty From takes the link
// as written in the entry point itself.
type FollowInput struct {
	Entry string
	Link  string
	From  string
}

// CheckInput is the dd-bound input for check. the whole-root sweep stays on
// the command line, so check always names one entry point.
type CheckInput struct {
	Entry string
}

// Opener opens the constellation root. the command line supplies the one it
// uses itself, so a root that cannot be opened is reported the same way.
type Opener func() (*constellation.Constellation, error)

// New returns a server whose tools read the constellation that open opens.
func New(open Opener) (*mcp.Server, error) {
	server := mcp.NewServer(&mcp.Implementation{Name: "zodiac", Version: build.String()}, nil)
	if err := registerTools(server, open); err != nil {
		return nil, err
	}
	return server, nil
}

// withConstellation opens the root for one call and closes it afterwards, so
// the server holds no handle on the tree between calls.
func withConstellation[Out any](open Opener, read func(*constellation.Constellation) (Out, error)) (Out, error) {
	c, err := open()
	if err != nil {
		var zero Out
		return zero, err
	}
	defer c.Close()
	return read(c)
}

func registerTools(server *mcp.Server, open Opener) error {
	if err := register(server, tool[BootstrapInput, answer.Bootstrap]{
		name: "bootstrap",
		description: "assemble what an entry point loads, as the start of an agent's work. entry is the entry point's directory from the constellation root, such as agents/design/v1. " +
			"returns, in reading order, the conventions note, the entry point's own text, each \"Load now\" note or section, and the \"Load when\" list with where each link lands, every piece with its path from the root. " +
			"completes is false when a link under \"Load now\" did not resolve: then defects names every such link and no guidance is returned. warnings carries every other defect in the entry point. " +
			"a completed bootstrap draws an agent name unless named is true. " +
			"the entry point alone sets scope; name the same entry on every later call.",
		input: objectSchema(map[string]*schema{
			"entry": entrySchema,
			"named": {
				Type:        "boolean",
				Description: "set true if you already have a name, including on a repeat bootstrap; omit on your first bootstrap if you have no name.",
			},
		}, "entry"),
		run: func(_ context.Context, in BootstrapInput) (answer.Bootstrap, error) {
			return withConstellation(open, func(c *constellation.Constellation) (answer.Bootstrap, error) {
				b, err := c.Bootstrap(in.Entry, in.Named)
				if err != nil {
					return answer.Bootstrap{}, err
				}
				return answer.FromBootstrap(in.Entry, b), nil
			})
		},
	}); err != nil {
		return err
	}

	if err := register(server, tool[FollowInput, answer.Follow]{
		name:       "follow",
		idempotent: true,
		description: "return the note or section a link lands on inside the entry point's scope, or the link's defect. " +
			"entry is the entry point's directory from the root, the same one given to bootstrap. link is the text inside the double brackets, as written, with any #heading. " +
			"from is the path from the root of the file the link is written in, as bootstrap and follow return it; a link is tried in that file's own module first. leave from out for a link written in the entry point itself. " +
			"a missing or ambiguous link is an answer and comes back in defect with its candidates. a from outside the entry point's scope is refused.",
		input: objectSchema(map[string]*schema{
			"entry": entrySchema,
			"link": {
				Type:        "string",
				Description: "the link text inside the double brackets, such as design-review or setup#Filling.",
			},
			"from": {
				Type:        "string",
				Description: "the file the link is written in, as a path from the root. defaults to the entry point's bootstrap.md.",
			},
		}, "entry", "link"),
		run: func(_ context.Context, in FollowInput) (answer.Follow, error) {
			return withConstellation(open, func(c *constellation.Constellation) (answer.Follow, error) {
				res, err := c.Follow(in.Entry, in.Link, in.From)
				if err != nil {
					return answer.Follow{}, err
				}
				return answer.FromFollow(in.Entry, in.Link, res), nil
			})
		},
	}); err != nil {
		return err
	}

	return register(server, tool[CheckInput, answer.Check]{
		name:       "check",
		idempotent: true,
		description: "resolve every link in an entry point and in every note of every module it uses, and report each defect. entry is the entry point's directory from the root. " +
			"returns one group under entries for that entry point, with its defects. error is set when the check could not be completed, and the defects found before it are kept.",
		input: objectSchema(map[string]*schema{
			"entry": entrySchema,
		}, "entry"),
		run: func(_ context.Context, in CheckInput) (answer.Check, error) {
			return withConstellation(open, func(c *constellation.Constellation) (answer.Check, error) {
				return answer.FromCheck([]constellation.EntryCheck{c.Check(in.Entry)}), nil
			})
		},
	})
}
