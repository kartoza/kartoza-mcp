<!-- SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com> -->
<!-- SPDX-License-Identifier: MIT -->

# Visualising results

`cluster_points` returns GeoJSON. That's a universal pivot — every
mapping toolchain understands it.

## QGIS

1. Save the response to `clusters.geojson`.
2. Drag the file onto the QGIS canvas (or use **Layer :material-arrow-right: Add Layer :material-arrow-right: Add Vector Layer**).
3. Style by `point_count` for a heat-style choropleth, or `radius_meters`
   for an "uncertainty" feel.

## geojson.io

The fastest way to eyeball output. Paste the JSON straight in:

[https://geojson.io](https://geojson.io)

## Leaflet

```html
<div id="map" style="height: 480px"></div>
<script>
  const map = L.map('map').setView([-26.2, 28.0], 6);
  L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png').addTo(map);

  fetch('clusters.geojson')
    .then(r => r.json())
    .then(data => L.geoJSON(data, {
      style: f => ({
        color: '#54A2CC',          // Kartoza Blue
        weight: 2,
        fillColor: '#54A2CC',
        fillOpacity: 0.15,
      }),
      onEachFeature: (f, l) => l.bindPopup(
        `Cluster ${f.properties.cluster_id} — ${f.properties.point_count} points`
      ),
    }).addTo(map));
</script>
```

## Mapbox GL

```js
map.addSource('clusters', { type: 'geojson', data: 'clusters.geojson' });
map.addLayer({
  id: 'clusters-fill',
  type: 'fill',
  source: 'clusters',
  paint: {
    'fill-color': '#54A2CC',
    'fill-opacity': 0.18,
  },
});
map.addLayer({
  id: 'clusters-stroke',
  type: 'line',
  source: 'clusters',
  paint: { 'line-color': '#54A2CC', 'line-width': 2 },
});
```

## Felt

Drop `clusters.geojson` into a Felt map — it'll auto-style and let you share
a link with collaborators.

!!! tip "Brand colours"
    Want a Kartoza-aligned palette? Use **`#54A2CC` (Kartoza Blue)** for
    primary strokes and fills, **`#EEB348` (Kartoza Amber)** to highlight
    flagged clusters, and **`#383939` (Charcoal)** for labels. The full
    token sheet lives at [About :material-arrow-right: Design](../about/design.md).
