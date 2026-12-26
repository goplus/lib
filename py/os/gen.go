package os

import "github.com/goplus/lib/py"

var pyMod = py.Module{Name: "os"}

// Perform a stat system call on the given path.
//
//	path
//	  Path to be examined; can be string, bytes, a path-like object or
//	  open-file-descriptor int.
//	dir_fd
//	  If not None, it should be a file descriptor open to a directory,
//	  and path should be a relative string; path will then be relative to
//	  that directory.
//	follow_symlinks
//	  If False, and the last element of the path is a symbolic link,
//	  stat will examine the symbolic link itself instead of the file
//	  the link points to.
//
// dir_fd and follow_symlinks may not be implemented
//
//	on your platform.  If they are unavailable, using them will raise a
//	NotImplementedError.
//
// It's an error to use dir_fd or follow_symlinks when specifying path as
//
//	an open file descriptor.
func Stat(path *py.Object) *py.Object {
	return pyMod.Call("stat", path)
}

// Use the real uid/gid to test for access to a path.
//
//	path
//	  Path to be tested; can be string, bytes, or a path-like object.
//	mode
//	  Operating-system mode bitfield.  Can be F_OK to test existence,
//	  or the inclusive-OR of R_OK, W_OK, and X_OK.
//	dir_fd
//	  If not None, it should be a file descriptor open to a directory,
//	  and path should be relative; path will then be relative to that
//	  directory.
//	effective_ids
//	  If True, access will use the effective uid/gid instead of
//	  the real uid/gid.
//	follow_symlinks
//	  If False, and the last element of the path is a symbolic link,
//	  access will examine the symbolic link itself instead of the file
//	  the link points to.
//
// dir_fd, effective_ids, and follow_symlinks may not be implemented
//
//	on your platform.  If they are unavailable, using them will raise a
//	NotImplementedError.
//
// Note that most operations will use the effective uid/gid, therefore this
//
//	routine can be used in a suid/sgid environment to test if the invoking user
//	has the specified access to the path.
func Access(path *py.Object, mode *py.Object) *py.Object {
	return pyMod.Call("access", path, mode)
}

// Return the name of the terminal device connected to 'fd'.
//
//	fd
//	  Integer file descriptor handle.
func Ttyname(fd *py.Object) *py.Object {
	return pyMod.Call("ttyname", fd)
}

// Change the current working directory to the specified path.
//
// path may always be specified as a string.
// On some platforms, path may also be specified as an open file descriptor.
//
//	If this functionality is unavailable, using it raises an exception.
func Chdir(path *py.Object) *py.Object {
	return pyMod.Call("chdir", path)
}

// Set file flags.
//
// If follow_symlinks is False, and the last element of the path is a symbolic
//
//	link, chflags will change flags on the symbolic link itself instead of the
//	file the link points to.
//
// follow_symlinks may not be implemented on your platform.  If it is
// unavailable, using it will raise a NotImplementedError.
func Chflags(path *py.Object, flags *py.Object, followSymlinks *py.Object) *py.Object {
	return pyMod.Call("chflags", path, flags, followSymlinks)
}

// Change the access permissions of a file.
//
//	path
//	  Path to be modified.  May always be specified as a str, bytes, or a path-like object.
//	  On some platforms, path may also be specified as an open file descriptor.
//	  If this functionality is unavailable, using it raises an exception.
//	mode
//	  Operating-system mode bitfield.
//	  Be careful when using number literals for *mode*. The conventional UNIX notation for
//	  numeric modes uses an octal base, which needs to be indicated with a ``0o`` prefix in
//	  Python.
//	dir_fd
//	  If not None, it should be a file descriptor open to a directory,
//	  and path should be relative; path will then be relative to that
//	  directory.
//	follow_symlinks
//	  If False, and the last element of the path is a symbolic link,
//	  chmod will modify the symbolic link itself instead of the file
//	  the link points to.
//
// It is an error to use dir_fd or follow_symlinks when specifying path as
//
//	an open file descriptor.
//
// dir_fd and follow_symlinks may not be implemented on your platform.
//
//	If they are unavailable, using them will raise a NotImplementedError.
func Chmod(path *py.Object, mode *py.Object) *py.Object {
	return pyMod.Call("chmod", path, mode)
}

// Change the access permissions of the file given by file descriptor fd.
//
//	fd
//	  The file descriptor of the file to be modified.
//	mode
//	  Operating-system mode bitfield.
//	  Be careful when using number literals for *mode*. The conventional UNIX notation for
//	  numeric modes uses an octal base, which needs to be indicated with a ``0o`` prefix in
//	  Python.
//
// Equivalent to os.chmod(fd, mode).
func Fchmod(fd *py.Object, mode *py.Object) *py.Object {
	return pyMod.Call("fchmod", fd, mode)
}

// Change the access permissions of a file, without following symbolic links.
//
// If path is a symlink, this affects the link itself rather than the target.
// Equivalent to chmod(path, mode, follow_symlinks=False)."
func Lchmod(path *py.Object, mode *py.Object) *py.Object {
	return pyMod.Call("lchmod", path, mode)
}

