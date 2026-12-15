package names

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
)

func TestEmbeddedLists(t *testing.T) {
	lists, err := Load(func(string) (string, error) { return "", fs.ErrNotExist })
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range []struct {
		words []string
		raw   string
	}{
		{lists.given, defaultGiven}, {lists.nouns, defaultNouns},
	} {
		if len(list.words) != strings.Count(list.raw, "\n") {
			t.Fatal("a built-in list contains an unusable or repeated word")
		}
	}
}

func TestValidWordLength(t *testing.T) {
	for _, test := range []struct {
		word string
		want bool
	}{
		{"an", false},
		{"ash", true},
		{"alexandriamarina", true},
		{"alexandriamarinax", false},
	} {
		if got := validWord(test.word); got != test.want {
			t.Errorf("validWord(%q) = %t, want %t", test.word, got, test.want)
		}
	}
}

func TestDraw(t *testing.T) {
	lists, err := Load(func(path string) (string, error) {
		if path == "names/given.txt" {
			return "thomas\n", nil
		}
		return "amber\nvale\n", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		random []byte
		want   string
	}{
		{[]byte{0, 0x3f, 0x9a}, "thomas-amber-vale-3f9a"},
		{[]byte{1, 0x00, 0x03}, "thomas-vale-amber-0003"},
	} {
		got, err := lists.Draw(bytes.NewReader(test.random))
		if err != nil || got != test.want {
			t.Errorf("draw = %q, %v, want %q", got, err, test.want)
		}
	}
	if got, err := lists.Draw(bytes.NewReader([]byte{0, 0xff})); got != "" || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("short random source: draw = %q, %v", got, err)
	}
}
