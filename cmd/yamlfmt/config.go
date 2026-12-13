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

package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/forkcloser/go-xos"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/command"
	"github.com/forkcloser/yamlfmt/engine"
	"github.com/forkcloser/yamlfmt/formatters/kyaml"
	"github.com/forkcloser/yamlfmt/internal/collections"
	"github.com/forkcloser/yamlfmt/internal/configmap"
	"github.com/forkcloser/yamlfmt/pkg/yaml"
)

// configFileNames are the names a configuration file is looked for under,
// in the order docs/config-file.md states, the first present winning; a
// set would make the choice between two present files depend on map
// iteration.
var configFileNames = []string{
	".yamlfmt",
	"yamlfmt.yml",
	"yamlfmt.yaml",
	".yamlfmt.yaml",
	".yamlfmt.yml",
}

const configHomeDir string = "yamlfmt"

var (
	errNoConfFlag       = errors.New("config path not specified in --conf")
	errConfPathInvalid  = errors.New("config path specified in --conf was invalid")
	errConfPathNotExist = errors.New("no config file found")
	errConfPathIsDir    = errors.New("config path is dir")
	errNoConfigHome     = errors.New("missing required env var for config home")
)

type configPathError struct {
	path string
	err  error
}

func (e *configPathError) Error() string {
	if errors.Is(e.err, errConfPathInvalid) {
		return fmt.Sprintf("config path %s was invalid", e.path)
	}

	if errors.Is(e.err, errConfPathNotExist) {
		return "no config file found in directory " + filepath.Dir(e.path)
	}

	if errors.Is(e.err, errConfPathIsDir) {
		return fmt.Sprintf("config path %s is a directory", e.path)
	}

	return e.err.Error()
}

func (e *configPathError) Unwrap() error {
	return e.err
}

func readConfig(path string) (map[string]any, error) {
	yamlBytes, err := xos.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var configData map[string]interface{}

	err = yaml.Unmarshal(yamlBytes, &configData)
	if err != nil {
		return nil, err
	}

	return configData, nil
}

func getConfigPath() (string, error) {
	// First priority: specified in cli flag
	configPath, err := getConfigPathFromFlag()
	if err != nil {
		// If they don't provide a conf flag, we continue. If
		// a conf flag is provided and it's wrong, we consider
		// that a failure state.
		if !errors.Is(err, errNoConfFlag) {
			return "", err
		}
	} else {
		return configPath, nil
	}

	// Second priority: in the working directory
	configPath, err = getConfigPathFromDirTree()
	// In this scenario, no errors are considered a failure state,
	// so we continue to the next fallback if there are no errors.
	if err == nil {
		return configPath, nil
	}

	if !*flagDisableGlobalConf {
		// Third priority: in home config directory
		configPath, err = getConfigPathFromConfigHome()
		// In this scenario, no errors are considered a failure state,
		// so we continue to the next fallback if there are no errors.
		if err == nil {
			return configPath, nil
		}
	}

	// All else fails, no path and no error (signals to
	// use default config).
	slog.Debug("no config file found, using default config", yamlfmt.DebugCodeAttr, yamlfmt.DebugCodeConfig)

	return "", nil
}

func getConfigPathFromFlag() (string, error) {
	// First check if the global configuration was explicitly requested as that takes precedence.
	if *flagGlobalConf {
		slog.Debug("using -global_conf flag", yamlfmt.DebugCodeAttr, yamlfmt.DebugCodeConfig)
		return getConfigPathFromConfigHome()
	}
	// If the global config wasn't explicitly requested, check if there was a specific configuration path supplied.
	configPath := *flagConf
	if configPath != "" {
		slog.Debug("using config path from -conf flag",
			yamlfmt.DebugCodeAttr, yamlfmt.DebugCodeConfig, "path", configPath)

		return configPath, validatePath(configPath)
	}

	slog.Debug("no config path specified in -conf", yamlfmt.DebugCodeAttr, yamlfmt.DebugCodeConfig)

	return configPath, errNoConfFlag
}

// This function searches up the directory tree until it finds
// a config file.
func getConfigPathFromDirTree() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	absPath, err := filepath.Abs(wd)
	if err != nil {
		return "", err
	}

	dir := absPath
	for {
		configPath, err := getConfigPathFromDir(dir)
		if err == nil {
			slog.Debug("found config", yamlfmt.DebugCodeAttr, yamlfmt.DebugCodeConfig, "path", configPath)
			return configPath, nil
		}

		previousDir := dir

		dir = filepath.Dir(dir)
		if dir == previousDir {
			break
		}
	}

	return "", errConfPathNotExist
}

func getConfigPathFromConfigHome() (string, error) {
	// Build tags are a veritable pain in the behind,
	// I'm putting both config home functions in this
	// file. You can't stop me.
	if runtime.GOOS == "windows" {
		return getConfigPathFromAppDataLocal()
	}

	return getConfigPathFromXdgConfigHome()
}

func getConfigPathFromXdgConfigHome() (string, error) {
	// An empty value is no value and a relative one is ignored: joined as
	// they are, they name a directory of the tree being formatted.
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(configHome) {
		home := os.Getenv("HOME")
		if home == "" {
			return "", errNoConfigHome
		}

		configHome = filepath.Join(home, ".config")
	}

	homeConfigPath := filepath.Join(configHome, configHomeDir)

	return getConfigPathFromDir(homeConfigPath)
}

func getConfigPathFromAppDataLocal() (string, error) {
	configHome := os.Getenv("LOCALAPPDATA")
	if configHome == "" {
		return "", errNoConfigHome
	}

	homeConfigPath := filepath.Join(configHome, configHomeDir)

	return getConfigPathFromDir(homeConfigPath)
}