// Change the owner and group id of path to the numeric uid and gid.\
//
//	path
//	  Path to be examined; can be string, bytes, a path-like object, or open-file-descriptor int.
//	dir_fd
//	  If not None, it should be a file descriptor open to a directory,
//	  and path should be relative; path will then be relative to that
//	  directory.
//	follow_symlinks
//	  If False, and the last element of the path is a symbolic link,
//	  stat will examine the symbolic link itself instead of the file
//	  the link points to.
//
// path may always be specified as a string.
// On some platforms, path may also be specified as an open file descriptor.
//
//	If this functionality is unavailable, using it raises an exception.
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// If follow_symlinks is False, and the last element of the path is a symbolic
//
//	link, chown will modify the symbolic link itself instead of the file the
//	link points to.
//
// It is an error to use dir_fd or follow_symlinks when specifying path as
//
//	an open file descriptor.
//
// dir_fd and follow_symlinks may not be implemented on your platform.
//
//	If they are unavailable, using them will raise a NotImplementedError.
func Chown(path *py.Object, uid *py.Object, gid *py.Object) *py.Object {
	return pyMod.Call("chown", path, uid, gid)
}

// Change the owner and group id of the file specified by file descriptor.
//
// Equivalent to os.chown(fd, uid, gid).
func Fchown(fd *py.Object, uid *py.Object, gid *py.Object) *py.Object {
	return pyMod.Call("fchown", fd, uid, gid)
}

// Change the owner and group id of path to the numeric uid and gid.
//
// This function will not follow symbolic links.
// Equivalent to os.chown(path, uid, gid, follow_symlinks=False).
func Lchown(path *py.Object, uid *py.Object, gid *py.Object) *py.Object {
	return pyMod.Call("lchown", path, uid, gid)
}

// Set file flags.
//
// This function will not follow symbolic links.
// Equivalent to chflags(path, flags, follow_symlinks=False).
func Lchflags(path *py.Object, flags *py.Object) *py.Object {
	return pyMod.Call("lchflags", path, flags)
}

// Change root directory to path.
func Chroot(path *py.Object) *py.Object {
	return pyMod.Call("chroot", path)
}

// Return the name of the controlling terminal for this process.
func Ctermid() *py.Object {
	return pyMod.Call("ctermid")
}

// Return a unicode string representing the current working directory.
func Getcwd() *py.Object {
	return pyMod.Call("getcwd")
}

// Return a bytes string representing the current working directory.
func Getcwdb() *py.Object {
	return pyMod.Call("getcwdb")
}

// Create a hard link to a file.
//
// If either src_dir_fd or dst_dir_fd is not None, it should be a file
//
//	descriptor open to a directory, and the respective path string (src or dst)
//	should be relative; the path will then be relative to that directory.
//
// If follow_symlinks is False, and the last element of src is a symbolic
//
//	link, link will create a link to the symbolic link itself instead of the
//	file the link points to.
//
// src_dir_fd, dst_dir_fd, and follow_symlinks may not be implemented on your
//
//	platform.  If they are unavailable, using them will raise a
//	NotImplementedError.
func Link(src *py.Object, dst *py.Object) *py.Object {
	return pyMod.Call("link", src, dst)
}

// Return a list containing the names of the files in the directory.
//
// path can be specified as either str, bytes, or a path-like object.  If path is bytes,
//
//	the filenames returned will also be bytes; in all other circumstances
//	the filenames returned will be str.
//
// If path is None, uses the path='.'.
//
//	On some platforms, path may also be specified as an open file descriptor;\
//	  the file descriptor must refer to a directory.
//	  If this functionality is unavailable, using it raises NotImplementedError.
//
// The list is in arbitrary order.  It does not include the special
// entries '.' and '..' even if they are present in the directory.
func Listdir(path *py.Object) *py.Object {
	return pyMod.Call("listdir", path)
}

// Perform a stat system call on the given path, without following symbolic links.
//
// Like stat(), but do not follow symbolic links.
// Equivalent to stat(path, follow_symlinks=False).
func Lstat(path *py.Object) *py.Object {
	return pyMod.Call("lstat", path)
}

// Create a directory.
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
//
// The mode argument is ignored on Windows. Where it is used, the current umask
// value is first masked out.
func Mkdir(path *py.Object, mode *py.Object) *py.Object {
	return pyMod.Call("mkdir", path, mode)
}

// Add increment to the priority of process and return the new priority.
func Nice(increment *py.Object) *py.Object {
	return pyMod.Call("nice", increment)
}

// Return program scheduling priority.
func Getpriority(which *py.Object, who *py.Object) *py.Object {
	return pyMod.Call("getpriority", which, who)
}

// Set program scheduling priority.
func Setpriority(which *py.Object, who *py.Object, priority *py.Object) *py.Object {
	return pyMod.Call("setpriority", which, who, priority)
}

// Remove a directory.
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
func Rmdir(path *py.Object) *py.Object {
	return pyMod.Call("rmdir", path)
}

// Create a symbolic link pointing to src named dst.
//
// target_is_directory is required on Windows if the target is to be
//
//	interpreted as a directory.  (On Windows, symlink requires
//	Windows 6.0 or greater, and raises a NotImplementedError otherwise.)
//	target_is_directory is ignored on non-Windows platforms.
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
func Symlink(src *py.Object, dst *py.Object, targetIsDirectory *py.Object) *py.Object {
	return pyMod.Call("symlink", src, dst, targetIsDirectory)
}

// Execute the command in a subshell.
func System(command *py.Object) *py.Object {
	return pyMod.Call("system", command)
}

// Set the current numeric umask and return the previous umask.
func Umask(mask *py.Object) *py.Object {
	return pyMod.Call("umask", mask)
}

// Return an object identifying the current operating system.
//
// The object behaves like a named tuple with the following fields:
//
//	(sysname, nodename, release, version, machine)
func Uname() *py.Object {
	return pyMod.Call("uname")
}

// Remove a file (same as remove()).
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
func Unlink(path *py.Object) *py.Object {
	return pyMod.Call("unlink", path)
}

