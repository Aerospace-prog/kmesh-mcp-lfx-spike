# Kmesh MCP Server — LFX 2026 Term 3 Technical Spike

Upstream issue: https://github.com/kmesh-net/kmesh/issues/1800

This is a small project-specific proof of concept for the proposed read-only MCP
layer. It models the boundary:

AI client -> MCP tool layer -> Kmesh adapter -> existing Kmesh APIs

It starts with three core tools explicitly named in #1800:
- get_version
- get_daemon_health
- list_daemon_pods

This is a technical spike, not an upstream contribution and not a claim that the
full MCP server is implemented.
