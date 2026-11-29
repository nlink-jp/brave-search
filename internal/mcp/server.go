package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/nlink-jp/mcptool"
)

// ServerName is the name the server reports when a client opens it.
const ServerName = "brave-search"

// Register adds one tool to the MCP server under def, with the Go type its
// arguments decode into. Handler builds one.
type Register func(ms *mcptool.Server, def mcptool.Tool) error

// Tool is one entry of tools/list plus how it registers.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Register    Register
}

// Handler is the Register of a tool whose arguments decode into A: mcptool
// reads them before h runs (a name the tool does not declare, a wrong type
// and a missing required argument are refused by name), and h's error becomes
// the structured error the agent sees (toolError).
func Handler[A any](h func(ctx context.Context, args A) (any, error)) Register {
	return func(ms *mcptool.Server, def mcptool.Tool) error {
		return mcptool.Add(ms, def, func(ctx context.Context, a A) (any, error) {
			v, err := h(ctx, a)
			if err != nil {
				return nil, toolError(err)
			}
			return v, nil
		})
	}
}

// Server holds the tools. Build makes the MCP server over them. The protocol
// — both eras, framing, versions, cancellation — is nlink-jp/mcp's
// (organization ADR-030, ADR-0002); the tool conventions — argument decoding,
// structured errors, results, serving — are nlink-jp/mcptool's (organization
// ADR-031, ADR-0003).
type Server struct {
	Version string
	// Log receives the protocol layer's diagnostics (Warn and above); nil
	// means os.Stderr. stdout belongs to the JSON-RPC stream.
	Log   io.Writer
	tools []Tool
}

// New builds a server over the given tools. get_usage is always present, and
// every tool's schema is closed on the way in.
func New(version string, tools ...Tool) *Server {
	s := &Server{Version: version}
	all := append([]Tool{}, tools...)
	all = append(all, usageTool())
	for _, t := range all {
		closeSchema(t.InputSchema)
		s.tools = append(s.tools, t)
	}
	return s
}

// closeSchema sets additionalProperties:false on a tool's top-level input
// schema, as organization ADR-021 §10 requires and mcptool's registration
// checks. It is the client-side half of the strictness mcptool enforces at
// the server: the schema stops a mistyped argument at a validating client.
//
// It is applied in New — the one place every tool passes through — rather than
// written into each schema literal, so a tool added later cannot forget it.
// Only the top level is touched; a nested object that deliberately accepts
// free-form keys keeps whatever it declares.
func closeSchema(schema map[string]any) {
	if schema != nil {
		schema["additionalProperties"] = false
	}
}

// Tools returns the registered tool definitions, in tools/list order.
func (s *Server) Tools() []Tool { return s.tools }

// Build returns the MCP server, its tools registered in tools/list order.
// Serve it with mcptool/serve's Run.
func (s *Server) Build() (*mcptool.Server, error) {
	log := s.Log
	if log == nil {
		log = os.Stderr
	}
	ms, err := mcptool.New(mcptool.Info{Name: ServerName, Version: s.Version, Instructions: Instructions}, mcptool.Options{
		Logger: slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelWarn})),
	})
	if err != nil {
		return nil, err
	}
	for _, t := range s.tools {
		schema, err := json.Marshal(t.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("tool %s: %w", t.Name, err)
		}
		if t.Register == nil {
			return nil, fmt.Errorf("tool %s has no handler", t.Name)
		}
		if err := t.Register(ms, mcptool.Tool{Name: t.Name, Description: t.Description, InputSchema: schema}); err != nil {
			return nil, fmt.Errorf("tool %s: %w", t.Name, err)
		}
	}
	return ms, nil
}

// Coded is implemented by errors that carry a stable code and optional
// machine-readable details — the brave package's Error does.
type Coded interface {
	error
	ErrorCode() string
	ErrorDetails() map[string]any
}

// toolError maps a tool's failure onto the {code, message, details} object
// an agent sees: an mcptool.Error is one already; a Coded error keeps its
// code and details (a local argument check is invalid_arguments naming the
// argument); anything else is internal_error — calling it an argument error
// would send the agent off to fix arguments that were never wrong.
func toolError(err error) error {
	var me *mcptool.Error
	if errors.As(err, &me) {
		return me
	}
	var c Coded
	if errors.As(err, &c) {
		e := mcptool.NewError(c.ErrorCode(), c.Error())
		if d := c.ErrorDetails(); len(d) > 0 {
			e = e.WithDetails(d)
		}
		return e
	}
	return mcptool.NewError(mcptool.CodeInternal, err.Error())
}
