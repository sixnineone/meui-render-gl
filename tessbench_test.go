package glrender

import (
	"math"
	"testing"
	"time"
)

// RENDER-1 measurement (frame4): CPU tessellation cost (flatten +
// earcut, the uncached path DrawPath takes on cache miss) as path
// complexity grows. Prints µs/op; run with -v. Static paths hit the
// 512-entry cache after frame 1, so this bounds the worst case:
// animated/morphing paths, map tiles, and cache-churn workloads.
func tessPathPoints(n int) []Point {
	// Alternating-radius star: concave contour, earcut worst case-ish.
	pts := make([]Point, 0, n)
	for i := 0; i < n; i++ {
		a := float64(i) * 2 * math.Pi / float64(n)
		r := 100.0
		if i%2 == 1 {
			r = 35.0
		}
		pts = append(pts, Point{X: float32(400 + r*math.Cos(a)), Y: float32(400 + r*math.Sin(a))})
	}
	return pts
}

func TestTessellationCliffMeasurement(t *testing.T) {
	for _, n := range []int{16, 64, 256, 1024, 4096, 16384} {
		pts := tessPathPoints(n)
		iters := 5
		if n > 4096 {
			iters = 1
		}
		start := time.Now()
		tris := 0
		for it := 0; it < iters; it++ {
			tris = len(earcut(pts))
		}
		per := time.Since(start) / time.Duration(iters)
		t.Logf("earcut n=%5d tris=%6d  %v/op (%.1fµs/100pts)", n, tris, per, float64(per.Microseconds())/float64(n)*100)
	}

	// Convex fast path (fan) vs earcut on the same convex ring:
	// triangulateContour selects the fan, so measure both directly.
	for _, n := range []int{256, 4096, 16384} {
		var ring []Point
		for i := 0; i < n; i++ {
			a := float64(i) * 2 * math.Pi / float64(n)
			ring = append(ring, Point{X: float32(400 + 200*math.Cos(a)), Y: float32(400 + 200*math.Sin(a))})
		}
		const iters = 3
		start := time.Now()
		for it := 0; it < iters; it++ {
			_ = triangulateContour(ring)
		}
		per := time.Since(start) / time.Duration(iters)
		t.Logf("triangulate convex n=%5d  %v/op (fan fast path)", n, per)
	}

	// Cubic-heavy path through buildContours (flattening cost).
	for _, segs := range []int{16, 128, 1024, 8192} {
		p := &Path{}
		p.MoveTo(Point{X: 0, Y: 0})
		for i := 0; i < segs; i++ {
			x := float32(i * 10)
			// No CubicTo builder on this Path type; append the
			// [ctrl1, ctrl2, end] PathCubic triple directly.
			p.points = append(p.points,
				PathPt{Verb: PathCubic, Pt: Point{X: x + 3, Y: 50}},
				PathPt{Verb: PathCubic, Pt: Point{X: x + 7, Y: -50}},
				PathPt{Verb: PathCubic, Pt: Point{X: x + 10, Y: 0}})
		}
		p.LineTo(Point{X: float32(segs * 10), Y: 200})
		p.LineTo(Point{X: 0, Y: 200})
		p.Close()
		const iters = 3
		start := time.Now()
		totalPts := 0
		for it := 0; it < iters; it++ {
			for _, ct := range buildContours(p) {
				totalPts += len(ct.points)
			}
		}
		per := time.Since(start) / time.Duration(iters)
		t.Logf("flatten cubics=%5d pts=%7d  %v/op", segs, totalPts/iters, per)
	}
}
