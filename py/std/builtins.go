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

package std

import "github.com/goplus/lib/py"

// https://docs.python.org/3/library/functions.html
// https://docs.python.org/3/library/constants.html

func Abs(x *py.Object) *py.Object {
	return pyMod.Call("abs", x)
}

// getattr(object, name)
func GetAttr(object, name *py.Object) *py.Object {
	return pyMod.Call("getattr", object, name)
}

// getattr(object, name, default)
func GetAttrEx(object, name, default_ *py.Object) *py.Object {
	return pyMod.Call("getattr", object, name, default_)
}

// max(iterable, *, key=None)
// max(iterable, *, default, key=None)
// max(arg1, arg2, *args, key=None)
//
// If one positional argument is provided, it should be an iterable. The largest
// item in the iterable is returned. If two or more positional arguments are
// provided, the largest of the positional arguments is returned.
func Max(args ...any) *py.Object {
	return pyMod.CallAny("max", args...)
}

// min(iterable, *, key=None)
// min(iterable, *, default, key=None)
// min(arg1, arg2, *args, key=None)
func Min(args ...any) *py.Object {
	return pyMod.CallAny("min", args...)
}

// iter(object)
func Iter(object *py.Object) *py.Object {
	return pyMod.Call("iter", object)
}

// next(iterator)
func Next(iterator *py.Object) *py.Object {
	return pyMod.Call("next", iterator)
}

// next(iterator, default)
//
// Retrieve the next item from the iterator by calling its __next__() method.
// If default is given, it is returned if the iterator is exhausted, otherwise
// StopIteration is raised.
func NextEx(iterator, default_ *py.Object) *py.Object {
	return pyMod.Call("next", iterator, default_)
}

// awaitable anext(async_iterator)
func Anext(asyncIterator *py.Object) *py.Object {
	return pyMod.Call("anext", asyncIterator)
}

// awaitable anext(async_iterator, default)
//
// When awaited, return the next item from the given asynchronous iterator,
// or default if given and the iterator is exhausted.
//
// This is the async variant of the next() builtin, and behaves similarly.
//
// This calls the __anext__() method of async_iterator, returning an awaitable.
// Awaiting this returns the next value of the iterator. If default is given,
// it is returned if the iterator is exhausted, otherwise StopAsyncIteration is
// raised.
func AnextEx(asyncIterator, default_ *py.Object) *py.Object {
	return pyMod.Call("anext", asyncIterator, default_)
}

// iter(object, sentinel)
func IterEx(callable, sentinel *py.Object) *py.Object {
	return pyMod.Call("iter", callable, sentinel)
}

// vars()
func Vars() *py.Object {
	return pyMod.Call("vars")
}

// vars(object)
//
// Return the __dict__ attribute for a module, class, instance, or any other object
// with a __dict__ attribute.
//
// See https://docs.python.org/3/library/functions.html#vars
func VarsEx(object *py.Object) *py.Object {
	return pyMod.Call("vars", object)
}

// dir()
func Dir() *py.Object {
	return pyMod.Call("dir")
}

// dir(object)
func DirEx(object *py.Object) *py.Object {
	return pyMod.Call("dir", object)
}

// Invoke the built-in help system. (This function is intended for interactive
// use.) If no argument is given, the interactive help system starts on the
// interpreter console. If the argument is a string, then the string is looked
// up as the name of a module, function, class, method, keyword, or documentation
// topic, and a help page is printed on the console. If the argument is any other
// kind of object, a help page on the object is generated.
//
// Note that if a slash(/) appears in the parameter list of a function when invoking
// help(), it means that the parameters prior to the slash are positional-only. For
// more info, see the FAQ entry on positional-only parameters.
func Help(object *py.Object) {
	if ret := pyMod.Call("help", object); ret != nil {
		ret.DecRef()
	}
}

// breakpoint(*args, **kws)
//
// See https://docs.python.org/3/library/functions.html#breakpoint
func Breakpoint(args ...any) {
	if ret := pyMod.CallAny("breakpoint", args...); ret != nil {
		ret.DecRef()
	}
}
