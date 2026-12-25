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

package numpy

import "github.com/goplus/lib/py"

// https://numpy.org/doc/stable/reference/index.html#reference

// Return evenly spaced values within a given interval.
//
//	numpy.arange([start, ]stop, [step, ]dtype=None, *, like=None)
//
// See https://numpy.org/doc/stable/reference/generated/numpy.arange.html#numpy-arange
func Arange(start, stop, step, dtype *py.Object) *py.Object {
	return pyMod.Call("arange", start, stop, step, dtype)
}

// Return a new array of given shape and type, without initializing entries.
//
//	numpy.empty(shape, dtype=float, order='C', *, like=None)
//
// See https://numpy.org/doc/stable/reference/generated/numpy.empty.html#numpy-empty
func Empty(shape, dtype, order *py.Object) *py.Object {
	return pyMod.Call("empty", shape, dtype, order)
}

// Return a new array of given shape and type, filled with zeros.
//
//	numpy.zeros(shape, dtype=float, order='C', *, like=None)
//
// See https://numpy.org/doc/stable/reference/generated/numpy.zeros.html#numpy-zeros
func Zeros(shape, dtype, order *py.Object) *py.Object {
	return pyMod.Call("zeros", shape, dtype, order)
}

// Create an array.
//
//	numpy.array(object, dtype=None, *, copy=True, order='K', subok=False, ndmin=0, like=None)
//
// See https://numpy.org/doc/stable/reference/generated/numpy.array.html#numpy-array
func Array(object, dtype *py.Object) *py.Object {
	return pyMod.Call("array", object, dtype)
}

// Convert the input to an array.
//
//	numpy.asarray(a, dtype=None, order=None, *, like=None)
//
// See https://numpy.org/doc/stable/reference/generated/numpy.asarray.html#numpy-asarray
func AsArray(a, dtype, order *py.Object) *py.Object {
	return pyMod.Call("asarray", a, dtype, order)
}
