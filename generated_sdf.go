package glrender

import (
	"fmt"
	"runtime"
	"unsafe"
)

type generatedSDFState struct {
	ready      bool
	program    uint32
	uboV       uint32
	uboF       uint32
	blockV     uint32
	blockF     uint32
	samplerLoc [8]int32
}

var generatedSDF generatedSDFState

func initGeneratedSDF() {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
		return
	}
	if glGetString == nil || glGetUniformBlockIndex == nil || glBindBufferRange == nil {
		return
	}
	if !glVersionAtLeast33(goStringGL(glGetString(0x1F02))) {
		return
	}
	prog, err := CompileGeneratedGLSL("sdf.vert.glsl", "sdf8.frag.glsl")
	if err != nil {
		fmt.Printf("mobilegles: generated sdf disabled: %v\n", err)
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
	st := generatedSDFState{ready: true, program: prog, uboV: bufs[0], uboF: bufs[1], blockV: vb, blockF: fb}
	for i := 0; i < 8; i++ {
		st.samplerLoc[i] = glGetUniformLocationCtx(prog, cstr(fmt.Sprintf("_group_2_binding_%d_fs", i)))
	}
	generatedSDF = st
}

var sdfUBOScratch [120]float32

func bindGeneratedSDFUniforms(clipEnabled float32) {
	u := sdfUBOScratch[:]
	for i := range u {
		u[i] = 0
	}
	u[0], u[1] = screenWidth, screenHeight
	u[2] = clipEnabled
	u[3] = boolF32(sdfBatch.hasMatrix)
	if sdfBatch.hasMatrix {
		m := sdfBatch.matrix
		// colorMatrix[5] rows at offset 100: rows are the 4 coeff rows
		// (each vec4 = m[row*4 .. +3]) then the offset row.
		for row := 0; row < 4; row++ {
			copy(u[100+row*4:100+row*4+4], m[row*4:row*4+4])
		}
		u[116], u[117], u[118], u[119] = m[4], m[9], m[14], m[19]
	}
	for i := 0; i < sdfMaxClipPlanes; i++ {
		base := 4 + i*4
		if i*3+2 < len(sdfBatch.clipPlanes) {
			u[base], u[base+1], u[base+2] = sdfBatch.clipPlanes[i*3], sdfBatch.clipPlanes[i*3+1], sdfBatch.clipPlanes[i*3+2]
		} else {
			u[base+2] = 1
		}
	}
	// One upload into the vertex UBO; the fragment UBO is bound to the
	// same buffer object (both blocks read identical layout values:
	// screen size, clip enable, clip planes), halving the crossings.
	glBindBuffer(0x8A11, generatedSDF.uboV)
	glBufferData(0x8A11, int32(len(u)*4), unsafe.Pointer(&u[0]), 0x88E8)
	glBindBufferRange(0x8A11, 1, generatedSDF.uboV, 0, len(u)*4)
	glBindBufferRange(0x8A11, 3, generatedSDF.uboV, 0, len(u)*4)
	for i := 0; i < 8; i++ {
		if generatedSDF.samplerLoc[i] >= 0 {
			glUniform1i(generatedSDF.samplerLoc[i], int32(i))
		}
	}
}
