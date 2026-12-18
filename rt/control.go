package rt

type Callable func(...Value) Value

// Each closes a live iterator when the body requests a break.
func Each(next func() (Value, bool), closeIterator func(), body func(Value) bool) {
	for {
		v, ok := next()
		if !ok {
			return
		}
		if !body(v) {
			if closeIterator != nil {
				closeIterator()
			}
			return
		}
	}
}

type Jobs struct {
	queue   []func()
	running bool
}

func (q *Jobs) Enqueue(job func()) { q.queue = append(q.queue, job) }
func (q *Jobs) Drain() {
	if q.running {
		return
	}
	q.running = true
	defer func() { q.running = false }()
	for len(q.queue) > 0 {
		job := q.queue[0]
		q.queue[0] = nil
		q.queue = q.queue[1:]
		job()
	}
}
