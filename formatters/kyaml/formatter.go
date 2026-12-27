// Copyright 2025 Google LLC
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

package kyaml

import (
	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/formatters/basic"
	"github.com/forkcloser/yamlfmt/formatters/basic/features"
)

// KYAMLFormatterType is the name the formatter is asked for by.
const KYAMLFormatterType string = "kyaml"

// KYAMLFormatter writes a document in the KYAML style: every collection in
// flow style with a line for each entry, every string in double quotes but
// the keys that need none, and every document started by its marker. It is
// the basic formatter with those rules set, and reads and writes whatever
// that one does: the comments, the anchors and the tags are kept.
//
//revive:disable-next-line:exported // the name is the package's interface, as upstream has it
type KYAMLFormatter struct {
	crlf bool
}

// Type is the name the formatter is asked for by.
func (*KYAMLFormatter) Type() string {
	return KYAMLFormatterType
}

// Format is input written in the KYAML style, or the error that input is no
// YAML with.
func (f *KYAMLFormatter) Format(input []byte) ([]byte, error) {
	config := basic.DefaultConfig()
	config.LineEnding = f.lineEnding()
	config.IncludeDocumentStart = true
	config.DropMergeTag = true
	config.FlowStyle = true
	config.ExpandFlow = true
	config.QuoteStrings = true
	config.ForceQuoteStyle = features.DoubleQuoteStyle
	config.SplitQuotedLines = true

	rules, err := basic.NewFormatter(config)
	if err != nil {
		return nil, err //nolint:wrapcheck // the error names the value
	}

	return rules.Format(input) //nolint:wrapcheck // the basic formatter's errors are this one's
}

// ConfigMap is the settings the formatter was made with, as a configuration
// file gives them.
func (f *KYAMLFormatter) ConfigMap() (map[string]any, error) {
	return map[string]any{"type": KYAMLFormatterType, "line_ending": string(f.lineEnding())}, nil
}

func (f *KYAMLFormatter) lineEnding() yamlfmt.LineBreakStyle {
	if f.crlf {
		return yamlfmt.LineBreakStyleCRLF
	}

	return yamlfmt.LineBreakStyleLF
}
