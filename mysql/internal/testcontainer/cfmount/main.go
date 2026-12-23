//go:build linux

// Command cfmount mounts a case-insensitive tmpfs at a directory and then
// runs a command: a MySQL server initialized with lower_case_table_names=2
// on it answers as it does on macOS's file system, where that setting is
// the default. A Linux server forces 2 to 0 on a case-sensitive file system
// (MY-010160). Docker's --tmpfs passes no casefold option, so a privileged
// container runs this first (testcontainer.StartFresh).
//
// Usage: cfmount <dir> <cmd> [args...]
package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	fsIocGetFlags = 0x80086601 // FS_IOC_GETFLAGS
	fsIocSetFlags = 0x40086602 // FS_IOC_SETFLAGS
	fsCasefoldFl  = 0x40000000 // FS_CASEFOLD_FL, chattr +F
)

func main() {
	if len(os.Args) < 3 {
		fail("usage: cfmount <dir> <cmd> [args...]")
	}
	dir := os.Args[1]
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("mkdir: %v", err)
	}
	if err := syscall.Mount("tmpfs", dir, "tmpfs", 0, "casefold=utf8-12.1.0,size=4g"); err != nil {
		fail("mount a casefold tmpfs (the kernel needs 6.13 or later): %v", err)
	}
	// Folding applies to an empty directory that carries the flag, and to
	// every directory made in it after.
	f, err := os.Open(dir)
	if err != nil {
		fail("open: %v", err)
	}
	var flags int32
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fsIocGetFlags, uintptr(unsafe.Pointer(&flags))); e != 0 {
		fail("get flags: %v", e)
	}
	flags |= fsCasefoldFl
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), fsIocSetFlags, uintptr(unsafe.Pointer(&flags))); e != 0 {
		fail("set the casefold flag: %v", e)
	}
	f.Close()
	probe := dir + "/CaseProbe"
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		fail("probe: %v", err)
	}
	_, err = os.Stat(dir + "/caseprobe")
	os.Remove(probe)
	if err != nil {
		fail("%s still tells names apart by case", dir)
	}
	if err := syscall.Exec(os.Args[2], os.Args[2:], os.Environ()); err != nil {
		fail("exec %s: %v", os.Args[2], err)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "cfmount: "+format+"\n", args...)
	os.Exit(1)
}
