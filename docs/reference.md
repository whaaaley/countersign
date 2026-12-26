# Countersign reference

[Back to the README](../README.md)

## countersign.toml

```toml
version = 1
files = ["scripts/check", ".github/workflows/**"]
```

Both keys are required, and any other is refused.
Each entry in `files` is a path from the project's root, written with `/`:

- `*` matches any characters within one name, and `?` one of them.
- `**` as a whole segment matches any number of folders, and at the end every file below.
- Every other character matches itself.

An entry that is empty, starts with `/` or `!`, ends with `/`, or holds a `.` or `..` segment is refused.
A folder named `.git` is searched only when the entry names it, as `.git/hooks/*` does.
Of a file's permissions only one is compared, whether its owner may execute it, since Git skips a hook that is not executable.
Windows has no such permission, so nothing is compared there.
A file approved before countersign compared it waits once if it is executable.
Do not list a file that holds secrets, since its content is copied into the records and shown by `diff`.

## Output

`check` prints one line for each waiting change, sorted by path:

```
<path> <id> +<lines gained> -<lines lost>
```

A path with a space or a character that does not print is quoted.
When the user rejected that very change, the line after it is `  rejected: <reason>`.
A `hint:` line names each pattern that matches no file, and another says how many changes wait.

`diff` prints the same line, then for each file of the change `<path>: ` and what became of it, and the changed lines with three around them.
Past 1,000 changed lines in one file, the part that differs is shown as wholly replaced.

In a project never approved, one change named `countersign.toml` holds the list and every file on it.

## Requests

Set a folder in `$XDG_CONFIG_HOME/countersign/config.toml`, or `~/.config/countersign/config.toml` when that variable is unset or not absolute:

```toml
version = 1
requests = "~/requests"
```

`requests` starts with `/` or `~/`, and is optional, as the file is.
Each command then makes `<requests>/<project>/countersign/` hold one file, `<id>.toml`, for each change that waits on an answer, where `<project>` is the project's path without its first `/`.
A change that was accepted, rejected, put back or replaced by a newer one has none, and neither has a folder that `config.toml` named before.

| key | holds |
|---|---|
| `tool` | `countersign` |
| `project` | the project's path, with every symlink resolved |
| `kind` | `changed`, or `unapproved` for a project never approved |
| `title` | the file, and that it changed |
| `detail` | the lines gained and lost, then what `diff` shows |

A front end answers in the project's folder, with `countersign accept --id <id>` or `countersign reject --id <id> <reason>`.
When a request cannot be filed, or `config.toml` cannot be read, countersign says so in a `warning:` line on stderr, and its exit code stays what it would have been.

## Records

They sit in `$XDG_STATE_HOME/countersign/<project>/`, or below `~/.local/state` when `XDG_STATE_HOME` is unset or not absolute, where `<project>` is the project's path with every symlink resolved.
A folder in that path named `records.json`, `log`, `lock` or `requests`, in any case of letters and even if it ends in `~` already, gains a `~`, so a project inside another never meets the other's records.
A project below such a folder that was approved before countersign v0.1.14 is asked for its approval once more.
Only the user can read them:

- `records.json`: the approved content of each file, and the reason for each reject;
- `log`: one line for each file an answer covers, `<time> accepted <path> <id>` or `<time> rejected <path> <id> <reason>`;
- `requests`: the folder requests were last filed in;
- `lock`: held while a command runs, so two at once never lose an answer.

An answer replaces the records in one step, and the log gains its lines right after.
When a crash or a failed write comes between the two, the answer stands, and the next command finishes the log or refuses while it cannot.
On systems where Go offers no file lock, such as Solaris, countersign refuses to run.

## Exit codes and refusals

Countersign exits 0 when it did what was asked, and `check` exits 1 when a change waits.
It exits 2, changing nothing and saying why on stderr, when:

- the arguments are wrong, or a reject has no reason;
- the current folder has no `countersign.toml`, or a symlink or folder of that name;
- `countersign.toml` is not valid TOML, has a `version` other than 1, no `files`, an unknown key or an entry refused above;
- an id given to `accept` or `reject` names no waiting change, in which case no other id of the command is approved either;
- `diff` is given a path the list does not guard;
- a guarded path is neither a file nor a symlink, such as a named pipe, or cannot be read;
- the path of a guarded file is not valid UTF-8, which the records cannot hold;
- the records cannot be read or written.
