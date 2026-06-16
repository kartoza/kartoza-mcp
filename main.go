// SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com>
// SPDX-License-Identifier: MIT
// Developed by Kartoza.com

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sync"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geo"
	"github.com/paulmach/orb/geojson"
	"github.com/paulmach/orb/quadtree"
)

// ClusterConfig holds the parameters for DBSCAN
type ClusterConfig struct {
	Eps    float64 // Maximum distance between two points to be considered as in the same neighborhood (meters)
	MinPts int     // Minimum number of points to form a dense region
}

func main() {
	// Create MCP server
	s := server.NewMCPServer(
		"Spatial Clustering Server",
		"1.0.0",
		server.WithLogging(),
	)

	// Register the cluster tool
	s.AddTool(mcp.NewTool("cluster_points",
		mcp.WithDescription("Clusters GeoJSON points and returns them as circles (polygons)."),
	), clusterHandler)

	// Start the server on stdio
	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func clusterHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := request.Params.Arguments.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("arguments must be a map")
	}

	geoJSONStr, ok := args["geojson"].(string)
	if !ok {
		return nil, fmt.Errorf("missing geojson parameter")
	}

	eps := 1000.0
	if val, ok := args["eps"].(float64); ok {
		eps = val
	}

	minPts := 3
	if val, ok := args["minPts"].(float64); ok {
		minPts = int(val)
	}

	config := ClusterConfig{Eps: eps, MinPts: minPts}

	// Parse GeoJSON
	fc, err := geojson.UnmarshalFeatureCollection([]byte(geoJSONStr))
	if err != nil {
		return nil, fmt.Errorf("failed to parse GeoJSON: %v", err)
	}

	var points []orb.Point
	for _, f := range fc.Features {
		if p, ok := f.Geometry.(orb.Point); ok {
			points = append(points, p)
		}
	}

	if len(points) == 0 {
		return mcp.NewToolResultText("No points found in collection"), nil
	}

	// Perform clustering
	clusters := performDBSCAN(points, config)

	// Convert clusters to circles (Polygons)
	resultFC := geojson.NewFeatureCollection()

	for i, cluster := range clusters {
		if len(cluster) == 0 {
			continue
		}

		// Calculate centroid and bounding radius for the "circle"
		centroid, radius := calculateClusterCircle(cluster)

		// Create a polygon representation of the circle
		circlePoly := createCirclePolygon(centroid, math.Max(radius, eps/2), 32)

		f := geojson.NewFeature(circlePoly)
		f.Properties["cluster_id"] = i
		f.Properties["point_count"] = len(cluster)
		f.Properties["radius_meters"] = radius
		f.Properties["kartoza_credit"] = "Processed by Kartoza.com tools"
		resultFC.Features = append(resultFC.Features, f)
	}

	output, _ := json.Marshal(resultFC)
	return mcp.NewToolResultText(string(output)), nil
}

// performDBSCAN implements a simple DBSCAN using a Quadtree for speed and Go routines for parallelism
func performDBSCAN(points []orb.Point, config ClusterConfig) [][]orb.Point {
	n := len(points)
	visited := make([]bool, n)
	clusters := [][]orb.Point{}

	// Create quadtree for fast neighbor search
	qt := quadtree.New(orb.Bound{Min: orb.Point{-180, -90}, Max: orb.Point{180, 90}})
	for i, p := range points {
		qt.Add(pointWithIndex{Loc: p, Index: i})
	}

	// Pre-calculate neighbors in parallel
	allNeighbors := make([][]int, n)
	var wg sync.WaitGroup
	numWorkers := 8 // Or use runtime.NumCPU()
	workChan := make(chan int, n)

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range workChan {
				allNeighbors[i] = findNeighbors(qt, points[i], config.Eps)
			}
		}()
	}

	for i := 0; i < n; i++ {
		workChan <- i
	}
	close(workChan)
	wg.Wait()

	for i := 0; i < n; i++ {
		if visited[i] {
			continue
		}
		visited[i] = true

		neighbors := allNeighbors[i]
		if len(neighbors) < config.MinPts {
			continue
		}

		// Start new cluster
		cluster := []orb.Point{points[i]}
		expandClusterOptimized(points, &visited, neighbors, &cluster, allNeighbors, config)
		clusters = append(clusters, cluster)
	}

	return clusters
}

func expandClusterOptimized(points []orb.Point, visited *[]bool, neighbors []int, cluster *[]orb.Point, allNeighbors [][]int, config ClusterConfig) {
	for i := 0; i < len(neighbors); i++ {
		idx := neighbors[i]
		if !(*visited)[idx] {
			(*visited)[idx] = true
			newNeighbors := allNeighbors[idx]
			if len(newNeighbors) >= config.MinPts {
				neighbors = append(neighbors, newNeighbors...)
			}
		}

		found := false
		for _, p := range *cluster {
			if p == points[idx] {
				found = true
				break
			}
		}
		if !found {
			*cluster = append(*cluster, points[idx])
		}
	}
}

type pointWithIndex struct {
	Loc   orb.Point
	Index int
}

func (p pointWithIndex) Point() orb.Point {
	return p.Loc
}

func findNeighbors(qt *quadtree.Quadtree, p orb.Point, epsMeters float64) []int {
	// Approximation: degrees to meters is roughly 111km per degree at equator
	// We'll use a bounding box first, then filter by geodesic distance
	epsDeg := epsMeters / 111000.0
	bound := orb.Bound{
		Min: orb.Point{p.X() - epsDeg, p.Y() - epsDeg},
		Max: orb.Point{p.X() + epsDeg, p.Y() + epsDeg},
	}

	matches := qt.InBound(nil, bound)
	var neighbors []int
	for _, m := range matches {
		pt := m.(pointWithIndex)
		dist := geo.Distance(p, pt.Loc)
		if dist <= epsMeters {
			neighbors = append(neighbors, pt.Index)
		}
	}
	return neighbors
}

func calculateClusterCircle(cluster []orb.Point) (orb.Point, float64) {
	if len(cluster) == 0 {
		return orb.Point{}, 0
	}

	var sumLat, sumLon float64
	for _, p := range cluster {
		sumLon += p.X()
		sumLat += p.Y()
	}
	centroid := orb.Point{sumLon / float64(len(cluster)), sumLat / float64(len(cluster))}

	maxDist := 0.0
	for _, p := range cluster {
		d := geo.Distance(centroid, p)
		if d > maxDist {
			maxDist = d
		}
	}

	return centroid, maxDist
}

func createCirclePolygon(center orb.Point, radiusMeters float64, segments int) orb.Ring {
	ring := orb.Ring{}
	for i := 0; i < segments; i++ {
		angle := float64(i) * 2 * math.Pi / float64(segments)
		// Use planar approximation for small distances, or geo offsets
		// 1 degree lat = 111111 meters
		// 1 degree lon = 111111 * cos(lat) meters
		latOffset := (radiusMeters * math.Sin(angle)) / 111111.0
		lonOffset := (radiusMeters * math.Cos(angle)) / (111111.0 * math.Cos(center.Y()*math.Pi/180.0))
		ring = append(ring, orb.Point{center.X() + lonOffset, center.Y() + latOffset})
	}
	ring = append(ring, ring[0]) // Close ring
	return ring
}
