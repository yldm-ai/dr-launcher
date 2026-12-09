// Package matcher scores how well a query matches a string, as Flow
// Launcher's search does.
//
// This file is a Go port of Flow Launcher's StringMatcher
// (Flow.Launcher.Infrastructure/StringMatcher.cs) and SearchPrecisionScore
// (Flow.Launcher.Plugin/SharedModels/MatchResult.cs), from
// https://github.com/Flow-Launcher/Flow.Launcher at commit
// a1d1e18d27491cb3fc08413cee6b8a84a2319ef7, used under the MIT License:
//
//	Copyright (c) 2019 Flow-Launcher
//	Copyright (c) 2015 Wox
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy of
//	this software and associated documentation files (the "Software"), to deal in
//	the Software without restriction, including without limitation the rights to
//	use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
//	the Software, and to permit persons to whom the Software is furnished to do so,
//	subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in all
//	copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
//	IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
//	FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
//	COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
//	IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
//	CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
//
// Changes from the original, by the dr-launcher authors:
//   - Translated from C# to Go. Strings are compared rune by rune, so match
//     indices count runes rather than UTF-16 units.
//   - Matching always ignores case. The alphabet translation (such as
//     Pinyin) and accent folding the original can apply are not ported yet.
//   - The search precision is passed to Match instead of read from settings.
package matcher

import (
	"strings"
	"unicode"
)

// Precision is the lowest raw score a match must reach to count, as Flow
// Launcher's SearchPrecisionScore.
type Precision int

const (
	PrecisionRegular Precision = 50
	PrecisionLow     Precision = 20
	PrecisionNone    Precision = 0
)

// Result is the outcome of Match.
type Result struct {
	// Success says whether every query character matched.
	Success bool
	// RawScore is the score before the precision filter.
	RawScore int
	// Indices are the matched runes' positions in the compared string, for
	// highlighting.
	Indices   []int
	Precision Precision
}

// PrecisionMet reports whether the raw score reaches the precision.
func (r Result) PrecisionMet() bool { return r.Success && r.RawScore >= int(r.Precision) }

// Score is the raw score when it reaches the precision, else 0.
func (r Result) Score() int {
	if r.PrecisionMet() {
		return r.RawScore
	}
	return 0
}

// Match matches query against target in two parts, as Flow Launcher's
// FuzzyMatch does.
//
// Acronym match: the characters below count as acronyms, and the match
// succeeds when every query character matches one in order:
//  1. the character at index 0,
//  2. a character after whitespace,
//  3. an upper-case character,
//  4. a digit; a run of digits counts as one acronym group, so "vs19"
//     matches "Visual Studio 2019" as the groups [v][s][19].
//
// Its score is the share of the target's acronym groups that matched.
//
// Fuzzy search: the query is split at spaces, and each part's characters
// are looked for in the target in order, preferring a contiguous run; it
// succeeds once every part matched, scored by how early, how tight and how
// complete the match is.
func Match(query, target string, precision Precision) Result {
	fail := Result{Precision: precision}
	query = strings.TrimSpace(query)
	if target == "" || query == "" {
		return fail
	}

	str := []rune(target)
	q := []rune(query)
	qc := []rune(strings.ToLower(query))

	var (
		currentAcronymQueryIndex int
		acronymMatchData         []int
		acronymsTotalCount       int
		acronymsMatched          int
	)

	parts := strings.Fields(string(qc))
	querySubstrings := make([][]rune, len(parts))
	for i, p := range parts {
		querySubstrings[i] = []rune(p)
	}
	currentQuerySubstringIndex := 0
	currentQuerySubstring := querySubstrings[0]
	currentQuerySubstringCharacterIndex := 0

	firstMatchIndex := -1
	firstMatchIndexInWord := -1
	lastMatchIndex := 0
	allQuerySubstringsMatched := false
	matchFoundInPreviousLoop := false
	allSubstringsContainedInCompareString := true

	var indexList, spaceIndices []int

	for i := 0; i < len(str); i++ {
		// Once the acronym match has finished, count the acronyms left for
		// its score.
		if currentAcronymQueryIndex >= len(q) && acronymsMatched == len(q) {
			if isAcronymCount(str, i) {
				acronymsTotalCount++
			}
			continue
		}
		if currentAcronymQueryIndex >= len(q) {
			break
		}

		c := unicode.ToLower(str[i])

		// The spaces in the target, recorded only for the first query part.
		if c == ' ' && currentQuerySubstringIndex == 0 {
			spaceIndices = append(spaceIndices, i)
		}

		// Acronym match.
		if isAcronym(str, i) && c == qc[currentAcronymQueryIndex] {
			acronymMatchData = append(acronymMatchData, i)
			acronymsMatched++
			currentAcronymQueryIndex++
		}
		if isAcronymCount(str, i) {
			acronymsTotalCount++
		}

		if allQuerySubstringsMatched || c != currentQuerySubstring[currentQuerySubstringCharacterIndex] {
			matchFoundInPreviousLoop = false
			continue
		}

		if firstMatchIndex < 0 {
			// The first matched character starts the match.
			firstMatchIndex = i
		}

		if currentQuerySubstringCharacterIndex == 0 {
			// The first letter of the current part.
			matchFoundInPreviousLoop = true
			firstMatchIndexInWord = i
		} else if !matchFoundInPreviousLoop {
			// Not a whole run yet: check whether the characters just before
			// this one hold the part so far, which is a better match.
			start := i - currentQuerySubstringCharacterIndex
			if allPreviousCharsMatched(start, currentQuerySubstringCharacterIndex, str, currentQuerySubstring) {
				matchFoundInPreviousLoop = true
				if currentQuerySubstringIndex == 0 {
					firstMatchIndex = start
				}
				indexList = updatedIndexList(start, currentQuerySubstringCharacterIndex, firstMatchIndexInWord, indexList)
			}
		}

		lastMatchIndex = i + 1
		indexList = append(indexList, i)
		currentQuerySubstringCharacterIndex++

		// The current part is done.
		if currentQuerySubstringCharacterIndex == len(currentQuerySubstring) {
			// Any part not matched as a run makes them all count as not.
			allSubstringsContainedInCompareString = matchFoundInPreviousLoop && allSubstringsContainedInCompareString
			currentQuerySubstringIndex++
			allQuerySubstringsMatched = currentQuerySubstringIndex >= len(querySubstrings)
			if allQuerySubstringsMatched {
				continue
			}
			currentQuerySubstring = querySubstrings[currentQuerySubstringIndex]
			currentQuerySubstringCharacterIndex = 0
		}
	}

	// The acronym match wins when every query character matched one.
	if acronymsMatched > 0 && acronymsMatched == len(q) && acronymsTotalCount > 0 {
		groups := countDistinctAcronymGroups(acronymMatchData, str)
		score := groups * 100 / acronymsTotalCount
		if score >= int(precision) {
			return Result{Success: true, RawScore: score, Indices: distinct(acronymMatchData), Precision: precision}
		}
	}

	if allQuerySubstringsMatched {
		nearestSpace := closestSpaceIndex(spaceIndices, firstMatchIndex)
		// Measure from just after the nearest space before the match, so
		// "world" in "hello world" starts at 0, ahead of "we or donald".
		score := searchScore(q, str, firstMatchIndex-nearestSpace-1, spaceIndices,
			lastMatchIndex-firstMatchIndex, allSubstringsContainedInCompareString)
		return Result{Success: true, RawScore: score, Indices: distinct(indexList), Precision: precision}
	}
	return fail
}

