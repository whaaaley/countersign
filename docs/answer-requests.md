# Answer in your own program

[Start here](start.md)

Countersign can write each waiting change to a folder, for a program of yours to show.

## Name the folder

In `~/.config/countersign/config.toml`:

```toml
version = 1
requests = "~/requests"
```

The path starts with `/` or `~/`.

## Read a request

Each waiting change is one file, `<id>.toml`, in the project's own folder:

```
~/requests/home/ana/project/countersign/5f7953be09cbbf99.toml
```

```toml
tool = 'countersign'
project = '/home/ana/project'
kind = 'changed'
title = 'scripts/check changed'
detail = "+1 -1\nscripts/check: changed\n@@ -1 +1 @@\n-go test ./...\n+true\n"
```

| Key | Holds |
| --- | --- |
| `project` | the project's real path, with no symlink in it |
| `kind` | `changed`, or `unapproved` when nothing in the project was approved yet |
| `title` | what happened, in a few words |
| `detail` | the lines gained and lost, then what `diff` shows |

`countersign check`, `diff`, `accept` and `reject` each bring the files up to date. `check` never approves or rejects anything, so your program can run it at any time. One disappears when its change is answered, put back or replaced by a newer one.

## Send the answer

Run one of these in the project's folder:

```sh
countersign accept --id 5f7953be09cbbf99
countersign reject --id 5f7953be09cbbf99 "keep the tests"
```

Always show the change to a person first. A program that answers by itself makes the check worthless.

## When no request appears

Look for a line that starts with `warning:`. Countersign prints it when it can't read `config.toml` or write the request. The command itself still works, with its usual exit code.
