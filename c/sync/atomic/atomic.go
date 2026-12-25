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

package atomic

import (
	std_atomic "sync/atomic"
	"unsafe"
)

type valtype interface {
	~int | ~uint | ~uintptr | ~int32 | ~uint32 | ~int64 | ~uint64 | ~unsafe.Pointer
}

func isUnsafePointer[T valtype]() bool {
	var zero T
	_, ok := any(zero).(unsafe.Pointer)
	return ok
}

func Add[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		d := *(*uint32)(unsafe.Pointer(&v))
		old := std_atomic.AddUint32((*uint32)(unsafe.Pointer(ptr)), d) - d
		return *(*T)(unsafe.Pointer(&old))
	}
	d := *(*uint64)(unsafe.Pointer(&v))
	old := std_atomic.AddUint64((*uint64)(unsafe.Pointer(ptr)), d) - d
	return *(*T)(unsafe.Pointer(&old))
}

func Sub[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		d := *(*uint32)(unsafe.Pointer(&v))
		old := std_atomic.AddUint32((*uint32)(unsafe.Pointer(ptr)), ^d+1) + d
		return *(*T)(unsafe.Pointer(&old))
	}
	d := *(*uint64)(unsafe.Pointer(&v))
	old := std_atomic.AddUint64((*uint64)(unsafe.Pointer(ptr)), ^d+1) + d
	return *(*T)(unsafe.Pointer(&old))
}

func And[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*uint32)(unsafe.Pointer(ptr))
		mask := *(*uint32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadUint32(p)
			if std_atomic.CompareAndSwapUint32(p, old, old&mask) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*uint64)(unsafe.Pointer(ptr))
	mask := *(*uint64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadUint64(p)
		if std_atomic.CompareAndSwapUint64(p, old, old&mask) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func NotAnd[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*uint32)(unsafe.Pointer(ptr))
		mask := *(*uint32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadUint32(p)
			if std_atomic.CompareAndSwapUint32(p, old, ^(old & mask)) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*uint64)(unsafe.Pointer(ptr))
	mask := *(*uint64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadUint64(p)
		if std_atomic.CompareAndSwapUint64(p, old, ^(old & mask)) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func Or[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*uint32)(unsafe.Pointer(ptr))
		mask := *(*uint32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadUint32(p)
			if std_atomic.CompareAndSwapUint32(p, old, old|mask) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*uint64)(unsafe.Pointer(ptr))
	mask := *(*uint64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadUint64(p)
		if std_atomic.CompareAndSwapUint64(p, old, old|mask) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func Xor[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*uint32)(unsafe.Pointer(ptr))
		mask := *(*uint32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadUint32(p)
			if std_atomic.CompareAndSwapUint32(p, old, old^mask) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*uint64)(unsafe.Pointer(ptr))
	mask := *(*uint64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadUint64(p)
		if std_atomic.CompareAndSwapUint64(p, old, old^mask) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func Max[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*int32)(unsafe.Pointer(ptr))
		val := *(*int32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadInt32(p)
			next := old
			if val > next {
				next = val
			}
			if std_atomic.CompareAndSwapInt32(p, old, next) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*int64)(unsafe.Pointer(ptr))
	val := *(*int64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadInt64(p)
		next := old
		if val > next {
			next = val
		}
		if std_atomic.CompareAndSwapInt64(p, old, next) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func Min[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*int32)(unsafe.Pointer(ptr))
		val := *(*int32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadInt32(p)
			next := old
			if val < next {
				next = val
			}
			if std_atomic.CompareAndSwapInt32(p, old, next) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*int64)(unsafe.Pointer(ptr))
	val := *(*int64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadInt64(p)
		next := old
		if val < next {
			next = val
		}
		if std_atomic.CompareAndSwapInt64(p, old, next) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func UMax[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*uint32)(unsafe.Pointer(ptr))
		val := *(*uint32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadUint32(p)
			next := old
			if val > next {
				next = val
			}
			if std_atomic.CompareAndSwapUint32(p, old, next) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*uint64)(unsafe.Pointer(ptr))
	val := *(*uint64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadUint64(p)
		next := old
		if val > next {
			next = val
		}
		if std_atomic.CompareAndSwapUint64(p, old, next) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func UMin[T valtype](ptr *T, v T) T {
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*uint32)(unsafe.Pointer(ptr))
		val := *(*uint32)(unsafe.Pointer(&v))
		for {
			old := std_atomic.LoadUint32(p)
			next := old
			if val < next {
				next = val
			}
			if std_atomic.CompareAndSwapUint32(p, old, next) {
				return *(*T)(unsafe.Pointer(&old))
			}
		}
	}
	p := (*uint64)(unsafe.Pointer(ptr))
	val := *(*uint64)(unsafe.Pointer(&v))
	for {
		old := std_atomic.LoadUint64(p)
		next := old
		if val < next {
			next = val
		}
		if std_atomic.CompareAndSwapUint64(p, old, next) {
			return *(*T)(unsafe.Pointer(&old))
		}
	}
}

func Load[T valtype](ptr *T) T {
	if isUnsafePointer[T]() {
		v := std_atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(ptr)))
		return *(*T)(unsafe.Pointer(&v))
	}
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		v := std_atomic.LoadUint32((*uint32)(unsafe.Pointer(ptr)))
		return *(*T)(unsafe.Pointer(&v))
	}
	v := std_atomic.LoadUint64((*uint64)(unsafe.Pointer(ptr)))
	return *(*T)(unsafe.Pointer(&v))
}

func Store[T valtype](ptr *T, v T) {
	if isUnsafePointer[T]() {
		std_atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(ptr)), *(*unsafe.Pointer)(unsafe.Pointer(&v)))
		return
	}
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		std_atomic.StoreUint32((*uint32)(unsafe.Pointer(ptr)), *(*uint32)(unsafe.Pointer(&v)))
		return
	}
	std_atomic.StoreUint64((*uint64)(unsafe.Pointer(ptr)), *(*uint64)(unsafe.Pointer(&v)))
}

