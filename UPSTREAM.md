# Upstream

Fork of https://github.com/google/yamlfmt (`main`).

- Forked from: [`dea0b79`](https://github.com/google/yamlfmt/commit/dea0b791be9796b82c2e7cf6864cb7dc36023d0b), committed 2026-10-13
- Reviewed through: [`dea0b79`](https://github.com/google/yamlfmt/commit/dea0b791be9796b82c2e7cf6864cb7dc36023d0b), reviewed 2026-10-14

## Incorporated

| Upstream commit | Here | What |
|---|---|---|

## Not incorporated

| Upstream commit | Why |
|---|---|

## Changes upstream does not have

| Change | Here |
| --- | --- |
| `ConsecutiveEngine` reports a path given twice instead of formatting it twice | https://github.com/forkcloser/yamlfmt/pull/2 |
| `preserve_comment_indents` keeps line comments at their source column | https://github.com/forkcloser/yamlfmt/pull/3 |
| `exclude` matches paths, not strings, in the default collector | https://github.com/forkcloser/yamlfmt/pull/4 |
| `line_ending` defaults to `lf` on every platform | https://github.com/forkcloser/yamlfmt/pull/5 |
| Retaining line breaks leaves block scalars' blank lines alone | https://github.com/forkcloser/yamlfmt/pull/21 |
| The emitter keeps a folded scalar's more-indented line as it is | https://github.com/forkcloser/yamlfmt/pull/25 |
| Retaining line breaks leaves quoted and plain multi-line scalars alone | https://github.com/forkcloser/yamlfmt/pull/26 |
| Retaining line breaks keeps an input's missing final newline | https://github.com/forkcloser/yamlfmt/pull/27 |
| Retaining line breaks keeps a block scalar's trailing lines of spaces | https://github.com/forkcloser/yamlfmt/pull/28 |
| The emitter keeps a block scalar's leading empty line | https://github.com/forkcloser/yamlfmt/pull/29 |
| An empty document keeps its marker and its comments | https://github.com/forkcloser/yamlfmt/pull/30 |
| `gitignore_excludes` finds the repository's gitignore and matches from it | https://github.com/forkcloser/yamlfmt/pull/31 |
| The configuration lookup is deterministic and does not dereference a failed stat | https://github.com/forkcloser/yamlfmt/pull/32 |
| The `line` and `gitlab` outputs report each file's own finding | https://github.com/forkcloser/yamlfmt/pull/33 |
| An `Unmarshaler` that wraps a `*TypeError` reports type errors, not a hard failure | https://github.com/forkcloser/yamlfmt/pull/34 |
| The empty value of a flow-sequence pair is positioned on the token after the `:`, as libyaml does | https://github.com/forkcloser/yamlfmt/pull/49 |
| The configuration decodes through the vendored YAML library instead of mapstructure | https://github.com/forkcloser/yamlfmt/pull/53 |
| `-kyaml` replaces the configured formatter and keeps the rest of the configuration | https://github.com/forkcloser/yamlfmt/pull/56 |
| `-formatter type=` takes any value as a formatter name instead of panicking on a number or a bool | https://github.com/forkcloser/yamlfmt/pull/56 |
| A `%YAML 1.2` directive is accepted, as libyaml accepts it | https://github.com/forkcloser/yamlfmt/pull/58 |
| A null written as a mapping key or inside a flow collection is `null`, not `''`; a comment after a key under CRLF heads the next key as under LF; a head comment left pending by a value written on its key's line is the mapping's foot; a keep-chomped block scalar before a foot comment is not separated from it; an empty block scalar's foot attaches as a plain scalar's; an explicit null key's foot at the root is the document's; a flow mapping's foot takes no comma; an empty document's comment on its marker line stays on it; a null sequence item takes the head comments before it | https://github.com/forkcloser/yamlfmt/pull/62 |
| A local tag whose suffix is an escaped `!` (`!%21`) is written back as it parsed, not as the bare `!!`; a block scalar whose content opens with a tab carries an indentation indicator, as one opening with a space does | https://github.com/forkcloser/yamlfmt/pull/65 |
| Comments keep their place over passes: an empty node takes the comments pending for it, a block collection's properties line carries its line comment, a foot is one block adjacent to its data, a foot pending at the next entry is the prior entry's, a document foot is written adjacent after a scalar or sequence root and apart after a mapping root or a nested leaf, a head is set apart from a nested block and from a written marker, the block scalar indicator is the content's indentation past its parent, an anchored null is not an empty document; FuzzFormat judges idempotence on comments | https://github.com/forkcloser/yamlfmt/pull/85 |
| An exclude pattern of the doublestar collector is matched against the path in the pattern's own form, relative to the working directory or absolute, so a relative exclude meets an absolute include and the reverse | https://github.com/forkcloser/yamlfmt/pull/86 |
| The parser reads YAML 1.2 where it changed the document: a `!` tag is kept and makes a scalar a string; a document's own block scalar may start at column 0; in a flow collection `?` and `:` indicate only where YAML says, a pair may have an empty key, and a flow mapping's key may have its colon on a later line; an anchor's name ends at a blank or a flow indicator; a tag shorthand ends at a flow indicator; a block scalar's last line of blanks keeps its break; the scanner refuses a token that takes no input | https://github.com/forkcloser/yamlfmt/pull/129 |
| The kyaml formatter refuses a document in which an anchor's node holds an alias to it (`a: &a [*a]`), which has no KYAML form; the encoder followed the alias until the stack ran out | https://github.com/forkcloser/yamlfmt/pull/147 |
| `pad_line_comments` pads a comment on the line of a sequence dash whose item starts on the next line (upstream's https://github.com/google/yamlfmt/issues/208) | https://github.com/forkcloser/yamlfmt/issues/93 |
| A comment on a line of its own between two block tokens is placed by its column and its order among the content, where go-yaml v3 splits a run of comments at its first empty line within a look-ahead of 512 bytes, and writes a comment in another collection than the one it was read in or after one it preceded | https://github.com/forkcloser/yamlfmt/pull/368 |
| A comment inside a flow collection is placed by the tokens around it: before a closing bracket or the comma after an entry it is that entry's foot, anywhere else it heads the content after it, and the one on the line of an opening bracket heads the first entry; go-yaml v3 places it by the first empty line within a look-ahead of 512 bytes, writes it outside the collection it was read in, and loses the one before a comma that ends a collection | https://github.com/forkcloser/yamlfmt/pull/370 |
| A comment at the end of a line stays on that line: the one after a value indicator is the key's and is written there, the value taking the next line; the one after a dash that holds nothing is the null entry's; the one on an explicit key's tag or anchor line stays on it; and the scan for it has no bound. go-yaml v3 gives a key's line comment to a scalar value, written after the value, and drops it when the value has one; looks for a line comment within 512 bytes; and makes the comment after a dash alone the head of what follows | https://github.com/forkcloser/yamlfmt/pull/371 |
| The comments before the tag or anchor line of a block collection are that collection's head, written over that line, and the properties take the line under a key that has a comment; go-yaml v3 gives the start of a block collection no pending comment but the one split off over an entry, so those comments go to the first entry and are written under the properties line | https://github.com/forkcloser/yamlfmt/pull/372 |
| The comment on the line of a start marker is the document's line comment, written on the marker's line, and the marker is written for it under every configuration; after a directive or an end marker no comment is a foot; go-yaml v3 gives a document's start no line comment, so that comment heads the first node and is written under the marker, and it reads a comment that an empty line follows as the foot of the token before it, a start marker included, written after the content | https://github.com/forkcloser/yamlfmt/pull/373 |
| A comment between an indicator alone on its line (a dash, the question mark of an explicit key, a value indicator that starts its line) and the node under it, and one between a node's tag or anchor and its content, has a place of its own on the node (`IndicatorComment`, `PropertiesComment`) and is written where it stood; go-yaml v3 has a head, a line and a foot comment only: it reads such a comment as the head or the line comment of the node or of its key, and writes it above the indicator, above the properties or after the content | https://github.com/forkcloser/yamlfmt/pull/377 |
| A comment between the bracket that opens a flow collection and what follows it, the first entry or the closing bracket, has a place of its own on the collection (`OpenComment`) and is written where it stood, after the bracket and under it; an empty collection with one is written on two lines. go-yaml v3 reads the comment of the bracket's line as the collection's line comment and writes it after the closing bracket, and reads those under the bracket as the head comment of the first entry | https://github.com/forkcloser/yamlfmt/pull/379 |
| A comment right under the empty lines a block scalar keeps (`\|+`, `>+`), or under a last line of blanks of any block scalar, follows the scalar as one right under any other content does: with an empty line after it, or where the document ends, it is the foot of the scalar's entry; go-yaml v3 counts those lines, which are the scalar's text, as lines between the scalar and the comment, which then heads the content after it, or is the document's foot where the document ends | https://github.com/forkcloser/yamlfmt/pull/380 |
| The comment on the line of a document's end marker, and the comments after it up to the last end marker of those in a row, have a place of their own on the document (`EndComment`) and are written on the marker's line and under it, the marker written for them; an end marker that ends nothing and has a comment is kept as a line of that comment (`EndMarkerLine`) and written as a marker; a document written as nothing is written with its start marker. go-yaml v3 reads the comment of an end marker's line with the token after the marker, as the next document's head comment or the document's foot comment, skips the markers that end nothing, and writes no end marker: the comment leaves the marker's line | https://github.com/forkcloser/yamlfmt/pull/382 |
| The comment on the line of a comma that starts its line in a flow collection has a place of its own on the node the comma ends (`CommaComment`) when that node has a line comment or a foot, and is written after the comma, on a line of its own; the comments between an entry and its comma are written before the comma when another entry follows; an empty key after its `?` and an empty value after its value indicator in a flow collection keep the comment of the indicator's line, inside the brackets. go-yaml v3 reads the comment after a comma as a line comment of the entry before it, joined to that entry's own on one line, leaves it pending after an empty value for the next node, and writes an entry's foot after its comma, where it reads back as the next entry's head | https://github.com/forkcloser/yamlfmt/pull/384 |
