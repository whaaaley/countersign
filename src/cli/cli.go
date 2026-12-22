package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/whaaaley/countersign/src/files"
	"github.com/whaaaley/countersign/src/guard"
	"github.com/whaaaley/countersign/src/requests"
)

const page = `NAME
    countersign - hold files to the version the user approved

SYNOPSIS
    countersign check
    countersign diff [<path>]
    countersign accept --id <id> [--id <id>]...
    countersign reject --id <id> <reason>
    countersign --version
    countersign help

DESCRIPTION
    Countersign compares the files countersign.toml lists in the
    current folder with the content the user approved. A changed,
    added or deleted file waits until the user accepts or rejects
    it, or until it is put back. countersign.toml guards itself.
    It makes a change visible and fails its check. It cannot stop
    an agent that runs as the user from approving its own change.

COMMANDS
    check
        Print each waiting change as <path> <id> +<lines gained>
        -<lines lost>, with a reject's reason below it.

    diff [<path>]
        Show each waiting change, or the one of <path>, against the
        approved version.

    accept --id <id> [--id <id>]...
        Approve the content each id names, all of them or none. An id
        whose file changed since is refused. For the user alone.

    reject --id <id> <reason>
        Keep the change waiting and show the reason at each check.
        For the user alone.

    --version, -v
        Print the version countersign was built at, such as v0.1.0,
        or (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    check: every file is as approved; the rest: it was done
    1    check: a change waits
    2    countersign could not do it, for the reason on stderr

FILES
    ./countersign.toml
        version = 1, and files, a list of paths to guard, where *
        and ? match within one folder and ** matches any number.

    $XDG_STATE_HOME/countersign/<project>/
        The approved content and a log of each decision, readable by
        the user alone. XDG_STATE_HOME defaults to ~/.local/state.

    $XDG_CONFIG_HOME/countersign/config.toml
        Optional: version = 1, and requests, a folder where each
        waiting change is filed for a front end to show and answer.
        XDG_CONFIG_HOME defaults to ~/.config.
`

const usage = "usage: countersign check | diff [<path>] | accept --id <id> [--id <id>]... | reject --id <id> <reason> | --version | help"

func Run(args []string, stdout, stderr io.Writer) int {
	stop := func(reason, next string) int {
		fmt.Fprintf(stderr, "countersign: %s\nnext: %s\n", reason, next)
		return 2
	}
	var run func(*guard.Project) error
	code := 0
	switch {
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		fmt.Fprint(stdout, page)
		return 0
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		fmt.Fprintln(stdout, "countersign", version())
		return 0
	case len(args) == 1 && args[0] == "check":
		run = func(p *guard.Project) error {
			code = check(p, stdout)
			return nil
		}
	case len(args) == 1 && args[0] == "diff":
		run = func(p *guard.Project) error { return show(p, "", stdout) }
	case len(args) == 2 && args[0] == "diff":
		run = func(p *guard.Project) error { return show(p, args[1], stdout) }
	case len(args) > 2 && args[0] == "accept":
		ids, ok := ids(args[1:])
		if !ok {
			return stop(usage, "give each id check prints after its own --id")
		}
		run = func(p *guard.Project) error {
			accepted, err := p.Accept(ids)
			for _, c := range accepted {
				if err == nil {
					fmt.Fprintln(stdout, "accepted", heading(c))
				}
			}
			return err
		}
	case len(args) == 4 && args[0] == "reject" && args[1] == "--id" && strings.TrimSpace(args[3]) != "":
		run = func(p *guard.Project) error {
			rejected, err := p.Reject(args[2], args[3])
			if err == nil {
				fmt.Fprintln(stdout, "rejected", heading(rejected))
			}
			return err
		}
	default:
		return stop(usage, "run countersign help for the full usage")
	}
	project, err := guard.Open()
	if err != nil {
		return stop(oneLine(err), "fix what the line above names, then run countersign again")
	}
	defer project.Close()
	err = run(project)
	// A request that cannot be filed changes no answer, since check and diff show the same change.
	if unfiled := requests.File(project.Root, project.State(), project.Waiting()); unfiled != nil {
		fmt.Fprintln(stderr, "warning: no request filed for a front end:", oneLine(unfiled))
	}
	if err != nil {
		return stop(oneLine(err), "run countersign check to see what waits")
	}
	return code
}

func oneLine(err error) string { return strings.ReplaceAll(err.Error(), "\n", " ") }

// ids reads one or more pairs of --id and an id.
func ids(args []string) (found []string, ok bool) {
	for pair := range slices.Chunk(args, 2) {
		if len(pair) != 2 || pair[0] != "--id" {
			return nil, false
		}
		found = append(found, pair[1])
	}
	return found, true
}

func heading(c guard.Change) string {
	return fmt.Sprintf("%s %s +%d -%d", guard.Name(c.Path), c.ID, c.Gained, c.Lost)
}

func check(p *guard.Project, stdout io.Writer) int {
	waiting := p.Waiting()
	for _, c := range waiting {
		fmt.Fprintln(stdout, heading(c))
		if c.Rejected != "" {
			fmt.Fprintln(stdout, "  rejected:", c.Rejected)
		}
	}
	for _, source := range p.Unused() {
		fmt.Fprintf(stdout, "hint: %s lists %s, which matches no file\n", files.List, guard.Name(source))
	}
	switch {
	case len(waiting) == 0:
		fmt.Fprintln(stdout, "hint: every guarded file is as approved")
		return 0
	case waiting[0].First:
		fmt.Fprintln(stdout, "hint: this project was never approved, so its whole list waits under one id")
	case len(waiting) == 1:
		fmt.Fprintln(stdout, "hint: 1 change waits")
	default:
		fmt.Fprintf(stdout, "hint: %d changes wait\n", len(waiting))
	}
	fmt.Fprintln(stdout, "next: put the file back, or ask the user to read countersign diff and accept or reject each id")
	return 1
}

func show(p *guard.Project, path string, stdout io.Writer) error {
	shown := false
	for _, c := range p.Waiting() {
		parts := c.Parts
		if path != "" {
			parts = slices.DeleteFunc(slices.Clone(parts), func(part guard.Part) bool { return part.Path != path })
		}
		if len(parts) == 0 {
			continue
		}
		shown = true
		fmt.Fprintln(stdout, heading(c))
		for _, part := range parts {
			fmt.Fprint(stdout, part)
		}
	}
	switch {
	case !shown && path != "" && !p.Guards(path):
		return fmt.Errorf("%s does not guard %s", files.List, guard.Name(path))
	case !shown:
		fmt.Fprintln(stdout, "hint: nothing waits")
	}
	return nil
}
