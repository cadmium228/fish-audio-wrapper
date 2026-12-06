package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"
)

const scale = 4

func main() {
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	canvas := image.NewNRGBA(image.Rect(0, 0, 512*scale, 512*scale))
	accent := color.NRGBA{R: 176, G: 71, B: 42, A: 255}
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}

	bars := []struct {
		x, height float64
	}{
		{136, 112}, {184, 196}, {232, 280}, {280, 232}, {328, 160}, {376, 88},
	}
	for y := 0; y < 512*scale; y++ {
		for x := 0; x < 512*scale; x++ {
			px := (float64(x) + 0.5) / scale
			py := (float64(y) + 0.5) / scale
			if roundedRect(px, py, 16, 16, 480, 480, 112) {
				canvas.SetNRGBA(x, y, accent)
			}
			for _, bar := range bars {
				top := 256 - bar.height/2
				bottom := 256 + bar.height/2
				if capsule(px, py, bar.x, 12, top, bottom) {
					canvas.SetNRGBA(x, y, white)
				}
			}
		}
	}

	icon := downsample(canvas, scale)
	for _, target := range []string{
		filepath.Join(root, "build", "appicon.png"),
		filepath.Join(root, "docs", "icon.png"),
	} {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			panic(err)
		}
		file, err := os.Create(target)
		if err != nil {
			panic(err)
		}
		if err := png.Encode(file, icon); err != nil {
			file.Close()
			panic(err)
		}
		if err := file.Close(); err != nil {
			panic(err)
		}
		fmt.Println(target)
	}

	iconPath := filepath.Join(root, "build", "windows", "icon.ico")
	if err := writeICO(iconPath, icon); err != nil {
		panic(err)
	}
	fmt.Println(iconPath)
}

func writeICO(path string, source *image.NRGBA) error {
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	images := make([][]byte, len(sizes))
	for index, size := range sizes {
		target := image.NewNRGBA(image.Rect(0, 0, size, size))
		xdraw.CatmullRom.Scale(target, target.Bounds(), source, source.Bounds(), xdraw.Over, nil)
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, target); err != nil {
			return err
		}
		images[index] = encoded.Bytes()
	}

	var file bytes.Buffer
	file.Write([]byte{0, 0, 1, 0})
	_ = binary.Write(&file, binary.LittleEndian, uint16(len(sizes)))
	offset := 6 + 16*len(sizes)
	for index, size := range sizes {
		dimension := byte(size)
		if size == 256 {
			dimension = 0
		}
		file.WriteByte(dimension)
		file.WriteByte(dimension)
		file.WriteByte(0)
		file.WriteByte(0)
		_ = binary.Write(&file, binary.LittleEndian, uint16(1))
		_ = binary.Write(&file, binary.LittleEndian, uint16(32))
		_ = binary.Write(&file, binary.LittleEndian, uint32(len(images[index])))
		_ = binary.Write(&file, binary.LittleEndian, uint32(offset))
		offset += len(images[index])
	}
	for _, encoded := range images {
		file.Write(encoded)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, file.Bytes(), 0o644)
}

func roundedRect(x, y, left, top, width, height, radius float64) bool {
	right := left + width
	bottom := top + height
	if x < left || x > right || y < top || y > bottom {
		return false
	}
	cx := math.Max(left+radius, math.Min(x, right-radius))
	cy := math.Max(top+radius, math.Min(y, bottom-radius))
	dx := x - cx
	dy := y - cy
	return dx*dx+dy*dy <= radius*radius
}

func capsule(x, y, centerX, radius, top, bottom float64) bool {
	cy := math.Max(top+radius, math.Min(y, bottom-radius))
	dx := x - centerX
	dy := y - cy
	return dx*dx+dy*dy <= radius*radius
}

func downsample(source *image.NRGBA, factor int) *image.NRGBA {
	bounds := source.Bounds()
	width := bounds.Dx() / factor
	height := bounds.Dy() / factor
	target := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var r, g, b, a int
			for sy := 0; sy < factor; sy++ {
				for sx := 0; sx < factor; sx++ {
					c := source.NRGBAAt(x*factor+sx, y*factor+sy)
					r += int(c.R)
					g += int(c.G)
					b += int(c.B)
					a += int(c.A)
				}
			}
			divisor := factor * factor
			target.SetNRGBA(x, y, color.NRGBA{
				R: uint8(r / divisor), G: uint8(g / divisor), B: uint8(b / divisor), A: uint8(a / divisor),
			})
		}
	}
	return target
}
