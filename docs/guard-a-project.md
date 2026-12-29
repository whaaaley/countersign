# Guard a project

[Start here](start.md)

## Choose the files

List what holds your agent to its work, such as the check script and the CI workflows:

```toml
version = 1
files = ["scripts/check", ".github/workflows/**"]
```

- Choose files that seldom change. If one waits several times a day, you soon accept without reading.
- Leave out files that hold secrets. Countersign copies what it guards, and `diff` shows it.

`countersign.toml` guards itself, so a file taken off the list stays guarded until you accept the shorter list.

## Choose where it runs

Run `countersign check` where work leaves your computer, such as in a hook before each push:

```sh
#!/bin/sh
exec countersign check
```

It can't run in CI, since what you approved is kept on your computer.

One answer covers every edit made to a file since your last one.

## Keep the answers yours

If the program that runs your agent can forbid commands, forbid these two:

- `countersign accept`
- `countersign reject`

An agent that runs as you could still approve its own change. Countersign catches an agent that loosens a check to get past it, and not one that sets out to cheat.

## Move or clone the project

The approval belongs to the folder. In a new folder, everything waits once more: read `countersign diff`, and accept it again.
