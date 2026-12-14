package main

import (
	"strconv"
	"strings"
	"unicode"
)

/*
ProcessText:
Applies all transformation rules
Removes instruction tags
Returns final formatted text
*/
func ProcessText(input string) string {
	words := strings.Fields(input)

	words = replaceHex(words)
	words = replaceBin(words)
	words = handleCase(words)
	words = normalizePunctuation(words)
	words = fixArticles(words)
	words = fixPunctuation(words)
	words = fixQuotes(words)

	return strings.Join(words, " ")
}

// Hex

func replaceHex(words []string) []string {
	return replaceBase(words, "(hex)", 16)
}

// Bin

func replaceBin(words []string) []string {
	return replaceBase(words, "(bin)", 2)
}

func replaceBase(words []string, tag string, base int) []string {
	for i := 1; i < len(words); i++ {
		if words[i] == tag {
			if n, err := strconv.ParseInt(words[i-1], base, 64); err == nil {
				words[i-1] = strconv.FormatInt(n, 10)
				words = remove(words, i)
				i--
			}
		}
	}
	return words
}

// Case Rules
func handleCase(words []string) []string {
	for i := 0; i < len(words); i++ {
		mode := ""
		if strings.HasPrefix(words[i], "(up") {
			mode = "up"
		} else if strings.HasPrefix(words[i], "(low") {
			mode = "low"
		} else if strings.HasPrefix(words[i], "(cap") {
			mode = "cap"
		}

		if mode == "" {
			continue
		}

		count := 1
		removeCount := 1

		// Handle (cap, 3) style
		if strings.Contains(words[i], ",") && i+1 < len(words) {
			n := strings.Trim(words[i+1], ")")
			if v, err := strconv.Atoi(n); err == nil {
				count = v
				removeCount = 2
			}
		}

		applyCase(words, i, mode, count)

		// Remove instruction tokens
		for r := 0; r < removeCount; r++ {
			words = remove(words, i)
		}

		i--
	}
	return words
}

func applyCase(words []string, index int, mode string, count int) {
	changed := 0
	for i := index - 1; i >= 0 && changed < count; i-- {
		if isWord(words[i]) {
			switch mode {
			case "up":
				words[i] = strings.ToUpper(words[i])
			case "low":
				words[i] = strings.ToLower(words[i])
			case "cap":
				words[i] = capitalize(words[i])
			}
			changed++
		}
	}
}

func capitalize(w string) string {
	if w == "" {
		return w
	}
	r := []rune(strings.ToLower(w))
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func isWord(w string) bool {
	for _, r := range w {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// Articles

func fixArticles(words []string) []string {
	for i := 0; i < len(words)-1; i++ {
		if strings.EqualFold(words[i], "a") && startsWithVowel(words[i+1]) {
			if unicode.IsUpper(rune(words[i][0])) {
				words[i] = "An"
			} else {
				words[i] = "an"
			}
		}
	}
	return words
}

func startsWithVowel(w string) bool {
	w = strings.ToLower(strings.Trim(w, ".,!?;:"))
	return w != "" && strings.ContainsRune("aeiouh", rune(w[0]))
}

//Quotes

func fixQuotes(words []string) []string {
	var out []string
	var buffer []string
	inQuote := false

	for _, w := range words {
		if w == "'" {
			if inQuote {
				// close quote
				text := strings.Join(buffer, " ")
				out = append(out, "'"+text+"'")
				buffer = nil
			}
			inQuote = !inQuote
			continue
		}

		if inQuote {
			buffer = append(buffer, w)
		} else {
			out = append(out, w)
		}
	}

	return out
}

// Punctuation

func normalizePunctuation(words []string) []string {
	var out []string

	for _, w := range words {
		start := ""
		end := ""

		// leading punctuation
		for len(w) > 0 && strings.ContainsRune(".,!?;:", rune(w[0])) {
			start += string(w[0])
			w = w[1:]
		}

		// trailing punctuation
		for len(w) > 0 && strings.ContainsRune(".,!?;:", rune(w[len(w)-1])) {
			end = string(w[len(w)-1]) + end
			w = w[:len(w)-1]
		}

		if start != "" {
			out = append(out, start)
		}
		if w != "" {
			out = append(out, w)
		}
		if end != "" {
			out = append(out, end)
		}
	}

	return out
}

func fixPunctuation(words []string) []string {
	var out []string

	for _, w := range words {
		if isOnlyPunct(w) && len(out) > 0 {
			// attach punctuation to previous word
			out[len(out)-1] += w
		} else {
			out = append(out, w)
		}
	}
	return out
}

func isOnlyPunct(w string) bool {
	for _, r := range w {
		if !strings.ContainsRune(".,!?;:", r) {
			return false
		}
	}
	return true
}

// Helpers

func remove(slice []string, i int) []string {
	return append(slice[:i], slice[i+1:]...)
}
