Tokenizer corpus: edge cases
============================

[testmark]:# (empty/doc)
```text
```

[testmark]:# (empty/tokens)
```text
```

A bang is not a token; the tokenizer rejects it.

[testmark]:# (bang/doc)
```text
hey!
```

[testmark]:# (bang/error)
```text
tokenize: "!" at offset 3
```
