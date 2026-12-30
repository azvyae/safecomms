//go:build unix

package main

import "syscall"

// noCoreDumps keeps keys and messages out of a crash dump on disk.
func noCoreDumps() { syscall.Setrlimit(syscall.RLIMIT_CORE, &syscall.Rlimit{}) }

func consoleReady() bool { return true }
