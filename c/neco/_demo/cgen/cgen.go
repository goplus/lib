package main

import (
	_ "unsafe"

	_ "github.com/goplus/lib/c"
	_ "github.com/goplus/lib/c/neco"
)

func main() {
	runMain()
}

//go:linkname runMain C.run_main
func runMain()
