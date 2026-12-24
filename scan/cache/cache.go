// Package cache is ordinary Go. Its contracts are in
// annotations/gonexample.local/scan/cache.gna.
package cache

type Item struct{ Name string }

type Cache struct{ items map[string]*Item }

// New never returns nil.
func New() *Cache { return &Cache{items: map[string]*Item{}} }

// Put needs a non-nil item.
func (c *Cache) Put(it *Item) { c.items[it.Name] = it }

// Get returns nil when the name is unknown.
func (c *Cache) Get(name string) *Item { return c.items[name] }
