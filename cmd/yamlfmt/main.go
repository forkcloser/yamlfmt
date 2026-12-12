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

package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"

	"github.com/forkcloser/yamlfmt"
	"github.com/forkcloser/yamlfmt/command"
	"github.com/forkcloser/yamlfmt/formatters/basic"
	"github.com/forkcloser/yamlfmt/formatters/kyaml"
)

var (
	version = ""
	commit  = ""
)

func main() {
	err := run()

	if usage, wrong := errors.AsType[*usageError](err); wrong {
		fmt.Fprint(os.Stderr, usage.text)
		os.Exit(2)
	}

	if err != nil {
		// The command's own failure is its output, as before: the lint and
		// format diffs are reported this way, not a log record.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	bindArrayFlags()
	configureHelp()

	if asked, err := parseFlags(); asked || err != nil {
		return err
	}

	// Every package logs through slog's default logger; the command decides
	// what is written, where, and which -debug codes get through.
	slog.SetDefault(slog.New(newDebugHandler(os.Stderr, flagDebug)))

	if *flagVersion {
		currentVersion, currentCommit := getVersion()

		versionMessage := "yamlfmt " + currentVersion
		if currentCommit != "" {
			versionMessage += fmt.Sprintf(" (%s)", currentCommit)
		}

		fmt.Println(versionMessage)

		return nil
	}

	c := &command.Command{
		Operation: getOperationFromFlag(),
		Registry:  getFullRegistry(),
		Quiet:     *flagQuiet || *flagQuietShort,
		Verbose:   *flagVerbose || *flagVerboseShort,
	}

	configData := map[string]any{}

	configPath, err := getConfigPath()
	if err != nil {
		return err
	}

	if configPath != "" {
		configData, err = readConfig(configPath)
		if err != nil {
			return err
		}
	} else if len(os.Args) == 1 {
		// If the user doesn't have a yamlfmt config and didn't provide
		// any arguments, the command is destined to no-op. Provide the
		// default help message to indicate proper usage.
		flag.Usage()
		return nil
	}

	commandConfig, err := makeCommandConfigFromData(configData)
	if err != nil {
		return err
	}

	c.Config = commandConfig

	return c.Run()
}

func getFullRegistry() *yamlfmt.Registry {
	registry := yamlfmt.NewFormatterRegistry(&basic.BasicFormatterFactory{})
	registry.Add(&kyaml.KYAMLFormatterFactory{})

	return registry
}

func getVersion() (string, string) {
	// If version was set via ldflags, return that.
	if version != "" {
		return version, commit
	}

	buildInfo, ok := debug.ReadBuildInfo()
	// If buildinfo can't be read, return default values.
	if !ok {
		return "dev", ""
	}

	// Otherwise read the version from buildInfo (this is to cover
	// the go install usecase).
	return buildInfo.Main.Version, ""
}