// Remove a file (same as unlink()).
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
func Remove(path *py.Object) *py.Object {
	return pyMod.Call("remove", path)
}

// Return a collection containing process timing information.
//
// The object returned behaves like a named tuple with these fields:
//
//	(utime, stime, cutime, cstime, elapsed_time)
//
// All fields are floating point numbers.
func Times() *py.Object {
	return pyMod.Call("times")
}

// Execute an executable path with arguments, replacing current process.
//
//	path
//	  Path of executable file.
//	argv
//	  Tuple or list of strings.
func Execv(path *py.Object, argv *py.Object) *py.Object {
	return pyMod.Call("execv", path, argv)
}

// Execute an executable path with arguments, replacing current process.
//
//	path
//	  Path of executable file.
//	argv
//	  Tuple or list of strings.
//	env
//	  Dictionary of strings mapping to strings.
func Execve(path *py.Object, argv *py.Object, env *py.Object) *py.Object {
	return pyMod.Call("execve", path, argv, env)
}

// Fork a child process.
//
// Return 0 to child process and PID of child to parent process.
func Fork() *py.Object {
	return pyMod.Call("fork")
}

// Get the minimum scheduling priority for policy.
func SchedGetPriorityMin(policy *py.Object) *py.Object {
	return pyMod.Call("sched_get_priority_min", policy)
}

// Voluntarily relinquish the CPU.
func SchedYield() *py.Object {
	return pyMod.Call("sched_yield")
}

// Open a pseudo-terminal.
//
// Return a tuple of (master_fd, slave_fd) containing open file descriptors
// for both the master and slave ends.
func Openpty() *py.Object {
	return pyMod.Call("openpty")
}

// Prepare the tty of which fd is a file descriptor for a new login session.
//
// Make the calling process a session leader; make the tty the
// controlling tty, the stdin, the stdout, and the stderr of the
// calling process; close fd.
func LoginTty(fd *py.Object) *py.Object {
	return pyMod.Call("login_tty", fd)
}

// Fork a new process with a new pseudo-terminal as controlling tty.
//
// Returns a tuple of (pid, master_fd).
// Like fork(), return pid of 0 to the child process,
// and pid of child to the parent process.
// To both, return fd of newly opened pseudo-terminal.
func Forkpty() *py.Object {
	return pyMod.Call("forkpty")
}

// Return the current process's effective group id.
func Getegid() *py.Object {
	return pyMod.Call("getegid")
}

// Return the current process's effective user id.
func Geteuid() *py.Object {
	return pyMod.Call("geteuid")
}

// Return the current process's group id.
func Getgid() *py.Object {
	return pyMod.Call("getgid")
}

// Returns a list of groups to which a user belongs.
//
//	user
//	  username to lookup
//	group
//	  base group id of the user
func Getgrouplist(user *py.Object, group *py.Object) *py.Object {
	return pyMod.Call("getgrouplist", user, group)
}

// Return list of supplemental group IDs for the process.
func Getgroups() *py.Object {
	return pyMod.Call("getgroups")
}

// Return the current process id.
func Getpid() *py.Object {
	return pyMod.Call("getpid")
}

// Return the current process group id.
func Getpgrp() *py.Object {
	return pyMod.Call("getpgrp")
}

// Return the parent's process id.
//
// If the parent process has already exited, Windows machines will still
// return its id; others systems will return the id of the 'init' process (1).
func Getppid() *py.Object {
	return pyMod.Call("getppid")
}

// Return the current process's user id.
func Getuid() *py.Object {
	return pyMod.Call("getuid")
}

// Return the actual login name.
func Getlogin() *py.Object {
	return pyMod.Call("getlogin")
}

// Kill a process with a signal.
func Kill(pid *py.Object, signal *py.Object) *py.Object {
	return pyMod.Call("kill", pid, signal)
}

// Kill a process group with a signal.
func Killpg(pgid *py.Object, signal *py.Object) *py.Object {
	return pyMod.Call("killpg", pgid, signal)
}

// Set the current process's user id.
func Setuid(uid *py.Object) *py.Object {
	return pyMod.Call("setuid", uid)
}

// Set the current process's effective user id.
func Seteuid(euid *py.Object) *py.Object {
	return pyMod.Call("seteuid", euid)
}

// Set the current process's real and effective user ids.
func Setreuid(ruid *py.Object, euid *py.Object) *py.Object {
	return pyMod.Call("setreuid", ruid, euid)
}

// Set the current process's group id.
func Setgid(gid *py.Object) *py.Object {
	return pyMod.Call("setgid", gid)
}

// Set the current process's effective group id.
func Setegid(egid *py.Object) *py.Object {
	return pyMod.Call("setegid", egid)
}

// Set the current process's real and effective group ids.
func Setregid(rgid *py.Object, egid *py.Object) *py.Object {
	return pyMod.Call("setregid", rgid, egid)
}

// Set the groups of the current process to list.
func Setgroups(groups *py.Object) *py.Object {
	return pyMod.Call("setgroups", groups)
}

// Initialize the group access list.
//
// Call the system initgroups() to initialize the group access list with all of
// the groups of which the specified username is a member, plus the specified
// group id.
func Initgroups(username *py.Object, gid *py.Object) *py.Object {
	return pyMod.Call("initgroups", username, gid)
}

// Call the system call getpgid(), and return the result.
func Getpgid(pid *py.Object) *py.Object {
	return pyMod.Call("getpgid", pid)
}

// Make the current process the leader of its process group.
func Setpgrp() *py.Object {
	return pyMod.Call("setpgrp")
}

// Wait for completion of a child process.
//
// Returns a tuple of information about the child process:
//
//	(pid, status)
func Wait() *py.Object {
	return pyMod.Call("wait")
}

