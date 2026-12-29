package runtime

// Size of the GoCont pool. The value of 10 was reached by trial-and-error but
// is probably not optimal.
const goContPoolSize = 10

// Pool for reusing Go continuations. It is modelled exactly on luacontpool.go,
// which has some documentation :)
type goContPool struct {
	conts [goContPoolSize]*GoCont
	next  int
}

// get returns a GoCont where only r is set.  All the calls to a pool must pass
// the same r, because a GoCont keeps it when it is released.
func (p *goContPool) get(r *Runtime) *GoCont {
	if p.next == 0 {
		return &GoCont{r: r}
	}
	p.next--
	c := p.conts[p.next]
	p.conts[p.next] = nil
	return c
}

func (p *goContPool) release(c *GoCont) {
	*c = GoCont{r: c.r}
	if p.next == goContPoolSize {
		return
	}
	p.conts[p.next] = c
	p.next++
}
