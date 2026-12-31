package watch

import (
	"fmt"
	"path/filepath"
	"strings"
)

func shellName(path string) string {
	return strings.TrimSuffix(strings.ToLower(filepath.Base(path)), ".exe")
}

func shellPrefix(path string) []string {
	switch shellName(path) {
	case "cmd":
		return []string{path, "/d", "/s", "/c"}
	case "pwsh", "powershell":
		return []string{path, "-Command"}
	case "nu", "sh", "bash", "zsh", "fish", "dash", "ksh":
		return []string{path, "-c"}
	default:
		return nil
	}
}

func (this *command) useShell(shell string) error {
	var prefix []string
	switch shell {
	case "none":
		return nil
	case "auto":
		prefix = detectShell()
		if prefix == nil {
			return fmt.Errorf("cannot detect a supported shell; specify one with --shell=<name>")
		}
	default:
		prefix = shellPrefix(shell)
		if prefix == nil {
			return fmt.Errorf("unsupported shell %q", shell)
		}
	}
	script := strings.Join(this.Arguments, " ")
	if shellName(prefix[0]) == "cmd" {
		this.sysProcAttr = cmdSysProcAttr(prefix, script)
	}
	this.Arguments = append(prefix, script)
	return nil
}
