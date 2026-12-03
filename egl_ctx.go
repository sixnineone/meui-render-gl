//go:build !android

package glrender

func eglContextReady() bool {
	return eglCtx != nil && eglCtx.ctx != nil && eglGetProcAddress != nil
}
