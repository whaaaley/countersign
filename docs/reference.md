# Reference

[Start here](start.md)

Look things up here. To learn how to do something, see the pages listed in [Start here](start.md#what-next).

- [Commands](#commands)
- [countersign.toml](#countersigntoml)
- [What counts as a change](#what-counts-as-a-change)
- [What check and diff print](#what-check-and-diff-print)
- [config.toml](#configtoml)
- [Where approvals are kept](#where-approvals-are-kept)
- [Exit codes and refusals](#exit-codes-and-refusals)

## Commands

| Command | Does |
| --- | --- |
| `countersign check` | prints each waiting change, and exits 1 if there is one |
| `countersign diff [<path>]` | shows the changed lines, of all files or of one |
| `countersign accept --id <id>` | approves a change; `--id` may be repeated |
| `countersign reject --id <id> <reason>` | keeps the change waiting, with your reason |
| `countersign --version` | prints the version |
| `countersign help` | prints the help page |

An id stands for exact content. If the file changes after you read it, its id is refused. When one id of an `accept` is refused, none is approved.

## countersign.toml

```toml
version = 1
files = ["scripts/check", ".github/workflows/**"]
```

Both keys are needed, and no other is allowed. Paths start at the project's root and use `/`.

| In a path | Matches |
| --- | --- |
| `*` | any characters within one name |
| `?` | one character within one name |
| `**` | any number of folders; at the end, every file below |

- A path can't be empty, start with `/` or `!`, end with `/`, or have `.` or `..` as a part.
- A folder named `.git` is searched only when the path names it, such as `.git/hooks/*`.

## What counts as a change

- A guarded file changed or was deleted.
- A new file matches a path in the list.
- A file became executable, or stopped being so.
- A file was replaced by a symlink, or a symlink points to another place.

Git skips a hook that isn't executable, so that counts. Windows has no such permission. What a symlink leads to is never read.

A file put back as it was is no change.

If an executable file was approved by a version that didn't look at this permission, it waits once.

## What check and diff print

```
scripts/check 5f7953be09cbbf99 +1 -1
  rejected: keep the tests
hint: 1 change waits
```

The first line holds the path, the id, and the lines gained and lost. The reason of a reject stands below it. Another `hint:` line names each path in the list that matches no file.

- In a project never approved, one change named `countersign.toml` holds every file.
- `diff` adds what became of each file, and the changed lines with three around them. Past 1,000 changed lines, the whole part that differs is shown as replaced.
- A path with a space or a hidden character is quoted. Hidden characters in a file are shown as escapes, so text can't mislead you.

## config.toml

`~/.config/countersign/config.toml` is optional, and so is `requests` in it:

```toml
version = 1
requests = "~/requests"
```

[Answer in your own program](answer-requests.md) shows what it does. If you name another folder later, the requests in the old one are cleared.

If `XDG_CONFIG_HOME` holds a full path, the file is in `countersign/` there.

## Where approvals are kept

In `~/.local/state/countersign/`, under the project's real path. Only you can read them. If `XDG_STATE_HOME` holds a full path, they are in `countersign/` there.

| File | Holds |
| --- | --- |
| `records.json` | the approved content, and the reason of each reject |
| `log` | one line for each file in each answer, with the time |
| `requests` | the folder that requests were last written to |
| `lock` | held while a command runs, so two at once lose no answer |

- After a crash during an answer, the next command finishes the log.
- A folder in the path named like one of these files gets a `~` at its end here, so projects inside each other don't mix.

## Exit codes and refusals

| Exit code | Means |
| --- | --- |
| 0 | done; for `check`, every file is as approved |
| 1 | `check` found a change that waits |
| 2 | countersign refused, changed nothing, and says why |

It refuses when:

- the arguments are wrong, or a reject has no reason
- the current folder has no `countersign.toml`, or it is a symlink or a folder
- `countersign.toml` isn't valid
- an id names no waiting change: it was answered, or the file changed since, so run `countersign diff` again
- `diff` gets a path the list doesn't guard
- a guarded path can't be read, is neither a file nor a symlink, or isn't valid UTF-8
- the approvals can't be read or written, or the system can't lock files, such as Solaris
