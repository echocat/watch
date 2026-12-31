# watch

> Like the unix one but works cross-platform without magic.

## Install

```
$ mise exec go@latest -- go install github.com/echocat/watch@latest
```

## Build from source

With [mise](https://mise.jdx.dev/) installed, run these commands from the repository root.
The project uses `go@latest`. The binary is written to `dist/`.

```
$ mise run build
$ mise run test
```

## Usage

```
usage: watch [<flags>] <command>...

Like the unix one but works cross-platform without magic.

Flags:
      --help                     Show context-sensitive help (also try
                                 --help-long and --help-man).
  -e, --exitCodes=EXITCODES ...  List of exit codes to leads to a next
                                 execution. Empty means always continue.
  -s, --successExitCodes=0 ...   List of exit codes that indicates successful
                                 execution.
      --shell="none"             Run directly (none) or join arguments with
                                 spaces for a shell (cmd, powershell, pwsh, nu,
                                 sh, bash, zsh, fish, dash, ksh). Use auto for
                                 the parent shell on Windows or $SHELL elsewhere.
  -n, --interval=5s              Execute every n duration.
  -r, --resetTerminal            If enabled before each execution the terminal
                                 will be reset.
      --timeFormat="2006-01-02 15:04:05"
                                 How to format the time. See:
                                 https://golang.org/pkg/time/
  -c, --colored=auto             "auto" - Will decide the best option | "always"
                                 - Will always use colors | "never" - Will never
                                 use colors
      --version                  Will print information about this version.
  -h, --header=[{{.Now}}] Execute [{{.Command}}] every {{.Interval}}
                                 Will print a header what will be executed. If
                                 empty no header will be displayed. See:
                                 https://golang.org/pkg/text/template/
  -t, --footer=[{{.Now}}] {{.Command.ResultSummary}}

                                 Will print a footer what was executed. If empty
                                 no footer will be displayed. See:
                                 https://golang.org/pkg/text/template/

Args:
  <command>  The command to be executed.
```

## Examples

```
$ watch kubectl -n foobar get pods
```

### Shell commands and pipelines

By default (`--shell=none`), `watch` runs the program directly and preserves
individual arguments. Use `--shell=auto` or select a shell to run a pipeline.
Quote the pipeline so your current shell passes it to `watch`:

```
$ watch --shell=auto "git branch | sort"
$ watch --shell=cmd "curl.exe -s https://api.github.com/repos/echocat/watch/issues?state=open^&per_page=5 | jq .[].title"
$ watch --shell=nu "ls | first 5"
```

In shell mode, `watch` joins the command arguments with a single space,
without adding quotes or escaping special characters. For example,
`watch --shell=pwsh "echo foo" "bar"` runs `pwsh -Command "echo foo bar"`.
Keep any quotes or escapes needed by the inner shell in the command itself.
For example, `^&` in the CMD example passes a literal `&` to `curl.exe`.
Only pass trusted input, as the shell interprets the entire command.

On Windows, `auto` checks the direct parent process. On all other platforms
it uses only `$SHELL`. If detection fails, specify the shell explicitly.
