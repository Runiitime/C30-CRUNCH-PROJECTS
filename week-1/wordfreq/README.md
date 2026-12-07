# Mini-Project — Lab 01: `wordfreq`, a Word-Frequency CLI with Table Tests and a Static Binary

```
$ go run . sample.txt --top 5
| rank | word  | count |
|-----:|-------|------:|
|    1 | the   |    42 |
|    2 | of    |    31 |
|    3 | and   |    27 |
|    4 | to    |    19 |
|    5 | a     |    15 |

$ cat sample.txt | go run . --top 3      # reads stdin when given no file
| rank | word | count |
|-----:|------|------:|
|    1 | the  |    42 |
...
```

## Functional requirements

### F1 — Input +

- `wordfreq <file>` reads from the named file.
- `wordfreq` with **no file argument** reads from **stdin**, so `cat x.txt | wordfreq` works. Detect this by checking whether a non-flag argument was supplied.
- Opening a non-existent file prints a clear error to **stderr** and exits with a non-zero status code (`os.Exit(1)`). It must *not* panic.

### F2 — Counting +

- Split input into words on Unicode whitespace (use `strings.Fields` or a `bufio.Scanner` with `bufio.ScanWords`).
- Normalize each word: lowercase it and strip surrounding punctuation, so `"Cat,"`, `"cat"`, and `"(cat)"` all count as `cat`. (Reuse the `NormalizeWord` idea from Exercise 3.)
- Tokens that normalize to the empty string (pure punctuation like `"---"`) are skipped, not counted as an empty word.
- Count with a `map[string]int`.

### F3 — Ranking +

- Produce the top *N* words by frequency, most-frequent first.
- **Ties broken alphabetically** (so output is deterministic and testable — never depend on map iteration order).
- If *N* exceeds the number of distinct words, print all of them (clamp, do not error).

### F4 — The `--top N` flag +

- Default *N* is **20**.
- `--top N` overrides it. Parse and validate with the standard library `flag` package (or your Exercise 3 `ParseTopN`); a non-positive or non-numeric value is a clear error to stderr and a non-zero exit.

### F5 — Output +

- Print a GitHub-flavoured Markdown table with columns `rank | word | count`, the rank and count right-aligned (`-----:`), the word left-aligned.
- Output goes to **stdout**; errors and diagnostics go to **stderr**. (This separation matters: `wordfreq big.txt > report.md` must produce a clean `report.md` with no error text in it.)

### F6 — Tests

- The counting/ranking logic lives in an `internal/` package and is covered by a **table-driven test suite** with named subtests.
- Cover at least: empty input, single repeated word, ties broken alphabetically, *N* larger than the vocabulary, punctuation stripping, and a pure-punctuation token that gets skipped.
- The package is clean under `go vet ./...` and `staticcheck ./...`, and `go test ./...` is green.

### F7 — The binary

- `CGO_ENABLED=0 go build -o wordfreq` produces a static binary.
- The `README.md` records its size (`ls -lh`) and a proof it has no dynamic dependencies (`ldd` on Linux, or a `GOOS=linux` cross-build inspected with `file`).

## Non-functional requirements

### NF1 — Idiomatic Go +

- File-level package layout: `main.go` (the CLI: flags, I/O, exit codes) and `internal/count/count.go` (the pure logic: count, rank). The pure logic takes a `string` (or an `io.Reader`) and returns data — it does no I/O and calls no `os.Exit`, so it is trivially testable.
- Every error is checked; no error is silently discarded. The program never `panic`s on bad input — bad input is an `error` returned and reported.
- `defer f.Close()` immediately after a successful `os.Open`.

### NF2 — Streaming-friendly (stretch-ready) +

- Prefer reading via a `bufio.Scanner` so the tool does not load a 1 GB file entirely into memory at once. (Counting into a map still holds the vocabulary in memory, but not the whole file text.)

## Stretch goals

1. **`--min-count N`.** Add a flag that drops words appearing fewer than N times before ranking. Add a table case.
2. **`--ignore-stopwords`.** Add a flag that excludes common English stop words (`the`, `of`, `and`, …) from the count, reading the stop-word list from an embedded file with `//go:embed` (a preview of how Go bundles static assets into the binary — <https://pkg.go.dev/embed>).
3. **Benchmark the hot path.** Add a `BenchmarkTop` over a large input and run `go test -bench . -benchmem`. Report allocations per operation. Then try the two-pass count-first allocation pattern you read in Challenge 2 and measure whether it helps. (This previews Week 4 and Week 8.)
4. **Read from many files.** Accept multiple file arguments (`wordfreq a.txt b.txt c.txt`) and aggregate the counts across all of them. Decide and document how an unreadable file mid-list is handled (skip with a stderr warning, or fail fast?).
5. **Output formats.** Add `--format json` that emits the top-N as a JSON array instead of a Markdown table, using `encoding/json` (a preview of Week 5). Keep Markdown the default.
