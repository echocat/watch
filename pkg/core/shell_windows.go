package watch

import (
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

func detectShell() []string {
	parent, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(os.Getppid()))
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(parent)

	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(parent, 0, &buf[0], &size); err != nil {
		return nil
	}
	return shellPrefix(windows.UTF16ToString(buf[:size]))
}

func cmdSysProcAttr(prefix []string, script string) *syscall.SysProcAttr {
	// cmd /s /c strips the outer quotes. Go's normal escaping would add
	// backslashes before quotes inside the script, which cmd treats literally.
	return &syscall.SysProcAttr{CmdLine: windows.ComposeCommandLine(prefix) + ` "` + script + `"`}
}
