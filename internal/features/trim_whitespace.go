// Copyright 2024 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package features

import (
	"bytes"
	"strings"

	"github.com/forkcloser/yamlfmt/internal/linescan"
)

// TrimTrailingWhitespace is content with the spaces that end its lines
// removed, its lines ended by linebreakStr, and its last line ended or not
// as it was. It trims every line, a scalar's included: it is for a text
// that holds no scalar, or for a line that is not one's.
func TrimTrailingWhitespace(content []byte, linebreakStr string) []byte {
	s := linescan.NewScanner(content)

	newLines := []string{}
	for s.Scan() {
		newLines = append(newLines, strings.TrimRight(s.Text(), " "))
	}

	trimmed := strings.Join(newLines, linebreakStr)
	if bytes.HasSuffix(content, []byte("\n")) {
		trimmed += linebreakStr
	}

	return []byte(trimmed)
}
