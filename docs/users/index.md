<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# For users

You don't need to write Go to get value from `kartoza-mcp`. If you can ask
Claude a question and paste in some GeoJSON, you're already most of the way
there.

<div class="grid cards" markdown>

-   :material-tools:{ .lg .middle } __Tool reference__

    ---

    Every tool the server exposes, what it accepts, and what it returns.

    [:octicons-arrow-right-24: Tool reference](tools.md)

-   :material-chat-question:{ .lg .middle } __Example prompts__

    ---

    Battle-tested prompts that get the model to use `cluster_points`
    well — and ones to avoid.

    [:octicons-arrow-right-24: Prompts](prompts.md)

-   :material-map:{ .lg .middle } __Visualising results__

    ---

    Drop the resulting GeoJSON into QGIS, geojson.io, Felt, Mapbox or
    Leaflet.

    [:octicons-arrow-right-24: Visualisation](visualisation.md)

-   :material-lifebuoy:{ .lg .middle } __Troubleshooting__

    ---

    What to do when the model can't find the tool, or the output looks
    off.

    [:octicons-arrow-right-24: Troubleshooting](troubleshooting.md)

</div>

## The 30-second pitch

You hand the model a pile of points. The model hands them to
`cluster_points`. The tool returns one polygon per density hotspot. You see
a map.

```mermaid
flowchart LR
    A[GeoJSON points] --> B(cluster_points)
    B --> C[Polygon circles]
    C --> D[Map overlay]
```

That's the whole loop. No notebooks. No clouds. No DBSCAN library to import.
