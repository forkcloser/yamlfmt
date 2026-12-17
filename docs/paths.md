# Paths

`yamlfmt` can collect paths in three modes: Standard, Doublestar, and Gitignore. The `match_type` option allows you to select between the modes, using the values `standard`, `doublestar`, and `gitignore`.

## Standard (default)

In standard path mode, you can specify a file or directory path directly. If specifying a file, it will simply include the file. If specifying a directory, it will include every file with the correct extension (as specified in `extensions`, default is `yml` and `yaml`).

A symbolic link to a directory, given by name, is the directory it leads to. One found in a directory is not followed.

A file found in a directory is left out when it is a FIFO, a device or a socket, or a symbolic link to one or to a directory: only a path given by name is read whatever it is.

This mode does *not* support wildcards, aka. globbing. That means with `*.yaml` yamlfmt will look for a file named asterisk dot yaml. If you require globbing, use the [Doublestar mode](#doublestar) instead.

## Doublestar

In Doublestar mode, paths are specified using wildcard patterns explained in the [doublestar](https://github.com/bmatcuk/doublestar) package. It is almost identical to bash and git's style of glob pattern specification.

A pattern descends into the directories of a tree, not into its symbolic links to directories: a file is found once, by its own path. A link written in the pattern before its first wildcard is followed, as a path given by name.

A pattern yields files: what it matches is left out when it is a directory, a FIFO, a device or a socket, or a symbolic link to one. A path with no wildcard in it is a path given by name, and is read whatever it is.

To enable the doublestar mode, set `match_type: doublestar` in the config file or use the `-match_type doublestar` command line flag.

## Gitignore

This mode allows you to use a file (or files) using the [gitignore](https://git-scm.com/docs/gitignore) syntax to determine which files to include and exclude.

Despite having "ignore" in the name, yamlfmt will format all files that match the patterns listed in the file, unless the patterns are negated. For example, the following file will format all `*.yaml` and `*.yml` files, while ignoring other files such as `README.md` as well as files in `testdata` directories:

```gitignore
# Include
*.yaml
*.yml

# Exclude
!testdata/
```

Please read the [gitignore manpage](https://git-scm.com/docs/gitignore) for the full syntax description and further examples. A pattern is read as git reads it, byte for byte: a name is matched in the case it is written in.

A pattern holds for everything under a directory it matches, and the last pattern to match a file, or a directory above it, decides for the file: a negation takes back what the patterns before it collect, and a pattern after a negation collects again.

To use the `gitignore` mode, set `match_type: gitignore` in the config file or use the `-match_type gitignore` command line flag.
In this mode, positional arguments on the command line and files listed in the `include` config option are considered to be files using the gitignore syntax.
If no file is specified, yamlfmt will look for a file called `yamlfmt.patterns` in the working directory.

The `exclude` option is ignored in this mode.


## Include and Exclude

In the `standard` and `doublestar` modes, `yamlfmt` will allow you to configure include and exclude paths. These can be paths to files in Standard or Doublestar modes, paths to directories in Standard mode, and valid doublestar patterns in Doublestar mode. These paths are relative to the working directory of `yamlfmt`, or absolute, and the two can be mixed: an exclude is matched against each path in the exclude's own form, so a relative exclude meets a file found by an absolute include, and the reverse, under the working directory and outside it.

With `gitignore_excludes`, a file is excluded when git ignores it by the gitignore files of the repository `yamlfmt` runs in: the `.gitignore` of each directory above the file, from the directory that holds `.git` down to the file's own, layered as git layers them. The patterns of a gitignore apply to the files under its own directory; the gitignore nearest to a file that has a pattern for it decides, by its last such pattern; under an ignored directory, no later pattern and no nearer gitignore brings a file back. The verdict on a file is the same wherever in the repository the command runs, and a file outside the repository is not excluded. Where no directory holds `.git`, at the working directory or above it, the gitignore of every directory above the working directory applies as well. A gitignore that is not a regular file, a symbolic link to one included, is not read, as in git. No other file of patterns is read: not `.git/info/exclude`, and not the file `core.excludesFile` names. A name is matched in the case it is written in, whatever the repository's `core.ignorecase`.

`gitignore_path` gives the gitignore of every directory another name when it is a file name and no more (`.special_gitignore`). A path with a directory in it, or an absolute path, names one file, the only one read then: its patterns apply to the files under its own directory, and a file outside it is not excluded by them. A relative one is looked for in the working directory and in each directory above it, up to the one that holds `.git`, and excludes nothing when it is not found; an absolute one that does not exist fails the run.

A file reached under several names (`a.yaml`, `./a.yaml` and its absolute path; in a directory and by name; by a relative and an absolute pattern) is one file: it is formatted and reported once, under the name it was first found at. A symbolic link and the file it leads to are two names in the tree, and stay two; so do two spellings of one name that differ only in case, on a filesystem that does not tell them apart.

In the `gitignore` mode, files specified on the command line or via the `include` config option are expected to contain patterns following the [gitignore](https://git-scm.com/docs/gitignore) syntax.

Exclude paths can be specified on the command line using the `-exclude` flag.
Paths excluded from the command line are **added* to excluded paths from the config file.
The `gitignore` mode ignores the `exclude` option.

Include paths can be specified on the command line via the positional arguments, i.e. there is no flag for it.
Paths from the command line take precedence over and **replace** any paths configured in the config file.

yamlfmt will build a list of all files to format using the include list, then discard any files matching the exclude list.

## Extensions

*Only in standard mode*

By default, yamlfmt formats all files ending in `.yaml` and `.yml`.
You can modify this behavior using the config file and command line flags.

The config file **sets** the list of extensions.
For example, with `extensions: ["foo"]`, yamlfmt will only match files ending in `.foo` and will *not* match files ending in `.yaml` or `.yml`.
An empty list triggers the default behavior.

The `-extensions` command line flag **adds** to the list of extensions from the config file.
For example, `-extensions yaml.gotmpl` will match files ending in `.yaml.gotmpl` *in addition to* files ending in `.yaml` and `.yml`.
