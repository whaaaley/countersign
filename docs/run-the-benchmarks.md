# Run the benchmarks

[Start here](start.md)

## Time countersign against git and sha256sum

```sh
BENCH_RUNS=200 scripts/bench
```

This times the newest release and writes the numbers to `charts.json`, and has [stave](https://github.com/whaaaley/stave) draw `assets/results-time.svg` and `assets/results-memory.svg` from them.

It needs [hyperfine](https://github.com/sharkdp/hyperfine) and GNU time, which macOS names `gtime`.

It won't start while the computer is busy, with a load above 1.5. Set `BENCH_ANY_LOAD=1` to run it anyway.

## What it measures

- Each tool must first find 1,000 files unchanged, or the benchmark stops.
- hyperfine reads the time, and GNU time the peak memory, over as many runs. The first three don't count.
- `git diff` skips a file whose size and times are as before. Countersign and `sha256sum` read every file.
- On Linux, 2 MiB huge pages are off for every tool while memory is read. One more or less would move a peak by 2 MiB.

## Check the comparison table

```sh
scripts/compared
```

This tries the rows of the table in the README. It prints each command that behaves another way, and exits 1 when there is one.
