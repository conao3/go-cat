<p align="center"><img src="docs/assets/banner.png" alt="go-cat: A simple Go version of cat that prints files or standard input" width="880"></p>
<p align="center"><strong>A simple Go version of cat that prints files or standard input</strong></p>
<p align="center"><a href="LICENSE"><img src="https://img.shields.io/github/license/conao3/go-cat" alt="License"></a> <a href="https://github.com/conao3/go-cat/stargazers"><img src="https://img.shields.io/github/stars/conao3/go-cat?style=flat" alt="GitHub stars"></a></p>
<p align="center"><a href="#install">Install</a> | <a href="#usage">Usage</a></p>
<h1>go-cat</h1>

Simple implementation of `cat`.

## Install

```sh
go install .
```

## Usage

- argument

```sh
$ go-cat -i /proc/version
Linux version 5.13.19-2-MANJARO (builduser@fv-az39-393) (gcc (GCC) 11.1.0, GNU ld (GNU Binutils) 2.36.1)
```

- stdin

```sh
$ cat /proc/version | go-cat
Linux version 5.13.19-2-MANJARO (builduser@fv-az39-393) (gcc (GCC) 11.1.0, GNU ld (GNU Binutils) 2.36.1)
```

```sh
$ go-cat
a
abc
[Ctrl-d]
a
abc
```

  - filename as `-` alias of stdin

  ```sh
  cat /proc/version | go-cat -i -
  Linux version 5.13.19-2-MANJARO (builduser@fv-az39-393) (gcc (GCC) 11.1.0, GNU ld (GNU Binutils) 2.36.1)
  ```
