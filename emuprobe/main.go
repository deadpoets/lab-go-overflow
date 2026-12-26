// Command emuprobe recovers nil dereferences at a few stack shapes and
// prints each step, so a crash shows which one the platform cannot handle.
package main

import (
	"fmt"
	"runtime"
)

var sink *int

//go:noinline
func fault() (ok bool) {
	defer func() { ok = recover() != nil }()
	return *sink == 0
}

//go:noinline
func grow(n int, f func() bool) bool {
	var pad [1024]byte
	pad[0] = byte(n)
	if n == 0 {
		return f()
	}
	return grow(n-1, f) && pad[0] == byte(n)
}

func onNew(f func() bool) bool {
	c := make(chan bool)
	go func() { c <- f() }()
	return <-c
}

func main() {
	fmt.Println(runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Println("1 fresh goroutine:", onNew(fault))
	fmt.Println("2 deep (64 frames of 1 KiB):", onNew(func() bool { return grow(64, fault) }))
	park, done := make(chan bool), make(chan bool)
	go func() {
		grow(64, func() bool { return true })
		<-park
		done <- fault()
	}()
	for i := 0; i < 8; i++ {
		runtime.GC()
	}
	park <- true
	fmt.Println("3 after grow, park, 8 GCs:", <-done)
}
