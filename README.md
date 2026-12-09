go-testmark
===========

Do you need test fixtures and example data for your project, in a language agnostic way?

Do you want it to be easy to combine with documentation, and easy for others to read?

Do you want those fixtures to be easy to maintain, because they're programmatically parsable, and programmatically patchable?

Do you want to be able to display those fixtures and examples in the middle of the docs you're already writing?
(Are those docs already in markdown, and all you need is some glue code to make those code blocks sing?)

You're looking for `testmark`.  And you found it.

This is `go-testmark`, a library implementing a parser, a patcher, and a test runner for the `testmark` format,
which is itself a subset of markdown that you can use anywhere you're already using markdown.

It'll make your code blocks sing.

Read on:

---

- [The Testmark Format](#what-is-the-testmark-format)
	- [Examples](#testmark-format-by-example)
	- [Purpose](#the-purpose-of-testmark)
- [Implementations](#implementations)
	- [go-testmark](#go-testmark)
	- [js-testmark](#js-testmark)
	- [rust-testmark](#rust-testmark)
	- [python-testmark](#python-testmark)
	- [your-language-here-testmark](#your-language-here-testmark)
- [Using go-testmark](#using-go-testmark)
	- [The workflow](#the-workflow)
	- [tmtest: fixture files as subtests](#tmtest-fixture-files-as-subtests)
	- [check: compare or regenerate, in a loop you own](#check-compare-or-regenerate-in-a-loop-you-own)
	- [patch: rewrite hunks from a tool](#patch-rewrite-hunks-from-a-tool)
	- [document: read hunks](#document-read-hunks)
- [Migrating from v1](#migrating-from-v1)
- [License](#license)
- [Acknowledgements](#acknowledgements)

---


What is the testmark format?
----------------------------

Testmark is a very simple, and language-agnostic, format.
It's also a subset of markdown.
Your markdown documents can also be testmark documents!

Testmark data is contained in a markdown codeblock -- you know, the things that start and end with triple-backticks.

Testmark data is labled by a markdown comment.

This means you can easily embed large blocks of data in a markdown file,
and give them whatever label is appropriate,
and do this seamlessly in a document you're also writing for a human audience.

This makes for great development of test fixtures, specs, and documentation, all in one.

### testmark format by example

You see markdown code blocks all the time.  They render like this:

[testmark]:# (this-is-testmark-btw)
```json
{"these things": "you know?",
 "syntax highlighed, typically": "etc, etc"}
```

That right there?  That was also testmark fixture data.

Check out the "raw" form of this page, if you're looking a rendered form.
There's a specially structured "comment" in markdown which is tagging that markdown code block,
marking it as testmark data, and giving it a name.

The comment looks like this:

```
[testmark]:# (the-data-name-goes-here)
```

... and then the triple-backticks go right after that.
Data follows until the next line starting with triple-backticks, as is usual in markdown.

So, in total, it looks like this:

```
	[testmark]:# (the-data-name-goes-here)
	```text
	this is your data block
	as big as you like
	```
```

That's it.

Check out the [testdata/example.md](testdata/example.md) file (and other files in that directory) for more examples.
Be sure to mind the [raw form of the file](https://raw.githubusercontent.com/warpfork/go-testmark/master/testdata/example.md) too.

### the purpose of testmark

Formats for test fixtures and example data are extremely useful.
Some kind of language-agnostic format is critically important any time you're working on a project that involves codebases in more than one language, or any kind of networked interoperability.

Yet, picking a format (and getting people to agree on it) is hard.  And then getting it in your documentation is hard.

And then *maintaining* the fixtures and your documentation is hard, because you're typically stuck between two choices that are both bad:
either you can put some very ugly fixture formats in your documentation (and eventually realize that most users won't read them anyway, because of the eyeburn);
or you can maintain the fixtures and documentation separately,
while manually putting very pretty examples in the middle of your documentation (but then fail to make them load-bearing, so eventually coderot strikes,
and now your documentation misleads users, and adoption drops and frustration rises, and oh dear).

**Testmark is meant to solve all of these things.**

- Because testmark is "just markdown", you can easily use it together with other things that are already markdown.  That means including in documentation, websites, etc.
- Because you can intersperse markdown and prose with the code blocks, you can make good, readable, living and verifiable documentation, directly intertwined with your test data.
  It's great for commenting; it's great for docs.  People will actually read this!  And you have full control over the formatting and presentation.  Annotate things however you like.
- Because testmark is "just markdown", you can probably conclusively leap past a lot of bikeshedding conversations about test fixture data formats.
  Markdown isn't great, but good heavens is it useful, and ubiquitous.  Your colleagues will probably agree.
- Because testmark is "just markdown", you get all the other tools that work on markdown, for free.  For example, that tasty, tasty syntax highlighting.
  There's no smoother way to getting pretty example data on a website and getting it directly used in tests at the same time.
  (No fancy website or publishing tool pipeline needed, either.  You can just use github readme files -- just like this one!)
- Because testmark is "just markdown", you can probably hand people links that jump them directly to headings in your fixtures files.
  Users who need those references will appreciate this; you who authors the fixtures and specs will probably take joy from being able to point directly at your latest work.
- Because more than one code block can be in a file, and you can tag them with names, you can cram many fixtures in one file.  (Or not.  Up to you.)
- Because it's machine-parsable, we can have tools and libraries that programmatically update the data blocks, too.
  And because testmark interacts with the markdown format in a very deterministic and well-bounded way, your markdown prose stays exactly where you put it, too.
  Easy fixture maintenance and automation, _and_ good human readability?  Yes, we _can_ have both.

tl;dr: deduplicate the work of spec fixtures and docs, both saving time, and getting more confident in the results, simultaneously.

### parsing testmark is easy

See [README_parsing](README_parsing.md) if you would like to write a testmark parser in another language.
It's _extremely_ straightforward.


Implementations
---------------

Testmark has implementations in a variety of languages already!

### go-testmark

It's right here :) https://github.com/warpfork/go-testmark/

### js-testmark

Check out https://github.com/rvagg/js-testmark/ !

### rust-testmark

Check out https://github.com/bsundsrud/rust-testmark !

### python-testmark

Check out https://github.com/iameru/python-testmark !

### your-language-here-testmark

It is _extremely easy_ to write new testmark parsers.

The average time taken to produce a testmark library in a new language empirically appears to be about 5 hours.
It's significantly less than a day's work.

See [README_parsing](README_parsing.md) for a guide.

Send us a note (or a PR to this list!) when you publish it!


Using go-testmark
-----------------

```
go get github.com/warpfork/go-testmark/v2
```

Here's a whole test file.
Every hunk named `SOMETHING/input` in any markdown file under `testdata/` becomes a subtest:
the hunk's body goes into your tool, and what comes out is checked against the hunk named `SOMETHING/output`.

```go
package mytool_test

import (
	"testing"

	"github.com/warpfork/go-testmark/v2/tmtest"
)

func TestFixtures(t *testing.T) {
	tmtest.Run(t, "testdata/*.md", tmtest.Rule{
		Match: "*/input",
		Exercise: func(t *testing.T, c *tmtest.Case) {
			c.Hunk("output").Check(mytool.Run(c.Trigger().Body()))
		},
	})
}
```

Adding a case is adding two blocks to a markdown file.

### the workflow

Write the input, and an empty block for the output to go in:

```
	[testmark]:# (greeting/input)
	```text
	hello, world
	```

	[testmark]:# (greeting/output)
	```text
	```
```

Run `go test`.  It fails, and shows a diff of what your tool produced against the empty block.

Run `TESTMARK_REGEN=1 go test`.  The output gets written into the block.

Read it with `git diff`.  If it's right, commit it.

Later, when the tool's output changes on purpose, it's the same: regen, read the diff, commit.
The diff is the review.

Regen fills blocks; it never creates them, so a typo in a hunk name is reported rather than materialized.

### tmtest: fixture files as subtests

[`tmtest`](https://pkg.go.dev/github.com/warpfork/go-testmark/v2/tmtest) is the package in the test above, and the only one most tests import.
It parses each file, matches rules to hunks, runs each case as a subtest, and writes the file back under `TESTMARK_REGEN`.
A case can read and check as many hunks as it likes, and an optional hunk is `c.Hunk("trace").Exists()`.
It fails closed: a hunk no case uses, a file whose hunks no rule matches, and a rule that matches nothing are each failures, so a typo can't pass by running nothing.
[`testdata/cases.md`](testdata/cases.md) is a fixture of that shape, and [`example_test.go`](example_test.go) runs it.
For a layout one glob doesn't reach (fixtures in several directories, say), `RunFiles` takes a list of paths you build yourself.

### check: compare or regenerate, in a loop you own

Import [`check`](https://pkg.go.dev/github.com/warpfork/go-testmark/v2/check) when your cases come from somewhere other than a fixture file's hunks (a Go table, say) and only the expectations live in markdown.
A `Checker` wraps one document; `Check(name, actual)` returns an error carrying a diff, or under `TESTMARK_REGEN` stages the new body instead; `WriteBack` writes the file.
You own the loop, the cleanup, and the reporting; the package doc shows the wiring.

### patch: rewrite hunks from a tool

Import [`patch`](https://pkg.go.dev/github.com/warpfork/go-testmark/v2/patch) for a program that computes hunk contents and writes them back, outside of any test.
Stage bodies into an `Accumulator` (`Stage` for a hunk the document has, `StageNew` for one it lacks), then `Apply` gives the document's new text.
Everything that isn't a staged body passes through byte-for-byte, so your prose stays exactly as you wrote it.

### document: read hunks

Import [`document`](https://pkg.go.dev/github.com/warpfork/go-testmark/v2/document), or the module's [root package](https://pkg.go.dev/github.com/warpfork/go-testmark/v2) which re-exports it, to read a file and nothing more.
`ReadFile` gives a `Document`; `Hunks()` ranges over it in document order, and `Hunk(name)` looks one up.
Parsing fails closed: anything that looks like testmark but isn't well-formed is an error, not a skipped hunk.


Migrating from v1
-----------------

v2 is a new module path, `github.com/warpfork/go-testmark/v2`, split into the packages above; the `v0.x` tags keep serving v1.
Most v1 test harnesses were a loop over `BuildDirIndex` with a check of the regen flag, and in v2 that whole harness is the `tmtest` test above.
Everything else maps like so:

| v1 | v2 |
| --- | --- |
| `testmark.Parse`, `testmark.ReadFile` | same names, in `document` and in the root package |
| `Document.DataHunks` | `Document.Hunks()` |
| `Document.HunksByName[name]` | `Document.Hunk(name)`, which never returns nil; `Exists()` replaces the map's `ok` |
| `Hunk.Name`, `Hunk.Body`, `Hunk.InfoString` fields | `Name()`, `Body()`, `InfoString()` methods; `Body()` is a `string` |
| `testmark.Patch(doc, hunks...)` | `patch.Accumulator` (`Stage`, `StageNew`) and `patch.Apply` |
| `PatchAccumulator.WriteFileWithPatches` | `check.Checker.WriteBack` |
| the `-testmark.regen` flag and `testmark.Regen` | the `TESTMARK_REGEN` environment variable; `check.RegenMode()` reads it |
| `suite.Manager` | `tmtest.Run` |
| `Document.BuildDirIndex`, `DirEnt` | `tmtest.Case`: the directory is the case, and `c.Hunk("output")` is its entry |
| `testexec`, `fs` | removed; no replacement |



License
-------

SPDX-License-Identifier: Apache-2.0 OR MIT


Acknowledgements
----------------

This is probably inspired by a lot of things.  (Mostly my own failings.  But hey.  Those *do* teach you something.)

- It's probably inspired heavily by rvagg's work on making IPLD Schema DSL parsers, which could parse content out of markdown codeblocks, and did this for similar "being able to embed the real data in the docs is cool" reasons.
  (That work differs slightly, in that that system just ran with the code block syntax tag hint, and also, has no patching capabilities, and also, aggregated all the data rather than making it accessible as named blocks.  But the goals and reasons are very similar!)
- It's probably inspired a bit by campoy's [`embedmd`](https://github.com/campoy/embedmd) tool.
  (That work uses markdown comments in a similar way.  Testmark differs in that it's meant for programmatic patching rather than use as a file-wangling tool, and also programmating reading; and that it treats the markdown file as the source of truth, rather than a terminal output.)
- It's influenced by "[taffy](https://github.com/warpfork/go-taffy)", another test fixture format I wrote not long before this one.
  (Taffy didn't get very far.  It was special for no reason.  Technically, it's "more correct" than testmark, because you can put *any* data in it.  But: describing things attractively within the taffy format was basically impossible.  That turns out to kill.  This lesson informed the idea for testmark.)
- It's also influenced by an even older attempt at test fixture format called [wishfix](https://github.com/warpfork/go-wish/blob/master/wishfix/format.md) ([example](https://github.com/polydawn/repeatr/blob/d581713218bad916aee5b67a55e93806bb8873f2/examples/hello-cached.tcase)).
  (You can see the "it should be attractive" rule applied more strongly in wishfix than in taffy; and yet, still, a lack of flexibility about formatting.  The lesson to learn was again: don't be special; just use a format that's already capable of being decorative.)
- Probably other things as well.  A lot of test fixture formats have passed, however briefly, through my brain over the years.  My apologies for any acknowledgements forgotten.
