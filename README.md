<p align="center"><img src="docs/assets/banner.png" alt="go-cat: A simple Go version of cat that prints files or standard input" width="880"></p>
<p align="center"><strong>A simple Go version of cat that prints files or standard input</strong></p>
<p align="center"><a href="LICENSE"><img src="https://img.shields.io/github/license/conao3/go-cat" alt="License"></a> <a href="https://github.com/conao3/go-cat/stargazers"><img src="https://img.shields.io/github/stars/conao3/go-cat?style=flat" alt="GitHub stars"></a></p>
<p align="center"><a href="#install">Install</a> | <a href="#usage">Usage</a></p>
<h1>go-cat</h1>

Copy files or standard input to standard output. By default, go-cat copies
bytes unchanged, including CRLF line endings and files without a final newline.

## Install

With Go 1.27.4 or later, run this from the repository checkout:

```sh
go install .
```

## Usage

```text
go-cat [OPTIONS] [FILE...]
```

Files are copied in the order given. With no files, or with `-` as a file,
go-cat reads standard input. A second `-` reads the same stream from its current
position, usually already at EOF. Use `--` before a filename that begins with
a dash, and use `./-` for a file literally named `-`.

```sh
go-cat first.txt second.txt
printf 'from stdin\n' | go-cat header.txt - footer.txt
go-cat -- -notes.txt
```

`-n` (or `--number`) numbers every output line, including blank lines, starting
at 1. Numbering follows the combined stream: if one file ends without a newline,
the next input continues that line.

```sh
go-cat -n first.txt second.txt
```

`-i FILE` (or `--input=FILE`) remains supported for a single input; use it
instead of positional filenames. `-i -` still reads standard input.

```sh
go-cat -i notes.txt
printf 'from stdin\n' | go-cat -i -
go-cat --help
```

If an input cannot be opened or read, go-cat prints a diagnostic and continues
with the remaining inputs. An output error stops the copy. Both cases exit with
a nonzero status.

## Development

```sh
go test ./...
go vet ./...
```
