# lintx

Go analyzers for checks that complement the standard lint suite.

## Analyzers

- `dircycles`: flags cycles between sibling directory trees in a Go module and shows the package imports behind them.
- `parsedbounds`: flags potentially out-of-range constant indexes into results from `strings.Fields`, `strings.Split`, and regexp submatch methods.
- `specificerror`: flags Testify assertions in tests that only check that an error occurred, which pass for any rejection including the wrong one.
