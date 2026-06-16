<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# PACKAGES — annotated dependency list

Single source of truth for "what runs inside `kartoza-mcp`, and why".

## Go runtime dependencies

| Package | Purpose | License |
|---------|---------|---------|
| [`github.com/mark3labs/mcp-go`](https://github.com/mark3labs/mcp-go) | MCP protocol implementation: server, transport, JSON-RPC framing. | MIT |
| [`github.com/paulmach/orb`](https://github.com/paulmach/orb) | Geometry primitives (`orb.Point`, `orb.Ring`, …) and GeoJSON marshalling. | MIT |
| `github.com/paulmach/orb/geo` | Geodesic distance helpers (WGS84). | MIT |
| `github.com/paulmach/orb/geojson` | RFC 7946 (un)marshalling of FeatureCollections. | MIT |
| `github.com/paulmach/orb/quadtree` | Spatial index used for `eps`-neighbourhood lookups. | MIT |

## System / linked dependencies

| Package | Purpose | License |
|---------|---------|---------|
| **GEOS** | Computational-geometry engine, linked statically via Nix `pkgsStatic`. Used for future buffer / hull tools. | LGPL-2.1-or-later |
| **musl** | C library used for the static build. | MIT |

## Build & dev-shell dependencies (`flake.nix`)

| Package | Purpose |
|---------|---------|
| `go` | Compiler & test runner (≥ 1.25). |
| `geos` | Header + library for the dev shell. |
| `pkg-config` | Locates GEOS at link time. |
| `staticPkgs.go` | Static Go toolchain for `nix run .#build`. |
| `staticPkgs.geos` | Static GEOS for `nix run .#build`. |
| `staticPkgs.stdenv.cc` | Static C toolchain (musl). |

## Documentation dependencies

| Package | Purpose | License |
|---------|---------|---------|
| `mkdocs-material` | Static-site generator with the Material theme. | MIT |
| `pymdown-extensions` | Admonitions, snippets, superfences, tabbed content. | MIT |
| `mkdocs` | Underlying engine. | BSD-2-Clause |
| Lato | Body & heading typeface (FR-020 in brand pack). | OFL-1.1 |
| JetBrains Mono | Monospace typeface for code blocks. | OFL-1.1 |

## CI dependencies

| GitHub Action | Purpose |
|---------------|---------|
| `actions/checkout@v4` | Source checkout. |
| `actions/setup-go@v5` | Provisions the Go toolchain. |
| `DeterminateSystems/nix-installer-action@v22` | Provisions Nix on Linux runners. |
| `actions/configure-pages@v5` | Configures GitHub Pages target. |
| `actions/upload-pages-artifact@v3` | Uploads built mkdocs site. |
| `actions/deploy-pages@v4` | Deploys to GitHub Pages. |

## Adding a dependency

When you add a runtime dependency:

1. Run `go get <pkg>` inside `nix develop`.
2. Add a row above with **purpose** in plain English.
3. Confirm the license is compatible with MIT.
4. Update `SPECIFICATION.md` if the addition unlocks new capability.

When you add a docs / CI dependency, append a row to the corresponding table.
