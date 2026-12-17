package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"reflect"
	"testing"
)

func TestCaptchaModelLoads(t *testing.T) {
	m, err := loadCaptchaModel()
	if err != nil {
		t.Fatal(err)
	}
	if m.N <= 0 {
		t.Errorf("模型 N = %d，应为正数", m.N)
	}
	if len(m.Samples) == 0 {
		t.Error("模型没有样本")
	}
}

func TestShiftBitsAndHamming(t *testing.T) {
	bits := make([]uint8, 9)
	bits[4] = 1 // 3x3 中心

	if got := shiftBits(bits, 3, 0, 0); !reflect.DeepEqual(got, bits) {
		t.Errorf("位移 0 应返回原数组: %v", got)
	}
	if got := shiftBits(bits, 3, 1, 0); got[5] != 1 {
		t.Errorf("右移一格应到下标 5: %v", got)
	}
	if got := shiftBits(bits, 3, 0, 1); got[7] != 1 {
		t.Errorf("下移一格应到下标 7: %v", got)
	}
	for _, v := range shiftBits(bits, 3, 5, 0) {
		if v != 0 {
			t.Errorf("移出网格后应全为 0: %v", shiftBits(bits, 3, 5, 0))
			break
		}
	}
	if got := hamming([]uint8{1, 0, 1}, []uint8{1, 1, 0}); got != 2 {
		t.Errorf("hamming = %d, want 2", got)
	}
	if got := hamming(bits, bits); got != 0 {
		t.Errorf("相同数组 hamming = %d", got)
	}
	if got := bestDistance(bits, bits, 3); got != 0 {
		t.Errorf("bestDistance 相同图应为 0，得到 %d", got)
	}
	shifted := shiftBits(bits, 3, 1, 0)
	if got := bestDistance(shifted, bits, 3); got != 0 {
		t.Errorf("允许 ±1 平移后距离应为 0，得到 %d", got)
	}
}

func TestInkCanvasBandsAndCellBits(t *testing.T) {
	c := &inkCanvas{W: 5, H: 3, Mask: make([]uint8, 15)}
	for y := 0; y < 3; y++ {
		c.Mask[y*5+1] = 1
		c.Mask[y*5+2] = 1
	}
	bands := c.findBands(2, 1)
	if len(bands) != 1 || bands[0] != [2]int{1, 3} {
		t.Fatalf("findBands = %v, want [[1 3]]", bands)
	}
	grid := c.cellBits(1, 3, 5)
	if len(grid) != 25 {
		t.Fatalf("cellBits 长度 = %d, want 25", len(grid))
	}
	sum := 0
	for _, v := range grid {
		sum += int(v)
	}
	if sum != 6 {
		t.Errorf("cellBits 墨迹数 = %d, want 6", sum)
	}
	if got := c.cellBits(3, 5, 5); got != nil {
		t.Errorf("没有墨迹的列应返回 nil: %v", got)
	}
}

func TestBuildInkCanvasFromGIF(t *testing.T) {
	pal := color.Palette{color.Black, color.White}
	frame := image.NewPaletted(image.Rect(0, 0, 2, 2), pal)
	g := &gif.GIF{Image: []*image.Paletted{frame, frame, frame}, Delay: []int{0, 0, 0}}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	c, n, err := buildInkCanvas(buf.Bytes(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 || c.W != 2 || c.H != 2 {
		t.Fatalf("canvas = %dx%d, n=%d", c.W, c.H, n)
	}
	for i, v := range c.Mask {
		if v != 1 {
			t.Errorf("3 帧全黑应全部为墨迹，mask[%d]=%d", i, v)
		}
	}
	if _, _, err := buildInkCanvas([]byte("not a gif"), 10); err == nil {
		t.Error("非 GIF 数据应报错")
	}
}
