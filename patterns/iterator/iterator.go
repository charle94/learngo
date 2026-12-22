package iterator

// Iterator walks a collection without exposing its storage.
type Iterator interface {
	First() (string, bool)
	Last() (string, bool)
	Next()
	Prev()
	Done() bool
	Current() (string, bool)
}

// Aggregate creates an iterator over its items.
type Aggregate struct {
	items []string
}

func NewAggregate(items []string) *Aggregate {
	cp := append([]string(nil), items...)
	return &Aggregate{items: cp}
}

func (a *Aggregate) Count() int { return len(a.items) }

func (a *Aggregate) Iterator() Iterator {
	return &sliceIterator{agg: a, current: 0}
}

type sliceIterator struct {
	agg     *Aggregate
	current int
}

func (it *sliceIterator) First() (string, bool) {
	it.current = 0
	return it.Current()
}

func (it *sliceIterator) Last() (string, bool) {
	if it.agg.Count() == 0 {
		it.current = 0
		return "", false
	}
	it.current = it.agg.Count() - 1
	return it.Current()
}

func (it *sliceIterator) Next() {
	if it.current < it.agg.Count() {
		it.current++
	}
}

func (it *sliceIterator) Prev() {
	if it.current >= 0 {
		it.current--
	}
}

func (it *sliceIterator) Done() bool {
	return it.current < 0 || it.current >= it.agg.Count()
}

func (it *sliceIterator) Current() (string, bool) {
	if it.Done() {
		return "", false
	}
	return it.agg.items[it.current], true
}
