<p align="center"><img src="docs/assets/banner.png" alt="cat: A simple Go version of cat that prints files or standard input" width="880"></p>
<p align="center"><strong>A simple Go version of cat that prints files or standard input</strong></p>
<p align="center"><a href="LICENSE"><img src="https://img.shields.io/github/license/conao3/go-cat" alt="License"></a> <a href="https://github.com/conao3/go-cat/stargazers"><img src="https://img.shields.io/github/stars/conao3/go-cat?style=flat" alt="GitHub stars"></a></p>
<p align="center"><a href="#install">Install</a> | <a href="#usage">Usage</a> | <a href="#license">License</a></p>

# cat

Many line-based text wrappers normalize line endings or append trailing newlines, which breaks byte-sensitive fixtures and CRLF files. `cat` (installed as `go-cat`) is a Go implementation of `cat` that copies files and standard input byte for byte, preserving CRLF sequences and missing trailing newlines while supporting optional line numbering.

## Install

Requires Go 1.27 or newer:

```sh
go install .
```

## Usage

Concatenate one or more files to standard output:

```sh
go-cat file1.txt file2.txt
```

Number all output lines with `-n` or `--number`:

```sh
go-cat -n notes.txt
```

Example output:

```text
     1	First line
     2	Second line
```

Read from standard input when no file paths are provided:

```sh
printf 'hello\r\nworld' | go-cat
```

### Capabilities

- Copies file contents and standard input without altering CRLF endings or missing trailing newlines.
- Supports `-n` and `--number` for 1-based line numbering.
- Run the test suite locally with `go test ./...`.

## License

Licensed under the Apache-2.0 License. See [LICENSE](LICENSE) for details.
