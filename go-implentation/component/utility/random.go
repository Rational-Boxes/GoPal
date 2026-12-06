package utility

import (
	"errors"
	"math/rand/v2"
	"strings"
)

// randomMaxTries is Random::MAXIMUM_TRIES.
const randomMaxTries = 100

// ErrRandomExhausted is PHP's \RuntimeException('Unable to generate a unique random …'): no
// unique value was found in randomMaxTries attempts.
var ErrRandomExhausted = errors.New("unable to generate a unique random value")

// Random is Drupal\Component\Utility\Random: random strings and names for tests and generated
// content (not for secrets: like mt_rand(), it is not cryptographically secure). Unique
// results are unique per generator, as in PHP.
type Random struct {
	strings      map[string]bool
	names        map[string]bool
	machineNames map[string]bool
}

// NewRandom returns a generator.
func NewRandom() *Random {
	return &Random{strings: map[string]bool{}, names: map[string]bool{}, machineNames: map[string]bool{}}
}

// unique runs gen until it gives a value not in seen (when unique) that ok accepts, at most
// randomMaxTries times.
func unique(seen map[string]bool, isUnique bool, gen func() string, ok func(string) bool) (string, error) {
	for counter := 0; ; counter++ {
		if counter == randomMaxTries {
			return "", ErrRandomExhausted
		}
		s := gen()
		retry := isUnique && seen[s]
		if !retry && ok != nil {
			retry = !ok(s)
		}
		if !retry {
			if isUnique {
				seen[s] = true
			}
			return s, nil
		}
	}
}

// String is Random::string(): random printable ASCII (32–126). validator, if not nil, must
// accept the string or a new one is generated.
func (r *Random) String(length int, isUnique bool, validator func(string) bool) (string, error) {
	return unique(r.strings, isUnique, func() string {
		b := make([]byte, length)
		for i := range b {
			b[i] = byte(32 + rand.IntN(95))
		}
		return string(b)
	}, validator)
}

const (
	lowerLetters = "abcdefghijklmnopqrstuvwxyz"
	nameChars    = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	machineChars = lowerLetters + "0123456789"
)

func randomFrom(first, rest string, length int) string {
	if length < 1 {
		length = 1 // PHP always emits the first character
	}
	b := make([]byte, length)
	b[0] = first[rand.IntN(len(first))]
	for i := 1; i < length; i++ {
		b[i] = rest[rand.IntN(len(rest))]
	}
	return string(b)
}

// Name is Random::name(): letters and digits, starting with a lowercase letter.
func (r *Random) Name(length int, isUnique bool) (string, error) {
	return unique(r.names, isUnique, func() string { return randomFrom(lowerLetters, nameChars, length) }, nil)
}

// MachineName is Random::machineName(): lowercase letters and digits, starting with a letter.
func (r *Random) MachineName(length int, isUnique bool) (string, error) {
	return unique(r.machineNames, isUnique, func() string { return randomFrom(lowerLetters, machineChars, length) }, nil)
}

var (
	wordVowels = []string{"a", "e", "i", "o", "u"}
	wordCons   = []string{"b", "c", "d", "g", "h", "j", "k", "l", "m", "n", "p", "r", "s", "t", "u", "v", "w", "tr",
		"cr", "br", "fr", "th", "dr", "ch", "ph", "wr", "st", "sp", "sw", "pr",
		"sl", "cl", "sh"}
)

// Word is Random::word(): a pronounceable random word.
func (r *Random) Word(length int) string {
	var b strings.Builder
	for b.Len() < length {
		b.WriteString(wordCons[rand.IntN(len(wordCons))])
		b.WriteString(wordVowels[rand.IntN(len(wordVowels))])
	}
	return b.String()[:length]
}

// Object is Random::object(): PHP returns a stdClass with size random properties; Go returns
// their names and values.
func (r *Random) Object(size int) map[string]string {
	obj := map[string]string{}
	for i := 0; i < size; i++ {
		k, _ := r.Name(8, false)
		v, _ := r.String(8, false, nil)
		obj[k] = v
	}
	return obj
}

var sentenceDictionary = strings.Fields(`abbas abdo abico abigo abluo accumsan
acsi ad adipiscing aliquam aliquip amet antehabeo appellatio aptent at augue autem bene
blandit brevitas caecus camur capto causa cogo comis commodo commoveo consectetuer consequat
conventio cui damnum decet defui diam dignissim distineo dolor dolore dolus duis ea eligo elit
enim erat eros esca esse et eu euismod eum ex exerci exputo facilisi facilisis fere feugiat
gemino genitus gilvus gravis haero hendrerit hos huic humo iaceo ibidem ideo ille illum immitto
importunus imputo in incassum inhibeo interdico iriure iusto iustum jugis jumentum jus laoreet
lenis letalis lobortis loquor lucidus luctus ludus luptatum macto magna mauris melior metuo meus
minim modo molior mos natu neo neque nibh nimis nisl nobis nostrud nulla nunc nutus obruo occuro
odio olim oppeto os pagus pala paratus patria paulatim pecus persto pertineo plaga pneum populus
praemitto praesent premo probo proprius quadrum quae qui quia quibus quidem quidne quis ratis
refero refoveo roto rusticus saepius sagaciter saluto scisco secundum sed si similis singularis
sino sit sudo suscipere suscipit tamen tation te tego tincidunt torqueo tum turpis typicus
ulciscor ullamcorper usitas ut utinam utrum uxor valde valetudo validus vel velit veniam venio
vereor vero verto vicis vindico virtus voco volutpat vulpes vulputate wisi ymo zelus`)

// pickWords is array_rand($dictionary_flipped, n): n distinct words, in dictionary order.
func pickWords(n int) []string {
	if n > len(sentenceDictionary) {
		n = len(sentenceDictionary)
	}
	idx := rand.Perm(len(sentenceDictionary))[:n]
	marked := make([]bool, len(sentenceDictionary))
	for _, i := range idx {
		marked[i] = true
	}
	words := make([]string, 0, n)
	for i, w := range sentenceDictionary {
		if marked[i] {
			words = append(words, w)
		}
	}
	return words
}

func ucfirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Sentences is Random::sentences(): Latin-like sentences of at least minWordCount words, or,
// capitalized, minWordCount title-cased words.
func (r *Random) Sentences(minWordCount int, capitalize bool) string {
	var b strings.Builder
	if !capitalize {
		for remaining := minWordCount; remaining > 0; {
			n := 3 + rand.IntN(8)
			b.WriteString(ucfirst(strings.Join(pickWords(n), " ")) + ". ")
			remaining -= n
		}
	} else {
		words := pickWords(minWordCount)
		for i, w := range words {
			words[i] = ucfirst(w)
		}
		b.WriteString(strings.Join(words, " "))
	}
	return strings.TrimSpace(b.String())
}

// Paragraphs is Random::paragraphs() (PHP's default count is 12).
func (r *Random) Paragraphs(count int) string {
	var b strings.Builder
	for i := 1; i <= count; i++ {
		b.WriteString(r.Sentences(20+rand.IntN(41), false) + "\n\n")
	}
	return b.String()
}
