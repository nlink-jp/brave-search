// Package mcp is brave-search's stdio MCP server, speaking both eras of the
// protocol through nlink-jp/mcp's server.ToolServer (ADR-0002), exposing
// web_search, llm_context, answer, research and get_usage.
//
// get_usage is canonical: the mcp-tactics skill deliberately documents no
// parameters, so the embedded manual is what an agent reads before its first
// call. Tool errors are structured JSON ({code, message, details}).
//
// notifications/cancelled cancels the call's ctx, which abandons the request
// in flight (for answer and research, its stream). A request Brave has
// already received is billed all the same; whether Brave stops a research run
// it has started is not measured. The server ends at end of
// input, answering every request that arrived, or on SIGINT or SIGTERM.
package mcp
