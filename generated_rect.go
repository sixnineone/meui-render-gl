package glrender

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"
)

type generatedRectState struct {
	ready         bool
	program       uint32
	vbo           uint32
	uboVertex     uint32
	uboFragment   uint32
	vertexBlock   uint32
	fragmentBlock uint32
}

var generatedRect generatedRectState

// initGeneratedRect switches DrawColor to the generated GLSL path when the
// context is modern enough. Failure leaves the legacy rect program in place.
func initGeneratedRect() {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return
	}
	if glGetString == nil || glGetUniformBlockIndex == nil || glBindBufferRange == nil {
		return
	}
	ver := goStringGL(glGetString(0x1F02))
	if !glVersionAtLeast33(ver) {
		return
	}
	prog, err := CompileGeneratedGLSL("rect.vert.glsl", "rect.frag.glsl")
	if err != nil {
		fmt.Printf("mobilegles: generated rect disabled: %v\n", err)
		return
	}
	cstr := func(s string) uintptr {
		b := append([]byte(s), 0)
		return uintptr(unsafe.Pointer(&b[0]))
	}
	vb := glGetUniformBlockIndex(prog, cstr("Uniforms_block_0Vertex"))
	fb := glGetUniformBlockIndex(prog, cstr("Uniforms_block_0Fragment"))
	if vb == ^uint32(0) || fb == ^uint32(0) {
		glDeleteProgram(prog)
		return
	}
	glUniformBlockBinding(prog, vb, 1)
	glUniformBlockBinding(prog, fb, 3)
	var bufs [2]uint32
	glGenBuffers(2, unsafe.Pointer(&bufs[0]))
	var vbo uint32
	glGenBuffers(1, unsafe.Pointer(&vbo))
	glBindBuffer(0x8892, vbo)
	quad := []float32{-0.5, -0.5, 0.5, -0.5, 0.5, 0.5, -0.5, -0.5, 0.5, 0.5, -0.5, 0.5}
	glBufferData(0x8892, int32(len(quad)*4), unsafe.Pointer(&quad[0]), 0x88E4)
	generatedRect = generatedRectState{ready: true, program: prog, vbo: vbo, uboVertex: bufs[0], uboFragment: bufs[1], vertexBlock: vb, fragmentBlock: fb}
}

func drawGeneratedColor(col uint32, mode BlendMode) bool {
	if !generatedRect.ready {
		return false
	}
	r := float32((col>>16)&0xFF) / 255
	g := float32((col>>8)&0xFF) / 255
	b := float32(col&0xFF) / 255
	a := float32((col>>24)&0xFF) / 255
	vu := []float32{screenWidth / 2, screenHeight / 2, screenWidth, screenHeight, screenWidth, screenHeight, 0, 0}
	fu := []float32{r, g, b, a, r, g, b, a, 0, 0, 0, 0}
	cacheUseProgram(generatedRect.program)
	cacheBindVBO(generatedRect.vbo)
	glBindBufferRange(0x8A11, 1, generatedRect.uboVertex, 0, len(vu)*4)
	glBindBufferRange(0x8A11, 3, generatedRect.uboFragment, 0, len(fu)*4)
	glBindBuffer(0x8A11, generatedRect.uboVertex)
	glBufferData(0x8A11, int32(len(vu)*4), unsafe.Pointer(&vu[0]), 0x88E8)
	glBindBuffer(0x8A11, generatedRect.uboFragment)
	glBufferData(0x8A11, int32(len(fu)*4), unsafe.Pointer(&fu[0]), 0x88E8)
	glBindBuffer(0x8892, generatedRect.vbo)
	glVertexAttribPointer(0, 2, 0x1406, 0, 0, nil)
	cacheEnableAttrib(0)
	glDrawArrays(4, 0, 6)
	_ = mode
	return true
}

func glVersionAtLeast33(s string) bool {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "OpenGL ES") {
		var major, minor int
		if _, err := fmt.Sscanf(s, "OpenGL ES %d.%d", &major, &minor); err == nil {
			return major > 3 || (major == 3 && minor >= 0)
		}
		return false
	}
	var major, minor int
	if _, err := fmt.Sscanf(s, "%d.%d", &major, &minor); err == nil {
		return major > 3 || (major == 3 && minor >= 3)
	}
	return false
}

func goStringGL(p uintptr) string {
	if p == 0 {
		return ""
	}
	var b []byte
	for {
		c := *(*byte)(unsafe.Pointer(p))
		if c == 0 {
			break
		}
		b = append(b, c)
		p++
	}
	return string(b)
}
