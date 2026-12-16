// Copyright 2026 Forkcloser
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gitignore

import "strings"

// What an item of a compiled pattern takes from a path.
const (
	// literal is the byte itself.
	literal = iota
	// one is a question mark: a byte that is not a slash.
	one
	// set is a bracket expression: a byte of it that is not a slash.
	set
	// run is an asterisk: any bytes that are not a slash.
	run
	// deep is two asterisks that are a whole element: any bytes.
	deep
	// skip is two asterisks that are a whole element with the slash after
	// it: nothing, or any bytes with a slash at their end.
	skip
)

type item struct {
	kind int
	byte byte
	set  *[256]bool
}

// glob is a pattern compiled to the items a path is matched against.
type glob struct {
	items []item
	// never is a pattern that matches no path: one with a bracket
	// expression left open or naming an unknown class, or with a backslash
	// at its end.
	never bool
}

func compile(pattern string) glob {
	var items []item

	for index := 0; index < len(pattern); index++ {
		switch pattern[index] {
		case '?':
			items = append(items, item{kind: one})
		case '[':
			members, end, ok := bracket(pattern, index+1)
			if !ok {
				return glob{never: true}
			}

			items = append(items, item{kind: set, set: members})
			index = end
		case '*':
			kind, end := asterisks(pattern, index)

			items = append(items, item{kind: kind})
			index = end
		default:
			char, end, ok := member(pattern, index)
			if !ok {
				return glob{never: true}
			}

			items = append(items, item{kind: literal, byte: char})
			index = end
		}
	}

	return glob{items: items}
}

// member reads the byte at pattern[index], or the one a backslash there
// stands before, and returns it with the index it is at. It reports false
// for a backslash at the end of the pattern.
func member(pattern string, index int) (byte, int, bool) {
	if pattern[index] == '\\' {
		index++
	}

	if index == len(pattern) {
		return 0, 0, false
	}

	return pattern[index], index, true
}

// asterisks reads the asterisks at pattern[start:], however many, and
// returns what they are with the index of the last byte read. Two or more
// are a whole element when a slash, written with a backslash or without,
// or an end of the pattern is on each side; any others are one asterisk.
func asterisks(pattern string, start int) (kind, last int) {
	end := start
	for end < len(pattern) && pattern[end] == '*' {
		end++
	}

	if end-start < 2 || start > 0 && pattern[start-1] != '/' {
		return run, end - 1
	}

	switch rest := pattern[end:]; {
	case rest == "", strings.HasPrefix(rest, `\/`):
		return deep, end - 1
	case rest[0] == '/':
		return skip, end
	}

	return run, end - 1
}

// bracket reads the bracket expression whose first member is at
// pattern[start:], and returns the bytes it takes with the index of its
// closing bracket. It reports false for one that is not closed, or that
// names a class there is not.
//
//nolint:gocognit // one loop over the members, in the order git tells them apart: split, that order is lost
func bracket(pattern string, start int) (*[256]bool, int, bool) {
	var (
		members [256]bool
		// low is the member a hyphen after it starts a range from, and -1
		// after what starts none: a range, a class.
		low   = -1
		index = start
	)

	negated := index < len(pattern) && (pattern[index] == '!' || pattern[index] == '^')
	if negated {
		index++
	}

	// A closing bracket that comes first is a member.
	for first := index; index == first || index < len(pattern) && pattern[index] != ']'; index++ {
		if index == len(pattern) {
			break
		}

		switch char := pattern[index]; {
		case char == '-' && low >= 0 && index+1 < len(pattern) && pattern[index+1] != ']':
			high, end, ok := member(pattern, index+1)
			if !ok {
				return nil, 0, false
			}

			for between := low; between <= int(high); between++ {
				members[between] = true
			}

			index, low = end, -1
		case char == '[' && strings.HasPrefix(pattern[index+1:], ":"):
			// A class is named up to the first closing bracket, which a
			// colon comes before; without the colon the bracket that
			// opened it is a member, and so is what follows it.
			length := strings.IndexByte(pattern[index+2:], ']')
			if length < 0 {
				return nil, 0, false
			}

			name, named := strings.CutSuffix(pattern[index+2:index+2+length], ":")
			if !named {
				members['['] = true

				continue
			}

			has := class(name)
			if has == nil {
				return nil, 0, false
			}

			for char := range members {
				members[char] = members[char] || has(byte(char))
			}

			index, low = index+2+length, -1
		default:
			char, end, ok := member(pattern, index)
			if !ok {
				return nil, 0, false
			}

			members[char] = true
			index, low = end, int(char)
		}
	}

	if index == len(pattern) {
		return nil, 0, false
	}

	for char := range members {
		members[char] = members[char] != negated
	}

	members['/'] = false

	return &members, index, true
}

