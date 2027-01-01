// SPDX-License-Identifier: GPL-2.0-only

//go:build rk3506

// Command sharetest uses everything on the board's USB port at the same time:
// it looks for Wi-Fi networks, receives and decodes pictures from a camera, and
// listens to mice, keyboards and game controllers. It shows how that goes, and
// keeps no picture.
package main

import (
	"fmt"
	"io"
	"runtime"
	"time"

	aic8800 "github.com/tinywidget/tiny_aic8800"
	"github.com/tinywidget/tiny_aic8800/firmware"
	"tinygo_rk3506/camera"
	"tinygo_rk3506/camera/jpeg"
	"tinygo_rk3506/usb"
)

const seconds = 40

func main() {
	h, err := usb.Open()
	if err != nil {
		fmt.Println("FAIL", err)
		return
	}
	go func() {
		fmt.Println("FAIL", h.Watch(func(d *usb.Device) {
			fmt.Printf("port %s: %04x:%04x %s %q %v\n", d.Port, d.Vendor, d.Product, d.Speed, d.Name, d.Err)
			go use(d)
		}))
	}()
	time.Sleep(seconds * time.Second)
	fmt.Println("done")
}

func use(d *usb.Device) {
	var err error
	switch c, cameraErr := camera.Open(d); {
	case d.Err != nil || d.Class == 9:
		return
	case cameraErr != camera.ErrNoCamera:
		err = cameraErr
		if err == nil {
			err = watch(c)
		}
	case d.Vendor == 0xA69C:
		err = scan(d)
	default:
		err = listen(d)
	}
	fmt.Printf("port %s ends: %v\n", d.Port, err)
}

func watch(c *camera.Camera) error {
	var size camera.Size
	for _, s := range c.Sizes {
		if s.W == 640 && s.H == 480 {
			size = s
		}
	}
	c.KeepRate(true)
	if err := c.Start(size); err != nil {
		return err
	}
	defer c.Stop()
	var decoder jpeg.Decoder
	decoded, bad := 0, 0
	for next := time.Now().Add(5 * time.Second); ; {
		file, err := c.Next(2 * time.Second)
		if err != nil {
			return err
		}
		if _, err := decoder.Decode(&reader{file}); err != nil {
			bad++
		}
		decoded++
		if time.Now().After(next) {
			next = next.Add(5 * time.Second)
			fmt.Printf("camera: %d decoded, %d of them bad, %+v\n", decoded, bad, c.Stats)
		}
	}
}

// reader gives a little at a time, and lets the others run in between.
type reader struct{ b []byte }

func (r *reader) Read(b []byte) (int, error) {
	runtime.Gosched()
	if len(r.b) == 0 {
		return 0, io.ErrUnexpectedEOF
	}
	n := copy(b[:min(len(b), 1024)], r.b)
	r.b = r.b[n:]
	return n, nil
}

func scan(d *usb.Device) error {
	aic8800.UseAntenna(aic8800.Onboard)
	c, err := aic8800.Open([]*usb.Device{d})
	if err != nil {
		return err
	}
	if _, err := c.Start(aic8800.Firmware{Patch: firmware.Patch, PatchTable: firmware.PatchTable, Calibration: firmware.Calibration}); err != nil {
		return err
	}
	for {
		start := time.Now()
		list, err := c.Scan()
		if err != nil {
			return err
		}
		fmt.Printf("wi-fi: %d networks in %d ms\n", len(list), time.Since(start).Milliseconds())
	}
}

func listen(d *usb.Device) error {
	if err := d.Configure(); err != nil {
		return err
	}
	asked, reports, failed := 0, 0, 0
	for next := time.Now().Add(5 * time.Second); ; time.Sleep(4 * time.Millisecond) {
		for _, i := range d.Interfaces {
			for _, e := range i.Endpoints {
				if i.Alternate != 0 || e.Type != usb.Interrupt || e.Address&0x80 == 0 {
					continue
				}
				asked++
				_, err := d.Interrupt(e, make([]byte, e.MaxPacket))
				switch err {
				case nil:
					reports++
				case usb.ErrGone:
					return err
				case usb.ErrNothing:
				default:
					failed++
				}
			}
		}
		if time.Now().After(next) {
			next = next.Add(5 * time.Second)
			fmt.Printf("port %s: asked %d times, %d reports, %d failed\n", d.Port, asked, reports, failed)
		}
	}
}
