<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

<p align="center">
  <img src="docs/assets/brand/kartoza-logo-horizontal-color.png" alt="Kartoza" width="320" />
</p>

<h1 align="center">Kartoza Spatial MCP</h1>

<p align="center">
  <strong>Spatial analytics, native to your LLM.</strong><br/>
  A high-performance Model Context Protocol server that puts real
  geospatial analysis in reach of Claude, Gemini and every other
  MCP-aware client.
</p>

<p align="center">
  <a href="https://github.com/kartoza/kartoza-mcp/actions"><img alt="CI" src="https://github.com/kartoza/kartoza-mcp/actions/workflows/go.yml/badge.svg"/></a>
  <a href="https://kartoza.github.io/kartoza-mcp/"><img alt="Docs" src="https://github.com/kartoza/kartoza-mcp/actions/workflows/docs.yml/badge.svg"/></a>
  <a href="https://github.com/kartoza/kartoza-mcp/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/kartoza/kartoza-mcp"/></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-blue.svg"/></a>
  <a href="https://github.com/sponsors/kartoza"><img alt="Sponsor" src="https://img.shields.io/badge/sponsor-%E2%9D%A4-EEB348"/></a>
</p>

---

> **TL;DR** — One static Go binary. Speaks MCP over stdio. Runs DBSCAN
> with a Quadtree on GeoJSON points and returns the clusters as
> map-ready polygon circles. Drop it into Claude Desktop or Gemini CLI
> and you're done.

## Why you might want this

| If you're a… | …this is for you because |
|--------------|--------------------------|
| **User**     | You want your LLM to actually *do* spatial analytics, not write Python that maybe runs somewhere. |
| **Developer** | You want a tiny, well-shaped place to add buffers, hulls, voronoi, isochrones — without re-doing MCP plumbing. |
| **DevOps**    | You want a single static binary that you can package, sandbox, observe and forget. |

📖 **Full documentation:** [kartoza.github.io/kartoza-mcp](https://kartoza.github.io/kartoza-mcp/)

## Quickstart

```bash
git clone https://github.com/kartoza/kartoza-mcp.git
cd kartoza-mcp
nix develop          # reproducible toolchain
nix run .#build      # build the static binary
nix run .#test       # green suite on first run

./spatial-cluster-static < test.json   # smoke test
```

Then wire it into Claude Desktop:

```json
{
  "mcpServers": {
    "kartoza-mcp": {
      "command": "nix",
      "args": ["run", "github:kartoza/kartoza-mcp#run"]
    }
  }
}
```

Restart Claude Desktop. Ask: *"What MCP tools do you have available?"* —
you should see `cluster_points`.

## Features

- **DBSCAN clustering** with **Quadtree** acceleration — `O(N log N)`
  neighbour search.
- **Parallel** neighbour pre-pass via goroutines.
- **Static binary** built with `musl` — drop on any Linux box, no
  shared libraries.
- **MCP-compliant** with protocol version `2024-11-05`.
- **REUSE / SPDX**-compliant. Every file headered. CI keeps it honest.
- **Brand-aligned** mkdocs site under the Kartoza palette and motif.

## Project shape

```text
kartoza-mcp/
├── main.go               # MCP server + cluster_points handler
├── main_test.go
├── flake.nix             # Reproducible dev shell + apps
├── docs/                 # mkdocs site (published to gh-pages)
├── mkdocs.yml
├── SPECIFICATION.md      # Authoritative product spec
├── PACKAGES.md           # Annotated dependency list
├── AGENT.md              # Brief for AI assistants
└── README.md
```

## Roadmap

The first tool is `cluster_points`. Next on the bench:

- `convex_hull` — smallest enclosing polygon.
- `buffer` — fixed-distance buffers around features.
- `voronoi` — Voronoi diagram from a point cloud.
- `nearest_neighbour` — k-NN with optional weight functions.

Open an issue if you'd like one of those (or something different)
prioritised.

## Documentation

The mkdocs site at
[**kartoza.github.io/kartoza-mcp**](https://kartoza.github.io/kartoza-mcp/) is
organised around three audiences:

- 🧭 [**Getting Started**](https://kartoza.github.io/kartoza-mcp/getting-started/) — install, first cluster, Claude Desktop config.
- 👤 [**For Users**](https://kartoza.github.io/kartoza-mcp/users/) — tool reference, example prompts, visualisation, troubleshooting.
- 💻 [**For Developers**](https://kartoza.github.io/kartoza-mcp/developers/) — architecture, adding a tool, coding standards, testing.
- 🛠 [**For DevOps**](https://kartoza.github.io/kartoza-mcp/devops/) — deployment, containers, systemd, observability, security.
- 📚 [**Reference**](https://kartoza.github.io/kartoza-mcp/reference/) — MCP protocol, schema, edge cases.

## Sponsor this work

Open source is sustained by people who choose to fund it. If
`kartoza-mcp` saves you time or sells you a contract, consider
[sponsoring on GitHub](https://github.com/sponsors/kartoza) or
[hiring Kartoza](https://kartoza.com) for bespoke work.

## License

[MIT](LICENSE) — REUSE-compliant. Every source file carries SPDX
headers. See [docs/about/license](https://kartoza.github.io/kartoza-mcp/about/license/) for the third-party bill of materials.

---

<p align="center">
  Made with 💗 by <a href="https://kartoza.com"><strong>Kartoza</strong></a> &middot;
  <a href="https://github.com/sponsors/kartoza">Donate</a> &middot;
  <a href="https://github.com/kartoza/kartoza-mcp">GitHub</a>
</p>
