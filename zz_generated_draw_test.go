package glrender

import (
	"os"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	sdl "github.com/sixnineone/meui-sdl"
)

func resetRendererForTest() {
	rectRenderer = nil
	generatedRect = generatedRectState{}
	generatedTri = generatedTriState{}
	generatedText = generatedTextState{}
	generatedSDF = generatedSDFState{}
	quadIBO = 0
	quadIBOMaxQuads = 0
	InvalidateGLStateCache()
	defaultRenderer = nil
	blurRenderer = nil
	textRenderer = nil
	shapeRenderer = nil
	sdfBatch = sdfBatchData{}
	triBatch.verts = nil
	triBatch.vboCap = 0
	triBatch.dirty = false
	textBatch.texID = 0
	textBatch.verts = nil
	textBatch.quads = 0
	textBatch.vboCap = 0
	textBatch.dirty = false
	textBatch.isImage = false
	textBatch.hasMatrix = false
	shapeBatch.verts = nil
	shapeBatch.dirty = false
	atlasCache = make(map[string]*glyphAtlas)
	fontCache = make(map[string]*Font)
	pathCache = make(map[uint64]*pathCacheEntry)
	pathCacheOrder = nil
	gradientAtlas = gradientAtlasData{}
	clipCanvasW, clipCanvasH = 0, 0
	scissorState.active = false
	scissorState.empty = false
	scissorState.x, scissorState.y, scissorState.w, scissorState.h = 0, 0, 0, 0
	clipPlaneState = nil
	clipGen++
	pathStencilKnown = false
	pathStencilBits = 0
}

// drawTestSlot serialises the GL draw tests to one per process.
// Root cause (gaps sprint): each draw test creates/destroys its own
// SDL window+context (Shutdown = SDL3_Quit). The first re-created
// context after a Quit cycle is a husk (glCreateShader==0), and
// later tests inherit polluted sampler/atlas state — every draw
// test passes alone but fails in sequence. Production apps never
// cycle windows like this. Run one-per-process via
// scripts/run-visual.sh (CI does); in-binary repeats skip (or fail
// loudly under MEUI_GL_REQUIRE=1).
var drawTestSlotUsed bool

func claimDrawTestSlot(t *testing.T) {
	t.Helper()
	if drawTestSlotUsed {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("GL draw tests must run one per process (scripts/run-visual.sh); %s is a repeat in this binary", t.Name())
		}
		t.Skip("GL draw tests run one-per-process (scripts/run-visual.sh)")
	}
	drawTestSlotUsed = true
}

// requireWorkingGLBinds skips the draw tests when VAO state does not
// stick in this environment. The check is functional, not a binding
// readback: on Mesa/llvmpipe under Xvfb, GL_VERTEX_ARRAY_BINDING and
// GL_ELEMENT_ARRAY_BUFFER_BINDING queries return 0 (with a queued
// INVALID_ENUM) even when the binds themselves work — the old
// readback guard therefore skipped every draw test. What actually
// matters: an attrib pointer + enable recorded into a bound VAO must
// read back as enabled. MEUI_GL_REQUIRE=1 turns the skip into a
// failure (CI should set it).
func requireWorkingGLBinds(t *testing.T) {
	t.Helper()
	if glGenVertexArrays == nil || glBindVertexArray == nil || glGenBuffers == nil || glBindBuffer == nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("VAO procs unregistered")
		}
		t.Skip("VAO procs unregistered in test env")
	}
	var getAttribIv func(uint32, uint32, unsafe.Pointer)
	purego.RegisterFunc(&getAttribIv, sdl.GetGL3ProcAddress("glGetVertexAttribiv"))
	if getAttribIv == nil {
		t.Skip("glGetVertexAttribiv unavailable")
	}
	var vao, vbo uint32
	glGenVertexArrays(1, unsafe.Pointer(&vao))
	glGenBuffers(1, unsafe.Pointer(&vbo))
	glBindVertexArray(vao)
	glBindBuffer(GL_ARRAY_BUFFER, vbo)
	glVertexAttribPointer(0, 2, GL_FLOAT, 0, 8, unsafe.Pointer(nil))
	glEnableVertexAttribArray(0)
	var enabled int32
	getAttribIv(0, 0x8622 /*GL_VERTEX_ATTRIB_ARRAY_ENABLED*/, unsafe.Pointer(&enabled))
	glBindVertexArray(0)
	if enabled != 1 {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("VAO attrib state did not stick (enabled=%d)", enabled)
		}
		t.Skipf("VAO state does not stick in this test env (enabled=%d); skipping draw tests", enabled)
	}
}

