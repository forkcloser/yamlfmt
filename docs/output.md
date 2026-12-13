# Output

The tool supports different output formats when writing to stdout/stderr. This can be configured through either a command line flag `-output_format` or through the `output_format` configuration field in the [config file](./config-file.md).

The following values are supported:

## `default`

Example:
```
The following formatting differences were found:

y.yaml:
  a:     a:
-  b: 1    b: 1
+
z.yaml:
  a:     a:
-  b: 1    b: 1
+
x.yaml:
  a:     a:
-  b: 1    b: 1
+
```

## `line`

Example:
```
x.yaml: formatting difference found
y.yaml: formatting difference found
z.yaml: formatting difference found
```

## `gitlab`

Generates a [GitLab Code Quality report](https://docs.gitlab.com/ee/ci/testing/code_quality.html#code-quality-report-format).

Example:

```json
[
  {
    "description": "Not formatted correctly, run yamlfmt to resolve.",
    "check_name": "yamlfmt",
    "fingerprint": "a134d39f4bf29b4a8bf979fc00a7f7b7ed0e4f200da83bbe5eaae7e9b88b2a81",
    "severity": "major",
    "location": {
      "path": "needs_format.yaml",
      "lines": {
        "begin": 3,
        "end": 4
      }
    }
  }
]
```

Each file that is not formatted is one finding:

* `fingerprint` is a hash of the file's path and of its content, so two files that hold the same bytes are two findings.
* `location.path` is the path the file was found at, with forward slashes and without a leading `./`. GitLab expects a path relative to the repository: run `yamlfmt` from the repository's root, on relative paths.
* `location.lines` are the first and the last line of the file that formatting would change. Where formatting only adds lines, it is the line they would be added at.

To use in a GitLab CI pipeline, first write the Code Quality report to a file, then upload the file as a Code Quality artifact.
Abbreviated example:

```yaml
yamlfmt:
  script:
    - yamlfmt -dry -output_format gitlab . >yamlfmt-report
  artifacts:
    when: always
    reports:
      codequality: yamlfmt-report
```

With `-quiet`, the GitLab format will omit unnecessary whitespace to produce a more compact output.

With `-dry`, and when formatting, the report is always a JSON array: when no file differs, it is `[]`.
