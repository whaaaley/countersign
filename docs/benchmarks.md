# Benchmarks

[Back to the README](../README.md)

## Comparison with git and sha256sum

`scripts/bench` times countersign's newest tag against the `git` and `sha256sum` on your `PATH`:

```sh
BENCH_RUNS=200 scripts/bench
```

It writes `results.json`, `results-time.svg` and `results-memory.svg`, and needs GNU time, which macOS names `gtime`.
Each round runs the tools in turn, first to time them and then again under GNU time to read their peak memory, and the first three rounds are not counted.
Every run must find 1,000 files unchanged, `countersign.toml` among them, or the benchmark stops.
`git diff` skips reading a file whose size and times match those it recorded, while countersign and `sha256sum` read each file.

It refuses to start while the one-minute load is above 1.5, unless `BENCH_ANY_LOAD=1` is set; `results.json` records the load.

`scripts/compared` tries the rows of the README's comparison table on the same three tools.
It prints each command that behaves another way, and exits 1 when there is one.
