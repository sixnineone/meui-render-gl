package glrender

import (
	"math"
	"math/rand"
	"testing"
)

func polyArea(pts []Point) float64 {
	var a float64
	for i := 0; i < len(pts); i++ {
		j := (i + 1) % len(pts)
		a += float64(pts[i].X)*float64(pts[j].Y) - float64(pts[j].X)*float64(pts[i].Y)
	}
	if a < 0 {
		a = -a
	}
	return a / 2
}

func triAreaSum(tris [][3]Point) float64 {
	var s float64
	for _, t := range tris {
		s += math.Abs(float64(crossArea(t[0], t[1], t[2]))) / 2
	}
	return s
}

func checkEarcut(t *testing.T, name string, pts []Point) {
	t.Helper()
	tris := earcut(pts)
	if len(tris) != len(pts)-2 {
		t.Fatalf("%s: tris=%d want %d", name, len(tris), len(pts)-2)
	}
	want, got := polyArea(pts), triAreaSum(tris)
	if math.Abs(got-want) > 1e-3*math.Max(1, want) {
		t.Fatalf("%s: area got %.2f want %.2f", name, got, want)
	}
}

func TestEarcutCorrectness(t *testing.T) {
	// Convex ring.
	var convex []Point
	for i := 0; i < 64; i++ {
		a := float64(i) * 2 * math.Pi / 64
		convex = append(convex, Point{X: float32(100 * math.Cos(a)), Y: float32(100 * math.Sin(a))})
	}
	checkEarcut(t, "convex", convex)

	// Concave star.
	checkEarcut(t, "star", tessPathPoints(512))

	// Random simple (star-shaped w.r.t. origin, random radii).
	rng := rand.New(rand.NewSource(42))
	var rnd []Point
	for i := 0; i < 300; i++ {
		a := float64(i) * 2 * math.Pi / 300
		r := 20 + rng.Float64()*180
		rnd = append(rnd, Point{X: float32(r * math.Cos(a)), Y: float32(r * math.Sin(a))})
	}
	checkEarcut(t, "random-star", rnd)

	// Reversed winding (CW).
	rev := make([]Point, len(convex))
	for i, p := range convex {
		rev[len(convex)-1-i] = p
	}
	checkEarcut(t, "convex-cw", rev)

	// Small cases.
	checkEarcut(t, "quad", []Point{{0, 0}, {10, 0}, {10, 10}, {5, 15}, {0, 10}})
}

func TestTriangulateContourConvexFastPath(t *testing.T) {
	// Convex ring → fan (n-2 tris, area preserved).
	var convex []Point
	for i := 0; i < 128; i++ {
		a := float64(i) * 2 * math.Pi / 128
		convex = append(convex, Point{X: float32(100 * math.Cos(a)), Y: float32(100 * math.Sin(a))})
	}
	if !isConvexContour(convex) {
		t.Fatal("ring classified non-convex")
	}
	tris := triangulateContour(convex)
	if len(tris) != len(convex)-2 {
		t.Fatalf("fan tris=%d want %d", len(tris), len(convex)-2)
	}
	if got, want := triAreaSum(tris), polyArea(convex); math.Abs(got-want) > 1e-3*want {
		t.Fatalf("fan area got %.2f want %.2f", got, want)
	}
	// Star (concave) → earcut path, still correct.
	star := tessPathPoints(64)
	if isConvexContour(star) {
		t.Fatal("star classified convex")
	}
	checkEarcut(t, "star-via-triangulate", star)
	// Collinear-heavy convex (square with edge midpoints) stays convex.
	sq := []Point{{0, 0}, {5, 0}, {10, 0}, {10, 10}, {0, 10}}
	if !isConvexContour(sq) {
		t.Fatal("square-with-collinear classified non-convex")
	}
	checkEarcut(t, "square-fan", sq)
}
