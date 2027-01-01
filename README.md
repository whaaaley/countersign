<h1 align="center">countersign</h1>

<p align="center">
  <a href="https://github.com/whaaaley/countersign/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/countersign/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/countersign"><img src="https://pkg.go.dev/badge/github.com/whaaaley/countersign.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Know when an agent changes a file that only you should change.**

Countersign is a command-line tool that remembers the last version of a file you approved, and fails its check when the file no longer matches.
You see what changed, and accept or reject it.

It is for the files that hold a coding agent to its work, such as a check script, lint rules or CI workflows.
An agent can pass any of those checks by loosening the file behind it, and only a careful reader would notice.

```sh
countersign check
# scripts/check a5f07ccc03ff8622 +1 -1
# hint: 1 change waits
# next: put the file back, or ask the user to read countersign diff and accept or reject each id
```

**What it cannot do.** An agent that runs under your account can do whatever you can: edit countersign's records, run `countersign accept`, or take the check out of a script.
Countersign makes a loosened rule visible, and blocks wherever its check runs.

It stops an agent that edits a rule to get past a check, by mistake or as a shortcut, and not one that sets out to defeat it.
Nor can it tell whether you read what you accept.

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.21 or later, run:

```sh
go install github.com/whaaaley/countersign@latest
countersign --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.

### First run

1. In an empty folder, make a script to guard:

   ```sh
   mkdir scripts
   echo 'go test ./...' > scripts/check
   ```

2. List it in `countersign.toml`, in the same folder:

   ```toml
   version = 1
   files = ["scripts/check"]
   ```

3. Run `countersign diff` and read it.
   Nothing is approved on first sight, so the whole list waits as one change, under the one id that `diff` prints in its first line.

4. Approve what you read, with the id `diff` printed: `countersign accept --id <id>`.
   Now `countersign check` finds nothing and exits 0.

5. Change the script, as an agent might, and check again:

   ```sh
   echo 'true' > scripts/check
   countersign check
   ```

   It names `scripts/check` with a new id and exits 1, until you accept the change or the file is put back.

If your agent's harness, the program that runs it, can deny commands, deny it `countersign accept` and `countersign reject`, which are yours alone.

In a project of yours, list its files the same way, such as `files = ["scripts/check", ".github/workflows/**"]`, and run `countersign check` where work leaves your machine, such as before a push or a release.
One answer to a file then covers every edit made to it since the last one.

List files that seldom change.
A file that waits several times a day teaches you to accept without reading, and from that day on, nothing in the project is guarded any more.

[Start here](docs/start.md) goes on from there, and leads to everything else countersign can do.

## Background

Rules for an agent live in files the agent can edit.
Version control shows each edit, but only to someone who looks, and one line dropped from a check script is easy to miss in a long day of commits.

Sealing or signing those files does not help, since a key the agent can read proves nothing about who used it.
Countersign signs nothing.
It keeps the approved text outside the project, compares, and asks.

## Usage

`countersign help` prints this page, and `countersign --help` prints the same.

```
NAME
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
```

## What it does

- **A changed, added or deleted file waits.**
  So does one that becomes executable or stops being so, since Git skips a hook that is not executable.
  An added file is one that newly matches a pattern.
  Putting a file back clears it, with nothing to answer.
- **An id names exact content.**
  It is worked out from the path and the approved and current content, execute bit included, so if the file changes after you read it, its id is refused and nothing is approved.
  `accept` and `reject` take nothing but ids.
- **The list guards itself.**
  A file taken off `countersign.toml` stays guarded until you accept the shorter list.
- **A front end can ask you.**
  With a folder named in your own config, each waiting change is filed there for a program to show, and that program answers with `accept --id` or `reject --id`.
  One that answers by itself, without showing you the change, makes the check worthless.
- **What a symlink leads to is never read.**
  Countersign guards only the place it points to, and replacing a file by a symlink is a change like any other.
- **Text cannot mislead.**
  Characters that do not print, such as terminal escapes and those that reorder text, are shown as escapes.

[Guard a project](docs/guard-a-project.md) says what to list and where to run the check, and [Answer in your own program](docs/answer-requests.md) how a front end works.
[The reference](docs/reference.md) covers the patterns, the output, the records and every refusal.

## Performance

[Run the benchmarks](docs/run-the-benchmarks.md) explains how to time countersign against `git diff` and `sha256sum`.

### Time

<img src="assets/results-time.svg" width="100%" alt="Time of countersign, git diff and sha256sum to look at 1,000 files">

Each tool looks at 1,000 files that didn't change, 200 times in turn, after three rounds that are not counted.
The median is 29.3 ms for countersign, 5.1 ms for `git diff` and 8.6 ms for `sha256sum`.

`git diff` skips a file whose size and times are as before. Countersign and `sha256sum` read every file.
Time and memory were measured on December 30, 2026, with countersign v0.1.29.

### Memory

<img src="assets/results-memory.svg" width="100%" alt="Peak memory of countersign, git diff and sha256sum looking at 1,000 files">

Memory is the peak of the largest process in one run.
The median is 9.3 MiB for countersign, 4.6 for `git diff` and 3.7 for `sha256sum`.
On Linux, it is read with 2 MiB huge pages turned off, since one more or less would move a peak by 2 MiB.

### Size

<img src="assets/results-size.svg" width="100%" alt="Lines of code of countersign">

The chart counts countersign's Go code, without tests, blanks, comments or generated code.
[Stave](https://github.com/whaaaley/stave) draws the charts from `charts.json`, and `stave count` counts the lines again.

## Compared with others

`git diff` and `sha256sum --check` can also tell that a file changed.
The table compares them on the same file, and `scripts/compared` tries its rows on all three tools:

```
                                 Countersign        git diff                 sha256sum --check
