package glrender

import (
	"embed"
	"fmt"
	"unsafe"
)

//go:embed shaders_generated/*.glsl
var generatedGLSL embed.FS

// CompileGeneratedGLSL compiles and links one generated GLSL 330 program from
// meui-shaders. It is the probe used before the renderer migrates a pipeline.
func CompileGeneratedGLSL(vert, frag string) (uint32, error) {
	vs, err := loadGeneratedShader(vert, GL_VERTEX_SHADER)
	if err != nil {
		return 0, err
	}
	defer glDeleteShaderCtx(vs)
	fs, err := loadGeneratedShader(frag, GL_FRAGMENT_SHADER)
	if err != nil {
		return 0, err
	}
	defer glDeleteShaderCtx(fs)
	prog := glCreateProgramCtx()
	glAttachShaderCtx(prog, vs)
	glAttachShaderCtx(prog, fs)
	glLinkProgramCtx(prog)
	var ok int32
	glGetProgramivCtx(prog, 0x8B82, uintptr(unsafe.Pointer(&ok)))
	if ok == 0 {
		log := programLog(prog)
		glDeleteProgram(prog)
		return 0, fmt.Errorf("generated program %s/%s link failed: %s", vert, frag, log)
	}
	return prog, nil
}

func loadGeneratedShader(name string, kind uint32) (uint32, error) {
	data, err := generatedGLSL.ReadFile("shaders_generated/" + name)
	if err != nil {
		return 0, err
	}
	src := append(data, 0)
	sh := glCreateShaderCtx(kind)
	ptr := uintptr(unsafe.Pointer(&src[0]))
	n := int32(len(src) - 1)
	glShaderSourceCtx(sh, 1, uintptr(unsafe.Pointer(&ptr)), unsafe.Pointer(&n))
	glCompileShaderCtx(sh)
	var ok int32
	glGetShaderivCtx(sh, 0x8B81, uintptr(unsafe.Pointer(&ok)))
	if ok == 0 {
		log := shaderLog(sh)
		glDeleteShaderCtx(sh)
		return 0, fmt.Errorf("generated shader %s: %s", name, log)
	}
	return sh, nil
}
