# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.1] - 2026-12-31

### Fixed

- Release archives no longer contain the absolute paths of the machine that built
  them (`go build -trimpath`), and `make verify-release` refuses an
  archive that does.
- Linux archives record `root:root` as the owner of every file. They named the
  account that built them.
- Built with Go 1.27.5, which `go.mod` now requires (it was 1.27.4). The
  published binaries were built with Go 1.27.4, whose standard library has
  GO-2026-7038, GO-2026-7049, GO-2026-7051 and GO-2026-7052.

## [0.3.0] - 2026-11-29

### Changed

- **The MCP tools run on the organization's tool-conventions module,
  nlink-jp/mcptool** (ADR-0003, organization ADR-031): arguments are decoded
  before a tool runs and the server is run by mcptool's `serve.Run`. What a
  client sees:
  - **Argument errors name the argument** in `details.argument`. `query` or
    `question` left out (or `null`) is `missing_argument`, worded `missing
    required argument "…"`; everything else stays `invalid_arguments` — a
    blank or too-long query, a number out of range, a malformed country or
    language, an unknown name (`unknown argument "…"`, in place of `json:
    unknown field "…"`) or a wrong type (`argument "…" must be …`, in place of
    a sentence naming Go types). The local checks' messages are unchanged;
    Brave's own codes and details stay, and an encode failure is worded
    mcptool's `the result could not be encoded`. The CLI's messages and exit
    codes are unchanged.
  - Results are JSON on one line (no indentation), and `<`, `>` and `&` arrive
    unescaped: in result values (the echoed query or question, and the
    titles, URLs, snippets, answers, citations and blind spots Brave and the
    pages wrote) and in error messages (Brave's error body, a request URL,
    those that quote the caller's value or argument name, and the Go error
    text an `internal_error` carries). The values are the same.
  - With several problems in one call, the first one reported may change
    (unknown → missing → type).

### Fixed

- `brave-search mcp` took a positional argument it does not use and
  ignored it. It refuses one by name (`mcp takes no arguments`), as
  web-fetch does.
- The MCP server's diagnostics (a stdin that cannot be read, a malformed
  request) went to the process's stderr, not to the stderr the `mcp`
  subcommand was given. They go to the subcommand's stderr.
- A failure that was neither the caller's nor Brave's came back as
  `invalid_arguments`, telling the caller to fix arguments that were fine. It
  is `internal_error`.

### Security

- **A redirect to another host no longer carries the API key.** net/http
  forwards a custom header such as `X-Subscription-Token` to whatever host a
  redirect names (it strips only `Authorization` and `Cookie`), so an answer
  redirecting elsewhere would have sent the key there. A redirect to another
  host now drops the key, and one from https to http is refused; a redirect
  within the API's own host works as before. This covers the CLI and the MCP
  server alike, and the research client with its own deadline.

## [0.2.0] - 2026-11-28

### Added

- **The MCP server speaks both eras of the protocol** (ADR-0002): the
  2026-07-28 revision, whose clients probe with `server/discover`, as well as
  the earlier `initialize` handshake (2025-11-25, 2025-06-18, 2024-11-05). The
  protocol layer is now the organization's shared module nlink-jp/mcp
  (organization ADR-030); the tools, their arguments and their results are
  unchanged.

### Changed

- An unknown tool is now refused by the protocol (-32602) rather than returned
  as an `invalid_arguments` tool result naming the tool.
- Protocol details now follow the module:
  - `tools/list`, `tools/call` and unknown methods before `initialize` are
    refused with -32602 (an unknown method was -32601);
  - `arguments` that is not an object is refused with -32602;
  - a request with `"id":null` gets -32600 (a `tools/call` with a null id was
    taken for a notification and not answered, and `initialize`, `ping` and
    `tools/list` were answered with a null id), and so does one without
    `"jsonrpc":"2.0"`;
  - a batch gets -32600 (it was a parse error); a parse error is answered
    "parse error" without the decoder's detail;
  - a line over 16 MiB gets -32600 and reading goes on (it ended the server
    with an error);
  - a panic in a tool is answered -32603 and the server goes on (it crashed);
  - up to 256 calls wait behind a running one; more are refused with -32603
    "server busy";
  - `notifications/cancelled` now cancels the call.
    A cancelled call abandons its request (for answer and research, its
    stream); a request Brave already received is billed all the same, and
    whether Brave stops a research run it has started is not measured.

  Requests piped in are still all answered before the server exits at end of
  input.
- `make vuln` — and so `make package` — scans every platform in `PLATFORMS`,
  with the environment `build-all` builds each with. It scanned the host's
  build alone, so an advisory in a Linux- or Windows-only package could not
  stop a release.

### Fixed

- An argument spelt in another case (`{"Query": ...}`) was accepted as the declared one; it is now refused by name, for every tool.
- `get_usage` accepted any argument: it was answered before the argument check. It now refuses an undeclared argument by name, as every other tool does (organization ADR-021 §4).
- SIGINT or SIGTERM ended the MCP server by killing the process; a signal now ends it through its context, so its cleanup runs.
- A result the server could not encode was reported as the caller's argument error; it is now `internal_error`.

## [0.1.2] - 2026-11-14

### Security

- **Rebuilt with Go 1.27.4, which `go.mod` now requires** (it was `go 1.25.0`).
  No code of the tool changed. v0.1.1 was built with Go 1.27.1; `govulncheck
  -mode binary` finds 10 standard-library advisories in its darwin-arm64
  binary, in `crypto/tls`, `crypto/x509`, `net/http` and `net/textproto`:
  GO-2026-6603, GO-2026-6605, GO-2026-6607, GO-2026-6608, GO-2026-6610,
  GO-2026-6611, GO-2026-6613, GO-2026-6617, GO-2026-6809, GO-2026-6859. All are
  fixed by Go 1.27.4. Binary mode shows that an affected function is linked
  into the binary, not that the tool calls it; each advisory is described at
  `https://pkg.go.dev/vuln/<ID>`.

