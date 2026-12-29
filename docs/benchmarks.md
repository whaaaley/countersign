# Benchmarks

[Back to the README](../README.md)

## Comparison with git and sha256sum

`scripts/bench` times countersign's newest tag against the `git` and `sha256sum` on your `PATH`:

```sh
BENCH_RUNS=200 scripts/bench
```

It writes `results.json`, `results-time.svg` and `results-memory.svg`, and needs [hyperfine](https://github.com/sharkdp/hyperfine) and GNU time, which macOS names `gtime`.
Each tool must first find 1,000 files unchanged, `countersign.toml` among them, or the benchmark stops.
hyperfine then times the tools one after the other, and GNU time reads their peak memory over as many runs. The first three runs of each are not counted.
On Linux, the memory is read with 2 MiB huge pages turned off for every tool, since one such page more or less would move a peak by 2 MiB from run to run.
`git diff` skips reading a file whose size and times match those it recorded, while countersign and `sha256sum` read each file.

It refuses to start while the one-minute load is above 1.5, unless `BENCH_ANY_LOAD=1` is set; `results.json` records the load.

`scripts/compared` tries the rows of the README's comparison table on the same three tools.
It prints each command that behaves another way, and exits 1 when there is one.
