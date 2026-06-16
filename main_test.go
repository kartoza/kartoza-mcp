// SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com>
// SPDX-License-Identifier: MIT
// Developed by Kartoza.com

package main

import (
	"testing"

	"github.com/paulmach/orb"
)

func TestPerformDBSCAN(t *testing.T) {
	// Points in two distinct clusters
	points := []orb.Point{
		{0, 0}, {0.001, 0.001}, {0.002, 0.002}, // Cluster 1 (~111m apart)
		{1, 1}, {1.001, 1.001}, {1.002, 1.002}, // Cluster 2
		{10, 10}, // Noise
	}

	config := ClusterConfig{
		Eps:    500.0,
		MinPts: 3,
	}

	clusters := performDBSCAN(points, config)

	if len(clusters) != 2 {
		t.Errorf("Expected 2 clusters, got %d", len(clusters))
	}

	for _, cluster := range clusters {
		if len(cluster) != 3 {
			t.Errorf("Expected cluster size 3, got %d", len(cluster))
		}
	}
}

func TestCalculateClusterCircle(t *testing.T) {
	cluster := []orb.Point{
		{-1, -1},
		{1, 1},
	}

	center, radius := calculateClusterCircle(cluster)

	expectedCenter := orb.Point{0, 0}
	if center != expectedCenter {
		t.Errorf("Expected center %v, got %v", expectedCenter, center)
	}

	// Distance from (0,0) to (1,1) is approx 157249 meters
	if radius < 157000 || radius > 158000 {
		t.Errorf("Radius %f out of expected range", radius)
	}
}

func TestCreateCirclePolygon(t *testing.T) {
	center := orb.Point{0, 0}
	radius := 1000.0
	segments := 32

	ring := createCirclePolygon(center, radius, segments)

	if len(ring) != segments+1 {
		t.Errorf("Expected %d points in ring, got %d", segments+1, len(ring))
	}

	if ring[0] != ring[segments] {
		t.Error("Ring is not closed")
	}
}
