---
hide:
  - navigation
  - toc
---
<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

<div class="kz-hero" markdown>

<span class="kz-eyebrow">KARTOZA · SPATIAL MCP</span>

# Spatial analytics, native to your LLM

A high-performance Model Context Protocol server that lets Claude, Gemini and
any MCP-aware client run real geospatial analysis on real GeoJSON — no plumbing,
no Python kernel, no cloud account.

<div class="kz-cta" markdown>
[:material-rocket-launch: Get started](getting-started/index.md){ .kz-cta__primary }
[:material-tools: Tool reference](reference/cluster-points.md){ .kz-cta__secondary }
[:simple-github: GitHub](https://github.com/kartoza/kartoza-mcp){ .kz-cta__secondary }
</div>

</div>

## Pick your path

<div class="grid cards kz-audience" markdown>

-   :material-account-tie:{ .lg .middle } __I want to **use** it__

    ---

    Wire the server into Claude Desktop or Gemini CLI, paste in some points,
    and get clusters back as map-ready polygons.

    [:octicons-arrow-right-24: User guide](users/index.md)

-   :material-code-tags:{ .lg .middle } __I want to **extend** it__

    ---

    Add new spatial analytics — buffer, hull, voronoi, nearest neighbour —
    using the same Go + Orb + Quadtree pattern.

    [:octicons-arrow-right-24: Developer guide](developers/index.md)

-   :material-server-network:{ .lg .middle } __I want to **deploy** it__

    ---

    Drop the static binary on any Linux host. Wrap it in a container or a
    systemd unit. No runtime, no shared libraries.

    [:octicons-arrow-right-24: DevOps guide](devops/index.md)

</div>

## What it does

Kartoza Spatial MCP exposes spatial-analysis tools to any Model Context Protocol
client. The first tool, `cluster_points`, runs **DBSCAN** with **Quadtree**
acceleration and parallel neighbour search over GeoJSON FeatureCollections and
returns the clusters as map-ready polygon circles.

```mermaid
sequenceDiagram
    autonumber
    participant U as You (in Claude / Gemini)
    participant C as MCP Client
    participant S as kartoza-mcp (stdio)
    participant Q as Quadtree + DBSCAN
    U->>C: "Cluster these survey points"
    C->>S: tools/call cluster_points { geojson, eps, minPts }
    S->>Q: index + parallel neighbour search
    Q-->>S: cluster assignments
    S-->>C: FeatureCollection of cluster circles
    C-->>U: rendered map overlay
```

## Why use it

<div class="grid cards" markdown>

-   :material-flash:{ .lg .middle } __Fast by design__

    ---

    O(N log N) neighbour search via Quadtree, parallelised with Go routines.
    Cluster thousands of points in milliseconds — entirely in-process.

    [:octicons-arrow-right-24: Architecture](developers/architecture.md)

-   :material-toolbox:{ .lg .middle } __MCP-native__

    ---

    Speaks Model Context Protocol over stdio. Drop into Claude Desktop,
    Gemini CLI, ChatGPT, or anything that speaks MCP `2024-11-05`.

    [:octicons-arrow-right-24: MCP protocol notes](reference/mcp-protocol.md)

-   :material-package-variant-closed:{ .lg .middle } __Single static binary__

    ---

    Static-linked Go binary with `musl` — no `libgeos`, no Python, no Docker
    needed. Ship it. Run it.

    [:octicons-arrow-right-24: Deployment](devops/deployment.md)

-   :material-puzzle:{ .lg .middle } __Built to extend__

    ---

    One handler per analytic. Add buffers, hulls, voronoi, isochrones — the
    Quadtree + Orb stack is ready.

    [:octicons-arrow-right-24: Add a tool](developers/add-a-tool.md)

-   :material-snowflake:{ .lg .middle } __Reproducible Nix shell__

    ---

    `nix develop` provisions Go, GEOS, pkg-config, mkdocs — every contributor
    on the exact same toolchain CI uses.

    [:octicons-arrow-right-24: Project structure](developers/project-structure.md)

-   :material-shield-check:{ .lg .middle } __REUSE-compliant__

    ---

    Every source file carries SPDX headers. Licensing is auditable.
    Kartoza ships software the EU procurement office can sign off on.

    [:octicons-arrow-right-24: License](about/license.md)

</div>

## Quickstart in 60 seconds

```bash
# Clone and enter the reproducible dev shell.
git clone https://github.com/kartoza/kartoza-mcp.git
cd kartoza-mcp
nix develop

# Build the static binary.
nix run .#build

# Smoke-test against a sample GeoJSON.
./spatial-cluster-static < test.json
```

Then point Claude Desktop at it — see [Configure Claude Desktop](getting-started/claude-desktop.md).

<div class="kz-footer-credits" markdown>
Made with 💗 by [Kartoza](https://kartoza.com) &middot;
[Sponsor on GitHub](https://github.com/sponsors/kartoza) &middot;
[Repository](https://github.com/kartoza/kartoza-mcp)
</div>