func TestGeneratedGLSLDraws(t *testing.T) {
	if os.Getenv("MEUI_GL_TESTS") != "1" {
		t.Skip("set MEUI_GL_TESTS=1")
	}
	claimDrawTestSlot(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	resetRendererForTest()
	sdl.SetGLContextVersion(3, 3, sdl.GLProfileCompatibility)
	defer sdl.SetGLContextVersion(2, 1, 0)
	if sdl.InitWindow(160, 120) == nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("no GL: %v", sdl.InitWindowError())
		}
		t.Skipf("no GL: %v", sdl.InitWindowError())
	}
	defer sdl.Shutdown()
	if err := InitRenderer(); err != nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("renderer: %v", err)
		}
		t.Skipf("renderer: %v", err)
	}
	requireWorkingGLBinds(t)
	sdl.MakeCurrentPrimary() // re-assert currency (RunFrame does this per frame in apps)
	SetScreenSize(160, 120)

	prog, err := CompileGeneratedGLSL("rect.vert.glsl", "rect.frag.glsl")
	if err != nil {
		t.Fatal(err)
	}
	defer glDeleteProgram(prog)

	var getBlock func(uint32, uintptr) uint32
	var blockBinding func(uint32, uint32, uint32)
	var bindRange func(uint32, uint32, uint32, int, int)
	for name, fn := range map[string]any{
		"glGetUniformBlockIndex": &getBlock,
		"glUniformBlockBinding":  &blockBinding,
		"glBindBufferRange":      &bindRange,
	} {
		p := sdl.GetGL3ProcAddress(name)
		if p == 0 {
			t.Fatalf("missing %s", name)
		}
		purego.RegisterFunc(fn, p)
	}
	cstr := func(s string) uintptr {
		b := append([]byte(s), 0)
		return uintptr(unsafe.Pointer(&b[0]))
	}
	vblock := getBlock(prog, cstr("Uniforms_block_0Vertex"))
	fblock := getBlock(prog, cstr("Uniforms_block_0Fragment"))
	if vblock == ^uint32(0) || fblock == ^uint32(0) {
		t.Fatalf("blocks not found: %d %d", vblock, fblock)
	}
	blockBinding(prog, vblock, 1)
	blockBinding(prog, fblock, 3)

	// Vertex UBO: pos, size, screenSize, angle, pad.
	vu := []float32{0, 0, 160, 120, 160, 120, 0, 0}
	// Fragment UBO: color, color2, blend, shape, gradient, pad.
	fu := []float32{0.2, 0.8, 0.3, 1, 0, 0, 0, 0}
	fu = append(fu, 0, 0, 0, 0)
	var bufs [2]uint32
	glGenBuffers(2, unsafe.Pointer(&bufs[0]))
	glBindBuffer(0x8A11, bufs[0])
	glBufferData(0x8A11, int32(len(vu)*4), unsafe.Pointer(&vu[0]), 0x88E4)
	glBindBuffer(0x8A11, bufs[1])
	glBufferData(0x8A11, int32(len(fu)*4), unsafe.Pointer(&fu[0]), 0x88E4)
	bindRange(0x8A11, 1, bufs[0], 0, len(vu)*4)
	bindRange(0x8A11, 3, bufs[1], 0, len(fu)*4)

	quad := []float32{0, 0, 1, 0, 1, 1, 0, 0, 1, 1, 0, 1}
	var vbo uint32
	glGenBuffers(1, unsafe.Pointer(&vbo))
	glBindBuffer(0x8892, vbo)
	glBufferData(0x8892, int32(len(quad)*4), unsafe.Pointer(&quad[0]), 0x88E4)
	UseProgramCached(prog)
	glEnableVertexAttribArray(0)
	glVertexAttribPointer(0, 2, 0x1406, 0, 0, nil)
	glDisable(0x0BE2) // GL_BLEND
	glViewport(0, 0, 160, 120)
	glClearColor(0, 0, 0, 1)
	glClear(0x4000)
	glDrawArrays(4, 0, 6)
	var px [4]uint8
	glReadPixels(80, 60, 1, 1, 0x1908, 0x1401, unsafe.Pointer(&px[0]))
	if px[0] < 20 || px[1] < 100 {
		t.Fatalf("pixel=%v, generated rect did not draw", px)
	}
}

