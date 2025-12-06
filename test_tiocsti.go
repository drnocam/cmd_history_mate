package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func main() {
	cmd := "echo Hello from TIOCSTI"
	for _, char := range cmd {
		c := char
		_, _, err := syscall.Syscall(syscall.SYS_IOCTL, uintptr(syscall.Stdin), syscall.TIOCSTI, uintptr(unsafe.Pointer(&c)))
		if err != 0 {
			fmt.Printf("Error injecting char '%c': %v\n", c, err)
			return
		}
	}
	fmt.Println("Injected. Now exiting. You should see the command on your prompt.")
}