// class is what tells the bytes of a named class, nil for a name that is
// none. The classes are those of ASCII, as git has them: a space is a
// blank, a tab, a line feed or a carriage return.
func class(name string) func(char byte) bool {
	switch name {
	case "alnum":
		return func(char byte) bool { return digit(char) || alpha(char) }
	case "alpha":
		return alpha
	case "blank":
		return func(char byte) bool { return char == ' ' || char == '\t' }
	case "cntrl":
		return func(char byte) bool { return char < ' ' || char == 0x7f }
	case "digit":
		return digit
	case "graph":
		return func(char byte) bool { return char > ' ' && char < 0x7f }
	case "lower":
		return func(char byte) bool { return char >= 'a' && char <= 'z' }
	case "print":
		return func(char byte) bool { return char >= ' ' && char < 0x7f }
	case "punct":
		return func(char byte) bool { return char > ' ' && char < 0x7f && !digit(char) && !alpha(char) }
	case "space":
		return func(char byte) bool { return char == ' ' || char == '\t' || char == '\n' || char == '\r' }
	case "upper":
		return func(char byte) bool { return char >= 'A' && char <= 'Z' }
	case "xdigit":
		return func(char byte) bool {
			return digit(char) || char >= 'a' && char <= 'f' || char >= 'A' && char <= 'F'
		}
	}

	return nil
}

func digit(char byte) bool { return char >= '0' && char <= '9' }

func alpha(char byte) bool { return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' }

// matches reports whether the pattern matches the whole of text.
//
//nolint:gocognit // one loop with two places to go back to: split, their state is passed around
func (g *glob) matches(text string) bool {
	var (
		// The item to match next, and how much of text is matched.
		step, taken int
		// The item after the last run, and how much of text is matched
		// when it takes one byte more; -1 without a run to go back to.
		runStep, runTaken = -1, 0
		// The same for the last deep or skip item.
		deepStep, deepTaken = -1, 0
		skipping            bool
	)

	for {
		if step == len(g.items) {
			if taken == len(text) {
				return true
			}
		} else if next := &g.items[step]; next.kind >= run {
			step++

			if next.kind == run {
				runStep, runTaken = step, taken

				continue
			}

			if next.kind == deep && step == len(g.items) {
				return true
			}

			// What comes before the last of these is settled: a later one
			// takes whatever an earlier one would have.
			deepStep, deepTaken, skipping, runStep = step, taken, next.kind == skip, -1

			continue
		} else if taken < len(text) && next.takes(text[taken]) {
			step++
			taken++

			continue
		}

		switch {
		case runStep >= 0 && runTaken < len(text) && text[runTaken] != '/':
			runTaken++
			step, taken = runStep, runTaken
		case deepStep >= 0 && deepTaken < len(text):
			if skipping {
				slash := strings.IndexByte(text[deepTaken:], '/')
				if slash < 0 {
					return false
				}

				deepTaken += slash
			}

			deepTaken++
			step, taken, runStep = deepStep, deepTaken, -1
		default:
			return false
		}
	}
}

// takes reports whether an item that takes one byte takes char.
func (i *item) takes(char byte) bool {
	switch i.kind {
	case literal:
		return char == i.byte
	case one:
		return char != '/'
	default:
		return i.set[char]
	}
}