// Wait for completion of a child process.
//
// Returns a tuple of information about the child process:
//
//	(pid, status, rusage)
func Wait3(options *py.Object) *py.Object {
	return pyMod.Call("wait3", options)
}

// Wait for completion of a specific child process.
//
// Returns a tuple of information about the child process:
//
//	(pid, status, rusage)
func Wait4(pid *py.Object, options *py.Object) *py.Object {
	return pyMod.Call("wait4", pid, options)
}

// Wait for completion of a given child process.
//
// Returns a tuple of information regarding the child process:
//
//	(pid, status)
//
// The options argument is ignored on Windows.
func Waitpid(pid *py.Object, options *py.Object) *py.Object {
	return pyMod.Call("waitpid", pid, options)
}

// Call the system call getsid(pid) and return the result.
func Getsid(pid *py.Object) *py.Object {
	return pyMod.Call("getsid", pid)
}

// Call the system call setsid().
func Setsid() *py.Object {
	return pyMod.Call("setsid")
}

// Call the system call setpgid(pid, pgrp).
func Setpgid(pid *py.Object, pgrp *py.Object) *py.Object {
	return pyMod.Call("setpgid", pid, pgrp)
}

// Return the process group associated with the terminal specified by fd.
func Tcgetpgrp(fd *py.Object) *py.Object {
	return pyMod.Call("tcgetpgrp", fd)
}

// Set the process group associated with the terminal specified by fd.
func Tcsetpgrp(fd *py.Object, pgid *py.Object) *py.Object {
	return pyMod.Call("tcsetpgrp", fd, pgid)
}

// Open a file for low level IO.  Returns a file descriptor (integer).
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
func Open(path *py.Object, flags *py.Object, mode *py.Object) *py.Object {
	return pyMod.Call("open", path, flags, mode)
}

// Close a file descriptor.
func Close(fd *py.Object) *py.Object {
	return pyMod.Call("close", fd)
}

// Closes all file descriptors in [fd_low, fd_high), ignoring errors.
func Closerange(fdLow *py.Object, fdHigh *py.Object) *py.Object {
	return pyMod.Call("closerange", fdLow, fdHigh)
}

// Return a string describing the encoding of a terminal's file descriptor.
//
// The file descriptor must be attached to a terminal.
// If the device is not a terminal, return None.
func DeviceEncoding(fd *py.Object) *py.Object {
	return pyMod.Call("device_encoding", fd)
}

// Return a duplicate of a file descriptor.
func Dup(fd *py.Object) *py.Object {
	return pyMod.Call("dup", fd)
}

// Duplicate file descriptor.
func Dup2(fd *py.Object, fd2 *py.Object, inheritable *py.Object) *py.Object {
	return pyMod.Call("dup2", fd, fd2, inheritable)
}

// Apply, test or remove a POSIX lock on an open file descriptor.
//
//	fd
//	  An open file descriptor.
//	command
//	  One of F_LOCK, F_TLOCK, F_ULOCK or F_TEST.
//	length
//	  The number of bytes to lock, starting at the current position.
func Lockf(fd *py.Object, command *py.Object, length *py.Object) *py.Object {
	return pyMod.Call("lockf", fd, command, length)
}

// Set the position of a file descriptor.  Return the new position.
//
//	fd
//	  An open file descriptor, as returned by os.open().
//	position
//	  Position, interpreted relative to 'whence'.
//	whence
//	  The relative position to seek from. Valid values are:
//	  - SEEK_SET: seek from the start of the file.
//	  - SEEK_CUR: seek from the current file position.
//	  - SEEK_END: seek from the end of the file.
//
// The return value is the number of bytes relative to the beginning of the file.
func Lseek(fd *py.Object, position *py.Object, whence *py.Object) *py.Object {
	return pyMod.Call("lseek", fd, position, whence)
}

// Read from a file descriptor.  Returns a bytes object.
func Read(fd *py.Object, length *py.Object) *py.Object {
	return pyMod.Call("read", fd, length)
}

// Read from a file descriptor fd into an iterable of buffers.
//
// The buffers should be mutable buffers accepting bytes.
// readv will transfer data into each buffer until it is full
// and then move on to the next buffer in the sequence to hold
// the rest of the data.
//
// readv returns the total number of bytes read,
// which may be less than the total capacity of all the buffers.
func Readv(fd *py.Object, buffers *py.Object) *py.Object {
	return pyMod.Call("readv", fd, buffers)
}

// Read a number of bytes from a file descriptor starting at a particular offset.
//
// Read length bytes from file descriptor fd, starting at offset bytes from
// the beginning of the file.  The file offset remains unchanged.
func Pread(fd *py.Object, length *py.Object, offset *py.Object) *py.Object {
	return pyMod.Call("pread", fd, length, offset)
}

// Reads from a file descriptor into a number of mutable bytes-like objects.
//
// Combines the functionality of readv() and pread(). As readv(), it will
// transfer data into each buffer until it is full and then move on to the next
// buffer in the sequence to hold the rest of the data. Its fourth argument,
// specifies the file offset at which the input operation is to be performed. It
// will return the total number of bytes read (which can be less than the total
// capacity of all the objects).
//
// The flags argument contains a bitwise OR of zero or more of the following flags:
//
// - RWF_HIPRI
// - RWF_NOWAIT
//
// Using non-zero flags requires Linux 4.6 or newer.
func Preadv(fd *py.Object, buffers *py.Object, offset *py.Object, flags *py.Object) *py.Object {
	return pyMod.Call("preadv", fd, buffers, offset, flags)
}

