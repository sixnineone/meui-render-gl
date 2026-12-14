package glrender

import (
	"fmt"
	"runtime"
	"unsafe"
)

type generatedTextState struct {
	ready      bool
	program    uint32
	uboV       uint32
	uboF       uint32
	blockV     uint32
	blockF     uint32
	samplerLoc int32
}

var generatedText generatedTextState

func initGeneratedText() {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return
	}
	if glGetString == nil || glGetUniformBlockIndex == nil || glBindBufferRange == nil {
		return
	}
	if !glVersionAtLeast33(goStringGL(glGetString(0x1F02))) {
		return
	}
	prog, err := CompileGeneratedGLSL("text.vert.glsl", "text.frag.glsl")
	if err != nil {
		fmt.Printf("mobilegles: generated text disabled: %v\n", err)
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
	samp := glGetUniformLocationCtx(prog, uintptr(unsafe.Pointer(&[]byte("samp\x00")[0])))
	var bufs [2]uint32
	glGenBuffers(2, unsafe.Pointer(&bufs[0]))
	generatedText = generatedTextState{ready: true, program: prog, uboV: bufs[0], uboF: bufs[1], blockV: vb, blockF: fb, samplerLoc: samp}
}

func bindGeneratedTextUniforms() {
	u := make([]float32, 24)
	u[0], u[1] = screenWidth, screenHeight
	u[2] = float32(clipEnabledUniform())
	u[3] = boolF32(textBatch.hasMatrix)
	if textBatch.hasMatrix {
		m := textBatch.matrix
		for row := 0; row < 4; row++ {
			copy(u[4+row*4:4+row*4+4], m[row*4:row*4+4])
		}
		u[20], u[21], u[22], u[23] = m[4], m[9], m[14], m[19]
	}
	glBindBuffer(0x8A11, generatedText.uboV)
	glBufferData(0x8A11, int32(len(u)*4), unsafe.Pointer(&u[0]), 0x88E8)
	glBindBufferRange(0x8A11, 1, generatedText.uboV, 0, len(u)*4)
	glBindBufferRange(0x8A11, 3, generatedText.uboV, 0, len(u)*4)
	if generatedText.samplerLoc >= 0 {
		glUniform1i(generatedText.samplerLoc, 0)
	}
}
