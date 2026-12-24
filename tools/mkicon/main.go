// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

// mkicon собирает иконку приложения из исходного PNG: уменьшенную копию для README и setti.ico.
//
//	go run ./tools/mkicon -src assets/setti-icon.png -ico setti.ico
//
// Картинка не редактируется: только уменьшение с усреднением по площади.
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

var sizes = []int{16, 32, 48, 64, 256}

const masterSize = 512

func main() {
	src := flag.String("src", "", "исходный PNG")
	ico := flag.String("ico", "", "выходной .ico")
	master := flag.String("png", "", "выходной PNG 512x512 (необязательно)")
	flag.Parse()
	if *src == "" || *ico == "" {
		fmt.Fprintln(os.Stderr, "usage: mkicon -src in.png -ico out.ico [-png master.png]")
		os.Exit(2)
	}
	f, err := os.Open(*src)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if b := img.Bounds(); b.Dx() != b.Dy() || b.Dx() < 256 {
		fmt.Fprintf(os.Stderr, "mkicon: нужен квадратный PNG не меньше 256 px, получено %dx%d\n", b.Dx(), b.Dy())
		os.Exit(1)
	}
	m := resize(img, masterSize, masterSize)
	if *master != "" {
		if err := os.MkdirAll(filepath.Dir(*master), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := writePNG(*master, m); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s: %dx%d, непрозрачных пикселей %.1f%%\n", *master, masterSize, masterSize, opaque(m)*100)
	}
	imgs := make([]*image.NRGBA, len(sizes))
	for i, s := range sizes {
		imgs[i] = resize(m, s, s)
	}
	if err := writeICO(*ico, imgs); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s: записи", *ico)
	for _, s := range sizes {
		fmt.Printf(" %d", s)
	}
	fmt.Println()
}

// overlap — длина пересечения отрезков [a0,a1) и [b0,b1).
func overlap(a0, a1, b0, b1 float64) float64 {
	lo, hi := math.Max(a0, b0), math.Min(a1, b1)
	if hi <= lo {
		return 0
	}
	return hi - lo
}

// resize — уменьшение с усреднением по площади в premultiplied-пространстве: прозрачные края не темнеют.
func resize(src image.Image, w, h int) *image.NRGBA {
	b := src.Bounds()
	sx, sy := float64(b.Dx())/float64(w), float64(b.Dy())/float64(h)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := float64(b.Min.Y)+float64(y)*sy, float64(b.Min.Y)+float64(y+1)*sy
		for x := 0; x < w; x++ {
			x0, x1 := float64(b.Min.X)+float64(x)*sx, float64(b.Min.X)+float64(x+1)*sx
			var r, g, bl, a, wsum float64
			for py := int(math.Floor(y0)); py < int(math.Ceil(y1)); py++ {
				wy := overlap(float64(py), float64(py+1), y0, y1)
				for px := int(math.Floor(x0)); px < int(math.Ceil(x1)); px++ {
					ww := wy * overlap(float64(px), float64(px+1), x0, x1)
					if ww <= 0 {
						continue
					}
					cr, cg, cb, ca := src.At(px, py).RGBA() // premultiplied, 0..65535
					r += float64(cr) * ww
					g += float64(cg) * ww
					bl += float64(cb) * ww
					a += float64(ca) * ww
					wsum += ww
				}
			}
			if wsum == 0 || a == 0 {
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{
				// r/a — доля цвета в premultiplied-виде (0..1), её и умножаем на 255.
				R: uint8(math.Round(r / a * 255)),
				G: uint8(math.Round(g / a * 255)),
				B: uint8(math.Round(bl / a * 255)),
				A: uint8(math.Round(a / wsum / 257)),
			})
		}
	}
	return out
}

// opaque — доля пикселей с альфой больше нуля.
func opaque(im *image.NRGBA) float64 {
	b := im.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if im.NRGBAAt(x, y).A > 0 {
				n++
			}
		}
	}
	return float64(n) / float64(b.Dx()*b.Dy())
}

func writePNG(path string, im image.Image) error {
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeICO(path string, imgs []*image.NRGBA) error {
	blobs := make([][]byte, len(imgs))
	for i, im := range imgs {
		if im.Bounds().Dx() >= 256 {
			var buf bytes.Buffer
			if err := png.Encode(&buf, im); err != nil {
				return err
			}
			blobs[i] = buf.Bytes()
		} else {
			blobs[i] = dib(im)
		}
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, [3]uint16{0, 1, uint16(len(imgs))})
	offset := 6 + 16*len(imgs)
	for i, im := range imgs {
		w, h := im.Bounds().Dx(), im.Bounds().Dy()
		dim := func(v int) byte {
			if v >= 256 {
				return 0
			}
			return byte(v)
		}
		buf.Write([]byte{dim(w), dim(h), 0, 0})
		binary.Write(&buf, binary.LittleEndian, uint16(1))  // плоскости
		binary.Write(&buf, binary.LittleEndian, uint16(32)) // бит на пиксель
		binary.Write(&buf, binary.LittleEndian, uint32(len(blobs[i])))
		binary.Write(&buf, binary.LittleEndian, uint32(offset))
		offset += len(blobs[i])
	}
	for _, b := range blobs {
		buf.Write(b)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// dib — запись иконки в формате BITMAPINFOHEADER: XOR-данные снизу вверх (BGRA) и AND-маска.
func dib(im *image.NRGBA) []byte {
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, struct {
		Size, Width, Height          int32
		Planes, BitCount             uint16
		Compression, SizeImage       uint32
		XPelsPerMeter, YPelsPerMeter int32
		ClrUsed, ClrImportant        uint32
	}{40, int32(w), int32(2 * h), 1, 32, 0, 0, 0, 0, 0, 0})
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			c := im.NRGBAAt(x, y)
			buf.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	row := (w + 31) / 32 * 4
	and := make([]byte, row*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if im.NRGBAAt(x, y).A == 0 {
				and[y*row+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	for y := h - 1; y >= 0; y-- {
		buf.Write(and[y*row : (y+1)*row])
	}
	return buf.Bytes()
}
