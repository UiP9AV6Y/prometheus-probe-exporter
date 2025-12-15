package probe

import (
	"github.com/google/cel-go/cel"
)

type Expect string

func (e Expect) Or(other Expect) Expect {
	if e != "" {
		return e
	}

	return other
}

func (e Expect) CelCompile(env *cel.Env) (*cel.Ast, *cel.Issues) {
	return env.Compile(string(e.Or("true == true")))
}

func (e Expect) CelProgram(opts ...cel.EnvOption) (cel.Program, error) {
	env, err := cel.NewEnv(opts...)
	if err != nil {
		return nil, err
	}

	ast, issues := e.CelCompile(env)
	if issues != nil && issues.Err() != nil {
		return nil, issues.Err()
	}

	return env.Program(ast, cel.InterruptCheckFrequency(100))
}