func TestDrawColorUsesGeneratedGLSL(t *testing.T) {
	if os.Getenv("MEUI_GL_TESTS") != "1" {
		t.Skip("set MEUI_GL_TESTS=1")
	}
	claimDrawTestSlot(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	resetRendererForTest()
	sdl.SetGLContextVersion(3, 3, sdl.GLProfileCompatibility)
	defer sdl.SetGLContextVersion(2, 1, 0)
	if sdl.InitWindow(160, 120) == nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("no GL: %v", sdl.InitWindowError())
		}
		t.Skipf("no GL: %v", sdl.InitWindowError())
	}
	defer sdl.Shutdown()
	if err := InitRenderer(); err != nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("renderer: %v", err)
		}
		t.Skipf("renderer: %v", err)
	}
	requireWorkingGLBinds(t)
	sdl.MakeCurrentPrimary() // re-assert currency (RunFrame does this per frame in apps)
	SetScreenSize(160, 120)
	t.Logf("GL=%q screen=%vx%v", goStringGL(glGetString(0x1F02)), screenWidth, screenHeight)
	if !generatedRect.ready {
		t.Skip("generated rect not enabled")
	}
	glViewport(0, 0, 160, 120)
	glClearColor(0, 0, 0, 1)
	glClear(0x4000)
	for glGetError() != 0 {
	}
	glDisable(0x0C11)
	glDisable(0x0B71)
	glDisable(0x0B44)
	(&DesktopRenderer{}).DrawColor(0xFFFF0000, BlendModeNormal)
	t.Logf("err=%d", glGetError())
	var px [4]uint8
	glReadPixels(80, 60, 1, 1, 0x1908, 0x1401, unsafe.Pointer(&px[0]))
	if px[0] < 200 || px[1] > 40 || px[2] > 40 {
		t.Fatalf("pixel=%v, generated DrawColor path not used", px)
	}
}

func TestDrawTrianglesUsesGeneratedGLSL(t *testing.T) {
	if os.Getenv("MEUI_GL_TESTS") != "1" {
		t.Skip("set MEUI_GL_TESTS=1")
	}
	claimDrawTestSlot(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	resetRendererForTest()
	t.Setenv("MEUI_SKIP_SDF", "1")
	t.Setenv("MEUI_NO_CLIP", "1")
	sdl.SetGLContextVersion(3, 3, sdl.GLProfileCompatibility)
	defer sdl.SetGLContextVersion(2, 1, 0)
	if sdl.InitWindow(160, 120) == nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("no GL: %v", sdl.InitWindowError())
		}
		t.Skipf("no GL: %v", sdl.InitWindowError())
	}
	defer sdl.Shutdown()
	if err := InitRenderer(); err != nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("renderer: %v", err)
		}
		t.Skipf("renderer: %v", err)
	}
	requireWorkingGLBinds(t)
	sdl.MakeCurrentPrimary() // re-assert currency (RunFrame does this per frame in apps)
	SetScreenSize(160, 120)
	if !generatedTri.ready {
		t.Skip("generated tri not enabled")
	}
	glViewport(0, 0, 160, 120)
	glClearColor(0, 0, 0, 1)
	glClear(0x4000)
	// pos2, bary3, color4 per vertex.
	verts := []float32{
		80, 10, 1, 0, 0, 0, 1, 0, 1,
		10, 110, 0, 1, 0, 0, 1, 0, 1,
		150, 110, 0, 0, 1, 0, 0, 1, 1,
	}
	(&DesktopRenderer{}).DrawTriangles(verts, 0xFFFFFFFF)
	flushBatches()
	var px [4]uint8
	glReadPixels(80, 60, 1, 1, 0x1908, 0x1401, unsafe.Pointer(&px[0]))
	if px[1] < 150 || px[0] > 80 || px[2] > 120 {
		t.Fatalf("pixel=%v, generated tri path not used", px)
	}
}

func TestDrawGlyphsUsesGeneratedGLSL(t *testing.T) {
	if os.Getenv("MEUI_GL_TESTS") != "1" {
		t.Skip("set MEUI_GL_TESTS=1")
	}
	claimDrawTestSlot(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	resetRendererForTest()
	sdl.SetGLContextVersion(3, 3, sdl.GLProfileCompatibility)
	defer sdl.SetGLContextVersion(2, 1, 0)
	if sdl.InitWindow(160, 120) == nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("no GL: %v", sdl.InitWindowError())
		}
		t.Skipf("no GL: %v", sdl.InitWindowError())
	}
	defer sdl.Shutdown()
	if err := InitRenderer(); err != nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("renderer: %v", err)
		}
		t.Skipf("renderer: %v", err)
	}
	requireWorkingGLBinds(t)
	sdl.MakeCurrentPrimary() // re-assert currency (RunFrame does this per frame in apps)
	SetScreenSize(160, 120)
	if !generatedText.ready {
		t.Skip("generated text not enabled")
	}
	if quadIBO == 0 {
		buildQuadIndexBuffer(1024)
	}
	var tex uint32
	glGenTextures(1, unsafe.Pointer(&tex))
	glBindTexture(0x0DE1, tex)
	white := []uint8{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}
	glTexImage2D(0x0DE1, 0, 0x1908, 2, 2, 0, 0x1908, 0x1401, unsafe.Pointer(&white[0]))
	glTexParameteri(0x0DE1, 0x2801, 0x2600)
	glTexParameteri(0x0DE1, 0x2800, 0x2600)
	glViewport(0, 0, 160, 120)
	glClearColor(0, 0, 0, 1)
	glClear(0x4000)
	verts := []float32{
		40, 40, 0, 1, 1, 0, 0, 1,
		120, 40, 1, 1, 1, 0, 0, 1,
		40, 120, 0, 0, 1, 0, 0, 1,
		120, 120, 1, 0, 1, 0, 0, 1,
	}
	glDisable(0x0BE2)
	(&DesktopRenderer{}).DrawTexturedQuads(verts, tex, 0xFFFFFFFF, false)
	flushBatches()
	var px [4]uint8
	glReadPixels(80, 60, 1, 1, 0x1908, 0x1401, unsafe.Pointer(&px[0]))
	if px[0] < 150 || px[1] > 80 {
		t.Fatalf("pixel=%v, generated text path not used", px)
	}
}

