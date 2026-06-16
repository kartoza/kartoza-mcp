<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# For developers

`kartoza-mcp` is a small, opinionated Go server. The fastest path to
productive work is:

1. **`nix develop`** — drops you in a shell with the exact toolchain.
2. **`nix run .#test`** — green tests on the first run.
3. **Add a tool** — copy `clusterHandler`, register it from `main`.

<div class="grid cards" markdown>

-   :material-sitemap:{ .lg .middle } __Architecture__

    ---

    How the MCP server, Quadtree, DBSCAN and Orb fit together. Sequence
    diagrams included.

    [:octicons-arrow-right-24: Architecture](architecture.md)

-   :material-plus-thick:{ .lg .middle } __Add a new tool__

    ---

    Step-by-step recipe for adding a new spatial analytic: buffer, hull,
    voronoi, isochrone — whatever your workflow needs.

    [:octicons-arrow-right-24: Add a tool](add-a-tool.md)

-   :material-clipboard-check:{ .lg .middle } __Coding standards__

    ---

    REUSE headers, Kartoza credit, gofmt, errcheck. The non-negotiables.

    [:octicons-arrow-right-24: Standards](standards.md)

-   :material-flask:{ .lg .middle } __Testing__

    ---

    Table-driven Go tests + golden-file JSON fixtures. How to write
    them, how to run them.

    [:octicons-arrow-right-24: Testing](testing.md)

-   :material-folder-tree:{ .lg .middle } __Project structure__

    ---

    Where things live and why.

    [:octicons-arrow-right-24: Project structure](project-structure.md)

-   :material-source-pull:{ .lg .middle } __Contributing__

    ---

    Branching, PR template, review expectations, release cadence.

    [:octicons-arrow-right-24: Contributing](contributing.md)

</div>

## The five-minute mental model

```mermaid
flowchart TB
    subgraph stdio["stdio"]
      C[MCP Client]
    end
    subgraph srv["kartoza-mcp (Go process)"]
      M[main.go<br/>server.NewMCPServer]
      H1[clusterHandler]
      H2[your new handler]
      Q[Quadtree / Orb]
    end
    C <-->|JSON-RPC over stdio| M
    M --> H1
    M --> H2
    H1 --> Q
    H2 --> Q
```

One Go file (`main.go`) wires up the MCP server. Each tool is a Go function
with the signature `func(ctx, mcp.CallToolRequest) (*mcp.CallToolResult,
error)`. That's the whole conceptual surface.

!!! info "Why so little structure?"
    Spatial-analysis tools tend to be small, mostly-stateless functions over
    geometry. We keep the codebase flat on purpose. When a handler outgrows
    `main.go`, lift it into its own `pkg/<tool>` directory — there's no
    rush.
