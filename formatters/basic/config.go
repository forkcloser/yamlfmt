// Copyright 2022 Google LLC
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

package basic

import (
	"github.com/forkcloser/yamlfmt"
	yamlFeatures "github.com/forkcloser/yamlfmt/formatters/basic/features"
)

type Config struct {
	Indent                    int                        `yaml:"indent"`
	IncludeDocumentStart      bool                       `yaml:"include_document_start"`
	LineEnding                yamlfmt.LineBreakStyle     `yaml:"line_ending"`
	LineLength                int                        `yaml:"max_line_length"`
	RetainLineBreaks          bool                       `yaml:"retain_line_breaks"`
	RetainLineBreaksSingle    bool                       `yaml:"retain_line_breaks_single"`
	DisallowAnchors           bool                       `yaml:"disallow_anchors"`
	ScanFoldedAsLiteral       bool                       `yaml:"scan_folded_as_literal"`
	IndentlessArrays          bool                       `yaml:"indentless_arrays"`
	DropMergeTag              bool                       `yaml:"drop_merge_tag"`
	PadLineComments           int                        `yaml:"pad_line_comments"`
	PreserveCommentIndents    bool                       `yaml:"preserve_comment_indents"`
	TrimTrailingWhitespace    bool                       `yaml:"trim_trailing_whitespace"`
	EOFNewline                bool                       `yaml:"eof_newline"`
	ArrayIndent               int                        `yaml:"array_indent"`
	IndentRootArray           bool                       `yaml:"indent_root_array"`
	DisableAliasKeyCorrection bool                       `yaml:"disable_alias_key_correction"`
	ForceArrayStyle           yamlFeatures.SequenceStyle `yaml:"force_array_style"`
	ForceQuoteStyle           yamlFeatures.QuoteStyle    `yaml:"force_quote_style"`

	// The rules below have no key in a configuration: a formatter built on
	// this one sets them.

	// FlowStyle has every collection written in flow style.
	FlowStyle bool `yaml:"-"`
	// ExpandFlow has a flow collection written with a line for each entry.
	ExpandFlow bool `yaml:"-"`
	// QuoteStrings has every string written in double quotes, but a key
	// that needs none. No folded scalar is written then, and
	// ScanFoldedAsLiteral has no lines to keep.
	QuoteStrings bool `yaml:"-"`
	// SplitQuotedLines has a double-quoted scalar that holds line feeds
	// written with a line for each of its own, whatever MaxLineLength.
	SplitQuotedLines bool `yaml:"-"`
}

func DefaultConfig() *Config {
	return &Config{
		Indent:          2,
		LineEnding:      yamlfmt.LineBreakStyleLF,
		PadLineComments: 1,
	}
}
