package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/nlink-jp/mcp/client"
	"github.com/nlink-jp/mcptool"
)

type codedErr struct {
	code    string
	msg     string
	details map[string]any
}

func (e *codedErr) Error() string                { return e.msg }
func (e *codedErr) ErrorCode() string            { return e.code }
func (e *codedErr) ErrorDetails() map[string]any { return e.details }

type echoArgs struct {
	Query string `json:"query"`
	Count int    `json:"count"`
}

func echoTool(fail error) Tool {
	return Tool{
		Name:        "echo",
		Description: "Echoes its arguments back, for exercising the protocol layer in tests.",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"query": map[string]any{"type": "string"}, "count": map[string]any{"type": "integer"}},
			"required":   []string{"query"},
		},
		Register: Handler(func(_ context.Context, a echoArgs) (any, error) {
			if fail != nil {
				return nil, fail
			}
			return a, nil
		}),
	}
}

// converse replays request lines through a client open on s and returns
// every response.
func converse(t *testing.T, s *Server, lines ...string) []map[string]any {
	t.Helper()
	out := serveOverClient(t, openWith(t, s, client.Options{}), strings.Join(lines, "\n"))
	var responses []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("non-JSON line: %q", line)
		}
		responses = append(responses, m)
	}
	return responses
}

func toolPayload(t *testing.T, resp map[string]any) (map[string]any, string, bool) {
	t.Helper()
	result, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result in %v", resp)
	}
	content := result["content"].([]any)[0].(map[string]any)
	isErr, _ := result["isError"].(bool)
	text := content["text"].(string)
	var payload map[string]any
	if err := json.Unmarshal([]byte(text), &payload); err != nil {
		t.Fatalf("tool text is not JSON: %v", err)
	}
	return payload, text, isErr
}

func TestLifecycle(t *testing.T) {
	s := New("1.2.3", echoTool(nil))
	responses := converse(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"echo","arguments":{"query":"a<b>&c","count":2}}}`,
	)
	if len(responses) != 3 {
		t.Fatalf("got %d responses, want 3", len(responses))
	}
	init := responses[0]["result"].(map[string]any)
	if info := init["serverInfo"].(map[string]any); info["name"] != ServerName || info["version"] != "1.2.3" {
		t.Errorf("serverInfo = %v", info)
	}
	if init["instructions"] != Instructions {
		t.Error("initialize did not carry the instructions")
	}
	tools := responses[1]["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 2 || tools[1].(map[string]any)["name"] != ToolGetUsage {
		t.Errorf("tools/list = %v", tools)
	}
	// A result is JSON on one line, < > & as written (ADR-0003).
	payload, text, isErr := toolPayload(t, responses[2])
	if isErr || payload["query"] != "a<b>&c" || payload["count"].(float64) != 2 || text != `{"query":"a<b>&c","count":2}` {
		t.Errorf("echo result = %s (isError=%v)", text, isErr)
	}
}

func TestGetUsageReturnsTheManualVerbatim(t *testing.T) {
	responses := converse(t, New("dev"), `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_usage"}}`)
	result := responses[0]["result"].(map[string]any)
	text := result["content"].([]any)[0].(map[string]any)["text"].(string)
	if text != UsageDoc() || result["isError"] == true {
		t.Error("get_usage did not return usage.md verbatim")
	}
}

// A required argument left out is missing_argument; an unknown name and a
// wrong type are invalid_arguments; each names the argument.
func TestArgumentErrorsNameTheArgument(t *testing.T) {
	cl := openWith(t, New("dev", echoTool(nil)), client.Options{})
	for _, tc := range []struct{ args, code, arg, msg string }{
		{`{}`, mcptool.CodeMissingArgument, "query", `missing required argument "query"`},
		{`{"query":"x","qeury":"y"}`, mcptool.CodeInvalidArguments, "qeury", `unknown argument "qeury"`},
		{`{"query":"x","Count":1}`, mcptool.CodeInvalidArguments, "Count", `unknown argument "Count"`},
		{`{"query":1}`, mcptool.CodeInvalidArguments, "query", `argument "query" must be a string`},
	} {
		te := toolErr(t, cl, "echo", tc.args)
		if te.Code != tc.code || te.Details["argument"] != tc.arg || te.Message != tc.msg {
			t.Errorf("%s: %+v, want %s naming %s: %q", tc.args, te, tc.code, tc.arg, tc.msg)
		}
	}
}

