//go:build windows

package main

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"testing"
)

func TestApplicationIconSizes(t *testing.T) {
	ico, err := os.ReadFile("assets/app.ico")
	if err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	if len(ico) < 6 || le.Uint32(ico) != 1<<16 {
		t.Fatal("无效的图标文件")
	}
	n := int(le.Uint16(ico[4:]))
	if len(ico) < 6+16*n {
		t.Fatal("图标目录不完整")
	}
	sizes := map[int]bool{}
	for i := 0; i < n; i++ {
		entry := ico[6+16*i:]
		size := int(entry[0])
		if size == 0 {
			size = 256
		}
		offset, length := int(le.Uint32(entry[12:])), int(le.Uint32(entry[8:]))
		if offset < 6+16*n || length > len(ico)-offset || entry[0] != entry[1] || sizes[size] {
			t.Fatalf("图标目录项 %d 不正确", i)
		}
		img, err := png.Decode(bytes.NewReader(ico[offset : offset+length]))
		if err != nil || img.Bounds().Dx() != size || img.Bounds().Dy() != size {
			t.Fatalf("%d 像素图标损坏或尺寸不符: %v", size, err)
		}
		sizes[size] = true
	}
	for _, size := range []int{16, 20, 24, 28, 30, 32, 36, 40, 42, 48, 60, 64, 72, 96, 128, 256} {
		if !sizes[size] {
			t.Errorf("缺少 %d 像素图标", size)
		}
	}
}