// Write a bytes object to a file descriptor.
func Write(fd *py.Object, data *py.Object) *py.Object {
	return pyMod.Call("write", fd, data)
}

// Iterate over buffers, and write the contents of each to a file descriptor.
//
// Returns the total number of bytes written.
// buffers must be a sequence of bytes-like objects.
func Writev(fd *py.Object, buffers *py.Object) *py.Object {
	return pyMod.Call("writev", fd, buffers)
}

// Write bytes to a file descriptor starting at a particular offset.
//
// Write buffer to fd, starting at offset bytes from the beginning of
// the file.  Returns the number of bytes writte.  Does not change the
// current file offset.
func Pwrite(fd *py.Object, buffer *py.Object, offset *py.Object) *py.Object {
	return pyMod.Call("pwrite", fd, buffer, offset)
}

// Writes the contents of bytes-like objects to a file descriptor at a given offset.
//
// Combines the functionality of writev() and pwrite(). All buffers must be a sequence
// of bytes-like objects. Buffers are processed in array order. Entire contents of first
// buffer is written before proceeding to second, and so on. The operating system may
// set a limit (sysconf() value SC_IOV_MAX) on the number of buffers that can be used.
// This function writes the contents of each object to the file descriptor and returns
// the total number of bytes written.
//
// The flags argument contains a bitwise OR of zero or more of the following flags:
//
// - RWF_DSYNC
// - RWF_SYNC
// - RWF_APPEND
//
// Using non-zero flags requires Linux 4.7 or newer.
func Pwritev(fd *py.Object, buffers *py.Object, offset *py.Object, flags *py.Object) *py.Object {
	return pyMod.Call("pwritev", fd, buffers, offset, flags)
}

// Copy count bytes from file descriptor in_fd to file descriptor out_fd.
func Sendfile(outFd *py.Object, inFd *py.Object, offset *py.Object, count *py.Object, headers *py.Object, trailers *py.Object, flags *py.Object) *py.Object {
	return pyMod.Call("sendfile", outFd, inFd, offset, count, headers, trailers, flags)
}

// Perform a stat system call on the given file descriptor.
//
// Like stat(), but for an open file descriptor.
// Equivalent to os.stat(fd).
func Fstat(fd *py.Object) *py.Object {
	return pyMod.Call("fstat", fd)
}

// Return True if the fd is connected to a terminal.
//
// Return True if the file descriptor is an open file descriptor
// connected to the slave end of a terminal.
func Isatty(fd *py.Object) *py.Object {
	return pyMod.Call("isatty", fd)
}

// Create a pipe.
//
// Returns a tuple of two file descriptors:
//
//	(read_fd, write_fd)
func Pipe() *py.Object {
	return pyMod.Call("pipe")
}

// Create a "fifo" (a POSIX named pipe).
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
func Mkfifo(path *py.Object, mode *py.Object) *py.Object {
	return pyMod.Call("mkfifo", path, mode)
}

// Create a node in the file system.
//
// Create a node in the file system (file, device special file or named pipe)
// at path.  mode specifies both the permissions to use and the
// type of node to be created, being combined (bitwise OR) with one of
// S_IFREG, S_IFCHR, S_IFBLK, and S_IFIFO.  If S_IFCHR or S_IFBLK is set on mode,
// device defines the newly created device special file (probably using
// os.makedev()).  Otherwise device is ignored.
//
// If dir_fd is not None, it should be a file descriptor open to a directory,
//
//	and path should be relative; path will then be relative to that directory.
//
// dir_fd may not be implemented on your platform.
//
//	If it is unavailable, using it will raise a NotImplementedError.
func Mknod(path *py.Object, mode *py.Object, device *py.Object) *py.Object {
	return pyMod.Call("mknod", path, mode, device)
}

// Extracts a device major number from a raw device number.
func Major(device *py.Object) *py.Object {
	return pyMod.Call("major", device)
}

// Extracts a device minor number from a raw device number.
func Minor(device *py.Object) *py.Object {
	return pyMod.Call("minor", device)
}

// Composes a raw device number from the major and minor device numbers.
func Makedev(major *py.Object, minor *py.Object) *py.Object {
	return pyMod.Call("makedev", major, minor)
}

// Truncate a file, specified by file descriptor, to a specific length.
func Ftruncate(fd *py.Object, length *py.Object) *py.Object {
	return pyMod.Call("ftruncate", fd, length)
}

// Truncate a file, specified by path, to a specific length.
//
// On some platforms, path may also be specified as an open file descriptor.
//
//	If this functionality is unavailable, using it raises an exception.
func Truncate(path *py.Object, length *py.Object) *py.Object {
	return pyMod.Call("truncate", path, length)
}

// Change or add an environment variable.
func Putenv(name *py.Object, value *py.Object) *py.Object {
	return pyMod.Call("putenv", name, value)
}

// Delete an environment variable.
func Unsetenv(name *py.Object) *py.Object {
	return pyMod.Call("unsetenv", name)
}

// Translate an error code to a message string.
func Strerror(code *py.Object) *py.Object {
	return pyMod.Call("strerror", code)
}

// Change to the directory of the given file descriptor.
//
// fd must be opened on a directory, not a file.
// Equivalent to os.chdir(fd).
func Fchdir(fd *py.Object) *py.Object {
	return pyMod.Call("fchdir", fd)
}

// Force write of fd to disk.
func Fsync(fd *py.Object) *py.Object {
	return pyMod.Call("fsync", fd)
}

// Force write of everything to disk.
func Sync() *py.Object {
	return pyMod.Call("sync")
}

