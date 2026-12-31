//go:build !windows

package watch

import (
	"os"
	"syscall"
)

func detectShell() []string {
	return shellPrefix(os.Getenv("SHELL"))
}

func cmdSysProcAttr(_ []string, _ string) *syscall.SysProcAttr {
	return nil
}