func getConfigPathFromDir(dir string) (string, error) {
	for _, filename := range configFileNames {
		configPath := filepath.Join(dir, filename)
		if err := validatePath(configPath); err == nil {
			slog.Debug("found config", yamlfmt.DebugCodeAttr, yamlfmt.DebugCodeConfig, "path", configPath)
			return configPath, nil
		}
	}

	slog.Debug("no config file found", yamlfmt.DebugCodeAttr, yamlfmt.DebugCodeConfig, "dir", dir)

	return "", errConfPathNotExist
}

func validatePath(path string) error {
	info, err := xos.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &configPathError{
				path: path,
				err:  errConfPathNotExist,
			}
		}

		return &configPathError{
			path: path,
			err:  err,
		}
	}

	// A directory is not a configuration file; the stat succeeded, so the
	// info is there to ask.
	if info.IsDir() {
		return &configPathError{
			path: path,
			err:  errConfPathIsDir,
		}
	}

	return nil
}

func makeCommandConfigFromData(configData map[string]any) (*command.Config, error) {
	altFormatter := detectAlternateFormatterFlag()

	config := command.Config{FormatterConfig: command.NewFormatterConfig()}
	if err := configmap.Decode(configData, &config); err != nil {
		return nil, err
	}

	// An alternate formatter flag replaces the configured formatter, its
	// settings included; the rest of the configuration stands.
	if altFormatter != "" {
		config.FormatterConfig = command.NewFormatterConfig()
		config.FormatterConfig.Type = altFormatter
	}

	// Parse overrides for formatter configuration
	if len(flagFormatter) > 0 {
		overrides, err := parseFormatterConfigFlag(flagFormatter)
		if err != nil {
			return nil, err
		}

		config.FormatterConfig, err = override(config.FormatterConfig, overrides)
		if err != nil {
			return nil, err
		}
	}

	if config.LineEnding == "" {
		config.LineEnding = yamlfmt.LineBreakStyleLF
	}

	// Default to yaml and yml extensions
	if len(config.Extensions) == 0 {
		config.Extensions = []string{"yaml", "yml"}
	}

	// Apply the general rule that the config takes precedence over
	// the command line flags.
	if !config.Doublestar {
		config.Doublestar = *flagDoublestar
	}

	if !config.ContinueOnError {
		config.ContinueOnError = *flagContinueOnError
	}

	if !config.GitignoreExcludes {
		config.GitignoreExcludes = *flagGitignoreExcludes
	}

	config.GitignorePath = pickFirst(config.GitignorePath, *flagGitignorePath)
	config.OutputFormat = pickFirst(config.OutputFormat, getOutputFormatFromFlag(), engine.EngineOutputDefault)

	defaultMatchType := yamlfmt.MatchTypeStandard
	if config.Doublestar {
		defaultMatchType = yamlfmt.MatchTypeDoublestar
	}

	config.MatchType = pickFirst(config.MatchType, yamlfmt.MatchType(*flagMatchType), defaultMatchType)

	// Overwrite config if includes are provided through args
	if len(flag.Args()) > 0 {
		config.Include = flag.Args()
	}

	// Append any additional data from array flags
	config.Exclude = append(config.Exclude, flagExclude...)
	config.Extensions = append(config.Extensions, flagExtensions...)

	return &config, nil
}

// pickFirst returns the first string in ss that is not empty.
func pickFirst[T ~string](ss ...T) T {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}

	return ""
}

// override is the formatter configuration with the flag's settings over
// it: a key of the flag takes the place of the one that names the same
// setting, in whatever case either is written, the type as any other.
func override(configured *command.FormatterConfig, flagged map[string]any) (*command.FormatterConfig, error) {
	settings := maps.Clone(configured.FormatterSettings)
	settings["type"] = configured.Type

	maps.DeleteFunc(settings, func(key string, _ any) bool {
		for given := range flagged {
			if strings.EqualFold(given, key) {
				return true
			}
		}

		return false
	})

	for key, value := range flagged {
		// A type names a formatter, whatever the flag parsing read it as.
		if strings.EqualFold(key, "type") {
			value = fmt.Sprint(value)
		}

		settings[key] = value
	}

	out := command.NewFormatterConfig()
	if err := configmap.Decode(settings, out); err != nil {
		return nil, err
	}

	return out, nil
}

func parseFormatterConfigFlag(flagValues []string) (map[string]any, error) {
	formatterValues := map[string]any{}
	flagErrors := collections.Errors{}

	// Expected format: fieldname=value
	for _, configField := range flagValues {
		if strings.Count(configField, "=") != 1 {
			flagErrors = append(
				flagErrors,
				fmt.Errorf("badly formatted config field: %s", configField),
			)

			continue
		}

		kv := strings.Split(configField, "=")

		// Try to parse as integer
		vInt, err := strconv.ParseInt(kv[1], 10, 64)
		if err == nil {
			formatterValues[kv[0]] = vInt
			continue
		}

		// Try to parse as boolean
		vBool, err := strconv.ParseBool(kv[1])
		if err == nil {
			formatterValues[kv[0]] = vBool
			continue
		}

		// Fall through to parsing as string
		formatterValues[kv[0]] = kv[1]
	}

	return formatterValues, flagErrors.Combine()
}

// detectAlternateFormatterFlag knows the one alternate formatter flag; a second
// one needs a check that at most one was given.
func detectAlternateFormatterFlag() string {
	if *flagKyaml {
		return kyaml.KYAMLFormatterType
	}

	return ""
}
