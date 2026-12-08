package native

import (
	"math"
	"testing"
)

// TestEarth: known distances and bearings.
func TestEarth(t *testing.T) {
	near := func(got, want, tol float64) bool { return math.Abs(got-want) <= tol }
	if d := DistanceKm(51.5007, -0.1246, 40.6892, -74.0445); !near(d, 5574.8, 1) {
		t.Errorf("London to New York: %.1f km", d)
	}
	if d := DistanceKm(30.2672, -97.7431, 30.2672, -97.7431); d != 0 {
		t.Errorf("a point to itself: %f km", d)
	}
	if b := Bearing(0, 0, 1, 0); !near(b, 0, 1e-9) {
		t.Errorf("due north: %f", b)
	}
	if b := Bearing(0, 0, 0, 1); !near(b, 90, 1e-9) {
		t.Errorf("due east: %f", b)
	}
	if b := Bearing(0, 0, -1, 0); !near(b, 180, 1e-9) {
		t.Errorf("due south: %f", b)
	}
}
