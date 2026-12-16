package main

import (
	"bufio"
	"io"
	"strings"
)

// Lineiter reads successive lines without their LF or CRLF terminators.
type Lineiter struct {
	reader *bufio.Reader
	line   string
	err    error
	done   bool
}

// NewLineiter creates a line iterator over reader.
func NewLineiter(reader io.Reader) *Lineiter {
	return &Lineiter{reader: bufio.NewReader(reader)}
}

// HasNext advances to the next line, including a final unterminated line.
func (l *Lineiter) HasNext() bool {
	if l.done {
		l.line = ""
		return false
	}

	line, err := l.reader.ReadString('\n')
	if err != nil {
		l.done = true
		if err != io.EOF {
			l.err = err
		}
		if len(line) == 0 {
			l.line = ""
			return false
		}
	}
	if trimmed, ok := strings.CutSuffix(line, "\n"); ok {
		line = strings.TrimSuffix(trimmed, "\r")
	}
	l.line = line
	return true
}

// Next returns the current line after a successful HasNext call.
func (l Lineiter) Next() string {
	return l.line
}

// Err returns the first non-EOF read error, if any.
func (l Lineiter) Err() error {
	return l.err
}
