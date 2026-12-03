//go:build windows

package glrender

// GLXDrawableSize is a GLX-only diagnostic; Windows has no GLX drawable.
func GLXDrawableSize() (int32, int32, bool) { return 0, 0, false }
