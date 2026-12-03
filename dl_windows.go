//go:build windows

package glrender

import "syscall"

func dlSymbol(handle uintptr, name string) uintptr {
	p, err := syscall.GetProcAddress(syscall.Handle(handle), name)
	if err != nil {
		return 0
	}
	return uintptr(p)
}
