// Copyright 2026
// license that can be found in the LICENSE file.

package params

import (
	"flag"
	"fmt"
	"os"
)

// Param describes a single configuration parameter backed by one or more CLI flag aliases
// and an environment variable, with optional default value and required validation.
// Param is not safe for concurrent modification before [Param.Init] is called.
type Param struct {
	set *flagSet

	name string
	help string

	required bool
	def      string

	envName   string
	argsNames []string

	argsFunc ArgsFunc
	envFunc  EnvFunc

	dest []*string
}

// NewParam creates a [Param] identified by name, bound to CLI flag aliases argsNames and environment variable envName,
// using help as its usage description.
func NewParam(name string, argsNames []string, envName string, help string) *Param {
	return &Param{
		name: name,

		help: help,

		envName:   envName,
		argsNames: argsNames,

		argsFunc: dummyArgsFunc,
		envFunc:  dummyEnvFunc,

		dest: make([]*string, 0, len(argsNames)),
	}
}

// SetFuncsForParams applies argsFunc and envFunc to all provided [Param] instances.
func SetFuncsForParams(argsFunc ArgsFunc, envFunc EnvFunc, params ...*Param) {
	for _, p := range params {
		p.WithArgsFunc(argsFunc).WithEnvFunc(envFunc)
	}
}

// ExtractParam extracts the string value from p via [Param.ExtractString] and converts it to T using converter.
func ExtractParam[T any](p *Param, converter func(string) (T, error)) (T, error) {
	var zero T

	strVal, err := p.ExtractString()
	if err != nil {
		return zero, err
	}

	return converter(strVal)
}

// Init registers the parameter's CLI flags on the first non-nil [flag.FlagSet] in set,
// or on the global [flag.CommandLine] if set is omitted or nil.
// It returns an error if the target flag set is already parsed or if any flag name collides.
func (p *Param) Init(set ...*flag.FlagSet) error {
	s, err := newFlagSet(set)
	if err != nil {
		return err
	}

	p.set = s

	names := p.argsFunc(p.argsNames...)

	defMsg := ""
	if p.def != "" {
		defMsg = ". By default " + p.def
	}

	help := fmt.Sprintf("%s (can be set with env %s)%s", p.help, p.getEnvName(), defMsg)

	return p.set.initFlags(names, &p.dest, help)
}

// WithArgsFunc sets a non-nil [ArgsFunc] used to transform CLI flag names during [Param.Init] and returns p.
func (p *Param) WithArgsFunc(f ArgsFunc) *Param {
	if f != nil {
		p.argsFunc = f
	}

	return p
}

// WithEnvFunc sets a non-nil [EnvFunc] used to transform the environment variable name and returns p.
func (p *Param) WithEnvFunc(f EnvFunc) *Param {
	if f != nil {
		p.envFunc = f
	}

	return p
}

// WithRequired configures whether [Param.ExtractString] fails when no flag, environment variable,
// or non-empty default is provided, and returns p.
func (p *Param) WithRequired(f bool) *Param {
	p.required = f
	return p
}

// WithDefault sets the fallback value d used when neither the environment variable nor any CLI flag is set,
// and returns p.
func (p *Param) WithDefault(d string) *Param {
	p.def = d
	return p
}

// ExtractString resolves and returns the parameter's string value after flags have been parsed.
// Precedence order is: non-empty environment variable, single non-empty CLI flag, then default value.
// It returns an error if p is uninitialized, flags are not yet parsed, multiple flag aliases were set,
// or the parameter is required and no value was found.
func (p *Param) ExtractString() (string, error) {
	if err := p.isInit(); err != nil {
		return "", err
	}

	if err := p.set.NotParsed(); err != nil {
		return "", err
	}

	envName := p.getEnvName()

	if envVal := os.Getenv(envName); envVal != "" {
		return envVal, nil
	}

	res := ""

	for _, vPtr := range p.dest {
		v := *vPtr

		if v == "" {
			continue
		}

		if res != "" {
			return "", fmt.Errorf("found multiple flags passed for Param '%s'", p.name)
		}

		res = v
	}

	if res == "" {
		if p.required {
			return "", fmt.Errorf("value for Param '%s' not found", p.name)
		}

		res = p.def

		if res == "" && p.required {
			return "", fmt.Errorf("value for Param '%s' not found and default val not set", p.name)
		}
	}

	return res, nil
}

func (p *Param) getEnvName() string {
	return p.envFunc(p.envName)
}

func (p *Param) isInit() error {
	if p == nil {
		return fmt.Errorf("Param is nil")
	}

	if p.set == nil {
		return fmt.Errorf("Param '%s' is not initialized. Please call Init before extract", p.name)
	}

	if len(p.dest) == 0 {
		return fmt.Errorf("Param '%s' is not initialized, empty destination array", p.name)
	}

	for i := range p.dest {
		if p.dest[i] == nil {
			return fmt.Errorf("Param '%s' is not initialized, nil string at %d", p.name, i)
		}
	}

	return nil
}
