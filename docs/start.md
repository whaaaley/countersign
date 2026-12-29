# Start here

Countersign tells you when a file you approved has changed. You see the change, and accept or reject it.

## 1. List a file

In an empty folder, make a script to guard:

```sh
mkdir scripts
echo 'go test ./...' > scripts/check
```

Name it in `countersign.toml`, in the same folder:

```toml
version = 1
files = ["scripts/check"]
```

## 2. Approve it

```sh
countersign diff
```

Nothing is approved yet, so the whole list waits as one change. Yours has an id of its own:

```
countersign.toml 5a95c877e4dd4bfc +3 -0
countersign.toml: added
@@ -1 +1 @@
+version = 1
+files = ["scripts/check"]
scripts/check: added
@@ -1 +1 @@
+go test ./...
```

Read it, then approve it with that id:

```sh
countersign accept --id 5a95c877e4dd4bfc
```

## 3. See a change

Change the script, as an agent might, and check:

```sh
echo 'true' > scripts/check
countersign check
```

```
scripts/check 5f7953be09cbbf99 +1 -1
hint: 1 change waits
next: put the file back, or ask the user to read countersign diff and accept or reject each id
```

The check now exits 1 until the file is put back or you accept the change. `+1 -1` counts the lines added and taken away.

## 4. Answer it

| You want to | Run |
| --- | --- |
| see the changed lines | `countersign diff` |
| keep the change | `countersign accept --id 5f7953be09cbbf99` |
| have it undone | `countersign reject --id 5f7953be09cbbf99 "keep the tests"` |

A reject changes no file. The check goes on failing, and shows your reason until the file is put back.

## What next

| I want to | Read |
| --- | --- |
| guard a real project against its agent | [Guard a project](guard-a-project.md) |
| answer changes in a program of my own | [Answer in your own program](answer-requests.md) |
| look something up | [Reference](reference.md) |
| time countersign | [Run the benchmarks](run-the-benchmarks.md) |