func isAcronym(s []rune, i int) bool { return isAcronymChar(s, i) || isAcronymNumber(s, i) }

// isAcronymCount counts a run of digits as one acronym, as "2019" in
// "Visual 2019".
func isAcronymCount(s []rune, i int) bool {
	if isAcronymChar(s, i) {
		return true
	}
	if isAcronymNumber(s, i) {
		return i == 0 || !isAcronymNumber(s, i-1)
	}
	return false
}

func isAcronymChar(s []rune, i int) bool {
	return unicode.IsUpper(s[i]) || i == 0 || unicode.IsSpace(s[i-1])
}

func isAcronymNumber(s []rune, i int) bool { return s[i] >= '0' && s[i] <= '9' }

// countDistinctAcronymGroups counts matched acronyms, each run of digits
// once: [0, 14, 17] in "Visual Studio 2019" is 'V' and "2019", two groups.
func countDistinctAcronymGroups(matched []int, s []rune) int {
	groups := 0
	seen := map[int]bool{}
	for _, m := range matched {
		if seen[m] {
			continue
		}
		seen[m] = true
		groups++
		if !isAcronymNumber(s, m) {
			continue
		}
		for end := m; end < len(s)-1 && isAcronymNumber(s, end+1); end++ {
			seen[end+1] = true
		}
	}
	return groups
}

// closestSpaceIndex is the last space before firstMatch, or -1.
func closestSpaceIndex(spaces []int, firstMatch int) int {
	closest := -1
	for _, i := range spaces {
		if i >= firstMatch {
			break
		}
		closest = i
	}
	return closest
}

func allPreviousCharsMatched(start, count int, s, part []rune) bool {
	for i := 0; i < count; i++ {
		if unicode.ToLower(s[start+i]) != part[i] {
			return false
		}
	}
	return true
}

func updatedIndexList(start, count, firstMatchIndexInWord int, list []int) []int {
	updated := make([]int, 0, len(list)+count)
	for _, i := range list {
		if i < firstMatchIndexInWord {
			updated = append(updated, i)
		}
	}
	for i := 0; i < count; i++ {
		updated = append(updated, start+i)
	}
	return updated
}

func searchScore(query, s []rune, firstIndex int, spaces []int, matchLen int, allContained bool) int {
	// A match near the start scores more than one near the end, and a
	// tight one more than a spread-out one.
	score := 100 * (len(query) + 1) / ((1 + firstIndex) + (matchLen + 1))

	// Between matches that both start right after a space, prefer the one
	// with fewer spaces before it: "world hello" over "hello world".
	if firstIndex == 0 && allContained {
		score -= len(spaces)
	}

	// Shorter strings score more.
	switch d := len(s) - len(query); {
	case d < 5:
		score += 20
	case d < 10:
		score += 10
	}

	if allContained {
		count := 0
		for _, r := range query {
			if !unicode.IsSpace(r) {
				count++
			}
		}
		// Cap the bonus so long queries don't drown out other results.
		const threshold = 4
		if count <= threshold {
			score += count * 10
		} else {
			score += threshold*10 + (count-threshold)*5
		}
	}
	return score
}

func distinct(xs []int) []int {
	seen := make(map[int]bool, len(xs))
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
