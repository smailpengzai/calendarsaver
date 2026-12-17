package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const (
	eviocgrab = 0x40044590 // EVIOCGRAB: _IOW('E', 0x90, int)
	kdmode    = 0x4B3A     // KDSETMODE
	kdText    = 0
	kdGraphic = 1
)

// inputDev is a raw evdev fd kept open for the process lifetime. We use raw
// syscalls plus poll(2) rather than os.File so the Go runtime poller cannot
// interfere with our own waiting.
type inputDev struct {
	fd   int
	path string
	name string
}

// InputState watches keyboard/pointer devices, tracks an activity counter and
// can take the console over (grab + graphics mode) while the saver is shown.
type InputState struct {
	devs     []inputDev
	tty      *os.File
	activity uint64
	stop     chan struct{}
	grabbed  bool
	debug    bool
}

// isKeyboardOrPointer filters out lid/power/audio switches.
func isKeyboardOrPointer(name string) bool {
	n := strings.ToLower(name)
	for _, k := range []string{"keyboard", "touchpad", "mouse", "stick", "trackpoint", "pointer"} {
		if strings.Contains(n, k) {
			return true
		}
	}
	return false
}

// OpenInput opens every keyboard/pointer evdev device non-blocking and starts
// a single poll loop over all of them.
func OpenInput(debug bool) (*InputState, error) {
	st := &InputState{stop: make(chan struct{}), debug: debug}
	paths, _ := filepath.Glob("/dev/input/event*")
	for _, p := range paths {
		sysName := filepath.Base(p)
		nb, err := os.ReadFile(filepath.Join("/sys/class/input", sysName, "device/name"))
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(nb))
		if !isKeyboardOrPointer(name) {
			continue
		}
		fd, err := syscall.Open(p, syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			continue
		}
		st.devs = append(st.devs, inputDev{fd: fd, path: p, name: name})
		if debug {
			log.Printf("input: watching %s (%s)", p, name)
		}
	}
	if len(st.devs) == 0 {
		return nil, fmt.Errorf("no keyboard/pointer devices")
	}
	go st.pollLoop()
	return st, nil
}

// pollLoop waits on all devices at once and bumps the activity counter for
// every readable batch. This is deterministic: no channel races, no runtime
// poller involvement.
func (st *InputState) pollLoop() {
	fds := make([]unix.PollFd, len(st.devs))
	for i := range st.devs {
		fds[i] = unix.PollFd{Fd: int32(st.devs[i].fd), Events: unix.POLLIN}
	}
	buf := make([]byte, 24*64)
	for {
		select {
		case <-st.stop:
			return
		default:
		}
		_, err := unix.Poll(fds, 500)
		if err != nil {
			if err == unix.EINTR {
				continue
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}
		for i := range fds {
			if fds[i].Revents&(unix.POLLIN|unix.POLLERR|unix.POLLHUP) == 0 {
				continue
			}
			for {
				n, rerr := unix.Read(st.devs[i].fd, buf)
				if n <= 0 || rerr != nil {
					break
				}
				if st.debug {
					logEvent(st.devs[i].name, buf[:n])
				}
				atomic.AddUint64(&st.activity, 1)
			}
		}
	}
}

// logEvent prints decoded input_event records (24 bytes each on 64-bit).
func logEvent(name string, b []byte) {
	for off := 0; off+24 <= len(b); off += 24 {
		typ := binary.LittleEndian.Uint16(b[off+16:])
		code := binary.LittleEndian.Uint16(b[off+18:])
		val := int32(binary.LittleEndian.Uint32(b[off+20:]))
		// Skip pure sync noise to keep logs readable.
		if typ == 0 {
			continue
		}
		log.Printf("event: %s type=%d code=%d value=%d", name, typ, code, val)
	}
}

// Activity returns a monotonically increasing counter of input events.
func (st *InputState) Activity() uint64 { return atomic.LoadUint64(&st.activity) }

// ResetActivity clears the counter so leftover events do not re-arm the timer.
func (st *InputState) ResetActivity() { atomic.StoreUint64(&st.activity, 0) }

// TakeOver grabs every device exclusively, unbinds fbcon and requests graphics
// mode. Failures are logged but not fatal.
func (st *InputState) TakeOver() {
	fbconBind(false)
	if st.tty == nil {
		if tty, err := os.OpenFile(saverTTY, os.O_RDWR, 0); err == nil {
			st.tty = tty
			_ = unix.IoctlSetInt(int(tty.Fd()), kdmode, kdGraphic)
		}
	}
	grabbedAny := false
	for _, d := range st.devs {
		if err := unix.IoctlSetInt(d.fd, eviocgrab, 1); err != nil {
			if st.debug {
				log.Printf("input: grab %s failed: %v", d.name, err)
			}
			continue
		}
		grabbedAny = true
	}
	st.grabbed = grabbedAny
	if st.debug {
		log.Printf("input: takeover done (grabbed=%v, devices=%d)", grabbedAny, len(st.devs))
	}
}

// Release ungrabs every device, rebinds fbcon and restores text mode. Safe to
// call repeatedly and even if the grab never succeeded.
func (st *InputState) Release() {
	for _, d := range st.devs {
		_ = unix.IoctlSetInt(d.fd, eviocgrab, 0)
	}
	if st.tty != nil {
		_ = unix.IoctlSetInt(int(st.tty.Fd()), kdmode, kdText)
		st.tty.Close()
		st.tty = nil
	}
	fbconBind(true)
	if st.debug && st.grabbed {
		log.Printf("input: released")
	}
	st.grabbed = false
}

func (st *InputState) Close() {
	close(st.stop)
	st.Release()
	for _, d := range st.devs {
		syscall.Close(d.fd)
	}
}
