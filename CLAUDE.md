# CLAUDE.md — brave-search

**Organization rules (mandatory): https://github.com/nlink-jp/.github/blob/main/CONVENTIONS.md**

## Purpose

CLI + local MCP server exposing three Brave Search API endpoints — **Web
Search** (`/web/search`), **LLM Context** (`/llm/context`) and **Answers**
(`/chat/completions`, single-search and research mode) — as search
primitives. It returns what Brave returns; it never stores, recomposes or
redistributes it. Design record: [docs/ja/brave-search-rfp.ja.md](docs/ja/brave-search-rfp.ja.md);
why Brave at all, given gem-search rejected it: [ADR-0001](docs/ja/adr/0001-adopt-brave-search-api.ja.md).

## Build & test

```bash
make build       # → dist/brave-search  (never `go build` directly — it drops the binary in the repo root)
make test        # go test -race -cover ./...   (fully offline)
make e2e         # live tests against the real Brave API (network + key required)
make check       # lint + test + build-all
```

Go 1.27.4+. **No third-party dependencies** — the standard library, plus the
organization's modules `github.com/nlink-jp/mcp` for the MCP protocol
(organization ADR-030; ADR-0002) and `github.com/nlink-jp/mcptool` for the
tool conventions (organization ADR-031; ADR-0003).

## Architecture

```
main.go                 CLI entry: main.version → app.Run
internal/config/        Sectioned-TOML subset + BRAVE_SEARCH_* resolution; local range validation
internal/brave/         Upstream client: web search, LLM context, answers (SSE) — net/http only
internal/engine/        Defaults + validation + response shaping; shared by CLI and MCP
internal/app/           Dispatch + web/context/answer/research/auth/mcp; text and JSON rendering
internal/mcp/           MCP tools on nlink-jp/mcptool (both eras through nlink-jp/mcp; ADR-0002, ADR-0003); embedded get_usage manual
e2e/                    Live tests behind the `e2e` build tag
```

## Key conventions

- **No disk cache, no live-response fixtures — this is the ToS, not a
  preference.** §3(b)(i) permits only transient retention of results, and
  "Search Results" includes Answers text. There is no `cache` subcommand and
  no `[cache]` section; every test fixture is synthetic — content invented,
  format confirmed against the live API on 2026-09-12 for web, context and
  both Answers modes. Do not add either.
- **The parameter matrix in the RFP is the single mapping** of CLI flag ↔ MCP
  argument ↔ config key ↔ upstream parameter. Add a parameter there first;
  the three surfaces derive from it.
- **Every result carries `meta` with cost and rate budget.** Every call is
  billed and nothing is cached; the tool never hides what a call spent.
- **Answers is always called with `stream=true`** and the SSE assembled into
  one response, because citations and research mode exist only in streaming
  mode. Tag parsing lives in the client; the CLI and MCP see structures.
- **`research` progress goes to stderr** while it runs. A silent five-minute
  wait is indistinguishable from a hang.
- **Brave's stream tags have no escaping.** JSON-carrying tags (citation,
  usage, progress) are honoured only when their body is a JSON object, so
  literal `<progress>` in prose survives; text-carrying tags (answer,
  blindspots, thinking, queries, analyzing) cannot be told apart and are
  stripped. Known limit, recorded in AGENTS.md.
- **Ranges are validated locally** before a request is spent. The upstream
  ranges are constants in `internal/config`; re-verify them against the
  documentation when they change.
- **The key is a secret.** Sent only in `X-Subscription-Token`; never in a
  URL, a flag or a log. `config.toml` is gitignored.
- **`notifications/cancelled` cancels the call** (ADR-0002): the request in
  flight is abandoned (for answer and research, the stream), but whatever
  Brave already received is billed, and whether Brave stops a research run it
  has started is not measured. Do not describe a cancelled call as free.
- **Engine is shared** by CLI and MCP so their behaviour cannot diverge.

## Status

Released (v0.1.0). Every endpoint has been measured against the live API;
the measurements live, dated, in AGENTS.md Gotchas, and the RFP carries a
post-implementation corrections section.

## Communication Language

All communication between contributors and Claude Code is conducted in
**Japanese**.