// Return True if the process returning status was dumped to a core file.
func WCOREDUMP(status *py.Object) *py.Object {
	return pyMod.Call("WCOREDUMP", status)
}

// Return True if a particular process was continued from a job control stop.
//
// Return True if the process returning status was continued from a
// job control stop.
func WIFCONTINUED(status *py.Object) *py.Object {
	return pyMod.Call("WIFCONTINUED", status)
}

// Return True if the process returning status was stopped.
func WIFSTOPPED(status *py.Object) *py.Object {
	return pyMod.Call("WIFSTOPPED", status)
}

// Return True if the process returning status was terminated by a signal.
func WIFSIGNALED(status *py.Object) *py.Object {
	return pyMod.Call("WIFSIGNALED", status)
}

// Return True if the process returning status exited via the exit() system call.
func WIFEXITED(status *py.Object) *py.Object {
	return pyMod.Call("WIFEXITED", status)
}

// Return the process return code from status.
func WEXITSTATUS(status *py.Object) *py.Object {
	return pyMod.Call("WEXITSTATUS", status)
}

// Return the signal that terminated the process that provided the status value.
func WTERMSIG(status *py.Object) *py.Object {
	return pyMod.Call("WTERMSIG", status)
}

// Return the signal that stopped the process that provided the status value.
func WSTOPSIG(status *py.Object) *py.Object {
	return pyMod.Call("WSTOPSIG", status)
}

// Perform an fstatvfs system call on the given fd.
//
// Equivalent to statvfs(fd).
func Fstatvfs(fd *py.Object) *py.Object {
	return pyMod.Call("fstatvfs", fd)
}

// Perform a statvfs system call on the given path.
//
// path may always be specified as a string.
// On some platforms, path may also be specified as an open file descriptor.
//
//	If this functionality is unavailable, using it raises an exception.
func Statvfs(path *py.Object) *py.Object {
	return pyMod.Call("statvfs", path)
}

// Return a string-valued system configuration variable.
func Confstr(name *py.Object) *py.Object {
	return pyMod.Call("confstr", name)
}

// Return an integer-valued system configuration variable.
func Sysconf(name *py.Object) *py.Object {
	return pyMod.Call("sysconf", name)
}

// Return the configuration limit name for the file descriptor fd.
//
// If there is no limit, return -1.
func Fpathconf(fd *py.Object, name *py.Object) *py.Object {
	return pyMod.Call("fpathconf", fd, name)
}

// Return the configuration limit name for the file or directory path.
//
// If there is no limit, return -1.
// On some platforms, path may also be specified as an open file descriptor.
//
//	If this functionality is unavailable, using it raises an exception.
func Pathconf(path *py.Object, name *py.Object) *py.Object {
	return pyMod.Call("pathconf", path, name)
}

// Abort the interpreter immediately.
//
// This function 'dumps core' or otherwise fails in the hardest way possible
// on the hosting operating system.  This function never returns.
func Abort() *py.Object {
	return pyMod.Call("abort")
}

// Return average recent system load information.
//
// Return the number of processes in the system run queue averaged over
// the last 1, 5, and 15 minutes as a tuple of three floats.
// Raises OSError if the load average was unobtainable.
func Getloadavg() *py.Object {
	return pyMod.Call("getloadavg")
}

// Return a bytes object containing random bytes suitable for cryptographic use.
func Urandom(size *py.Object) *py.Object {
	return pyMod.Call("urandom", size)
}

// Return the number of CPUs in the system; return None if indeterminable.
//
// This number is not equivalent to the number of CPUs the current process can
// use.  The number of usable CPUs can be obtained with
// “len(os.sched_getaffinity(0))“
func CpuCount() *py.Object {
	return pyMod.Call("cpu_count")
}

// Get the close-on-exe flag of the specified file descriptor.
func GetInheritable(fd *py.Object) *py.Object {
	return pyMod.Call("get_inheritable", fd)
}

// Set the inheritable flag of the specified file descriptor.
func SetInheritable(fd *py.Object, inheritable *py.Object) *py.Object {
	return pyMod.Call("set_inheritable", fd, inheritable)
}

// Get the blocking mode of the file descriptor.
//
// Return False if the O_NONBLOCK flag is set, True if the flag is cleared.
func GetBlocking(fd *py.Object) *py.Object {
	return pyMod.Call("get_blocking", fd)
}

// Set the blocking mode of the specified file descriptor.
//
// Set the O_NONBLOCK flag if blocking is False,
// clear the O_NONBLOCK flag otherwise.
func SetBlocking(fd *py.Object, blocking *py.Object) *py.Object {
	return pyMod.Call("set_blocking", fd, blocking)
}

// Return an iterator of DirEntry objects for given path.
//
// path can be specified as either str, bytes, or a path-like object.  If path
// is bytes, the names of yielded DirEntry objects will also be bytes; in
// all other circumstances they will be str.
//
// If path is None, uses the path='.'.
func Scandir(path *py.Object) *py.Object {
	return pyMod.Call("scandir", path)
}

// Return the file system path representation of the object.
//
// If the object is str or bytes, then allow it to pass through as-is. If the
// object defines __fspath__(), then return the result of that method. All other
// types raise a TypeError.
func Fspath(path *py.Object) *py.Object {
	return pyMod.Call("fspath", path)
}

// Convert a wait status to an exit code.
//
// On Unix:
//
// * If WIFEXITED(status) is true, return WEXITSTATUS(status).
// * If WIFSIGNALED(status) is true, return -WTERMSIG(status).
// * Otherwise, raise a ValueError.
//
// On Windows, return status shifted right by 8 bits.
//
// On Unix, if the process is being traced or if waitpid() was called with
// WUNTRACED option, the caller must first check if WIFSTOPPED(status) is true.
// This function must not be called if WIFSTOPPED(status) is true.
func WaitstatusToExitcode(status *py.Object) *py.Object {
	return pyMod.Call("waitstatus_to_exitcode", status)
}

