/*
 * Copyright (c) 2026 The XGo Authors (xgo.dev). All rights reserved.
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

package py

import (
	"sync"

	"github.com/goplus/lib/c"
)

// EnsureInit initializes the embedded CPython interpreter if it is not already
// initialized.
func EnsureInit() {
	if IsInitialized() == 0 {
		Initialize()
	}
}

// Module lazily imports a Python module via the CPython C-API and caches
// resolved attributes for reuse across calls.
type Module struct {
	Name  string
	once  sync.Once
	mod   *Object
	mu    sync.RWMutex
	attrs map[string]*Object
}

// Load returns the imported Python module object, initializing CPython first
// if needed.
func (m *Module) Load() *Object {
	m.once.Do(func() {
		EnsureInit()
		m.mod = ImportModule(c.Str(m.Name))
	})
	return m.mod
}

// Attr returns a cached attribute object from the module.
func (m *Module) Attr(name string) *Object {
	m.mu.RLock()
	obj := m.attrs[name]
	m.mu.RUnlock()
	if obj != nil {
		return obj
	}
	mod := m.Load()
	if mod == nil {
		return nil
	}
	obj = mod.GetAttrString(c.Str(name))
	if obj == nil {
		return nil
	}
	m.mu.Lock()
	if m.attrs == nil {
		m.attrs = make(map[string]*Object)
	}
	if existing := m.attrs[name]; existing != nil {
		m.mu.Unlock()
		obj.DecRef()
		return existing
	}
	m.attrs[name] = obj
	m.mu.Unlock()
	return obj
}

func isNilArg(v any) bool {
	if v == nil {
		return true
	}
	if obj, ok := v.(*Object); ok && obj == nil {
		return true
	}
	return false
}

func argToObject(v any) (*Object, bool) {
	if obj, ok := v.(*Object); ok {
		return obj, false
	}
	return toObject(v), true
}

// Call invokes a callable module attribute with positional *Object arguments.
// Trailing nil arguments terminate the argument list, matching CPython's
// PyObject_CallFunctionObjArgs convention.
func (m *Module) Call(name string, args ...*Object) *Object {
	fn := m.Attr(name)
	if fn == nil {
		return nil
	}
	n := 0
	for n < len(args) && args[n] != nil {
		n++
	}
	switch n {
	case 0:
		return fn.CallNoArgs()
	case 1:
		return fn.CallOneArg(args[0])
	default:
		tup := NewTuple(n)
		if tup == nil {
			return nil
		}
		for i := 0; i < n; i++ {
			args[i].IncRef()
			tup.TupleSetItem(i, args[i])
		}
		ret := fn.CallObject(tup)
		tup.DecRef()
		return ret
	}
}

// CallAny invokes a callable module attribute with positional Go or *Object
// arguments. Arguments stop at the first nil value.
func (m *Module) CallAny(name string, args ...any) *Object {
	fn := m.Attr(name)
	if fn == nil {
		return nil
	}
	n := 0
	for n < len(args) && !isNilArg(args[n]) {
		n++
	}
	switch n {
	case 0:
		return fn.CallNoArgs()
	case 1:
		obj, owned := argToObject(args[0])
		if obj == nil {
			return fn.CallNoArgs()
		}
		ret := fn.CallOneArg(obj)
		if owned {
			obj.DecRef()
		}
		return ret
	default:
		tup := NewTuple(n)
		if tup == nil {
			return nil
		}
		for i := 0; i < n; i++ {
			tup.TupleSetItem(i, toObject(args[i]))
		}
		ret := fn.CallObject(tup)
		tup.DecRef()
		return ret
	}
}

// CallMixed invokes a callable module attribute with a fixed *Object prefix
// followed by variadic Go or *Object arguments.
func (m *Module) CallMixed(name string, fixed []*Object, rest ...any) *Object {
	fn := m.Attr(name)
	if fn == nil {
		return nil
	}
	nf := 0
	for nf < len(fixed) && fixed[nf] != nil {
		nf++
	}
	nr := 0
	if nf == len(fixed) {
		for nr < len(rest) && !isNilArg(rest[nr]) {
			nr++
		}
	}
	total := nf + nr
	switch total {
	case 0:
		return fn.CallNoArgs()
	case 1:
		if nf == 1 {
			return fn.CallOneArg(fixed[0])
		}
		obj, owned := argToObject(rest[0])
		if obj == nil {
			return fn.CallNoArgs()
		}
		ret := fn.CallOneArg(obj)
		if owned {
			obj.DecRef()
		}
		return ret
	default:
		tup := NewTuple(total)
		if tup == nil {
			return nil
		}
		for i := 0; i < nf; i++ {
			fixed[i].IncRef()
			tup.TupleSetItem(i, fixed[i])
		}
		for i := 0; i < nr; i++ {
			tup.TupleSetItem(nf+i, toObject(rest[i]))
		}
		ret := fn.CallObject(tup)
		tup.DecRef()
		return ret
	}
}
