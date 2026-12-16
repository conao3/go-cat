package main

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestLineiterLines(t *testing.T) {
	boundary := strings.Repeat("x", 4096)
	veryLong := strings.Repeat("y", 70_000)
	for _, tc := range []struct {
		name  string
		input string
		want  []string
	}{
		{"empty", "", nil},
		{"line endings", "\nfoo\r\nbar\rbaz\nlast\r", []string{"", "foo", "bar\rbaz", "last\r"}},
		{"no extra line after final newline", "one\n", []string{"one"}},
		{"unterminated buffer boundary", boundary, []string{boundary}},
		{"CRLF across buffer boundary", boundary[:4095] + "\r\n", []string{boundary[:4095]}},
		{"long lines", veryLong + "\r\n" + veryLong, []string{veryLong, veryLong}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			iter := NewLineiter(strings.NewReader(tc.input))
			var got []string
			for iter.HasNext() {
				got = append(got, iter.Next())
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %d lines, want %d; lengths or contents differ", len(got), len(tc.want))
			}
			if iter.HasNext() || iter.Err() != nil {
				t.Fatalf("iterator did not stop cleanly: %v", iter.Err())
			}
		})
	}
}

func TestLineiterKeepsDataBeforeReadError(t *testing.T) {
	want := strings.Repeat("x", 9000)
	readErr := errors.New("read failed")
	src := io.MultiReader(strings.NewReader(want), iotest.ErrReader(readErr))
	iter := NewLineiter(src)

	if !iter.HasNext() || iter.Next() != want {
		t.Fatal("iterator lost the partial line")
	}
	if iter.HasNext() || iter.HasNext() || !errors.Is(iter.Err(), readErr) {
		t.Fatalf("iterator did not stop with the read error: %v", iter.Err())
	}
}
