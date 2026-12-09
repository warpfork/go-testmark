Key schemas
===========

A schema is a list of required keys, one per line; a document is `key=value` lines.
Unifying reports which required keys the document has and lacks.

[testmark]:# (intro/comment)
```text
Comment hunks are prose for the reader; the test matches them so they count as used.
```

### a document that satisfies its schema

[testmark]:# (complete/schema)
```text
name
age
```

[testmark]:# (complete/compile)
```text
ok: 2 keys
```

[testmark]:# (complete/document)
```text
name=ada
age=36
```

[testmark]:# (complete/result)
```text
have: name, age
lack: none
```

[testmark]:# (complete/trace)
```text
require name: present
require age: present
```

### a document missing a key, without a trace

[testmark]:# (partial/schema)
```text
name
age
```

[testmark]:# (partial/compile)
```text
ok: 2 keys
```

[testmark]:# (partial/document)
```text
name=bob
```

[testmark]:# (partial/result)
```text
have: name
lack: age
```

### a schema that does not compile

[testmark]:# (broken/schema)
```text
name
first name
```

[testmark]:# (broken/compile)
```text
error: line 2: key "first name" contains a space
```
