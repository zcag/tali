package counter

import "sort"

type Counter struct {
	m     map[string]int
	total int
}

type Entry struct {
	S string
	N int
}

func New() *Counter {
	return &Counter{m: make(map[string]int)}
}

func (c *Counter) Add(s string) {
	c.m[s]++
	c.total++
}

func (c *Counter) Total() int { return c.total }

func (c *Counter) Sorted() []Entry {
	es := make([]Entry, 0, len(c.m))
	for k, v := range c.m {
		es = append(es, Entry{S: k, N: v})
	}
	sort.Slice(es, func(i, j int) bool {
		if es[i].N == es[j].N {
			return es[i].S < es[j].S
		}
		return es[i].N < es[j].N
	})
	return es
}
