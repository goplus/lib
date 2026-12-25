package sys

import "github.com/goplus/lib/py"

var pyMod = py.Module{Name: "sys"}

// Adds a new audit hook callback.
func Addaudithook(hook *py.Object) *py.Object {
	return pyMod.Call("addaudithook", hook)
}

// Print an object to sys.stdout and also save it in builtins._
func Displayhook(object *py.Object) *py.Object {
	return pyMod.Call("displayhook", object)
}

// Return the current exception.
//
// Return the most recent exception caught by an except clause
// in the current stack frame or in an older stack frame, or None
// if no such exception exists.
func Exception() *py.Object {
	return pyMod.Call("exception")
}

// Return current exception information: (type, value, traceback).
//
// Return information about the most recent exception caught by an except
// clause in the current stack frame or in an older stack frame.
func ExcInfo() *py.Object {
	return pyMod.Call("exc_info")
}

// Handle an exception by displaying it with a traceback on sys.stderr.
func Excepthook(exctype *py.Object, value *py.Object, traceback *py.Object) *py.Object {
	return pyMod.Call("excepthook", exctype, value, traceback)
}

// Exit the interpreter by raising SystemExit(status).
//
// If the status is omitted or None, it defaults to zero (i.e., success).
// If the status is an integer, it will be used as the system exit status.
// If it is another kind of object, it will be printed and the system
// exit status will be one (i.e., failure).
func Exit(status *py.Object) *py.Object {
	return pyMod.Call("exit", status)
}

// Return the current default encoding used by the Unicode implementation.
func Getdefaultencoding() *py.Object {
	return pyMod.Call("getdefaultencoding")
}

// Return the current value of the flags that are used for dlopen calls.
//
// The flag constants are defined in the os module.
func Getdlopenflags() *py.Object {
	return pyMod.Call("getdlopenflags")
}

// Return the number of memory blocks currently allocated.
func Getallocatedblocks() *py.Object {
	return pyMod.Call("getallocatedblocks")
}

// Return the number of elements of the unicode interned dictionary
func Getunicodeinternedsize() *py.Object {
	return pyMod.Call("getunicodeinternedsize")
}

// Return the encoding used to convert Unicode filenames to OS filenames.
func Getfilesystemencoding() *py.Object {
	return pyMod.Call("getfilesystemencoding")
}

// Return the error mode used Unicode to OS filename conversion.
func Getfilesystemencodeerrors() *py.Object {
	return pyMod.Call("getfilesystemencodeerrors")
}

// Return the reference count of object.
//
// The count returned is generally one higher than you might expect,
// because it includes the (temporary) reference as an argument to
// getrefcount().
func Getrefcount(object *py.Object) *py.Object {
	return pyMod.Call("getrefcount", object)
}

// Return the current value of the recursion limit.
//
// The recursion limit is the maximum depth of the Python interpreter
// stack.  This limit prevents infinite recursion from causing an overflow
// of the C stack and crashing Python.
func Getrecursionlimit() *py.Object {
	return pyMod.Call("getrecursionlimit")
}

// “Intern” the given string.
//
// This enters the string in the (global) table of interned strings whose
// purpose is to speed up dictionary lookups. Return the string itself or
// the previously interned string object with the same value.
func Intern(string *py.Object) *py.Object {
	return pyMod.Call("intern", string)
}

// Return True if Python is exiting.
func IsFinalizing() *py.Object {
	return pyMod.Call("is_finalizing")
}

// Set the ideal thread switching delay inside the Python interpreter.
//
// The actual frequency of switching threads can be lower if the
// interpreter executes long sequences of uninterruptible code
// (this is implementation-specific and workload-dependent).
//
// The parameter must represent the desired switching delay in seconds
// A typical value is 0.005 (5 milliseconds).
func Setswitchinterval(interval *py.Object) *py.Object {
	return pyMod.Call("setswitchinterval", interval)
}

// Return the current thread switch interval; see sys.setswitchinterval().
func Getswitchinterval() *py.Object {
	return pyMod.Call("getswitchinterval")
}

// Set the flags used by the interpreter for dlopen calls.
//
// This is used, for example, when the interpreter loads extension
// modules. Among other things, this will enable a lazy resolving of
// symbols when importing a module, if called as sys.setdlopenflags(0).
// To share symbols across extension modules, call as
// sys.setdlopenflags(os.RTLD_GLOBAL).  Symbolic names for the flag
// modules can be found in the os module (RTLD_xxx constants, e.g.
// os.RTLD_LAZY).
func Setdlopenflags(flags *py.Object) *py.Object {
	return pyMod.Call("setdlopenflags", flags)
}

// Set the maximum depth of the Python interpreter stack to n.
//
// This limit prevents infinite recursion from causing an overflow of the C
// stack and crashing Python.  The highest possible limit is platform-
// dependent.
func Setrecursionlimit(limit *py.Object) *py.Object {
	return pyMod.Call("setrecursionlimit", limit)
}

// Return the global debug tracing function set with sys.settrace.
//
// See the debugger chapter in the library manual.
func Gettrace() *py.Object {
	return pyMod.Call("gettrace")
}

// Call func(*args), while tracing is enabled.
//
// The tracing state is saved, and restored afterwards.  This is intended
// to be called from a debugger from a checkpoint, to recursively debug
// some other code.
func CallTracing(func_ *py.Object, args *py.Object) *py.Object {
	return pyMod.Call("call_tracing", func_, args)
}

// Enable or disable origin tracking for coroutine objects in this thread.
//
// Coroutine objects will track 'depth' frames of traceback information
// about where they came from, available in their cr_origin attribute.
//
// Set a depth of 0 to disable.
func SetCoroutineOriginTrackingDepth(depth *py.Object) *py.Object {
	return pyMod.Call("set_coroutine_origin_tracking_depth", depth)
}

// Check status of origin tracking for coroutine objects in this thread.
func GetCoroutineOriginTrackingDepth() *py.Object {
	return pyMod.Call("get_coroutine_origin_tracking_depth")
}

// Deactivate the current stack profiler trampoline backend.
//
// If no stack profiler is activated, this function has no effect.
func DeactivateStackTrampoline() *py.Object {
	return pyMod.Call("deactivate_stack_trampoline")
}

// Return *True* if a stack profiler trampoline is active.
func IsStackTrampolineActive() *py.Object {
	return pyMod.Call("is_stack_trampoline_active")
}

// Handle an unraisable exception.
//
// The unraisable argument has the following attributes:
//
// * exc_type: Exception type.
// * exc_value: Exception value, can be None.
// * exc_traceback: Exception traceback, can be None.
// * err_msg: Error message, can be None.
// * object: Object causing the exception, can be None.
func Unraisablehook(unraisable *py.Object) *py.Object {
	return pyMod.Call("unraisablehook", unraisable)
}

// Return the maximum string digits limit for non-binary int<->str conversions.
func GetIntMaxStrDigits() *py.Object {
	return pyMod.Call("get_int_max_str_digits")
}

// Set the maximum string digits limit for non-binary int<->str conversions.
func SetIntMaxStrDigits(maxdigits *py.Object) *py.Object {
	return pyMod.Call("set_int_max_str_digits", maxdigits)
}
