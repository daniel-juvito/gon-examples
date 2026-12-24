// Package store is ordinary Go: no ! anywhere. gon annotate proves some.
package store

type Item struct{ Name string }

type Store struct {
	items map[string]*Item
}

// New returns a composite literal on every path: its result is provable.
func New() *Store {
	return &Store{items: map[string]*Item{}}
}

// Default returns what New returns, so it is provable once New is.
func Default() *Store {
	return New()
}

// Put is only ever called with a non-nil item.
func (s *Store) Put(it *Item) {
	s.items[it.Name] = it
}

// Get may return nil: not provable.
func (s *Store) Get(name string) *Item {
	return s.items[name]
}

// First hands on what Get returns: not provable either. Its parameter is, since
// every caller in the module passes a proven *Store.
func First(s *Store) *Item {
	return s.Get("first")
}

// Label is only called with a non-nil item, but it checks for nil itself: a ! on
// it would contradict the code.
func Label(it *Item) string {
	if it == nil {
		return "none"
	}
	return it.Name
}
