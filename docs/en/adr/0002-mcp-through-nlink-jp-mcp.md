# ADR-0002: The MCP protocol layer becomes nlink-jp/mcp — both eras

| Field | Value |
|-------|-------|
| Status | **Accepted** (2026-11-28) |
| Date | 2026-11-28 |
| Binds | brave-search |
| Decision makers | nlink-jp maintainers |
| Triggered by | Organization ADR-030 (every MCP implementation speaks both eras and takes its protocol layer only from nlink-jp/mcp); issue nlink-jp/brave-search#1 |

## Context

`internal/mcp/server.go` was a hand-written stdio MCP server speaking the legacy era only (the `initialize`
handshake), so a modern-only client of the 2026-07-28 revision could not reach it. brave-search is a member of family B
(the `mcp.New(version, tools…)` shape it shares with its twin; nlink-jp/mcp's server-migration §1), whose reference
implementation is shodan-lookup (its ADR-0001). The re-measured peers of 2026-11-27 are in asn-lookup's ADR-0001:
Claude Code 2.1.311, gem-agent and lagent are all dual-era.

## Decision

> Decisions 1 (`Serve` keeps its shape), 2 (`Workers`, `QueueDepth`, the logger), 3 (`decodeArgs`'s strict decoding and the isError text) and 6 (a ctx cancelled by the signals passed to `Serve`) are superseded by ADR-0003: the server runs through `(*Server).Build` and mcptool's `serve.Run` (which takes the signals too), mcptool decodes the arguments, an argument error names the argument in `details.argument`, and a missing required one is `missing_argument` (Brave's failure codes stay). The options are mcptool's defaults, with the same values.

Follow the common policy (nlink-jp/mcp's `docs/en/server-migration.md`, v0.3.0) as shodan-lookup does:

1. **The shape seen from outside stays (policy §2).** `New(version, tools…)`, `Tools()` and `Serve(ctx, stdin, stdout)` keep their shape. Inside
   `Serve` is a `server.ToolServer`: the tools are registered in `Tools()` order (get_usage last) and each handler calls
   `callTool(ctx, name, args)`. The hand-written read/write loop, handshake and `rpcError` go.
2. **Options (policy §2)**: `Workers` 1, `QueueDepth` 256, a `slog` to stderr (Warn and above). Name, version and
   instructions as today.
3. **Tool failures (policy §3)**: strict decoding through `decodeArgs` and the isError texts stay; argument names are
   now matched exactly.
4. **Behaviour that changes (policy §4)**:
   - An unknown tool is -32602 instead of an isError `invalid_arguments` naming the tool.
   - `tools/*` and unknown methods before initialize are -32602 (an unknown method was -32601), and so are
     `arguments` that is not an object.
   - A request with `"id":null` gets -32600 (a `tools/call` with a null id was taken for a notification and not
     answered, and `initialize`, `ping` and `tools/list` were answered with a null id); so does a request without
     `"jsonrpc"`.
   - A batch gets -32600 (it was a parse error); a parse error is answered "parse error" without the decoder's detail. A line over 16 MiB gets -32600 and reading goes on (it ended the
     server with an error).
   - A panic in a tool is answered -32603 and the server goes on (it crashed); up to 256 calls wait, more get -32603 "server busy".
   - The version moves from a fixed 2024-11-05 to legacy negotiation and the modern era.
5. **Cancellation (policy §5)**: `notifications/cancelled` now cancels the call's ctx. A cancelled call abandons its request (for answer and research, its stream); a request Brave already received is billed all the same, and whether Brave stops a research run it has started is not measured.
6. **Signals (policy §2)**: the `mcp` subcommand passes `Serve` a ctx cancelled by SIGINT and SIGTERM.
7. **Dependency and version**: `github.com/nlink-jp/mcp` is added; minor (v0.2.0).

## Defects found (each fixed in its own fix commit)

- An argument spelt in another case (`{"Query": ...}`) was accepted as the declared one; it is now refused by name, for every tool.
- `get_usage` accepted any argument: it was answered before the argument check. It now refuses an undeclared argument by name, as every other tool does (organization ADR-021 §4).
- SIGINT or SIGTERM ended the MCP server by killing the process; a signal now ends it through its context, so its cleanup runs.
- A result the server could not encode was reported as the caller's argument error; it is now `internal_error`.

## Consequences

- Modern-only clients reach it too; legacy clients are answered as before.
- Protocol-layer updates arrive through the module.
- Tests replay their requests through the module's `client`; tests of protocol details went (the module tests them);
  a test against the three probe clients was added.

## Alternatives considered

| Alternative | Why not |
|---|---|
| Add `server/discover` to the hand-written layer | Leaves the copy of the handshake that ADR-030 §6 forbids |
| Keep `QueueDepth` at the default 16 | The 17th call sent side by side would be refused as "server busy"; before the move it waited |

## References

- Organization ADR-030, ADR-025, ADR-021 §4
- nlink-jp/mcp v0.3.0: `docs/en/server-migration.md`
- shodan-lookup ADR-0001 (family B's reference); asn-lookup ADR-0001 (the re-measured peers)
- Issue nlink-jp/brave-search#1
