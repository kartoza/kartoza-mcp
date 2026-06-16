/**
 * Spatial Cluster Lab
 * Developed by Kartoza.com
 */

document.addEventListener('DOMContentLoaded', () => {
    initApp();
});

let map;
let markerLayer;
let clusterLayer;
let currentGeoJSON = null;

function initApp() {
    initMap();
    initControls();
    initDragAndDrop();
}

function initMap() {
    // Start with a global view
    map = L.map('map', {
        zoomControl: false,
        attributionControl: false
    }).setView([0, 0], 2);

    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png').addTo(map);

    L.control.zoom({
        position: 'bottomright'
    }).addTo(map);

    markerLayer = L.featureGroup().addTo(map);
    clusterLayer = L.featureGroup().addTo(map);
}

function initControls() {
    const epsSlider = document.getElementById('eps-slider');
    const epsValue = document.getElementById('eps-value');
    const minPtsSlider = document.getElementById('min-pts-slider');
    const minPtsValue = document.getElementById('min-pts-value');
    const reClusterBtn = document.getElementById('re-cluster-btn');

    epsSlider.addEventListener('input', () => {
        epsValue.textContent = epsSlider.value;
    });

    minPtsSlider.addEventListener('input', () => {
        minPtsValue.textContent = minPtsSlider.value;
    });

    reClusterBtn.addEventListener('click', () => {
        if (currentGeoJSON) {
            processClustering(currentGeoJSON);
        } else {
            showStatus('Please upload a GeoJSON file first', 'warning');
        }
    });

    // File input click handler
    const dropZone = document.getElementById('drop-zone');
    const fileInput = document.getElementById('file-input');

    dropZone.addEventListener('click', () => fileInput.click());
    fileInput.addEventListener('change', (e) => {
        const file = e.target.files[0];
        if (file) handleFile(file);
    });
}

function initDragAndDrop() {
    const dropZone = document.getElementById('drop-zone');

    ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
        dropZone.addEventListener(eventName, preventDefaults, false);
    });

    function preventDefaults(e) {
        e.preventDefault();
        e.stopPropagation();
    }

    ['dragenter', 'dragover'].forEach(eventName => {
        dropZone.addEventListener(eventName, () => dropZone.classList.add('dragover'), false);
    });

    ['dragleave', 'drop'].forEach(eventName => {
        dropZone.addEventListener(eventName, () => dropZone.classList.remove('dragover'), false);
    });

    dropZone.addEventListener('drop', (e) => {
        const dt = e.dataTransfer;
        const file = dt.files[0];
        if (file) handleFile(file);
    });
}

function handleFile(file) {
    if (!file.name.endsWith('.geojson') && !file.name.endsWith('.json')) {
        showStatus('Invalid file type. Please upload GeoJSON.', 'error');
        return;
    }

    const reader = new FileReader();
    reader.onload = (e) => {
        try {
            const data = JSON.parse(e.target.result);
            currentGeoJSON = data;
            showStatus('File loaded successfully', 'success');
            processClustering(data);
        } catch (err) {
            showStatus('Failed to parse GeoJSON: ' + err.message, 'error');
        }
    };
    reader.readAsText(file);
}

function processClustering(geojson) {
    // Extract points
    const points = [];
    if (geojson.type === 'FeatureCollection') {
        geojson.features.forEach(f => {
            if (f.geometry && f.geometry.type === 'Point') {
                points.push({
                    lat: f.geometry.coordinates[1],
                    lng: f.geometry.coordinates[0],
                    properties: f.properties
                });
            }
        });
    }

    if (points.length === 0) {
        showStatus('No points found in GeoJSON', 'warning');
        return;
    }

    updateStats(points.length, 0);
    renderPoints(points);

    // In a real production app, we would call the Go MCP server via a bridge.
    // Here we implement a simplified DBSCAN for demonstration and UX speed.
    const eps = parseFloat(document.getElementById('eps-slider').value);
    const minPts = parseInt(document.getElementById('min-pts-slider').value);

    showStatus('Clustering ' + points.length + ' points...', 'info');

    // Simulate clustering delay
    setTimeout(() => {
        const clusters = dummyClustering(points, eps, minPts);
        renderClusters(clusters, eps);
        updateStats(points.length, clusters.length);
        showStatus('Clusters updated', 'success');

        // Fit map to points
        if (markerLayer.getLayers().length > 0) {
            map.fitBounds(markerLayer.getBounds(), { padding: [20, 20] });
        }
    }, 100);
}