// makedirs(name [, mode=0o777][, exist_ok=False])
//
//	Super-mkdir; create a leaf directory and all intermediate ones.  Works like
//	mkdir, except that any intermediate path segment (not just the rightmost)
//	will be created if it does not exist. If the target directory already
//	exists, raise an OSError if exist_ok is False. Otherwise no exception is
//	raised.  This is recursive.
func Makedirs(name *py.Object, mode *py.Object, existOk *py.Object) *py.Object {
	return pyMod.Call("makedirs", name, mode, existOk)
}

// removedirs(name)
//
//	Super-rmdir; remove a leaf directory and all empty intermediate
//	ones.  Works like rmdir except that, if the leaf directory is
//	successfully removed, directories corresponding to rightmost path
//	segments will be pruned away until either the whole path is
//	consumed or an error occurs.  Errors during this latter phase are
//	ignored -- they generally mean that a directory was not empty.
func Removedirs(name *py.Object) *py.Object {
	return pyMod.Call("removedirs", name)
}

// renames(old, new)
//
//	Super-rename; create directories as necessary and delete any left
//	empty.  Works like rename, except creation of any intermediate
//	directories needed to make the new pathname good is attempted
//	first.  After the rename, directories corresponding to rightmost
//	path segments of the old name will be pruned until either the
//	whole path is consumed or a nonempty directory is found.
//
//	Note: this function can fail with the new directory structure made
//	if you lack permissions needed to unlink the leaf directory or
//	file.
func Renames(old *py.Object, new *py.Object) *py.Object {
	return pyMod.Call("renames", old, new)
}

// Directory tree generator.
//
//	For each directory in the directory tree rooted at top (including top
//	itself, but excluding '.' and '..'), yields a 3-tuple
//
//	    dirpath, dirnames, filenames
//
//	dirpath is a string, the path to the directory.  dirnames is a list of
//	the names of the subdirectories in dirpath (including symlinks to directories,
//	and excluding '.' and '..').
//	filenames is a list of the names of the non-directory files in dirpath.
//	Note that the names in the lists are just names, with no path components.
//	To get a full path (which begins with top) to a file or directory in
//	dirpath, do os.path.join(dirpath, name).
//
//	If optional arg 'topdown' is true or not specified, the triple for a
//	directory is generated before the triples for any of its subdirectories
//	(directories are generated top down).  If topdown is false, the triple
//	for a directory is generated after the triples for all of its
//	subdirectories (directories are generated bottom up).
//
//	When topdown is true, the caller can modify the dirnames list in-place
//	(e.g., via del or slice assignment), and walk will only recurse into the
//	subdirectories whose names remain in dirnames; this can be used to prune the
//	search, or to impose a specific order of visiting.  Modifying dirnames when
//	topdown is false has no effect on the behavior of os.walk(), since the
//	directories in dirnames have already been generated by the time dirnames
//	itself is generated. No matter the value of topdown, the list of
//	subdirectories is retrieved before the tuples for the directory and its
//	subdirectories are generated.
//
//	By default errors from the os.scandir() call are ignored.  If
//	optional arg 'onerror' is specified, it should be a function; it
//	will be called with one argument, an OSError instance.  It can
//	report the error to continue with the walk, or raise the exception
//	to abort the walk.  Note that the filename is available as the
//	filename attribute of the exception object.
//
//	By default, os.walk does not follow symbolic links to subdirectories on
//	systems that support them.  In order to get this functionality, set the
//	optional argument 'followlinks' to true.
//
//	Caution:  if you pass a relative pathname for top, don't change the
//	current working directory between resumptions of walk.  walk never
//	changes the current directory, and assumes that the client doesn't
//	either.
//
//	Example:
//
//	import os
//	from os.path import join, getsize
//	for root, dirs, files in os.walk('python/Lib/email'):
//	    print(root, "consumes ")
//	    print(sum(getsize(join(root, name)) for name in files), end=" ")
//	    print("bytes in", len(files), "non-directory files")
//	    if 'CVS' in dirs:
//	        dirs.remove('CVS')  # don't visit CVS directories
func Walk(top *py.Object, topdown *py.Object, onerror *py.Object, followlinks *py.Object) *py.Object {
	return pyMod.Call("walk", top, topdown, onerror, followlinks)
}

// Directory tree generator.
//
//	This behaves exactly like walk(), except that it yields a 4-tuple
//
//	    dirpath, dirnames, filenames, dirfd
//
//	`dirpath`, `dirnames` and `filenames` are identical to walk() output,
//	and `dirfd` is a file descriptor referring to the directory `dirpath`.
//
//	The advantage of fwalk() over walk() is that it's safe against symlink
//	races (when follow_symlinks is False).
//
//	If dir_fd is not None, it should be a file descriptor open to a directory,
//	  and top should be relative; top will then be relative to that directory.
//	  (dir_fd is always supported for fwalk.)
//
//	Caution:
//	Since fwalk() yields file descriptors, those are only valid until the
//	next iteration step, so you should dup() them if you want to keep them
//	for a longer period.
//
//	Example:
//
//	import os
//	for root, dirs, files, rootfd in os.fwalk('python/Lib/email'):
//	    print(root, "consumes", end="")
//	    print(sum(os.stat(name, dir_fd=rootfd).st_size for name in files),
//	          end="")
//	    print("bytes in", len(files), "non-directory files")
//	    if 'CVS' in dirs:
//	        dirs.remove('CVS')  # don't visit CVS directories
func Fwalk(top *py.Object, topdown *py.Object, onerror *py.Object) *py.Object {
	return pyMod.Call("fwalk", top, topdown, onerror)
}

