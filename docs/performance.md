# 0.9 performance baseline

Run `python3 tools/measure.py` from a Linux checkout with the [build dependencies](../README.md#build). The [measurement workflow](../.github/workflows/measure.yml) runs the same script. It builds a test executable once and starts a fresh process per workload. No private inputs, provider or network access are needed during measurement.

The local baseline used the 0.8.0 engine at `70f5490` plus the 09.1 benchmarks. Debian 13 x86-64, Go 1.27.5, AMD EPYC 9V74, nine logical CPUs, 9.73 GiB RAM visible, 9.04 GiB available at start. This VM is distinct from the requested Windows desktop.

| Synthetic workload | Median ms/op | Bytes allocated/op | Allocations/op | Peak RSS MiB | Process CPU s |
| --- | ---: | ---: | ---: | ---: | ---: |
| 3 MiB UTF-8 file | 1014.6393 | 7151528 | 108 | 17.9 | 3.13 |
| 256 × 32 KiB text entries in ZIP | 2798.4235 | 22984456 | 7600 | 15.5 | 8.40 |
| 2,000 components in a ring | 5.0647 | 4732960 | 60188 | 24.7 | 2.75 |
| Bilingual study pack | 0.0138 | 7547 | 157 | 16.3 | 2.00 |
| 1,000 SQLite history summaries | 3.6396 | 614969 | 6031 | 25.7 | 1.93 |

Each median uses three benchmark samples with a target of 500 ms per sample. Long reads run once per sample. Allocation totals include transient objects. Peak resident memory and combined user and system CPU time cover the full test process, including setup and all repetitions. GUI rendering, WebView memory and startup are outside these measurements. The archive contains 8 MiB of repetitive text before compression. Different content, storage, operating systems and processor scheduling will affect results.