Compares a file with             what you approved  what Git last stored     a sum you saved
Fails on a changed file          yes                with --exit-code         yes
Shows the lines that changed     yes                yes                      no
Still fails once committed       yes                against an older commit  yes
Fails on a new file beside them  yes                no                       no
Refuses an approval gone stale   yes                has no approval          has no approval
Works in a fresh clone           no, approve again  yes                      yes, with the sums
```

`git diff <commit>` can hold files to one commit, but then you keep track of which commit you approved, and move it for each file you accept.
Choose Git alone when someone reviews every commit before it counts, since that review already is the approval.

## Project structure

```
main.go                  entry point, passes arguments to cli.Run
src/
  cli/                   reads the arguments and prints the page, the answers and each refusal
  guard/                 compares guarded files with the approved ones, and takes each answer
  files/                 reads countersign.toml and the files its patterns match
  requests/              files each waiting change for a front end to show and answer
  records/               keeps the approved content and the log, one process at a time
  diff/                  shows how one text became another
lib/                     packages that know nothing of the tool that uses them
  filelock/              turns between commands that change one file
docs/
  start.md               a first file, change and answer
  guard-a-project.md     what to list, and where to check
  answer-requests.md     the requests, for a front end
  reference.md           patterns, output, records and every refusal
  run-the-benchmarks.md  the comparison with git and sha256sum
bench/                   the program scripts/bench times the three tools with
SKILL.md                 rules for coding agents in a project countersign guards
AGENTS.md                links to this README, for coding agents
CLAUDE.md                links to this README, for Claude Code
.canon/                  countersign's rules, and those for docs, scripts and workflows
.canon-shared/           the canon rules shared word for word with the sibling projects
.hooks/                  the maintainer's Git hooks, which need tools countersign does not ship
.parity/                 what it keeps in step with its sibling projects, and why not the rest
countersign.toml         the checks and hooks only the maintainer may approve changes to
.gitattributes           checks every text file out with LF line endings, on every platform
assets/
  results-time.svg       the chart of the time, drawn by scripts/bench
  results-memory.svg     the chart of the memory, drawn by scripts/bench
  results-size.svg       the lines-of-code chart
scripts/
  bench                  times countersign against git and sha256sum
  compared               tries each row of the comparison table
  check                  runs the lint, test, rule and github checks
.github/workflows/       the checks, the release once they pass, and the file names
```

[Canon](https://github.com/whaaaley/canon) is a separate tool that tests the rules in `.canon/` against the files; `scripts/check decisions` runs it.

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet on each system, exhaustive, dogtag, and the charts
scripts/check test       # go test ./..., on projects and records in temporary folders
scripts/check cov        # go test -cover ./..., each package's share
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
```

When `lint` names a chart, it no longer shows what `charts.json` says or how many lines the files have: `go run github.com/whaaaley/stave@v0.1.2 count` draws it again.

[Dogtag](https://whaaaley.github.io/dogtag/) holds each name to Conventional Files, and `scripts/check lint` runs it: `go run github.com/whaaaley/dogtag@v0.5.0`.
A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics including `go`, and the README's badge block.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases countersign with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass.
Cadence numbers the release from the Conventional Commits since the newest one: before 1.0.0 a `feat` or a breaking change raises the minor version, and anything else raises the patch version by one.

## Code style

Countersign is written in Go with two dependencies: `github.com/pelletier/go-toml/v2` decodes `countersign.toml`, and `golang.org/x/sys` opens files without following a symlink.
The code is formatted by `gofmt` and checked by `go vet`, which `scripts/check lint` runs.

## Unsupported

These features were proposed and decided against:

- **Signing, keys and codes.** A secret in a file the agent can read proves nothing about who used it.
- **Running in CI.** The approved content lives on your machine, so CI has nothing to compare with, and a pull request already shows each change to its reviewer.
- **Approving a path rather than an id.** It would approve whatever is on disk at that moment, read or not.
- **Guarding part of a file, or letting some edits through.** Countersign would have to understand each format, and whole files work for all of them.
- **Watching files, or blocking a write as it happens.** The check runs where you put it, and only the harness, the program that runs the agent, can stop a write.

## Common issues

### A new clone has no approvals

```
hint: this project was never approved, so its whole list waits under one id
next: put the file back, or ask the user to read countersign diff and accept or reject each id
```

**Why:** An approval belongs to one folder, so a second clone or a moved project starts without any.

**Fix:** Read what waits in that folder, then accept the id it prints:

```sh
countersign diff
countersign accept --id <id>
```

### The id is no longer known

```
countersign: no change waits under id 8f421f50c5057bd7: it was answered, or the file changed since
next: run countersign check to see what waits
```

**Why:** The change was answered already, or the file changed again after that id was printed.

**Fix:** Read what waits now, under its new id:

```sh
countersign diff
```

## License

Countersign is released under the [MIT license](LICENSE), copyright 2026 Dustin Dowell.
