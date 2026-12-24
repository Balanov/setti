// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/binary"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestResizeKeepsColourAndAlpha(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	blue := color.NRGBA{R: 52, G: 122, B: 191, A: 255}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			src.SetNRGBA(x, y, blue)
		}
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			src.SetNRGBA(x, y, color.NRGBA{})
		}
	}
	out := resize(src, 2, 2)
	if got := out.NRGBAAt(0, 0); got != (color.NRGBA{}) {
		t.Errorf("прозрачный квадрант: %+v", got)
	}
	if got := out.NRGBAAt(1, 1); got != blue {
		t.Errorf("синий квадрант: %+v, ожидалось %+v", got, blue)
	}
}

func TestResizeAverages(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	orange := color.NRGBA{R: 200, G: 100, B: 0, A: 255}
	green := color.NRGBA{R: 100, G: 200, B: 0, A: 255}
	src.SetNRGBA(0, 0, orange)
	src.SetNRGBA(1, 0, green)
	src.SetNRGBA(0, 1, green)
	src.SetNRGBA(1, 1, orange)
	out := resize(src, 1, 1)
	if got, want := out.NRGBAAt(0, 0), (color.NRGBA{R: 150, G: 150, B: 0, A: 255}); got != want {
		t.Errorf("среднее: %+v, ожидалось %+v", got, want)
	}
}

func TestResizeSemiTransparent(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 128})
		}
	}
	out := resize(src, 1, 1)
	if got, want := out.NRGBAAt(0, 0), (color.NRGBA{R: 255, G: 255, B: 255, A: 128}); got != want {
		t.Errorf("полупрозрачный белый: %+v, ожидалось %+v", got, want)
	}
}

func TestWriteICOLayout(t *testing.T) {
	imgs := make([]*image.NRGBA, len(sizes))
	for i, s := range sizes {
		imgs[i] = image.NewNRGBA(image.Rect(0, 0, s, s))
	}
	path := filepath.Join(t.TempDir(), "test.ico")
	if err := writeICO(path, imgs); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint16(b[0:]) != 0 || binary.LittleEndian.Uint16(b[2:]) != 1 {
		t.Fatalf("заголовок ICO: % x", b[:4])
	}
	if n := int(binary.LittleEndian.Uint16(b[4:])); n != len(sizes) {
		t.Fatalf("записей: %d, ожидалось %d", n, len(sizes))
	}
	end := 6 + 16*len(sizes)
	for i, s := range sizes {
		o := 6 + 16*i
		w, h := int(b[o]), int(b[o+1])
		if s == 256 {
			w, h = 256, 256 // ноль в байте означает 256
		}
		if w != s || h != s {
			t.Errorf("запись %d: %dx%d, ожидалось %d", i, w, h, s)
		}
		if bits := binary.LittleEndian.Uint16(b[o+6:]); bits != 32 {
			t.Errorf("запись %d: %d бит на пиксель", i, bits)
		}
		size := int(binary.LittleEndian.Uint32(b[o+8:]))
		off := int(binary.LittleEndian.Uint32(b[o+12:]))
		if off != end {
			t.Errorf("запись %d: смещение %d, ожидалось %d", i, off, end)
		}
		if off+size > len(b) {
			t.Fatalf("запись %d выходит за конец файла", i)
		}
		if s == 256 {
			if string(b[off:off+4]) != "\x89PNG" {
				t.Errorf("запись 256 должна быть PNG")
			}
		} else if size != 40+s*s*4+(s+31)/32*4*s {
			t.Errorf("запись %d: размер %d", i, size)
		}
		end = off + size
	}
	if end != len(b) {
		t.Errorf("данные занимают %d байт из %d", end, len(b))
	}
}