func Exchange[T valtype](ptr *T, v T) T {
	if isUnsafePointer[T]() {
		old := std_atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(ptr)), *(*unsafe.Pointer)(unsafe.Pointer(&v)))
		return *(*T)(unsafe.Pointer(&old))
	}
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		old := std_atomic.SwapUint32((*uint32)(unsafe.Pointer(ptr)), *(*uint32)(unsafe.Pointer(&v)))
		return *(*T)(unsafe.Pointer(&old))
	}
	old := std_atomic.SwapUint64((*uint64)(unsafe.Pointer(ptr)), *(*uint64)(unsafe.Pointer(&v)))
	return *(*T)(unsafe.Pointer(&old))
}

func CompareAndExchange[T valtype](ptr *T, old, new T) (T, bool) {
	if isUnsafePointer[T]() {
		p := (*unsafe.Pointer)(unsafe.Pointer(ptr))
		o := *(*unsafe.Pointer)(unsafe.Pointer(&old))
		n := *(*unsafe.Pointer)(unsafe.Pointer(&new))
		for {
			cur := std_atomic.LoadPointer(p)
			if cur != o {
				return *(*T)(unsafe.Pointer(&cur)), false
			}
			if std_atomic.CompareAndSwapPointer(p, o, n) {
				return old, true
			}
		}
	}
	var zero T
	if unsafe.Sizeof(zero) == 4 {
		p := (*uint32)(unsafe.Pointer(ptr))
		o := *(*uint32)(unsafe.Pointer(&old))
		n := *(*uint32)(unsafe.Pointer(&new))
		for {
			cur := std_atomic.LoadUint32(p)
			if cur != o {
				return *(*T)(unsafe.Pointer(&cur)), false
			}
			if std_atomic.CompareAndSwapUint32(p, o, n) {
				return old, true
			}
		}
	}
	p := (*uint64)(unsafe.Pointer(ptr))
	o := *(*uint64)(unsafe.Pointer(&old))
	n := *(*uint64)(unsafe.Pointer(&new))
	for {
		cur := std_atomic.LoadUint64(p)
		if cur != o {
			return *(*T)(unsafe.Pointer(&cur)), false
		}
		if std_atomic.CompareAndSwapUint64(p, o, n) {
			return old, true
		}
	}
}