// execl(file, *args)
//
//	Execute the executable file with argument list args, replacing the
//	current process.
func Execl(file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("execl", []*py.Object{file}, args...)
}

// execle(file, *args, env)
//
//	Execute the executable file with argument list args and
//	environment env, replacing the current process.
func Execle(file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("execle", []*py.Object{file}, args...)
}

// execlp(file, *args)
//
//	Execute the executable file (which is searched for along $PATH)
//	with argument list args, replacing the current process.
func Execlp(file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("execlp", []*py.Object{file}, args...)
}

// execlpe(file, *args, env)
//
//	Execute the executable file (which is searched for along $PATH)
//	with argument list args and environment env, replacing the current
//	process.
func Execlpe(file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("execlpe", []*py.Object{file}, args...)
}

// execvp(file, args)
//
//	Execute the executable file (which is searched for along $PATH)
//	with argument list args, replacing the current process.
//	args may be a list or tuple of strings.
func Execvp(file *py.Object, args *py.Object) *py.Object {
	return pyMod.Call("execvp", file, args)
}

// execvpe(file, args, env)
//
//	Execute the executable file (which is searched for along $PATH)
//	with argument list args and environment env, replacing the
//	current process.
//	args may be a list or tuple of strings.
func Execvpe(file *py.Object, args *py.Object, env *py.Object) *py.Object {
	return pyMod.Call("execvpe", file, args, env)
}

// Returns the sequence of directories that will be searched for the
//
//	named executable (similar to a shell) when launching a process.
//
//	*env* must be an environment variable dict or None.  If *env* is None,
//	os.environ will be used.
func GetExecPath(env *py.Object) *py.Object {
	return pyMod.Call("get_exec_path", env)
}

// Get an environment variable, return None if it doesn't exist.
//
//	The optional second argument can specify an alternate default.
//	key, default and the result are str.
func Getenv(key *py.Object, default_ *py.Object) *py.Object {
	return pyMod.Call("getenv", key, default_)
}

// Get an environment variable, return None if it doesn't exist.
//
//	The optional second argument can specify an alternate default.
//	key, default and the result are bytes.
func Getenvb(key *py.Object, default_ *py.Object) *py.Object {
	return pyMod.Call("getenvb", key, default_)
}

// Encode filename (an os.PathLike, bytes, or str) to the filesystem
//
//	encoding with 'surrogateescape' error handler, return bytes unchanged.
//	On Windows, use 'strict' error handler if the file system encoding is
//	'mbcs' (which is the default encoding).
func Fsencode(filename *py.Object) *py.Object {
	return pyMod.Call("fsencode", filename)
}

// Decode filename (an os.PathLike, bytes, or str) from the filesystem
//
//	encoding with 'surrogateescape' error handler, return str unchanged. On
//	Windows, use 'strict' error handler if the file system encoding is
//	'mbcs' (which is the default encoding).
func Fsdecode(filename *py.Object) *py.Object {
	return pyMod.Call("fsdecode", filename)
}

// spawnv(mode, file, args) -> integer
//
// Execute file with arguments from args in a subprocess.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnv(mode *py.Object, file *py.Object, args *py.Object) *py.Object {
	return pyMod.Call("spawnv", mode, file, args)
}

// spawnve(mode, file, args, env) -> integer
//
// Execute file with arguments from args in a subprocess with the
// specified environment.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnve(mode *py.Object, file *py.Object, args *py.Object, env *py.Object) *py.Object {
	return pyMod.Call("spawnve", mode, file, args, env)
}

// spawnvp(mode, file, args) -> integer
//
// Execute file (which is looked for along $PATH) with arguments from
// args in a subprocess.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnvp(mode *py.Object, file *py.Object, args *py.Object) *py.Object {
	return pyMod.Call("spawnvp", mode, file, args)
}

// spawnvpe(mode, file, args, env) -> integer
//
// Execute file (which is looked for along $PATH) with arguments from
// args in a subprocess with the supplied environment.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnvpe(mode *py.Object, file *py.Object, args *py.Object, env *py.Object) *py.Object {
	return pyMod.Call("spawnvpe", mode, file, args, env)
}

// spawnl(mode, file, *args) -> integer
//
// Execute file with arguments from args in a subprocess.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnl(mode *py.Object, file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("spawnl", []*py.Object{mode, file}, args...)
}

// spawnle(mode, file, *args, env) -> integer
//
// Execute file with arguments from args in a subprocess with the
// supplied environment.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnle(mode *py.Object, file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("spawnle", []*py.Object{mode, file}, args...)
}

// spawnlp(mode, file, *args) -> integer
//
// Execute file (which is looked for along $PATH) with arguments from
// args in a subprocess with the supplied environment.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnlp(mode *py.Object, file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("spawnlp", []*py.Object{mode, file}, args...)
}

// spawnlpe(mode, file, *args, env) -> integer
//
// Execute file (which is looked for along $PATH) with arguments from
// args in a subprocess with the supplied environment.
// If mode == P_NOWAIT return the pid of the process.
// If mode == P_WAIT return the process's exit code if it exits normally;
// otherwise return -SIG, where SIG is the signal that killed it.
func Spawnlpe(mode *py.Object, file *py.Object, args ...interface{}) *py.Object {
	return pyMod.CallMixed("spawnlpe", []*py.Object{mode, file}, args...)
}
