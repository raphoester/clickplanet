# A command's `run` is a table of contents

**Every command-line tool splits its `main` into named stages with one job each.** The top-level `run` names the
stages and wires them together, and does nothing else. Never one `run` that parses, works and prints inline.

```go
func run(ctx context.Context, logger *slog.Logger) error {
    flags, err := parseFlags()
    if err != nil {
        return err
    }
    results, err := doWork(ctx, flags)
    if err != nil {
        return err
    }
    if !displayResults(results) {
        return errors.New("one or more checks failed")
    }
    return nil
}
```

- **`parseFlags` returns a typed config struct.** A raw `*string` flag value is never an argument downstream.
- **A work function returns values.** It does not write into a variable of an outer scope. The body of a goroutine is
  ideally one assignment: `results[i] = doOneUnit(...)`.
- **A display function returns a `bool` or a status.** It owns the output, not the errors: the caller decides what to
  do with its answer. A display that writes a file can fail, so it returns an `error` beside its `bool`.
- **A signature is honest**: a function that can fail returns an `error`, and one that cannot does not.
- **Package `main` stays thin**: `main`, `run`, the dispatch and nothing that does a stage's work. The stages live in
  packages of their own under `cmd/<tool>/internal/`, so nothing else can import them, and they import the work, never
  the reverse.
- **With subcommands, `run` parses, then picks the command**, and each command is its own short list of stages.
- **A dispatch names every value it acts on, and anything else is an error.** No `default:` that runs a command: an
  unexpected value would then do the last thing in the list, which in `cmd/clips` is posting.

`cmd/clips` is the model (see [The clips job](clips-job.md)). `cmd/api` is a server, not a tool: its `run` loads the
config and hands the modules to `cpbootstrap`.
