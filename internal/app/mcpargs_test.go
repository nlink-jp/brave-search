package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/mcp/client"
	"github.com/nlink-jp/mcptool"
	"github.com/nlink-jp/mcptool/tooltest"

	"github.com/nlink-jp/brave-search/internal/config"
	mcpsrv "github.com/nlink-jp/brave-search/internal/mcp"
)

// openTools serves the real tool set and opens it with nlink-jp/mcp's client.
// The upstream is a closed loopback port with a dummy key, so a call that got
// past the argument check fails at once and reaches no paid endpoint.
func openTools(t *testing.T) (*client.Client, []mcpsrv.Tool) {
	t.Helper()
	cfg := config.Defaults()
	cfg.BaseURL = "http://127.0.0.1:9"
	cfg.APIKey = "test"
	cfg.AnswersAPIKey = "test"
	srv := mcpsrv.New("t", tools(cfg, "t")...)
	cl := tooltest.Open(t, func(t testing.TB) *mcptool.Server {
		ms, err := srv.Build()
		if err != nil {
			t.Fatal(err)
		}
		return ms
	})
	return cl, srv.Tools()
}

func toolMessage(t *testing.T, cl *client.Client, tool, args string) (string, bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := cl.CallTool(ctx, tool, json.RawMessage(args), nil)
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	var block struct{ Text string }
	_ = json.Unmarshal(res.Content[0], &block)
	var e struct{ Message string }
	_ = json.Unmarshal([]byte(block.Text), &e)
	return e.Message, res.IsError
}

// Organization ADR-021 §4: every tool, including get_usage, refuses an
// argument it does not declare, by name.
func TestEveryToolRefusesAnUndeclaredArgumentByName(t *testing.T) {
	cl, defs := openTools(t)
	for _, def := range defs {
		msg, isErr := toolMessage(t, cl, def.Name, `{"no_such_argument":1}`)
		if !isErr || msg != `unknown argument "no_such_argument"` {
			t.Errorf("%s accepted an undeclared argument: %q", def.Name, msg)
		}
	}
}

// encoding/json matches names case-insensitively; the schema does not. Every
// declared argument, spelt with a capital first letter, is refused by name.
func TestAnArgumentInAnotherCaseIsRefused(t *testing.T) {
	cl, defs := openTools(t)
	for _, def := range defs {
		props, _ := def.InputSchema["properties"].(map[string]any)
		for prop, spec := range props {
			other := strings.ToUpper(prop[:1]) + prop[1:]
			if other == prop {
				continue
			}
			v := `"x"`
			if m, ok := spec.(map[string]any); ok {
				switch m["type"] {
				case "integer", "number":
					v = "1"
				case "boolean":
					v = "true"
				case "array":
					v = "[]"
				case "object":
					v = "{}"
				}
			}
			msg, isErr := toolMessage(t, cl, def.Name, `{"`+other+`":`+v+`}`)
			if !isErr || msg != `unknown argument "`+other+`"` {
				t.Errorf("%s accepted %q for %q: %q", def.Name, other, prop, msg)
			}
		}
	}
}

// The real tool table against the three probe clients and ADR-021 §10's
// schema contract (no tool returns a path; no retired spelling). The
// upstream is a closed loopback port, and the probes call nothing.
func TestTheRealToolsMeetTheContract(t *testing.T) {
	cfg := config.Defaults()
	cfg.BaseURL = "http://127.0.0.1:9"
	build := func(t testing.TB) *mcptool.Server {
		ms, err := mcpsrv.New("t", tools(cfg, "t")...).Build()
		if err != nil {
			t.Fatal(err)
		}
		return ms
	}
	tooltest.ProbeMatrix(t, build)
	tooltest.SchemaContract(t, build(t), tooltest.Contract{})
}
