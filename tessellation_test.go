package glrender

import "testing"

func TestQuadSegmentsAdaptive(t *testing.T) {
	// Tiny curve: minimum segments.
	if n := quadSegments(Point{0, 0}, Point{2, 2}, Point{4, 0}); n != 4 {
		t.Fatalf("tiny quad segments=%d, want 4 (min)", n)
	}
	// Large curve: many more segments than the old fixed 8.
	n := quadSegments(Point{0, 0}, Point{500, 400}, Point{1000, 0})
	if n <= 8 {
		t.Fatalf("large quad segments=%d, want > 8 (adaptive)", n)
	}
	// Pathological control point: capped.
	if n := quadSegments(Point{0, 0}, Point{1e6, 1e6}, Point{10, 0}); n != 64 {
		t.Fatalf("pathological quad segments=%d, want cap 64", n)
	}
	if n := cubicSegments(Point{0, 0}, Point{1e6, 0}, Point{0, 1e6}, Point{10, 0}); n != 96 {
		t.Fatalf("pathological cubic segments=%d, want cap 96", n)
	}
}

func TestBuildContoursIncludesCubics(t *testing.T) {
	p := NewPath()
	p.MoveTo(Point{0, 0})
	// No CubicTo builder on this Path type; append the verb triple
	// directly (what the core-seam conversion produces).
	p.points = append(p.points,
		PathPt{Verb: PathCubic, Pt: Point{10, 50}},
		PathPt{Verb: PathCubic, Pt: Point{90, 50}},
		PathPt{Verb: PathCubic, Pt: Point{100, 0}},
	)
	p.LineTo(Point{100, 100})
	p.LineTo(Point{0, 100})
	p.Close()
	contours := buildContours(p)
	if len(contours) != 1 {
		t.Fatalf("contours=%d, want 1", len(contours))
	}
	pts := contours[0].points
	// Cubic contributes segments; total must exceed the 3 line corners.
	if len(pts) < 8 {
		t.Fatalf("cubic contour points=%d, want >= 8 (cubic was dropped before)", len(pts))
	}
	// Curve apex near x=50 should be high (y close to ~37.5 at t=0.5 for
	// controls at y=50 with endpoints y=0: B(0.5)=0.375*50+0.375*50=37.5).
	maxY := float32(0)
	for _, pt := range pts {
		if pt.Y > maxY {
			maxY = pt.Y
		}
	}
	if maxY < 30 {
		t.Fatalf("cubic apex y=%v, want ~37.5 (curve missing?)", maxY)
	}
}

func TestPathCacheKeyStable(t *testing.T) {
	a := NewPath()
	a.MoveTo(Point{1, 2})
	a.LineTo(Point{3, 4})
	a.Close()
	b := NewPath()
	b.MoveTo(Point{1, 2})
	b.LineTo(Point{3, 4})
	b.Close()
	if pathCacheKey(a) != pathCacheKey(b) {
		t.Fatal("identical paths must hash identically")
	}
	c := NewPath()
	c.MoveTo(Point{1, 2})
	c.LineTo(Point{3, 5})
	c.Close()
	if pathCacheKey(a) == pathCacheKey(c) {
		t.Fatal("different paths hashed identically")
	}
}
