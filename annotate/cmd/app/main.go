package main

import (
	"fmt"

	"gonexample.local/annotate/internal/store"
)

func main() {
	s := store.Default()
	s.Put(&store.Item{Name: "first"})
	if it := store.First(s); it != nil {
		fmt.Println(it.Name)
	}
	fmt.Println(store.Label(&store.Item{Name: "second"}))
}
