package glrender

import (
	"fmt"
	"runtime"
	"unsafe"
)

type generatedTriState struct {
	ready   bool
	program uint32
	uboV    uint32
	uboF    uint32
	blockV  uint32
	blockF  uint32
}

var generatedTri generatedTriState

func initGeneratedTri() {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return
	}
	if glGetString == nil || glGetUniformBlockIndex == nil || glBindBufferRange == nil {
		return
	}
	if !glVersionAtLeast33(goStringGL(glGetString(0x1F02))) {
		return
	}
	prog, err := CompileGeneratedGLSL("tri.vert.glsl", "tri.frag.glsl")
	if err != nil {
		fmt.Printf("mobilegles: generated tri disabled: %v\n", err)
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
	generatedTri = generatedTriState{ready: true, program: prog, uboV: bufs[0], uboF: bufs[1], blockV: vb, blockF: fb}
}

func bindGeneratedTriUniforms() bool {
	if !generatedTri.ready {
		return false
	}
	u := []float32{screenWidth, screenHeight, float32(clipEnabledUniform()), 0}
	glBindBuffer(0x8A11, generatedTri.uboV)
	glBufferData(0x8A11, int32(len(u)*4), unsafe.Pointer(&u[0]), 0x88E8)
	glBindBufferRange(0x8A11, 1, generatedTri.uboV, 0, len(u)*4)
	glBindBuffer(0x8A11, generatedTri.uboF)
	glBufferData(0x8A11, int32(len(u)*4), unsafe.Pointer(&u[0]), 0x88E8)
	glBindBufferRange(0x8A11, 3, generatedTri.uboF, 0, len(u)*4)
	return true
}
