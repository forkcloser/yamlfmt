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
	"github.com/forkcloser/yamlfmt/internal/configmap"
)

// settings is what the formatter is given: the line ending, and nothing of
// its own.
type settings struct {
	LineEnding yamlfmt.LineBreakStyle `yaml:"line_ending"`
}

type KYAMLFormatterFactory struct{}

func (f *KYAMLFormatterFactory) Type() string {
	return KYAMLFormatterType
}

func (f *KYAMLFormatterFactory) NewFormatter(configData map[string]any) (yamlfmt.Formatter, error) {
	given := settings{LineEnding: yamlfmt.LineBreakStyleLF}
	if err := configmap.Decode(configData, &given); err != nil {
		return nil, err //nolint:wrapcheck // the problems are worded for whoever wrote the keys
	}

	if _, err := given.LineEnding.Separator(); err != nil {
		return nil, err //nolint:wrapcheck // the error names the value
	}

	return &KYAMLFormatter{crlf: given.LineEnding == yamlfmt.LineBreakStyleCRLF}, nil
}
