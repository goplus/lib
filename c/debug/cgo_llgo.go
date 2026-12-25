//go:build llgo && linux

package debug

// #cgo LDFLAGS: -lunwind
import "C"
