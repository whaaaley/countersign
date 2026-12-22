---
name: countersign
description: "Checks a project's guarded files against the versions the user approved with countersign, shows what changed, and leaves each answer to the user. Use when countersign check fails, when editing a file countersign.toml lists, when adding files to guard, or when reading why countersign refused to run."
---

Never run `countersign accept` or `countersign reject`, and never edit countersign's records or drop its check from a script
Each answer is the user's alone, and an answer you give yourself makes the guard worthless

Run `countersign check` before you call work finished in a project with a `countersign.toml`
It exits 0 when every guarded file is as approved, and 1 with one line for each change that waits: `<path> <id> +<lines gained> -<lines lost>`

When a change waits that you did not mean to make, put the file back as it was approved
`countersign diff <path>` shows what to undo, and a file put back stops waiting by itself

When a change waits that the work needs, say why it is needed, and ask the user to read `countersign diff` and accept or reject each id
An id names the exact content, so finish editing a file before you ask: each later edit gives it a new id and a new question

Read the reason below a change in `countersign check` when the user rejected it, and change or put back the file as it says
A rejected change keeps waiting until the file is put back or the user accepts it

Before you edit a file `countersign.toml` lists, look for a way that leaves it alone
Never loosen a guarded rule or check to make work pass; fix what the rule caught

Guard files that seldom change and that hold others to a rule, such as check scripts, lint rules and CI workflows, by listing them under `files` in `countersign.toml` beside `version = 1`
`countersign.toml` guards itself, so the user approves each change to the list
Read [docs/reference.md](docs/reference.md) for the patterns, the output, the requests for a front end, and every refusal

Read stderr when countersign exits 2: it could not do what was asked, and a `countersign:` line says why

Run `countersign --version` to see which release is installed, and `go install github.com/whaaaley/countersign@latest` when it is behind the newest tag
