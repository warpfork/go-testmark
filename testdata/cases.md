A fixture file with cases
=========================

This file is shaped the way the `tmtest` package reads one:
hunk names are paths, and the hunks sharing a prefix make up one case.
Here each case is an input and the uppercased output a test expects from it.

The test that runs this file is `TestFixtures` in `example_test.go` at the repository root.
`TESTMARK_REGEN=1 go test` rewrites the outputs.

[testmark]:# (greeting/input)
```text
hello, world
```

[testmark]:# (greeting/output)
```text
HELLO, WORLD
```

A case may hold several lines, and a file may hold several cases.

[testmark]:# (verse/input)
```text
the quick brown fox
jumps over the lazy dog
```

[testmark]:# (verse/output)
```text
THE QUICK BROWN FOX
JUMPS OVER THE LAZY DOG
```
