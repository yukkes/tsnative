package front

import (
	"github.com/microsoft/typescript-go/tsnative"
	"github.com/yukkes/tsnative/internal/ir"
)

func (c *compiler) log(x *shim.Node) (value, error) {
	if !c.global("console") {
		return value{}, c.fail(c.at(x), "uninitialized local console")
	}
	out := ir.Output{Span: c.span(c.at(x))}
	for _, arg := range x.Arguments() {
		v, e := c.expr(arg)
		if e != nil {
			return value{}, e
		}
		if v.fields != nil || v.fn != nil || v.class != nil || v.keyAdapter {
			return value{}, c.fail(c.at(arg), "unsupported object display")
		}
		out.Args = append(out.Args, v.id)
	}
	c.p = append(c.p, out)
	return c.apply(x, ir.Missing), nil
}

type job struct {
	fn       *closure
	argument value
}

// The supported reactions are on already fulfilled promises. Append their
// operations after the synchronous body, including jobs enqueued by jobs.
func (c *compiler) schedule(call, p *shim.Node) (value, error) {
	resolve := shim.Unwrap(p.Expression())
	if !directCall(resolve) || !method(resolve, "Promise", "resolve") || !c.global("Promise") || len(resolve.Arguments()) > 1 || len(call.Arguments()) != 1 {
		return value{}, c.fail(c.at(call), "unsupported promise chain")
	}
	arg := c.apply(resolve, ir.Missing)
	if len(resolve.Arguments()) == 1 {
		v, e := c.expr(resolve.Arguments()[0])
		if e != nil {
			return value{}, e
		}
		if v.fields != nil {
			return value{}, c.fail(c.at(resolve), "unsupported thenable")
		}
		arg = v
	}
	callback, e := c.expr(call.Arguments()[0])
	if e != nil {
		return value{}, e
	}
	if callback.fn == nil || callback.fn.generator {
		return value{}, c.fail(c.at(call), "unsupported reaction")
	}
	c.jobs = append(c.jobs, job{callback.fn, arg})
	return c.apply(call, ir.Missing), nil
}
func (c *compiler) drain() error {
	for i := 0; i < len(c.jobs); i++ {
		j := c.jobs[i]
		c.source = j.fn.src
		if i >= 10000 {
			return c.fail(c.at(j.fn.node), "unsupported unbounded job queue")
		}
		if _, e := c.invokeWith(j.fn.node, j.fn, nil, []value{j.argument}); e != nil {
			return e
		}
	}
	return nil
}
