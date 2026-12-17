package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// consoleSessionActive reports whether the given console tty currently has an
// active logged-in user session. The saver must never take the framebuffer
// over while that is true, otherwise it covers the shell the user is typing
// into.
//
// Primary source is systemd-logind's session state (/run/systemd/sessions),
// with a /proc fallback that looks for an interactive shell whose controlling
// terminal is that tty.
func consoleSessionActive(tty string) bool {
	if logindSessionActive(tty) {
		return true
	}
	return ttyShellRunning(tty)
}

// sessionTTY matches a logind TTY value (e.g. "tty1") against our device path
// (e.g. "/dev/tty1").
func sessionTTY(tty string) string {
	return strings.TrimPrefix(tty, "/dev/")
}

// logindSessionActive scans logind session records for an active user session
// attached to tty.
func logindSessionActive(tty string) bool {
	files, _ := filepath.Glob("/run/systemd/sessions/*")
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		values := map[string]string{}
		for _, line := range strings.Split(string(data), "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				values[k] = v
			}
		}
		if values["TTY"] != sessionTTY(tty) || values["STATE"] != "active" || values["ACTIVE"] != "1" {
			continue
		}
		switch values["CLASS"] {
		case "user", "user-early", "greeter":
			return true
		}
	}
	return false
}

// ttyShellRunning is the fallback detector: any live shell process whose
// controlling terminal is tty counts as a logged-in console.
func ttyShellRunning(tty string) bool {
	var st syscall.Stat_t
	if err := syscall.Stat(tty, &st); err != nil {
		return false
	}
	want := int(unix.Major(uint64(st.Rdev))<<8 | unix.Minor(uint64(st.Rdev)))
	procs, _ := filepath.Glob("/proc/[0-9]*/stat")
	shells := map[string]bool{
		"bash": true, "sh": true, "dash": true, "zsh": true, "fish": true, "ksh": true, "ash": true,
	}
	for _, p := range procs {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		s := string(data)
		open := strings.IndexByte(s, '(')
		closeIdx := strings.LastIndexByte(s, ')')
		if open < 0 || closeIdx <= open || closeIdx+2 >= len(s) {
			continue
		}
		comm := s[open+1 : closeIdx]
		if !shells[comm] {
			continue
		}
		// Fields after comm: state(3) ppid(4) pgrp(5) session(6) tty_nr(7).
		rest := strings.Fields(s[closeIdx+2:])
		if len(rest) < 5 {
			continue
		}
		if rest[0] == "Z" {
			continue
		}
		ttyNr, err := strconv.Atoi(rest[4])
		if err != nil {
			continue
		}
		if ttyNr == want {
			return true
		}
	}
	return false
}