// A local check's refusal keeps its code, message and details — the argument
// it names, or the reset an upstream error carries — and error text arrives
// as written.
func TestCodedErrorsKeepTheirCodeAndDetails(t *testing.T) {
	for _, fail := range []*codedErr{
		{code: "rate_limited", msg: "slow <down> & wait", details: map[string]any{"reset_seconds": float64(3)}},
		{code: mcptool.CodeInvalidArguments, msg: "count must be between 1 and 20 (got 99)", details: map[string]any{"argument": "count"}},
		{code: "unauthorized", msg: "the key was rejected"},
	} {
		te := toolErr(t, openWith(t, New("dev", echoTool(fail)), client.Options{}), "echo", `{"query":"x"}`)
		got, _ := json.Marshal(te.Details)
		want, _ := json.Marshal(fail.details)
		if te.Code != fail.code || te.Message != fail.msg || (len(fail.details) > 0 && string(got) != string(want)) || (len(fail.details) == 0 && te.Details != nil) {
			t.Errorf("%s: %+v", fail.code, te)
		}
	}
	responses := converse(t, New("dev", echoTool(&codedErr{code: "rate_limited", msg: "slow <down> & wait"})),
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"echo","arguments":{"query":"x"}}}`)
	if _, text, isErr := toolPayload(t, responses[0]); !isErr || text != `{"code":"rate_limited","message":"slow <down> & wait"}` {
		t.Errorf("error text = %s", text)
	}
}

// An error nothing classified is internal_error: calling it an argument
// error, as before, sent the agent off to fix arguments that were fine.
func TestUnclassifiedErrorsAreInternal(t *testing.T) {
	te := toolErr(t, openWith(t, New("dev", echoTool(errors.New("something odd"))), client.Options{}), "echo", `{"query":"x"}`)
	if te.Code != mcptool.CodeInternal || te.Message != "something odd" || te.Details != nil {
		t.Errorf("%+v", te)
	}
}

// An unknown tool is the protocol module's to refuse (-32602).
func TestUnknownToolIsAProtocolError(t *testing.T) {
	responses := converse(t, New("dev"),
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"nope","arguments":{}}}`)
	e, _ := responses[0]["error"].(map[string]any)
	if e == nil || int(e["code"].(float64)) != -32602 {
		t.Errorf("unknown tool: %v, want -32602", responses[0])
	}
}

// A tool without a handler is a build error, not a tool that answers nothing.
func TestAToolWithoutAHandlerDoesNotBuild(t *testing.T) {
	tl := echoTool(nil)
	tl.Register = nil
	if _, err := New("dev", tl).Build(); err == nil || !strings.Contains(err.Error(), "echo") {
		t.Errorf("Build = %v", err)
	}
}

// An mcptool.Error a handler returns is answered as it is: code, message and
// details.
func TestAnMCPToolErrorPassesThrough(t *testing.T) {
	fail := mcptool.NewError("unauthorized", "the key was rejected").With("status", 401)
	te := toolErr(t, openWith(t, New("dev", echoTool(fail)), client.Options{}), "echo", `{"query":"x"}`)
	if te.Code != "unauthorized" || te.Message != "the key was rejected" || te.Details["status"] != float64(401) {
		t.Errorf("%+v", te)
	}
}

// Wrapped, it is found all the same.
func TestAWrappedMCPToolErrorPassesThrough(t *testing.T) {
	fail := fmt.Errorf("answer: %w", mcptool.NewError("rate_limited", "slow down").With("reset_seconds", 3))
	te := toolErr(t, openWith(t, New("dev", echoTool(fail)), client.Options{}), "echo", `{"query":"x"}`)
	if te.Code != "rate_limited" || te.Message != "slow down" || te.Details["reset_seconds"] != float64(3) {
		t.Errorf("%+v", te)
	}
}
