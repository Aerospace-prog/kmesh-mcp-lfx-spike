# Architecture

The proposal for #1800 places an MCP server between Claude/Cursor/Copilot and
Kmesh infrastructure, with HTTP+SSE transport, authentication, Kubernetes API,
status server, eBPF maps and xDS.

For the first evidence-producing slice:

AI client
  -> MCP tool layer
  -> typed Kmesh adapter
  -> /version, /debug/ready, Kubernetes API

The tool layer should validate inputs and return structured results; Kmesh-specific
transport/error handling should stay in the adapter. This keeps tools thin and
testable, matching #1800's stated goal that each core tool be a small wrapper around
existing APIs.
