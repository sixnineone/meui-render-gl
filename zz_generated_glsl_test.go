package glrender_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/sixnineone/meui-render-gl"
	sdl "github.com/sixnineone/meui-sdl"
)

func TestGeneratedGLSLCompiles(t *testing.T) {
	if os.Getenv("MEUI_GL_TESTS") != "1" {
		t.Skip("set MEUI_GL_TESTS=1")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	sdl.SetGLContextVersion(3, 3, sdl.GLProfileCompatibility)
	defer sdl.SetGLContextVersion(2, 1, 0)
	if sdl.InitWindow(160, 120) == nil {
		t.Skipf("no GL 3.3 context: %v", sdl.InitWindowError())
	}
	defer sdl.Shutdown()
	if err := glrender.InitRenderer(); err != nil {
		t.Skipf("renderer init: %v", err)
	}
	glrender.SetScreenSize(160, 120)
	for _, pair := range [][2]string{
		{"rect.vert.glsl", "rect.frag.glsl"},
		{"tri.vert.glsl", "tri.frag.glsl"},
		{"sdf.vert.glsl", "sdf_simple.frag.glsl"},
		{"sdf.vert.glsl", "sdf8.frag.glsl"},
		{"text.vert.glsl", "text.frag.glsl"},
	} {
		p, err := glrender.CompileGeneratedGLSL(pair[0], pair[1])
		if err != nil {
			t.Errorf("%v: %v", pair, err)
			continue
		}
		glrender.UseProgramCached(p)
	}
}
