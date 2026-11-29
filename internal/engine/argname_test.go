package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/nlink-jp/brave-search/internal/brave"
	"github.com/nlink-jp/brave-search/internal/config"
)

// Every local refusal names the argument it refused (details.argument), the
// name the MCP tools declare. The upstream is never reached: each request
// fails validation, and the client points at a closed port.
func TestEveryRefusalNamesItsArgument(t *testing.T) {
	e := New(config.Defaults(), brave.New("http://127.0.0.1:9", "k", "k", time.Second, "t"))
	ctx := context.Background()
	long := strings.Repeat("a", 401)
	many := strings.Repeat("w ", 51)
	for _, tc := range []struct {
		name string
		arg  string
		call func() error
	}{
		{"web blank query", "query", func() error { _, err := e.Web(ctx, WebRequest{Query: "  "}); return err }},
		{"web long query", "query", func() error { _, err := e.Web(ctx, WebRequest{Query: long}); return err }},
		{"web wordy query", "query", func() error { _, err := e.Web(ctx, WebRequest{Query: many}); return err }},
		{"web count", "count", func() error { _, err := e.Web(ctx, WebRequest{Query: "q", Count: 99}); return err }},
		{"web offset", "offset", func() error { _, err := e.Web(ctx, WebRequest{Query: "q", Offset: 99}); return err }},
		{"web country", "country", func() error { _, err := e.Web(ctx, WebRequest{Query: "q", Country: "USA"}); return err }},
		{"web search_lang", "search_lang", func() error { _, err := e.Web(ctx, WebRequest{Query: "q", SearchLang: "1"}); return err }},
		{"web freshness", "freshness", func() error { _, err := e.Web(ctx, WebRequest{Query: "q", Freshness: "yesterday"}); return err }},
		{"web safesearch", "safesearch", func() error { _, err := e.Web(ctx, WebRequest{Query: "q", Safesearch: "on"}); return err }},
		{"context count", "count", func() error { _, err := e.Context(ctx, ContextRequest{Query: "q", Count: 99}); return err }},
		{"context max_tokens", "max_tokens", func() error { _, err := e.Context(ctx, ContextRequest{Query: "q", MaxTokens: 1}); return err }},
		{"context max_urls", "max_urls", func() error { _, err := e.Context(ctx, ContextRequest{Query: "q", MaxURLs: 99}); return err }},
		{"context search_lang", "search_lang", func() error { _, err := e.Context(ctx, ContextRequest{Query: "q", SearchLang: "1"}); return err }},
		{"answer blank question", "question", func() error { _, err := e.Answer(ctx, AnswerRequest{Question: " "}); return err }},
		{"answer language", "language", func() error { _, err := e.Answer(ctx, AnswerRequest{Question: "q", Language: "1"}); return err }},
		{"answer country", "country", func() error { _, err := e.Answer(ctx, AnswerRequest{Question: "q", Country: "USA"}); return err }},
		{"answer safesearch", "safesearch", func() error { _, err := e.Answer(ctx, AnswerRequest{Question: "q", Safesearch: "on"}); return err }},
		{"answer max_tokens", "max_tokens", func() error { _, err := e.Answer(ctx, AnswerRequest{Question: "q", MaxTokens: -1}); return err }},
		{"research max_queries", "max_queries", func() error {
			_, err := e.Research(ctx, ResearchRequest{Question: "q", MaxQueries: 99}, nil)
			return err
		}},
		{"research max_iterations", "max_iterations", func() error {
			_, err := e.Research(ctx, ResearchRequest{Question: "q", MaxIterations: 99}, nil)
			return err
		}},
		{"research max_seconds", "max_seconds", func() error {
			_, err := e.Research(ctx, ResearchRequest{Question: "q", MaxSeconds: 999}, nil)
			return err
		}},
	} {
		err := tc.call()
		be, ok := err.(*brave.Error)
		if !ok || be.Code != brave.CodeInvalidArguments || be.Details["argument"] != tc.arg {
			t.Errorf("%s: %#v, want invalid_arguments naming %s", tc.name, err, tc.arg)
		}
	}
}