function renderPoints(points) {
    markerLayer.clearLayers();
    points.forEach(p => {
        L.circleMarker([p.lat, p.lng], {
            radius: 3,
            fillColor: '#4cc9f0',
            color: '#fff',
            weight: 1,
            opacity: 1,
            fillOpacity: 0.8
        }).addTo(markerLayer);
    });
}

function renderClusters(clusters, eps) {
    clusterLayer.clearLayers();
    clusters.forEach((cluster, i) => {
        if (cluster.length < 1) return;

        // Calculate centroid
        let sumLat = 0, sumLng = 0;
        cluster.forEach(p => {
            sumLat += p.lat;
            sumLng += p.lng;
        });
        const centroid = [sumLat / cluster.length, sumLng / cluster.length];

        // Find max distance for radius
        let maxDist = 0;
        cluster.forEach(p => {
            const d = map.distance(centroid, [p.lat, p.lng]);
            if (d > maxDist) maxDist = d;
        });

        // Use epsilon if maxDist is too small
        const radius = Math.max(maxDist, eps / 2);

        L.circle(centroid, {
            radius: radius,
            color: '#f72585',
            weight: 2,
            opacity: 0.8,
            fillColor: '#f72585',
            fillOpacity: 0.15,
            dashArray: '5, 5'
        }).addTo(clusterLayer)
            .bindPopup(`<b>Cluster ${i + 1}</b><br>Points: ${cluster.length}<br>Radius: ${Math.round(radius)}m`);
    });
}

// Simple DBSCAN-like implementation for frontend demo
function dummyClustering(points, eps, minPts) {
    const visited = new Set();
    const clusters = [];

    for (let i = 0; i < points.length; i++) {
        if (visited.has(i)) continue;

        const neighbors = findNeighbors(i, points, eps);
        if (neighbors.length >= minPts) {
            const cluster = [];
            expandCluster(i, neighbors, cluster, visited, points, eps, minPts);
            clusters.push(cluster);
        }
    }

    return clusters;
}

function findNeighbors(index, points, eps) {
    const neighbors = [];
    const p1 = points[index];
    for (let i = 0; i < points.length; i++) {
        const p2 = points[i];
        // simple distance approximation or use map.distance
        const d = map.distance([p1.lat, p1.lng], [p2.lat, p2.lng]);
        if (d <= eps) neighbors.push(i);
    }
    return neighbors;
}

function expandCluster(index, neighbors, cluster, visited, points, eps, minPts) {
    cluster.push(points[index]);
    visited.add(index);

    let i = 0;
    while (i < neighbors.length) {
        const nextIdx = neighbors[i];
        if (!visited.has(nextIdx)) {
            visited.add(nextIdx);
            const nextNeighbors = findNeighbors(nextIdx, points, eps);
            if (nextNeighbors.length >= minPts) {
                neighbors.push(...nextNeighbors);
            }
            cluster.push(points[nextIdx]);
        }
        i++;
    }
}

function updateStats(pts, cls) {
    document.getElementById('stat-points').textContent = pts;
    document.getElementById('stat-clusters').textContent = cls;
}

function showStatus(msg, type) {
    const el = document.getElementById('status-msg');
    el.textContent = msg;
    el.style.opacity = 1;

    const colors = {
        'success': '#4cc9f0',
        'error': '#f72585',
        'warning': '#ff9f1c',
        'info': '#e0e6ed'
    };

    el.style.borderColor = colors[type] || '#fff';
    el.style.color = colors[type] || '#fff';
}
