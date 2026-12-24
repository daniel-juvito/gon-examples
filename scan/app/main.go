package main

import (
	"fmt"

	"gonexample.local/scan/cache"
)

func main() {
	c := cache.New()
	if c == nil { // GW001: New's result is non-nil (contract from cache.gna)
		return
	}
	c.Put(nil) // GN001: Put's parameter is non-nil

	seen := make(map[string]bool)
	if seen == nil { // GW001: make never gives nil
		return
	}

	it := c.Get("x")
	if it == nil { // ok: Get's result is ordinary (GW002 on the call: not in cache.gna)
		fmt.Println("missing", len(seen))
	}
}