func TestSDFUsesGeneratedGLSL(t *testing.T) {
	if os.Getenv("MEUI_GL_TESTS") != "1" {
		t.Skip("set MEUI_GL_TESTS=1")
	}
	claimDrawTestSlot(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	resetRendererForTest()
	sdl.SetGLContextVersion(3, 3, sdl.GLProfileCompatibility)
	defer sdl.SetGLContextVersion(2, 1, 0)
	if sdl.InitWindow(160, 120) == nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("no GL: %v", sdl.InitWindowError())
		}
		t.Skipf("no GL: %v", sdl.InitWindowError())
	}
	defer sdl.Shutdown()
	if err := InitRenderer(); err != nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("renderer: %v", err)
		}
		t.Skipf("renderer: %v", err)
	}
	requireWorkingGLBinds(t)
	sdl.MakeCurrentPrimary() // re-assert currency (RunFrame does this per frame in apps)
	SetScreenSize(160, 120)
	if !generatedSDF.ready {
		t.Skip("generated sdf not enabled")
	}
	glViewport(0, 0, 160, 120)
	glClearColor(0, 0, 0, 1)
	glClear(0x4000)
	SDFBatchRect(40, 30, 80, 60, 12, 0xFFFF0000, 0, 0, 0)
	flushSDFBatch()
	var px [4]uint8
	glReadPixels(80, 60, 1, 1, 0x1908, 0x1401, unsafe.Pointer(&px[0]))
	if px[0] < 150 || px[1] > 80 {
		t.Fatalf("pixel=%v, generated sdf path not used", px)
	}
}

func TestSDFImageUsesGeneratedGLSL(t *testing.T) {
	if os.Getenv("MEUI_GL_TESTS") != "1" {
		t.Skip("set MEUI_GL_TESTS=1")
	}
	claimDrawTestSlot(t)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	resetRendererForTest()
	sdl.SetGLContextVersion(3, 3, sdl.GLProfileCompatibility)
	defer sdl.SetGLContextVersion(2, 1, 0)
	if sdl.InitWindow(160, 120) == nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("no GL: %v", sdl.InitWindowError())
		}
		t.Skipf("no GL: %v", sdl.InitWindowError())
	}
	defer sdl.Shutdown()
	if err := InitRenderer(); err != nil {
		if os.Getenv("MEUI_GL_REQUIRE") == "1" {
			t.Fatalf("renderer: %v", err)
		}
		t.Skipf("renderer: %v", err)
	}
	requireWorkingGLBinds(t)
	sdl.MakeCurrentPrimary() // re-assert currency (RunFrame does this per frame in apps)
	SetScreenSize(160, 120)
	if !generatedSDF.ready {
		t.Skip("generated sdf not enabled")
	}
	var tex uint32
	glGenTextures(1, unsafe.Pointer(&tex))
	glBindTexture(0x0DE1, tex)
	white := []uint8{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}
	glTexImage2D(0x0DE1, 0, 0x1908, 2, 2, 0, 0x1908, 0x1401, unsafe.Pointer(&white[0]))
	glTexParameteri(0x0DE1, 0x2801, 0x2600)
	glTexParameteri(0x0DE1, 0x2800, 0x2600)
	glViewport(0, 0, 160, 120)
	glClearColor(0, 0, 0, 1)
	glClear(0x4000)
	verts := []float32{
		40, 40, 0, 1, 1, 0, 0, 1,
		120, 40, 1, 1, 1, 0, 0, 1,
		40, 120, 0, 0, 1, 0, 0, 1,
		120, 120, 1, 0, 1, 0, 0, 1,
	}
	SDFBatchTexturedQuads(verts, tex, true)
	flushSDFBatch()
	var px [4]uint8
	glReadPixels(80, 60, 1, 1, 0x1908, 0x1401, unsafe.Pointer(&px[0]))
	if px[0] < 150 || px[1] > 80 {
		t.Fatalf("pixel=%v, generated sdf image path not used", px)
	}
}
