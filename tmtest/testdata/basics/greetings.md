Greetings
=========

Each case is an input and the output `shout` produces from it.
The fixture is exercised by the tests of the tmtest package; `TESTMARK_REGEN=1 go test` rewrites the outputs.

[testmark]:# (hello/input)
```text
hello, world
```

[testmark]:# (hello/output)
```text
HELLO, WORLD
```

A case may span several lines.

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
