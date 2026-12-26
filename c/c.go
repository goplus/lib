/*
 * Copyright (c) 2024 The XGo Authors (xgo.dev). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package c

import (
	"unsafe"
)

type (
	Void = [0]byte

	Char8T  = byte
	Char16T = uint16
	Char32T = uint32

	Float  = float32
	Double = float64

	Float16 = uint16 // TODO(xsw): implement Float16

	Pointer = unsafe.Pointer
	FilePtr = *FILE

	Int  int32
	Uint uint32

	// Long, Ulong, SizeT, SsizeT, PtrdiffT, IntptrT, UintptrT and WcharT
	// are defined in platform-specific files.

	LongLong  int64
	UlongLong uint64
)

type FILE struct {
	Unused [0]byte
}

type integer interface {
	~int | ~uint | ~uintptr | ~int32 | ~uint32 | ~int64 | ~uint64
}

type Int8T = int8
type Int16T = int16
type Int32T = int32
type Int64T = int64

type Uint8T = uint8
type Uint16T = uint16
type Uint32T = uint32
type Uint64T = uint64

type IntmaxT = LongLong
type UintmaxT = UlongLong

// -----------------------------------------------------------------------------

type DivT struct {
	Quot Int
	Rem  Int
}

type LdivT struct {
	Quot Long
	Rem  Long
}

type LldivT struct {
	Quot LongLong
	Rem  LongLong
}

// -----------------------------------------------------------------------------

// Str returns a NUL-terminated C string for s.
func Str(s string) *Char {
	s += "\x00"
	return (*Char)(Pointer(unsafe.StringData(s)))
}

// Func returns the underlying function address for a Go or native function value.
func Func(fn any) Pointer {
	if fn == nil {
		return nil
	}
	data := (*[2]Pointer)(Pointer(&fn))[1]
	if data == nil {
		return nil
	}
	return *(*Pointer)(data)
}

func Advance[PtrT any, I integer](ptr PtrT, offset I) PtrT {
	if unsafe.Sizeof(ptr) != unsafe.Sizeof(Pointer(nil)) {
		panic("c.Advance: PtrT must be a pointer type")
	}
	var stride uintptr = 1
	switch any(ptr).(type) {
	case Pointer, *int8, *byte:
		stride = 1
	case *int16, *uint16:
		stride = 2
	case *int32, *uint32, *Int, *Uint, *Float:
		stride = 4
	case *int64, *uint64, *LongLong, *UlongLong, *Double:
		stride = 8
	case *int, *uint, *uintptr, *Pointer, **int8, **byte:
		stride = unsafe.Sizeof(uintptr(0))
	case *Long, *Ulong:
		stride = unsafe.Sizeof(Long(0))
	case *SizeT, *SsizeT:
		stride = unsafe.Sizeof(SizeT(0))
	case *PtrdiffT, *IntptrT, *UintptrT:
		stride = unsafe.Sizeof(IntptrT(0))
	case *WcharT:
		stride = unsafe.Sizeof(WcharT(0))
	}
	p := *(*Pointer)(Pointer(&ptr))
	p = unsafe.Add(p, uintptr(offset)*stride)
	return *(*PtrT)(Pointer(&p))
}

func Index[T any, I integer](ptr *T, offset I) T {
	var zero T
	return *(*T)(unsafe.Add(Pointer(ptr), uintptr(offset)*unsafe.Sizeof(zero)))
}

var emptyAlloca byte

func Alloca(size uintptr) Pointer {
	if size == 0 {
		return Pointer(&emptyAlloca)
	}
	buf := make([]byte, size)
	return Pointer(&buf[0])
}

func AllocaCStr(s string) *Char {
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	return (*Char)(Pointer(&buf[0]))
}

func AllocaCStrs(strs []string, endWithNil bool) **Char {
	n := len(strs)
	if endWithNil {
		n++
	}
	if n == 0 {
		return nil
	}
	ptrs := make([]*Char, n)
	for i, s := range strs {
		ptrs[i] = AllocaCStr(s)
	}
	return &ptrs[0]
}

func AllocaNew[T any]() *T {
	return new(T)
}

//go:linkname Malloc C.malloc
func Malloc(size uintptr) Pointer

//go:linkname Calloc C.calloc
func Calloc(num uintptr, size uintptr) Pointer

//go:linkname Free C.free
func Free(ptr Pointer)

//go:linkname Realloc C.realloc
func Realloc(ptr Pointer, size uintptr) Pointer

//go:linkname Memcpy C.memcpy
func Memcpy(dst, src Pointer, n uintptr) Pointer

//go:linkname Memmove C.memmove
func Memmove(dst, src Pointer, n uintptr) Pointer

//go:linkname Memset C.memset
func Memset(s Pointer, c Int, n uintptr) Pointer

//go:linkname Memchr C.memchr
func Memchr(s Pointer, c Int, n uintptr) Pointer

//go:linkname Memcmp C.memcmp
func Memcmp(s1, s2 Pointer, n uintptr) Int

// -----------------------------------------------------------------------------

//go:linkname Strlen C.strlen
func Strlen(s *Char) uintptr

//go:linkname Strcpy C.strcpy
func Strcpy(dst, src *Char) *Char

//go:linkname Strncpy C.strncpy
func Strncpy(dst, src *Char, n uintptr) *Char

//go:linkname Strcat C.strcat
func Strcat(dst, src *Char) *Char

//go:linkname Strncat C.strncat
func Strncat(dst, src *Char, n uintptr) *Char

//go:linkname Strcmp C.strcmp
func Strcmp(s1, s2 *Char) Int

//go:linkname Strncmp C.strncmp
func Strncmp(s1, s2 *Char, n uintptr) Int

//go:linkname Strchr C.strchr
func Strchr(s *Char, c Int) *Char

//go:linkname Strrchr C.strrchr
func Strrchr(s *Char, c Int) *Char

//go:linkname Strstr C.strstr
func Strstr(s1, s2 *Char) *Char

//go:linkname Strdup C.strdup
func Strdup(s *Char) *Char

//go:linkname Strndup C.strndup
func Strndup(s *Char, n uintptr) *Char

//go:linkname Strtok C.strtok
func Strtok(s, delim *Char) *Char

//go:linkname Strerror C.strerror
func Strerror(errnum Int) *Char

//go:linkname Sprintf C.sprintf
func Sprintf(s *Char, format *Char, __llgo_va_list ...any) Int

//go:linkname Snprintf C.snprintf
func Snprintf(s *Char, n uintptr, format *Char, __llgo_va_list ...any) Int

//go:linkname Vsnprintf C.vsnprintf
func Vsnprintf(s *Char, n uintptr, format *Char, ap Pointer) Int

// -----------------------------------------------------------------------------

// GoString converts a C string to a Go string.
func GoString(cstr *Char, n ...any) string {
	if cstr == nil {
		return ""
	}
	var length uintptr
	if len(n) == 0 {
		length = Strlen(cstr)
	} else {
		switch v := n[0].(type) {
		case int:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case uintptr:
			length = v
		case uint:
			length = uintptr(v)
		case int32:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case uint32:
			length = uintptr(v)
		case int64:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case uint64:
			length = uintptr(v)
		case Int:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case Uint:
			length = uintptr(v)
		case Long:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case Ulong:
			length = uintptr(v)
		case LongLong:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case UlongLong:
			length = uintptr(v)
		case SizeT:
			length = uintptr(v)
		case SsizeT:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case PtrdiffT:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case IntptrT:
			if v <= 0 {
				return ""
			}
			length = uintptr(v)
		case UintptrT:
			length = uintptr(v)
		default:
			panic("c.GoString: unsupported length type")
		}
	}
	if length == 0 {
		return ""
	}
	return string(unsafe.Slice((*byte)(Pointer(cstr)), int(length)))
}

func GoStringData(s string) *Char {
	return (*Char)(Pointer(unsafe.StringData(s)))
}

func GoDeferData() Pointer {
	return nil
}

// -----------------------------------------------------------------------------

func ClosureData[ClosureT any](closure ClosureT) Pointer {
	ret := new(ClosureT)
	*ret = closure
	return Pointer(ret)
}

func GoClosure[ClosureT any](data Pointer) (closure ClosureT) {
	return *(*ClosureT)(data)
}

// -----------------------------------------------------------------------------

func AllocaSigjmpBuf() Pointer {
	var buf [64]uintptr
	return Pointer(&buf[0])
}

func Unreachable() {
	panic("unreachable")
}

// -----------------------------------------------------------------------------

//go:linkname Exit C.exit
func Exit(Int)

// -----------------------------------------------------------------------------

//go:linkname Rand C.rand
func Rand() Int

//llgo:cdecl
type QsortCompare func(a, b Pointer) Int

//go:linkname Qsort C.qsort
func Qsort(base Pointer, count, elem uintptr, compar QsortCompare)

// -----------------------------------------------------------------------------

//go:linkname Atoi C.atoi
func Atoi(s *Char) Int

// -----------------------------------------------------------------------------

//go:linkname Printf C.printf
func Printf(format *Char, __llgo_va_list ...any) Int

//go:linkname Fprintf C.fprintf
func Fprintf(fp FilePtr, format *Char, __llgo_va_list ...any) Int

//go:linkname Fwrite C.fwrite
func Fwrite(data Pointer, size, count uintptr, fp FilePtr) uintptr

//go:linkname Fputc C.fputc
func Fputc(c Int, fp FilePtr) Int

//go:linkname Fputs C.fputs
func Fputs(s *Char, fp FilePtr) Int

//go:linkname Fread C.fread
func Fread(data Pointer, size, count uintptr, fp FilePtr) uintptr

//go:linkname Fflush C.fflush
func Fflush(fp FilePtr) Int

//go:linkname Fopen C.fopen
func Fopen(c *Char, mod *Char) FilePtr

//go:linkname Fclose C.fclose
func Fclose(fp FilePtr) Int

//go:linkname Perror C.perror
func Perror(s *Char)

// -----------------------------------------------------------------------------

type IconvT = Pointer

// -----------------------------------------------------------------------------

type LocaleT = Pointer

// -----------------------------------------------------------------------------

//go:linkname Usleep C.usleep
func Usleep(useconds Uint) Int

// -----------------------------------------------------------------------------

type Option struct {
	Name   *Char
	HasArg Int
	Flag   *Int
	Val    Int
}

//go:linkname Argc C.__llgo_argc
var Argc Int

//go:linkname Argv C.__llgo_argv
var Argv **Char

//go:linkname Optarg C.optarg
var Optarg *Char

//go:linkname Optind C.optind
var Optind Int

//go:linkname Opterr C.opterr
var Opterr Int

//go:linkname Optopt C.optopt
var Optopt Int

//go:linkname Getopt C.getopt
func Getopt(argc Int, argv **Char, optstring *Char) Int

//go:linkname GetoptLong C.getopt_long
func GetoptLong(argc Int, argv **Char, optstring *Char, longopts *Option, longindex *Int) Int

//go:linkname GetoptLongOnly C.getopt_long_only
func GetoptLongOnly(argc Int, argv **Char, optstring *Char, longopts *Option, longindex *Int) Int

// -----------------------------------------------------------------------------

// SRC_FILE expands at compile time to a NUL-terminated C string containing the
// source file path at the point of use (equivalent to C's __FILE__).
//
//go:linkname SRC_FILE llgo.file
var SRC_FILE *Char

// SRC_LINE expands at compile time to the source line number at the point of
// use (equivalent to C's __LINE__).
//
//go:linkname SRC_LINE llgo.line
var SRC_LINE Int

// -----------------------------------------------------------------------------
