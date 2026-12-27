// Copyright 2026
// license that can be found in the LICENSE file.

package params

import (
	"fmt"
	"strings"
)

type (
	// ArgsFunc transforms one or more CLI flag names (for example, by prepending a prefix).
	ArgsFunc func(...string) []string

	// ArgFunc transforms a single CLI flag name.
	ArgFunc func(string) string

	// EnvFunc transforms an environment variable name (for example, by prepending a prefix).
	EnvFunc func(string) string
)

// ArgsWithPrefixFunc returns an [ArgsFunc] that prepends argPrefix (trimmed of leading/trailing '-')
// separated by '-' to each flag name.
// If argPrefix is empty, flag names are returned unchanged.
func ArgsWithPrefixFunc(argPrefix string) ArgsFunc {
	argPrefix = strings.Trim(argPrefix, "-")

	return func(args ...string) []string {
		return argsWithPrefix(argPrefix, args...)
	}
}

// ArgWithPrefixFunc returns an [ArgFunc] that prepends argPrefix to a single CLI flag name.
func ArgWithPrefixFunc(argPrefix string) ArgFunc {
	fn := ArgsWithPrefixFunc(argPrefix)

	return func(a string) string {
		return fn(a)[0]
	}
}

// EnvWithPrefixFunc returns an [EnvFunc] that prepends envPrefix (trimmed of leading/trailing '_')
// separated by '_' to an environment variable name.
// If envPrefix is empty, the variable name is returned unchanged.
func EnvWithPrefixFunc(envPrefix string) EnvFunc {
	envPrefix = strings.Trim(envPrefix, "_")

	return func(envName string) string {
		return envWithPrefix(envPrefix, envName)
	}
}

// ArgsOrDefault returns passed if non-empty, or def when passed is empty.
// It panics with panicMsg if passed contains only empty strings or names starting with '-'.
func ArgsOrDefault(passed, def []string, panicMsg string) []string {
	if len(passed) == 0 {
		return def
	}

	res := make([]string, 0, len(passed))

	for _, f := range passed {
		if f == "" || strings.HasPrefix(f, "-") {
			continue
		}

		res = append(res, f)
	}

	if len(res) == 0 {
		panic(fmt.Sprintf("passed empty flags names or all names started with '-' for %s", panicMsg))
	}

	return passed
}

var (
	dummyArgsFunc ArgsFunc = func(args ...string) []string {
		return argsWithPrefix("", args...)
	}

	dummyEnvFunc EnvFunc = func(env string) string {
		return envWithPrefix("", env)
	}
)

func argsWithPrefix(argPrefix string, argName ...string) []string {
	if len(argName) == 0 {
		panic("pass empty args to ArgsFunc")
	}

	res := make([]string, 0, len(argName))

	for _, a := range argName {
		if a == "" {
			continue
		}

		if argPrefix != "" {
			a = fmt.Sprintf("%s-%s", argPrefix, a)
		}

		res = append(res, a)
	}

	if len(res) == 0 {
		panic("result of ArgsFunc is empty array")
	}

	return res
}

func envWithPrefix(envPrefix string, envName string) string {
	if envPrefix == "" {
		return envName
	}

	return fmt.Sprintf("%s_%s", envPrefix, envName)
}
