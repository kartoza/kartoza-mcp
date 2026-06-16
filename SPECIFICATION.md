<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# Kartoza Spatial MCP — Specification

## 1. Overview

`kartoza-mcp` is a high-performance Go-based Model Context Protocol (MCP)
server that exposes spatial-analytics tools to LLM clients. The first tool
exposed is `cluster_points`, which performs DBSCAN clustering on a GeoJSON
FeatureCollection of points and returns map-ready polygon circles per cluster.

The design is opinionated: stdio-only transport, statically-linked binary, Nix
toolchain, REUSE-compliant source tree.

## 2. Audiences & user stories

### 2.1 End users (LLM operators)

> **U1.** As an analyst, I want to ask Claude to cluster a GeoJSON point
> collection so that I can see density hotspots without writing code.

> **U2.** As an analyst, I want the model to pick reasonable DBSCAN parameters
> for me when I describe the use case in natural language.

> **U3.** As an analyst, I want the output GeoJSON to drop directly into QGIS,
> Felt, geojson.io, Leaflet or Mapbox without conversion.

### 2.2 Developers

> **D1.** As a developer, I want to add a new spatial tool by writing a single
> handler function and registering it from `main`.

> **D2.** As a developer, I want a reproducible toolchain so the test suite that
> passes on my laptop also passes in CI.

> **D3.** As a developer, I want all source files to carry SPDX headers and
> Kartoza credit so licensing is auditable.

### 2.3 DevOps

> **O1.** As a DevOps engineer, I want a single static binary so I can drop it
> on any Linux host with no shared-library dependencies.

> **O2.** As a DevOps engineer, I want a `FROM scratch` container image so my
> attack surface is minimal.

> **O3.** As a DevOps engineer, I want logs on stderr and MCP frames on stdout
> so I can wire either into my logging stack without disturbing the other.

## 3. Functional requirements

### 3.1 Spatial clustering — `cluster_points`

| ID    | Requirement |
|-------|-------------|
| FR-01 | Implement DBSCAN over GeoJSON `Point` features. |
| FR-02 | Accept a GeoJSON `FeatureCollection` as a JSON string in the `geojson` parameter. |
| FR-03 | Accept an `eps` parameter in metres, default `1000`. |
| FR-04 | Accept a `minPts` integer parameter, default `3`. |
| FR-05 | Use a Quadtree for O(N log N) neighbour search. |
| FR-06 | Parallelise neighbour pre-computation across goroutines. |
| FR-07 | Return a GeoJSON `FeatureCollection` of `Polygon` features. |
| FR-08 | Each polygon is a 32-vertex regular polygon approximating the cluster bounding circle. |
| FR-09 | Each feature carries `cluster_id`, `point_count`, `radius_meters`, `kartoza_credit`. |
| FR-10 | Silently drop points that don't belong to any cluster (noise). |

### 3.2 MCP interface

| ID    | Requirement |
|-------|-------------|
| FR-11 | Speak Model Context Protocol version `2024-11-05`. |
| FR-12 | Transport over stdio (stdin/stdout). |
| FR-13 | Log human-readable diagnostics on stderr. |
| FR-14 | Expose tool metadata via `tools/list`. |
| FR-15 | Validate input parameters before dispatch; return JSON-RPC errors on failure. |

### 3.3 Build & tooling

| ID    | Requirement |
|-------|-------------|
| FR-20 | Provide `flake.nix` with a `default` dev shell. |
| FR-21 | Provide `nix run .#build` producing a static binary. |
| FR-22 | Provide `nix run .#run`, `nix run .#test`, `nix run .#clean`, `nix run .#format`. |
| FR-23 | Provide `nix run .#build-all` for cross-platform binaries. |
| FR-24 | Static link via `pkgsStatic` with `musl`. |

### 3.4 Documentation

| ID    | Requirement |
|-------|-------------|
| FR-30 | Maintain a brand-aligned mkdocs-material site under `docs/`. |
| FR-31 | Publish to GitHub Pages on every push to `main` via the `Docs` workflow. |
| FR-32 | Organise navigation around three audiences: users, developers, DevOps. |
| FR-33 | Mirror the Kartoza Brand Pack v1.0.1 palette and motif. |
| FR-34 | Maintain authoritative `SPECIFICATION.md`, `PACKAGES.md`, `README.md`. |

## 4. Non-functional requirements

| ID     | Requirement |
|--------|-------------|
| NFR-01 | Cluster 10 000 points in ≤ 100 ms on a modern laptop. |
| NFR-02 | Binary size ≤ 20 MB. |
| NFR-03 | Container image size ≤ 15 MB. |
| NFR-04 | Zero shared-library dependencies in the static build. |
| NFR-05 | Every source file carries SPDX headers (REUSE 3.0). |
| NFR-06 | Test coverage of `main.go` ≥ 80 %. |
| NFR-07 | All builds reproducible via Nix flake. |

## 5. Architecture

See [Developers :material-arrow-right: Architecture](docs/developers/architecture.md) for diagrams.

- **Language:** Go 1.25+.
- **MCP library:** `github.com/mark3labs/mcp-go`.
- **Spatial:** `github.com/paulmach/orb` (geojson, geo, quadtree).
- **Geometry:** GEOS, statically linked via `pkgsStatic`.
- **Build:** Nix flake with `musl` static toolchain.
- **Docs:** MkDocs Material with the Kartoza brand pack.
- **CI:** GitHub Actions — Go test/lint + mkdocs publish.

## 6. Testing requirements

- Table-driven Go tests in `main_test.go`.
- Golden-file fixtures for canonical IO.
- Pre-commit hooks for `gofmt`, `govet`, `errcheck`, `markdownlint`, `reuse`, spell-check.
- CI runs the same suite as pre-commit on every PR.

## 7. Documentation requirements

- README oriented to value proposition + audience-aware quick links.
- mkdocs site with audience-first navigation (Users / Developers / DevOps).
- Reference section with byte-level contract for every tool.
- About section with specification mirror, design notes, sponsors, license.
- Every Markdown page carries SPDX headers.

## 8. Versioning

- Semantic versioning (semver).
- Per-commit bumps: PATCH for fixes, MINOR for new tools, MAJOR for breaking
  wire changes.
- API path versioning when HTTP/Websocket bridges are introduced (`/api/v1/`).

## 9. Out of scope

- Map rendering, tile serving.
- Raster analysis.
- Network routing (isochrones may arrive but as a separate tool).
- HTTP listener — bridges live in a sibling repo.

## 10. Brand commitments

- Every payload carries `properties.kartoza_credit = "Processed by Kartoza.com tools"`.
- Every page footer carries *"Made with 💗 by Kartoza · Donate · GitHub"*.
- Brand assets are versioned curated copies under `docs/assets/brand/` — never
  the full brand pack tarball.
