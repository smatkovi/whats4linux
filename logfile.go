//go:build linux

package main

import (
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// teeOutputToLogFile copies everything written to stdout and stderr (the
// app's own log, whatsmeow's client log, GTK warnings) into
// ~/.cache/whats4linux/whats4linux.log as well, so a missing message or a
// disconnect can be traced after the fact. The terminal still gets it all.
// The file is private (0600) and rotated once at 5 MB.
func teeOutputToLogFile() {
	dir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	dir = filepath.Join(dir, "whats4linux")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	path := filepath.Join(dir, "whats4linux.log")
	if st, err := os.Stat(path); err == nil && st.Size() > 5<<20 {
		_ = os.Rename(path, path+".1")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	terminalFd, err := syscall.Dup(1)
	if err != nil {
		file.Close()
		return
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		file.Close()
		return
	}
	if syscall.Dup3(int(writer.Fd()), 1, 0) != nil || syscall.Dup3(int(writer.Fd()), 2, 0) != nil {
		file.Close()
		return
	}
	terminal := os.NewFile(uintptr(terminalFd), "terminal")
	go func() {
		_, _ = io.Copy(io.MultiWriter(terminal, file), reader)
	}()
}
