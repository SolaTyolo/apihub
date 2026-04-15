package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/expr-lang/expr"
)

// evalExpr evaluates a github.com/expr-lang/expr program against vars.
// JSON fields are still named transformCel/outputCel for forward compatibility with a future CEL backend.
func evalExpr(src string, vars map[string]any) (any, error) {
	prog, err := expr.Compile(src)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	type result struct {
		v   any
		err error
	}
	ch := make(chan result, 1)
	go func() {
		v, err := expr.Run(prog, vars)
		ch <- result{v: v, err: err}
	}()
	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("expression evaluation timed out")
	case r := <-ch:
		return r.v, r.err
	}
}
