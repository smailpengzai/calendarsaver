package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// FB writes raw BGRA/XRGB pixels to /dev/fb0.
type FB struct {
	f        *os.File
	W, H     int
	Stride   int
	BPP      int
	lineBuff []byte
}

const (
	fbIOGetVScreenInfo = 0x4600
	fbIOGetFScreenInfo = 0x4602
)

// fbFixScreenInfo mirrors struct fb_fix_screeninfo from linux/fb.h.
type fbFixScreenInfo struct {
	ID           [16]byte
	SmemStart    uintptr
	SmemLen      uint32
	Type         uint32
	TypeAux      uint32
	Visual       uint32
	XpanStep     uint16
	YpanStep     uint16
	YwrapStep    uint16
	_            uint16
	LineLength   uint32
	MmioStart    uint32
	MmioLen      uint32
	Accel        uint32
	Capabilities uint16
	_            uint16
	Reserved     [2]uint32
}

type fbVarScreenInfo struct {
	XRes           uint32
	YRes           uint32
	XResVirtual    uint32
	YResVirtual    uint32
	XOffset        uint32
	YOffset        uint32
	BitsPerPixel   uint32
	Grayscale      uint32
	RedOffset      uint32
	RedLength      uint32
	RedMSB         uint32
	GreenOffset    uint32
	GreenLength    uint32
	GreenMSB       uint32
	BlueOffset     uint32
	BlueLength     uint32
	BlueMSB        uint32
	TranspOffset   uint32
	TranspLength   uint32
	TranspMSB      uint32
	Nonstd         uint32
	Activate       uint32
	Height         uint32
	Width          uint32
	AccelFlags     uint32
	PixClock       uint32
	LeftMargin     uint32
	RightMargin    uint32
	UpperMargin    uint32
	LowerMargin    uint32
	HSyncLen       uint32
	VSyncLen       uint32
	Sync           uint32
	VMode          uint32
	Rotate         uint32
	Colorspace     uint32
	Reserved       [4]uint32
}

// OpenFB opens the framebuffer and queries its geometry.
func OpenFB(path string) (*FB, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	fb := &FB{f: f}
	var v fbVarScreenInfo
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(),
		uintptr(fbIOGetVScreenInfo), uintptr(unsafe.Pointer(&v)))
	if errno != 0 {
		f.Close()
		return nil, fmt.Errorf("ioctl FBIOGET_VSCREENINFO: %w", errno)
	}
	fb.W, fb.H = int(v.XRes), int(v.YRes)
	fb.BPP = int(v.BitsPerPixel)
	fb.Stride = fb.W * (fb.BPP / 8)
	if fb.BPP != 32 && fb.BPP != 16 {
		f.Close()
		return nil, fmt.Errorf("unsupported bpp %d", fb.BPP)
	}
	// The hardware line stride can be larger than W*bpp (e.g. i915drmfb uses
	// 5504 for a 1366-wide 32bpp mode). Read the real value from
	// FBIOGET_FSCREENINFO or rows will drift and shear the picture.
	var fix fbFixScreenInfo
	_, _, errno = syscall.Syscall(syscall.SYS_IOCTL, f.Fd(),
		uintptr(fbIOGetFScreenInfo), uintptr(unsafe.Pointer(&fix)))
	if errno == 0 && fix.LineLength > 0 {
		fb.Stride = int(fix.LineLength)
	} else {
		fb.Stride = fb.W * (fb.BPP / 8)
	}
	if fb.Stride < fb.W*(fb.BPP/8) {
		fb.Stride = fb.W * (fb.BPP / 8)
	}
	fb.lineBuff = make([]byte, fb.Stride)
	return fb, nil
}

func (fb *FB) Close() { fb.f.Close() }

// Blit copies an RGBA canvas (4 bytes/pixel, RGBA byte order) to the display.
// Most Linux framebuffers use XRGB8888 little-endian = B,G,R,X in memory, so we
// swap channels when the device is 32bpp. For 16bpp we truncate to RGB565.
func (fb *FB) Blit(c *Canvas) error {
	w, h := c.W, c.H
	if w > fb.W {
		w = fb.W
	}
	if h > fb.H {
		h = fb.H
	}
	if fb.BPP == 32 {
		for y := 0; y < h; y++ {
			srcRow := c.Pix[y*c.W*4 : y*c.W*4+w*4]
			dst := fb.lineBuff[:w*4]
			for x := 0; x < w*4; x += 4 {
				dst[x] = srcRow[x+2] // B
				dst[x+1] = srcRow[x+1]
				dst[x+2] = srcRow[x] // R
				dst[x+3] = 0
			}
			if err := fb.writeAt(dst, int64(y*fb.Stride)); err != nil {
				return err
			}
		}
	} else {
		for y := 0; y < h; y++ {
			dst := fb.lineBuff[:w*2]
			srcRow := c.Pix[y*c.W*4 : y*c.W*4+w*4]
			for x := 0; x < w; x++ {
				r, g, b := srcRow[x*4], srcRow[x*4+1], srcRow[x*4+2]
				v := uint16(r>>3)<<11 | uint16(g>>2)<<5 | uint16(b>>3)
				dst[x*2] = byte(v)
				dst[x*2+1] = byte(v >> 8)
			}
			if err := fb.writeAt(dst, int64(y*fb.Stride)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (fb *FB) writeAt(p []byte, off int64) error {
	_, err := fb.f.WriteAt(p, off)
	return err
}
