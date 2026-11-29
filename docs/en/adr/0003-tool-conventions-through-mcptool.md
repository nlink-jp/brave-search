# ADR-0003: The tool conventions come from nlink-jp/mcptool

| Item | Value |
|-------|-----|
| Status | **Accepted** (2026-11-29) |
| Date | 2026-11-29 |
| Binds | brave-search |
| Decision makers | nlink-jp maintainers |
| Triggered by | Organization ADR-031 (the MCP tool conventions live in one module, and servers stop copying them). Issue nlink-jp/brave-search#2 |

> The Japanese text (`docs/ja/adr/0003-tool-conventions-through-mcptool.ja.md`) is the source; this is its translation.

## Context

ADR-0002 moved the protocol layer onto nlink-jp/mcp. The conventions above it stayed copied into this repository:
- the shell in `internal/mcp/server.go` (`handle`, `callTool`, `toolText`, `toolRawText`, `toolError`) and `StructuredError`
- `DecodeArgs`, `argNames`, `ArgError`, `ArgErrorf`
- the start-up hook (`notifyContext`) and `(*Server).Serve`
- the three probes and the client-over-a-pipe tests

brave-search and web-fetch are siblings that move as a set (mcptool's migration policy §2, §7). Both assemble their tool table in `internal/app`; `internal/mcp` holds only the plumbing.

## Decision

Follow mcptool's migration policy (`docs/en/migration.md`, up to v0.1.6). The items that apply here:

1. **Registering the tools (policy §2.1)**:
   - `mcp.Tool` carries `Register` in place of `Handle` (a function given the raw arguments). `mcp.Handler[A]` builds a `Register` that calls `mcptool.Add` over the argument struct `A`; `web_search`, `llm_context`, `answer` and `research` each use it with their own struct.
   - `get_usage` is registered with `AddNoArgs`. Its schema has an empty `properties: {}`; it stays.
   - `closeSchema` stays in `New` (mcptool's registration requires `additionalProperties: false`). The schemas' and the structs' sets of names matched (registration checks this).
   - `(*Server).Serve` gives way to `(*Server).Build`, which returns a `*mcptool.Server`. `New(version, tools…)` and `Tools()` keep their shape.
2. **Handlers and errors (policy §2.2)**: argument errors are `invalid_arguments` already. Only a missing required argument changes.

| Failure | Code today | Code from now | details |
|---|---|---|---|
| `query` (`web_search`, `llm_context`) or `question` (`answer`, `research`) left out or `null` | `invalid_arguments` | `missing_argument` (mcptool) | `argument: <name>` |
| Those blank, too long or too many words; a number out of range; a malformed `country`, `search_lang`, `language` or `freshness`; an unknown `safesearch` | `invalid_arguments` | `invalid_arguments` | `argument: <name>` (none today) |
| An unknown name, a wrong type | `invalid_arguments` | `invalid_arguments` (mcptool) | `argument: <name>` (none today) |
| An argument Brave refused (`VALIDATION`) | `invalid_arguments` | unchanged | unchanged (`upstream_code` and the rest) |
| Brave's failures | `missing_api_key`, `unauthorized`, `plan_not_subscribed`, `rate_limited`, `upstream_error`, `timeout`, `network_error`, `decode_error` | unchanged | unchanged |
| The result cannot be encoded | `internal_error` | `internal_error` (mcptool) | — |
| An unclassified error | `invalid_arguments` | `internal_error` (mcptool) | — |

   - The messages are today's (the engine's checks' messages too). A call with a required argument left out is refused by mcptool, so it is worded mcptool's `missing required argument "…"` (a blank one keeps today's `query is required`). An unknown name or a wrong type is worded mcptool's `unknown argument "…"` / `argument "…" must be …` instead of `json: unknown field "…"` or a sentence naming Go types. An encode failure is worded mcptool's `the result could not be encoded` instead of `encode result: …`.
   - The engine's checks (`brave.Argf`, 19 sites) name the argument they refused in `details.argument`; the message is the check's own. The handler copies no check. The CLI looks only at the message and the code, so neither its exit codes nor its messages change.
   - A `brave.Error` (`Coded`) keeps its code, message and details. Anything else is mcptool's `internal_error`.
   - `get_usage` returns the manual as plain text, as before (`mcptool.Text`).
3. **The response budget**: this repository has none (the size is set by arguments such as `count` and `max_tokens`; ADR-0001). Nothing is out of scope.
4. **Serving (policy §2.3)**: `runMCP` builds the server with `(*Server).Build` and runs it with `serve.Run`. `notifyContext` goes; the signal test uses the `serve.NotifyContext` hook. mcptool's default options (`Workers` 1, `QueueDepth` 256, a log of Warn and above to stderr) are the values used until now (ADR-0002 decision 2). A cancellation abandons the request through the call's ctx, as before (ADR-0002 decision 5). `Serve`'s "refuse a nil input" check goes, since `serve.Run` takes nil as stdin (`runMCP` always passes one).
5. **Tests (policy §5)**:
   - The tool tests sit on `tooltest`. The tests written as request lines stay, on a shim (`serveOverClient`) that turns each line into a call on a `tooltest` client.
   - `tooltest.ProbeMatrix` and `tooltest.SchemaContract` run against the real tool table (no tool returns a path).
   - The engine's tests pin the argument name of all 19 refusals (every mutant that renames one fails).
   - Each failure code has a test at the MCP level. `missing_argument`, `invalid_arguments` (an unknown name, a name in another case, a wrong type, Brave's details passed through) and `internal_error` (an unclassified error, a result that cannot be encoded) are compared whole, message included. That results and error texts arrive on one line with `<`, `>` and `&` kept is compared too.
   - Before and after are compared with `mcpsnap` v0.1.6 (before: v0.2.0, with the key unset; every call it sends is refused while its arguments are read, so nothing reaches Brave). The e2e tests are not run (the real API, billed; policy §5).
6. **Dependency**: add `github.com/nlink-jp/mcptool` v0.1.5 or later (the floor is v0.1.1; ADR-031 §3). `github.com/nlink-jp/mcp` becomes v0.4.0 (mcptool requires it).
7. **Version**: a minor bump (v0.3.0).

## What changes outside (from mcptool's detailed design §5.1)

- A value's JSON is on one line (no indentation). The values are the same.
- `<`, `>` and `&` arrive unescaped: as they are, not as `\u003c`, `\u003e`, `\u0026`. The values are the same. Specifically:
  - result values: the echoed `query` and `question` (which may hold `&`), and the titles, URLs, snippets, answer text, citation text and blind spots Brave and the pages wrote;
  - error texts: Brave's error body (`upstream_detail`); a `network_error` message quoting the request URL (a query string may hold `&`); the checks' messages that quote the caller's value; mcptool's `unknown argument "…"`, which quotes the caller's name; `internal_error` texts (Go error strings).
- Argument errors carry `details.argument`; a missing required argument is `missing_argument`; an unknown or wrong-typed one is worded as in 2 above.
- An unclassified error is `internal_error`, not `invalid_arguments`.
- With several problems in one call, the first one reported may change (unknown → missing → type).
- The manual's (`usage.md`) recovery table is rewritten with the codes above.

These changes are one commit: all of them follow from replacing the shell with mcptool and none can be had apart from the others.

## Defects found (closed by the migration; those fixed in a commit of their own say so)

- A failure that was neither the caller's nor Brave's came back as `invalid_arguments`, telling the caller to fix arguments that were fine. It is `internal_error` (2 above).
- A redirect to another host carried the `X-Subscription-Token` header (net/http forwards a custom header other than `Authorization` and `Cookie` to the host a redirect names; measured in a test). A redirect to another host now drops the key, and one from https to http is refused (the `security(brave)` commit).
- The `mcp` subcommand took a positional argument it does not use and ignored it. It refuses one by name, as the sibling web-fetch does (the `fix(app)` commit).
- The MCP server's diagnostics (a stdin that cannot be read, a malformed request) went to the process's stderr, not to the stderr the `mcp` subcommand was given. `Server.Log` takes the subcommand's stderr (the `fix(mcp)` commit).

## Consequences

- `internal/mcp` keeps only a thin assembly over the tool table (`New`, `Handler`, `Build`, `toolError`) and the manual.
- A defect in the conventions is fixed once in mcptool and arrives when the floor is raised.

## Alternatives considered

| Option | Why not |
|---|---|
| Keep today's shell and call mcptool inside it | The copy stays, and ADR-031 §6's check (no `ToolServer` built outside mcptool) fails |
| Move the tool table into `internal/mcp`, out of `internal/app` | The sibling web-fetch would take another shape. Where the table is assembled (`internal/app`, which holds the configuration and the engine) does not change |
| Name the argument in the handler, ahead of the check | Two copies of one check; fixing one would split the CLI from MCP. The check naming the argument in its error is enough |

## References

- Organization ADR-031, ADR-030, ADR-021 §4
- nlink-jp/mcptool v0.1.6: `docs/en/migration.md`, `docs/en/design.md` §5.1
- ADR-0002, web-fetch's ADR-0005
- Issue nlink-jp/brave-search#2
