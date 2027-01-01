# Configuration File

## Config File Discovery

The config file is a YAML file that contains a valid yamlfmt configuration. yamlfmt will automatically search for files with the following names; the first present wins, in this order:

  - `.yamlfmt`
  - `yamlfmt.yml`
  - `yamlfmt.yaml`
  - `.yamlfmt.yaml`
  - `.yamlfmt.yml`

You can also pass a config file to yamlfmt using the `-conf` flag. When using the `-conf` flag, the config file can be named anything.
When not using one of the config file flags, it will be automatically discovered in the following priority order:

1. Specified in the `-conf` flag (if this is an invalid path or doesn't exist, the tool will fail)
1. A config file in the current working directory
1. The first config file found up the tree step by step from the current working directory
1. A `yamlfmt` folder with a config file in the system config directory (`$XDG_CONFIG_HOME`, `$HOME/.config`, `%LOCALAPPDATA%`) e.g. `$HOME/.config/yamlfmt/.yamlfmt`. A variable that is empty counts as not set, and a `$XDG_CONFIG_HOME` that is not an absolute path is ignored.

If none of these are found, the tool's default configuration will be used.

### Config File Discovery Caveats

If the flag `-global_conf` is passed, all other steps will be circumvented and the config file will be discovered from the system config directory. See [the command line flag docs](./command-usage.md#configuration-flags).

In the `-conf` flag, the config file can be named anything. As long as it's valid YAML, yamlfmt will read it as a config file. This can be useful for applying unique configs to different directories in a project. The automatic discovery paths do need to use one of the known names.

In the `-print_conf` flag, merged config values will be printed.

## Command

The command package defines the main command engine that `cmd/yamlfmt` uses. It uses the top level configuration that any run of the yamlfmt command will use.

### Configuration

A key is read in whatever case it is written. A key that names no setting, at the top level or under `formatter`, in the file or in the `-formatter` flag, fails the run and is named in the error, and so do two keys that name one setting in two cases: a mistyped key is not a setting left at its default.

| Key                      | Type           | Default      | Description |
|:-------------------------|:---------------|:-------------|:------------|
| `line_ending`            | `lf` or `crlf` | `lf` | Write the file with "lf" or "crlf" line endings. The formatter's own `line_ending`, where it is set, stands in place of this one. Any other value fails the run. |
| `doublestar`             | bool                | false         | Use [doublestar](https://github.com/bmatcuk/doublestar) for include and exclude paths. (This was the default before 0.7.0) |
| `continue_on_error`      | bool                | false         | Continue formatting and don't exit with code 1 when there is an invalid YAML file found. |
| `match_type`             | `standard`, `doublestar` or `gitignore` | `standard` | Controls how `include` and `exclude` are interpreted. Any other value fails the run. See [Specifying Paths][] for more details. |
| `include`                | []string            | []            | The paths for the command to include for formatting. See [Specifying Paths][] for more details. |
| `exclude`                | []string            | []            | The paths for the command to exclude from formatting. See [Specifying Paths][] for more details. |
| `gitignore_excludes`     | bool                | false         | Exclude the files git ignores by the gitignore files of the repository. This is in addition to the patterns from the `exclude` option. See [Specifying Paths][] for more details. |
| `gitignore_path`         | string              | `.gitignore`  | The name of the gitignore file of every directory, or the path of one gitignore file. See [Specifying Paths][] for more details. |
| `regex_exclude`          | []string            | []            | Regex patterns to match file contents for, if the file content matches the regex the file will be excluded. Use [Go regexes](https://regex101.com/). |
| `extensions`             | []string            | `[yaml, yml]` | The extensions to use for standard mode path collection. See [Specifying Paths][] for more details. |
| `formatter`              | map[string]any      | `type: basic` | Formatter settings. See [Formatter](#formatter) for more details. |
| `output_format`          | `default`, `line` or `gitlab` | `default` | The output format to use. Any other value fails the run. See [Output docs](./output.md) for more details. |

## Formatter

Formatter settings are specified by giving a formatter type in the `type` field, and specifying the rest of the formatter settings in the same block. For example, to get a default `basic` formatter, use the following configuration:
```yaml
formatter:
  type: basic
```
To include other settings for the basic formatter, include them in the same `formatter` block.
```yaml
formatter:
  type: basic
  include_document_start: true
```
To change to a different formatter, you can change the `type`:
```yaml
formatter:
  type: kyaml
```
Keep in mind that each formatter has its own distinct set of configuration, and attempting to provide options for one formatter to another will cause `yamlfmt` to fail.

## Basic Formatter

The `basic` formatter is the default formatter that takes the data provided, serializes it with a fork of [gopkg.in/yaml.v3][1] and encodes it again. This provides a consistent output format that is very opinionated with some minor tweak options.

### Configuration

| Key                         | Type           | Default | Description |
|:----------------------------|:---------------|:--------|:------------|
| `indent`                    | int            | 2       | The indentation level in spaces to use for the formatted YAML, from 2 to 9. 0 is written as 4, and any other value outside that range as 2. |
| `include_document_start`    | bool           | false   | Include `---` at document start. A start marker with a comment on its line is written whatever this option, and so is an end marker `...` with a comment on its line, before it among end markers in a row, or after it at the end of the file: the comments stay there. |
| `line_ending`               | `lf` or `crlf` | `lf` | Write the file with "lf" or "crlf" line endings. Where it is not set, the global `line_ending` is used. Any other value fails the run. |
| `retain_line_breaks`        | bool           | false   | Keep the empty lines of the file: between entries, around comments and document markers, at its start and at its end. Each is written where a comment in its place is ([see note below](#retain_line_breaks)), and no empty line is added outside a scalar. An empty line inside a scalar is the scalar's content, and is kept with or without this option. |
| `retain_line_breaks_single` | bool           | false   | (NOTE: Takes precedence over `retain_line_breaks`) As `retain_line_breaks`, with one empty line kept for a run of them. |
| `disallow_anchors`          | bool           | false   | If true, reject any YAML anchors or aliases found in the document. |
| `max_line_length`           | int            | 0       | Set the maximum line length ([see note below](#max_line_length)). if not set, defaults to 0 which means no limit. |
| `scan_folded_as_literal`    | bool           | false   | Option that will preserve newlines in folded block scalars (blocks that start with `>`). |
| `indentless_arrays`         | bool           | false   | Render `-` array items (block sequence items) without an increased indent. |
| `drop_merge_tag`            | bool           | false   | Assume that any well formed merge using just a `<<` token will be a merge, and drop the `!!merge` tag from the formatted result. |
| `pad_line_comments`         | int            | 1       | The number of padding spaces to insert before line comments, a comment alone on the line of a sequence dash among them. 0 and negative values are written as 1. |
| `preserve_comment_indents`  | bool           | false   | Keep each line comment at the same column it had in the source. If the reformatted content would collide with the comment, use `pad_line_comments` spaces instead. |
| `trim_trailing_whitespace`  | bool           | false   | Trim trailing whitespace from lines. What a scalar holds is never trimmed: the spaces that end a line of a block scalar are its content, and stay. |
| `eof_newline`               | bool           | false   | Always add a newline at end of file. Useful in the scenario where `retain_line_breaks` is disabled but the trailing newline is still needed. |
| `array_indent`              | int            | = indent | Set a different indentation level for block sequences specifically. A value at the end of an integer's range, with which a sequence's column cannot be counted, is an error and the file is left as it is. |
| `indent_root_array`         | bool           | false   | Tells the formatter to indent an array that is at the lowest indentation level of the document. |
| `disable_alias_key_correction` | bool        | false   | Disables functionality to fix alias nodes being used as keys. See #247 for details. |
| `force_array_style`         | `flow`, `block`, or empty | empty   | If set, forces arrays to be output in a particular style, either `flow` (`[]`) or `block` (`- x`). If unset, the style from the original document is used. With `block`, a flow mapping (`{}`) that holds an array is written in block style too, as an array inside one cannot be; an array with no item stays `[]`. |
| `force_quote_style`         | `single`, `double`, or empty | empty   | If set, forces all nodes with quotes into either single `'` or double `"` quotes, the quotes the formatter itself gives a value it cannot write without them included. A value single quotes cannot hold stays in double quotes. |

### Additional Notes

#### `max_line_length`

It's not perfect; it uses the `best_width` setting from the [gopkg.in/yaml.v3][1] library. If there's a very long token that extends too far for the line width, it won't split it up properly. I will keep trying to make this work better, but decided to get a version of the feature in that works for a lot of scenarios even if not all of them.

#### `retain_line_breaks`

An empty line is read as a line of the comment that stands there, or as a comment of its own, and is written where that comment is. Where a comment is moved or lost, an empty line in its place, or right after it, is too:

- between a sequence dash or a `?` and, on a later line, a scalar, a flow collection or the tag or anchor line of a block collection, it is written above the dash or the `?`;
- before the colon of an entry written with a `?`, it is written after the colon;
- after the marker of a last document that holds nothing, it is written before the marker, and not written when the document before ends in a block scalar that keeps its trailing lines (`|+`, `>+`), where it would be one more of them ([#252](https://github.com/forkcloser/yamlfmt/issues/252)).

#### Directives

The formatter keeps directives: each `%YAML` and `%TAG` line, and each line of a directive YAML gives no meaning to, is written back before the `---` of its document, in the order it was in, with the comment over it and the comment on its line, and a tag written with a `%TAG` handle keeps a handle. A directive after another document is written after a `...`, which it needs.

The formatter reads every document as [YAML 1.2](https://yaml.org/spec/1.2.2/), whatever its `%YAML` directive says: a version from 1.1 on in the first major version, such as `%YAML 1.1`, `%YAML 1.2` or `%YAML 1.3`, is written back as it is, and any other version is an error.

## KYAML Formatter

The `kyaml` formatter reads any YAML file and writes it in the [KYAML style](https://kubernetes.io/docs/reference/encodings/kyaml/). It is the basic formatter with the rules of that style set in place of its options:

* every document starts with `---`;
* every mapping and every sequence is written in flow style, with each entry on a line of its own, indented by two, and a comma after the last one too; an empty one is `{}` or `[]`;
* a sequence whose items are all mappings or sequences is written against them (`[{`, `}, {`, `}]`), unless an item has a comment before or after it;
* every string is written in double quotes, and one that holds a line feed with each of its lines on a line of its own;
* a key that is a string is written with no quotes when it is made of letters and numbers of any script and underscores, with dashes, dots and slashes between them, and spells no boolean, null, number or date, in any letter case and with or without its underscores (`1a`, `10-config`, `café` have none; `no`, `on`, `y`, `True`, `nulL`, `inf`, `_10`, `2001-12-14` are quoted).

The style changes how a document is written, and nothing of what it holds. A scalar that is no string is written as it is: a number, a boolean, a null, a date, as a value or as a key. Comments, anchors and aliases, tags, merge keys (`<<`) and keys that are sequences or mappings are kept, and no document the basic formatter reads is refused. A file that holds no document, such as one of comments only, is left as it is, but for its line endings.

The Kubernetes encoder of KYAML writes a document as JSON holds it: it copies what an alias names, turns a date and a key that is no string into strings, and drops tags. This formatter does none of that, so that what it writes reads back as what it read.

It writes a key with or without quotes as that encoder does, and quotes these besides, which the encoder leaves with none and a YAML reader takes for something other than a string, or fails on:

* a number too large for 64 bits (`0xFFFFFFFFFFFFFFFFF`, `1e999`);
* a boolean word spelled with a letter that folds to an ASCII one (`yeſ`, `oﬀ`);
* `0b` or `0o` before a signed number (`0b-1`), which a reader built on go-yaml v3 takes for a number;
* `0x` or `0b` before underscores alone (`0x_`), and the shape of a date the calendar does not have (`2001-02-30`), on both of which PyYAML fails;
* 29 February of a year that is a leap year by the Julian calendar alone (`1500-2-29`), a date to Ruby.

It takes none of the [Basic Formatter config options](#configuration), and `yamlfmt` fails if you give it one. `line_ending` alone is its own too: the file is written with it, or with the global `line_ending` where it is not set.

[1]: ../pkg/yaml/
[Specifying Paths]: ./paths.md
