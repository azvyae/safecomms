package media

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	_ "golang.org/x/image/webp"
)

const maxPixels = 40_000_000

// Preview draws a picture with half block characters in 24 bit colour. It
// returns false when the data is not a picture it can or should draw.
func Preview(data []byte, mime string, maxCols, maxRows int) (string, bool) {
	return preview(data, mime, maxCols, maxRows, func(c [3]int) string { return fmt.Sprintf("2;%d;%d;%d", c[0], c[1], c[2]) })
}

// Preview256 is Preview for terminals with 256 colours.
func Preview256(data []byte, mime string, maxCols, maxRows int) (string, bool) {
	return preview(data, mime, maxCols, maxRows, func(c [3]int) string {
		return fmt.Sprintf("5;%d", 16+36*cube(c[0])+6*cube(c[1])+cube(c[2]))
	})
}

func cube(v int) int {
	if v < 48 {
		return 0
	}
	if v < 115 {
		return 1
	}
	return (v - 35) / 40
}

func preview(data []byte, mime string, maxCols, maxRows int, code func([3]int) string) (out string, ok bool) {
	// The data comes from the other side: a decoder that fails must not end the program.
	defer func() {
		if recover() != nil {
			out, ok = "", false
		}
	}()
	if !strings.HasPrefix(mime, "image/") || maxCols < 1 || maxRows < 1 {
		return "", false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return "", false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", false
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 || int64(w)*int64(h) > maxPixels {
		return "", false
	}
	scale := min(1, float64(maxCols)/float64(w), float64(2*maxRows)/float64(h))
	cols, lines := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))

	lines += lines % 2 // whole characters

	// The average of up to 8x8 points of the area behind each dot.
	dot := func(x, y int) [3]int {
		x0, x1 := x*w/cols, max((x+1)*w/cols, x*w/cols+1)
		y0, y1 := y*h/lines, max((y+1)*h/lines, y*h/lines+1)
		sx, sy := max(1, (x1-x0)/8), max(1, (y1-y0)/8)
		var sum [3]int
		n := 0
		for py := y0; py < y1; py += sy {
			for px := x0; px < x1; px += sx {
				r, g, bl, _ := img.At(b.Min.X+px, b.Min.Y+py).RGBA()
				sum[0] += int(r >> 8)
				sum[1] += int(g >> 8)
				sum[2] += int(bl >> 8)
				n++
			}
		}
		return [3]int{sum[0] / n, sum[1] / n, sum[2] / n}
	}
	var s strings.Builder
	for y := 0; y < lines; y += 2 {
		if y > 0 {
			s.WriteByte('\n')
		}
		for x := range cols {
			low := [3]int{}
			if y+1 < lines {
				low = dot(x, y+1)
			}
			fmt.Fprintf(&s, "\x1b[38;%s;48;%sm\u2580", code(dot(x, y)), code(low))
		}
		s.WriteString("\x1b[0m")
	}
	return s.String(), true
}
