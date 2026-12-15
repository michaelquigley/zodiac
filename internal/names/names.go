// Package names draws ephemeral agent names from the constellation's word lists.
package names

import (
	"crypto/rand"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"strings"
)

const (
	GivenPath = "names/given.txt"
	NounsPath = "names/nouns.txt"

	minWordLength = 3
	maxWordLength = 16
)

//go:embed given.txt
var defaultGiven string

//go:embed nouns.txt
var defaultNouns string

type Lists struct {
	given []string
	nouns []string
}

// Load reads either override through read. a missing file uses its embedded
// list. a list must contain enough distinct words to make a name.
func Load(read func(string) (string, error)) (Lists, error) {
	given, err := loadList(read, GivenPath, defaultGiven, 1)
	if err != nil {
		return Lists{}, err
	}
	nouns, err := loadList(read, NounsPath, defaultNouns, 2)
	if err != nil {
		return Lists{}, err
	}
	return Lists{given: given, nouns: nouns}, nil
}

func loadList(read func(string) (string, error), path, fallback string, minimum int) ([]string, error) {
	text, err := read(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		text = fallback
	case err != nil:
		return nil, fmt.Errorf("read name list %q: %w", path, err)
	}
	seen := make(map[string]struct{})
	var words []string
	for line := range strings.SplitSeq(text, "\n") {
		word := strings.TrimSpace(line)
		if _, duplicate := seen[word]; duplicate || !validWord(word) {
			continue
		}
		seen[word] = struct{}{}
		words = append(words, word)
	}
	if len(words) < minimum {
		return nil, fmt.Errorf("name list %q needs at least %d distinct words of %d to %d lowercase ASCII letters",
			path, minimum, minWordLength, maxWordLength)
	}
	return words, nil
}

func validWord(word string) bool {
	if len(word) < minWordLength || len(word) > maxWordLength {
		return false
	}
	for _, letter := range word {
		if letter < 'a' || letter > 'z' {
			return false
		}
	}
	return true
}

// Draw picks a given name, an ordered pair of distinct nouns, and 16 random bits.
func (lists Lists) Draw(random io.Reader) (string, error) {
	given, err := index(random, len(lists.given))
	if err != nil {
		return "", err
	}
	first, err := index(random, len(lists.nouns))
	if err != nil {
		return "", err
	}
	second, err := index(random, len(lists.nouns)-1)
	if err != nil {
		return "", err
	}
	// the second draw skips the first noun's slot.
	if second >= first {
		second++
	}
	var suffix [2]byte
	if _, err := io.ReadFull(random, suffix[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%s-%x", lists.given[given], lists.nouns[first], lists.nouns[second], suffix), nil
}

func index(random io.Reader, length int) (int, error) {
	value, err := rand.Int(random, big.NewInt(int64(length)))
	if err != nil {
		return 0, err
	}
	return int(value.Int64()), nil
}