### Changed

- `make package` runs `govulncheck ./...` first (`make vuln`) and stops on a
  finding, so a release cannot be built past one.

### Fixed

- **`make verify-release` now fails closed.** Its last block chained unzip, the
  packaged binary's `--version` and `spctl` with `&&` and ended the whole chain
  in `|| true`, so a zip that did not unpack or a binary that did not run exited
  0 and the upload proceeded. Each step is now judged on its own, the packaged
  binary's `--version` must contain the tag being released, and only the
  informational `spctl` line may be ignored. Matches the org template
  (CONVENTIONS.md §Code Signing → Verifying a release).
- **The Linux archives no longer carry macOS file metadata.** macOS `tar` wrote
  each bundled file's extended attributes (`com.apple.provenance`, and a Dropbox
  attribute where the tree is synced) into the `.tar.gz` twice: as AppleDouble
  `._` members, which GNU tar extracts as stray `._<name>` files beside the real
  ones, and as `LIBARCHIVE.xattr.*` / `SCHILY.xattr.*` pax headers, which it
  reports as unknown keywords. `make package` now archives with
  `COPYFILE_DISABLE=1 tar --no-xattrs`; each setting stops one of the two.
  Archives already published still carry them; the files themselves are
  unaffected.

### Internal

- `make verify-release` also judges each Linux archive: no AppleDouble or other
  macOS metadata members — listed with `--options 'tar:!mac-ext'`, because a
  plain macOS listing folds `._` members away — no extended attributes as pax
  headers, and exactly the canonical binary, `README.md` and `LICENSE`, compared
  in the C locale.
- The Linux-archive check in `make verify-release` reads each archive's pax
  headers with Python's `tarfile` instead of grepping the decompressed stream,
  which also matched file text that names the keywords (a bundled CHANGELOG,
  for one).

## [0.1.1] - 2026-09-21

### Fixed

- Every MCP tool schema now sets `additionalProperties: false`, as
  organization ADR-021 §10 requires. A validating client refuses a mistyped
  argument instead of forwarding it; `mcp.DecodeArgs` already decoded
  strictly, so the two halves of the contract now agree. Applied inside
  `mcp.New`, the one place every tool passes through, so a tool added later
  cannot omit it.

### Added

- `TestEveryToolSchemaIsClosed` and `TestClosedSchemaSurvivesTheWire` — the
  arch assertion over the real five-tool set, checked both on the Go value
  and in the `tools/list` JSON a client actually validates against.
- `TestUnknownArgumentIsRejected` — proves the strictness is real and not
  merely declared: a misspelled `count` comes back as an error naming the
  field, rather than silently falling back to the configured default.

## [0.1.0] - 2026-09-12

### Added

- Research's `<answer>` body is a JSON object and is unwrapped; unknown keys
  of it are kept in `answer_extra`, and `tags_seen` records what the stream
  carried (in JSON results: CLI `--json` and MCP).
- Live measurements (2026-09-12) folded in: Brave's error code is read before
  the HTTP status (a bad key is a 422 `SUBSCRIPTION_TOKEN_INVALID`); a
  0-limit rate window is uncapped, not exhausted; a stream without `[DONE]`
  is an incomplete answer; citations proved unreliable for non-English
  replies, so a non-English answer without citations carries a `note`.
- `--` ends flag parsing so a query word starting with `-` (the exclusion
  operator) can be passed; `-h` on a subcommand prints usage and exits 0;
  `research --timeout` overrides the derived deadline; the 400-character /
  50-word limit applies to web and context only.
- `auth check`: per-plan key standing (valid / rejected / not subscribed /
  absent / unreachable) via unbilled invalid-request probes, plus the config
  file actually read and the paths searched.
- Live e2e suite (`make e2e`, `e2e` build tag) that measures the open
  questions and skips cleanly without a key; `scripts/e2e.sh` for the built
  binary's exit codes, stdout/stderr split and MCP stdio session.
- `answer` / `answer` and `research` / `research`: Brave Answers, always
  streamed and assembled into one result — answer text, citations, Brave's
  declared blind spots (research), and `meta` with Brave's own cost report
  (searches, tokens, USD). research defaults are tighter than the API's;
  its progress is printed to stderr while it runs; its HTTP deadline derives
  from `max_seconds`.
- `[api] answers_api_key` / `BRAVE_SEARCH_ANSWERS_API_KEY`: Brave issues one
  key per plan, so the Answers endpoint has its own required key and the
  Search key is never sent to it.
- `web` / `web_search`: Brave Web Search with count, offset, country,
  search language, freshness, safesearch and extra snippets; compact result
  shape with `--full` pass-through on the CLI; every result carries `meta`
  with the estimated cost and the rate budget left.
- `context` / `llm_context`: Brave LLM Context with token and URL budgets,
  source metadata folded into each chunk.
- Local validation of every documented range before a request is spent;
  structured errors (`invalid_arguments`, `missing_api_key`, `unauthorized`,
  `plan_not_subscribed`, `rate_limited` with reset seconds, `upstream_error`,
  `timeout`, `network_error`, `decode_error`).
- Scaffold: config resolution (sectioned TOML under `[api]` / `[search]` /
  `[context]` / `[answers]`, `BRAVE_SEARCH_*` environment variables, strict
  keys, local range validation), the CLI shell with the version and help
  contracts, and the stdio MCP server skeleton exposing `get_usage`.
