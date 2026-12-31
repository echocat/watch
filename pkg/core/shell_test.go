package watch

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/kingpin/v2"
)

func TestShellArguments(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want []string
	}{
		{"default", []string{"echo", "foo bar", "|", "sort"}, []string{"echo", "foo bar", "|", "sort"}},
		{"none", []string{"--shell=none", "echo", "foo bar", ""}, []string{"echo", "foo bar", ""}},
		{"pwsh", []string{"--shell=pwsh", "echo foo", "bar"}, []string{"pwsh", "-Command", "echo foo bar"}},
		{"powershell", []string{"--shell=powershell", "echo", "foo | sort"}, []string{"powershell", "-Command", "echo foo | sort"}},
		{"nu", []string{"--shell=nu", "ls", "|", "first 1"}, []string{"nu", "-c", "ls | first 1"}},
		{"cmd", []string{"--shell=cmd", `echo "a&b" | findstr b`}, []string{"cmd", "/d", "/s", "/c", `echo "a&b" | findstr b`}},
		{"bash", []string{"--shell=bash", "printf", "'%s'", `"foo bar"`}, []string{"bash", "-c", `printf '%s' "foo bar"`}},
		{"zsh", []string{"--shell=zsh", "echo", "-n", "foo"}, []string{"zsh", "-c", "echo -n foo"}},
		{"fish", []string{"--shell=fish", "echo foo"}, []string{"fish", "-c", "echo foo"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cli := kingpin.New("watch", "").Interspersed(false)
			cmd := newCommand()
			cmd.ConfigureCli(cli)
			if _, err := cli.Parse(tt.args); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(cmd.Arguments, tt.want) {
				t.Fatalf("got %q, want %q", cmd.Arguments, tt.want)
			}
		})
	}
}

func TestUnknownShell(t *testing.T) {
	cli := kingpin.New("watch", "").Interspersed(false)
	newCommand().ConfigureCli(cli)
	if _, err := cli.Parse([]string{"--shell=unknown", "echo foo"}); err == nil {
		t.Fatal("expected an error for an unknown shell")
	}
}

func TestAutoShellFromEnvironment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows detects the parent process")
	}
	t.Setenv("SHELL", "/opt/bin/zsh")
	cmd := newCommand()
	cmd.Arguments = []string{"echo foo", "bar"}
	if err := cmd.useShell("auto"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"/opt/bin/zsh", "-c", "echo foo bar"}; !slices.Equal(cmd.Arguments, want) {
		t.Fatalf("got %q, want %q", cmd.Arguments, want)
	}

	t.Setenv("SHELL", "")
	if err := newCommand().useShell("auto"); err == nil {
		t.Fatal("expected an error for an empty SHELL")
	}
}

func TestShellPipeline(t *testing.T) {
	t.Chdir(t.TempDir())
	shell, filter, want := "sh", "grep", "foo & bar"
	if runtime.GOOS == "windows" {
		shell, filter, want = "cmd", "findstr", `"foo & bar"`
	}
	cmd := newCommand()
	cmd.Arguments = []string{`echo "foo & bar"`, "|", filter, "bar > output.txt"}
	if err := cmd.useShell(shell); err != nil {
		t.Fatal(err)
	}
	cmd.execute()
	if err := cmd.Error(); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile("output.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
