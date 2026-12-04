//go:build ignore

// 将 manifest 写成 Go 链接器可直接使用的 AMD64 COFF 资源，无外部工具依赖。
// 在 source 目录运行：go run ./tools/manifest.go
package main

import (
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"os"
)

func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate() error {
	manifest, err := os.ReadFile("app.manifest")
	if err != nil {
		return err
	}
	var document any
	if err := xml.Unmarshal(manifest, &document); err != nil {
		return fmt.Errorf("manifest XML 无效：%w", err)
	}
	ico, err := os.ReadFile("assets/app.ico")
	if err != nil {
		return err
	}
	icons, group, err := iconResources(ico)
	if err != nil {
		return err
	}
	resources := []struct {
		kind     int
		payloads [][]byte
	}{{3, icons}, {14, [][]byte{group}}, {24, [][]byte{manifest}}}
	var data []byte
	var fixups []int
	alloc := func(size int) int { at := len(data); data = append(data, make([]byte, (size+3)&^3)...); return at }
	u16 := func(b []byte, at int, v uint16) { binary.LittleEndian.PutUint16(b[at:], v) }
	u32 := func(b []byte, at int, v uint32) { binary.LittleEndian.PutUint32(b[at:], v) }
	dir := func(count int) int { at := alloc(16 + 8*count); u16(data, at+14, uint16(count)); return at }
	entry := func(parent, index, id, child int, subdir bool) {
		at := parent + 16 + 8*index
		u32(data, at, uint32(id))
		offset := uint32(child)
		if subdir {
			offset |= 0x80000000
		}
		u32(data, at+4, offset)
	}
	root := dir(len(resources))
	for i, kind := range resources {
		names := dir(len(kind.payloads))
		entry(root, i, kind.kind, names, true)
		for j, payload := range kind.payloads {
			languages := dir(1)
			entry(names, j, j+1, languages, true)
			desc := alloc(16)
			entry(languages, 0, 0, desc, false)
			at := alloc(len(payload))
			copy(data[at:], payload)
			u32(data, desc, uint32(at))
			u32(data, desc+4, uint32(len(payload)))
			fixups = append(fixups, desc)
		}
	}

	relocations := 60 + len(data)
	symbols := relocations + 10*len(fixups)
	object := make([]byte, symbols+18+4)
	u16(object, 0, 0x8664)
	u16(object, 2, 1)
	u32(object, 8, uint32(symbols))
	u32(object, 12, 1)
	copy(object[20:], ".rsrc")
	u32(object, 36, uint32(len(data)))
	u32(object, 40, 60)
	u32(object, 44, uint32(relocations))
	u16(object, 52, uint16(len(fixups)))
	u32(object, 56, 0x40300040) // 已初始化、只读、4 字节对齐。
	copy(object[60:], data)
	for i, at := range fixups {
		u32(object, relocations+i*10, uint32(at))
		u16(object, relocations+i*10+8, 3)
	} // IMAGE_REL_AMD64_ADDR32NB
	copy(object[symbols:], ".rsrc")
	u16(object, symbols+12, 1)
	object[symbols+16] = 3 // IMAGE_SYM_CLASS_STATIC
	u32(object, symbols+18, 4)
	return os.WriteFile("app_windows_amd64.syso", object, 0644)
}

// Convert the ICO directory into an RT_GROUP_ICON referencing separate RT_ICON payloads.
func iconResources(ico []byte) ([][]byte, []byte, error) {
	if len(ico) < 6 || binary.LittleEndian.Uint32(ico) != 0x10000 {
		return nil, nil, fmt.Errorf("invalid ICO header")
	}
	count := int(binary.LittleEndian.Uint16(ico[4:]))
	if count == 0 || len(ico) < 6+count*16 {
		return nil, nil, fmt.Errorf("invalid ICO directory")
	}
	group := make([]byte, 6+14*count)
	copy(group, ico[:6])
	icons := make([][]byte, count)
	for i := range icons {
		src := ico[6+i*16:]
		dst := group[6+i*14:]
		size := int(binary.LittleEndian.Uint32(src[8:]))
		offset := int(binary.LittleEndian.Uint32(src[12:]))
		if size == 0 || offset < 6+16*count || offset > len(ico)-size {
			return nil, nil, fmt.Errorf("invalid ICO image %d", i)
		}
		copy(dst[:12], src[:12])
		binary.LittleEndian.PutUint16(dst[12:], uint16(i+1))
		icons[i] = ico[offset : offset+size]
	}
	return icons, group, nil
}
