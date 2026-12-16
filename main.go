package main

import (
	"bytes"
	"fmt"
	"io"
	"os"

	flags "github.com/jessevdk/go-flags"
)

// NewReader opens path for reading. An empty path or "-" means standard input;
// closing the returned reader in that case does not close standard input.
func NewReader(path string) (io.ReadCloser, error) {
	if path == "" {
		path = "-"
	}
	return openInput(path, os.Stdin)
}

func openInput(path string, stdin io.Reader) (io.ReadCloser, error) {
	if path == "-" {
		return io.NopCloser(stdin), nil
	}
	return os.Open(path)
}

func copyInput(dst io.Writer, path string, stdin io.Reader) error {
	src, err := openInput(path, stdin)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	closeErr := src.Close()
	if err != nil {
		if path == "-" {
			return fmt.Errorf("read standard input: %w", err)
		}
		return fmt.Errorf("read %q: %w", path, err)
	}
	return closeErr
}

// catWriter keeps numbering state across chunks and input files. It records
// write failures separately so run can continue after a bad input, but not
// after a bad output.
type catWriter struct {
	dst      io.Writer
	writeErr error
	number   bool
	inLine   bool
	line     uint64
}

func (w *catWriter) write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	if err != nil {
		w.writeErr = err
	}
	return n, err
}

func (w *catWriter) Write(p []byte) (int, error) {
	if !w.number {
		return w.write(p)
	}

	written := 0
	for len(p) != 0 {
		if !w.inLine {
			var prefix [32]byte
			w.line++
			if _, err := w.write(fmt.Appendf(prefix[:0], "%6d\t", w.line)); err != nil {
				return written, err
			}
			w.inLine = true
		}

		newline := bytes.IndexByte(p, '\n')
		end := len(p)
		if newline >= 0 {
			end = newline + 1
		}
		n, err := w.write(p[:end])
		written += n
		if err != nil {
			return written, err
		}
		w.inLine = newline < 0
		p = p[end:]
	}
	return written, nil
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "go-cat:", err)
	return 1
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var opts struct {
		Input  string `short:"i" long:"input" description:"Read a single input file instead of using FILE operands"`
		Number bool   `short:"n" long:"number" description:"Number all output lines"`
	}

	parser := flags.NewNamedParser("go-cat", flags.HelpFlag|flags.PassDoubleDash)
	parser.Usage = "[OPTIONS] [FILE...]"
	if _, err := parser.AddGroup("Application Options", "", &opts); err != nil {
		return fail(stderr, err)
	}
	files, err := parser.ParseArgs(args)
	if err != nil {
		if parseErr, ok := err.(*flags.Error); ok && parseErr.Type == flags.ErrHelp {
			if _, err := io.WriteString(&catWriter{dst: stdout}, parseErr.Message); err != nil {
				return fail(stderr, fmt.Errorf("write standard output: %w", err))
			}
			return 0
		}
		return fail(stderr, err)
	}

	if parser.FindOptionByLongName("input").IsSet() {
		if len(files) != 0 {
			return fail(stderr, fmt.Errorf("use --input or FILE operands, not both"))
		}
		if opts.Input != "" {
			files = []string{opts.Input}
		}
	}
	if len(files) == 0 {
		files = []string{"-"}
	}

	out := &catWriter{dst: stdout, number: opts.Number}
	status := 0
	for _, path := range files {
		err := copyInput(out, path, stdin)
		if out.writeErr != nil {
			return fail(stderr, fmt.Errorf("write standard output: %w", out.writeErr))
		}
		if err != nil {
			status = fail(stderr, err)
		}
	}
	return status
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
