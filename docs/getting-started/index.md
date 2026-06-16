<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# Getting started

You can be running your first cluster in under five minutes. The path depends
on **how** you plan to use the server.

<div class="grid cards" markdown>

-   :material-download-box:{ .lg .middle } __1. Install__

    ---

    Pick the install path that matches your platform: Nix, `go install`, or
    a prebuilt static binary.

    [:octicons-arrow-right-24: Install](install.md)

-   :material-map-marker-radius:{ .lg .middle } __2. Run your first cluster__

    ---

    Smoke-test the server with a sample GeoJSON FeatureCollection and watch
    DBSCAN do its thing.

    [:octicons-arrow-right-24: First cluster](first-cluster.md)

-   :material-robot-happy:{ .lg .middle } __3. Plug it into your LLM__

    ---

    Configure Claude Desktop (or Gemini CLI) so the server is just another
    tool your model can call.

    [:octicons-arrow-right-24: Configure Claude Desktop](claude-desktop.md)

</div>

## Choose your audience guide

When you've completed the three steps above, jump to the guide that matches
your role:

- **End users** — [User Guide](../users/index.md): writing prompts, rendering
  results on a map, troubleshooting.
- **Developers** — [Developer Guide](../developers/index.md): adding new
  spatial tools, coding standards, testing.
- **DevOps** — [DevOps Guide](../devops/index.md): containerising, running as a
  systemd service, observability, security hardening.

!!! tip "Prefer Nix?"
    Kartoza is a Nix-first shop. The `flake.nix` in the repo provides a
    reproducible dev shell **and** static build targets — `nix run .#build`,
    `nix run .#run`, `nix run .#test`. Everything CI does, you can do
    locally with one command.
