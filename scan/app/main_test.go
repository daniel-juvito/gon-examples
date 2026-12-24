package main

import (
	"testing"

	"gonexample.local/scan/cache"
)

// *_test.go files are skipped by scan: this nil is not reported.
func TestPut(t *testing.T) {
	defer func() { _ = recover() }()
	cache.New().Put(nil)
}
