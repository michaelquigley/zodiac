package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/michaelquigley/df/dd"
	"github.com/michaelquigley/zodiac/internal/answer"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type schema = jsonschema.Schema

func ptr[T any](v T) *T { return &v }

// the schemas name the arguments and their types and nothing more, so the
// framework decides what an empty entry point or link means, as it does for
// the command line.
var entrySchema = &schema{
	Type:        "string",
	Description: "the entry point's directory, as a path from the constellation root, such as agents/design/v1.",
}

// objectSchema accepts the named properties and nothing else.
func objectSchema(properties map[string]*schema, required ...string) *schema {
	return &schema{
		Type:                 "object",
		Properties:           properties,
		Required:             required,
		AdditionalProperties: &schema{Not: &schema{}},
	}
}

type tool[In, Out any] struct {
	name        string
	description string
	idempotent  bool
	input       *schema
	run         func(context.Context, In) (Out, error)
}

// register resolves the input schema once and installs a raw handler, so the
// one dd path binds every input and unbinds every answer.
func register[In, Out any](server *mcp.Server, t tool[In, Out]) error {
	input, err := t.input.Resolve(&jsonschema.ResolveOptions{ValidateDefaults: true})
	if err != nil {
		return fmt.Errorf("resolve input schema for '%s': %w", t.name, err)
	}
	server.AddTool(&mcp.Tool{
		Name:        t.name,
		Description: t.description,
		InputSchema: t.input,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    true,
			DestructiveHint: ptr(false),
			IdempotentHint:  t.idempotent,
			OpenWorldHint:   ptr(false),
		},
	}, newToolHandler(t.run, input))
	return nil
}

func newToolHandler[In, Out any](run func(context.Context, In) (Out, error), input *jsonschema.Resolved) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		args := bytes.TrimSpace(req.Params.Arguments)
		if len(args) == 0 || bytes.Equal(args, []byte("null")) {
			args = []byte("{}")
		}
		decoded, err := dd.DecodeStrictJSON(args)
		if err != nil {
			return faultResult(fmt.Errorf("malformed arguments: %w", err)), nil
		}
		if err := input.Validate(schemaValue(decoded)); err != nil {
			return faultResult(fmt.Errorf("arguments failed schema validation: %w", err)), nil
		}
		var in In
		if err := dd.Bind(&in, decoded, dd.Strict()); err != nil {
			return faultResult(fmt.Errorf("bind arguments: %w", err)), nil
		}

		out, err := run(ctx, in)
		if err != nil {
			return faultResult(err), nil
		}
		raw, err := answer.JSON(out)
		if err != nil {
			return nil, fmt.Errorf("encode answer: %w", err)
		}
		// the text is the command line's --json output without its newline.
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: string(raw)}},
			StructuredContent: json.RawMessage(raw),
		}, nil
	}
}

// faultResult reports a fault in the call or the host: a bad argument, an
// entry point that cannot be read, or a source outside the entry point's
// scope. it carries the message the command line prints on stderr. a defect is
// never a fault; it is part of an answer.
func faultResult(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
		IsError: true,
	}
}

// schemaValue copies the decoded arguments with native Go numbers, because
// jsonschema-go classifies json.Number as a string. strict binding still reads
// the original tree.
func schemaValue(value any) any {
	switch value := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(value))
		for key, entry := range value {
			out[key] = schemaValue(entry)
		}
		return out
	case []any:
		out := make([]any, len(value))
		for i, entry := range value {
			out[i] = schemaValue(entry)
		}
		return out
	case json.Number:
		if integer, err := value.Int64(); err == nil {
			return integer
		}
		if float, err := value.Float64(); err == nil {
			return float
		}
		return value.String()
	default:
		return value
	}
}
