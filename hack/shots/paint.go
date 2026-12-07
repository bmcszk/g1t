package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/gdamore/tcell/v2"
)

const (
	cellWidth  = 10
	cellHeight = 18

	fontWidth  = 5
	fontHeight = 7
)

var (
	// terminalFg and terminalBg stand in for a color the skin left at the terminal default.
	terminalFg = color.RGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff}
	terminalBg = color.RGBA{R: 0x10, G: 0x10, B: 0x14, A: 0xff}
)

// writePNG paints the frame and lands it on disk as one PNG.
func writePNG(path string, f frame) error {
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(&buf, paintFrame(f)); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

// paintFrame draws every cell of the frame at its own rectangle of the image.
func paintFrame(f frame) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, f.width*cellWidth, f.height*cellHeight))
	for y := range f.height {
		for x := range f.width {
			paintCell(img, x*cellWidth, y*cellHeight, f.cells[y*f.width+x])
		}
	}

	return img
}

// paintCell fills the cell with its background and draws the glyph in its foreground; a reversed cell swaps the two,
// which is how the table shows the row under the cursor.
func paintCell(img *image.RGBA, x, y int, c cell) {
	ink, paper := cellColor(c.fg, terminalFg), cellColor(c.bg, terminalBg)
	if c.reverse {
		ink, paper = paper, ink
	}
	fillRect(img, x, y, cellWidth, cellHeight, paper)
	paintGlyph(img, x, y, c.r, ink)
}

// cellColor resolves one tcell color to the RGB the image can hold.
func cellColor(c tcell.Color, fallback color.RGBA) color.RGBA {
	r, g, b := c.RGB()
	if r < 0 || g < 0 || b < 0 {
		return fallback
	}

	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 0xff}
}

// paintGlyph draws one character. The built-in font carries printable ASCII, so the box drawing, the block elements and
// the braille the view draws are stroked here. A glyph none of those cover, a nerd-font icon above all, lands as a
// solid block: an image cannot carry the font, and a block is what tells the icon pair apart at a glance.
func paintGlyph(img *image.RGBA, x, y int, r rune, ink color.RGBA) {
	if r <= ' ' {
		return
	}
	if r < 0x7f {
		drawText(img, x, y, r, ink)
		return
	}
	if edges, ok := boxRune(r); ok {
		drawBox(img, x, y, edges, ink)
		return
	}
	if r >= 0x2581 && r <= 0x2588 {
		height := cellHeight * int(r-0x2580) / 8
		fillRect(img, x, y+cellHeight-height, cellWidth, height, ink)
		return
	}
	if r >= 0x2800 && r <= 0x28ff {
		drawBraille(img, x, y, r-0x2800, ink)
		return
	}
	if twin, ok := glyphTwin[r]; ok {
		drawText(img, x, y, twin, ink)
		return
	}
	fillRect(img, x+1, y+2, cellWidth-2, cellHeight-4, ink)
}

// edgeMask names the strokes of a box drawing character, one bit per side.
type edgeMask uint8

const (
	edgeLeft edgeMask = 1 << iota
	edgeRight
	edgeUp
	edgeDown
)

// boxRunes maps the box drawing characters tview frames its views with onto their strokes.
var boxRunes = map[rune]edgeMask{
	'─': edgeLeft | edgeRight,
	'│': edgeUp | edgeDown,
	'┌': edgeRight | edgeDown,
	'┐': edgeLeft | edgeDown,
	'└': edgeRight | edgeUp,
	'┘': edgeLeft | edgeUp,
	'├': edgeRight | edgeUp | edgeDown,
	'┤': edgeLeft | edgeUp | edgeDown,
	'┬': edgeLeft | edgeRight | edgeDown,
	'┴': edgeLeft | edgeRight | edgeUp,
	'┼': edgeLeft | edgeRight | edgeUp | edgeDown,
}

// boxRune reports the strokes of one box drawing character.
func boxRune(r rune) (edgeMask, bool) {
	edges, ok := boxRunes[r]

	return edges, ok
}

// drawBox strokes the edges of one box drawing cell: the horizontal through the middle row, the vertical through the
// middle column.
func drawBox(img *image.RGBA, x, y int, edges edgeMask, ink color.RGBA) {
	midX, midY := x+cellWidth/2, y+cellHeight/2
	switch edges {
	case edgeLeft | edgeRight:
		fillRect(img, x, midY, cellWidth, 1, ink)
	case edgeUp | edgeDown:
		fillRect(img, midX, y, 1, cellHeight, ink)
	default:
		if edges&edgeLeft != 0 {
			fillRect(img, x, midY, cellWidth/2+1, 1, ink)
		}
		if edges&edgeRight != 0 {
			fillRect(img, midX, midY, cellWidth/2+1, 1, ink)
		}
		if edges&edgeUp != 0 {
			fillRect(img, midX, y, 1, cellHeight/2+1, ink)
		}
		if edges&edgeDown != 0 {
			fillRect(img, midX, midY, 1, cellHeight/2+1, ink)
		}
	}
}

// drawBraille fills the dots of one braille character, which is the shape the sparklines draw in. The two by four dots
// are spread over the cell, so a chart reads as a chart at the capture's scale.
func drawBraille(img *image.RGBA, x, y int, bits rune, ink color.RGBA) {
	dotWidth, dotHeight := cellWidth/2, cellHeight/4
	for bit, dot := range brailleDots {
		if bits&(1<<bit) == 0 {
			continue
		}
		fillRect(img, x+dot[0]*dotWidth+dotInset, y+dot[1]*dotHeight+dotInset, dotWidth-dotInset, dotHeight-dotInset, ink)
	}
}

// dotInset is the gap a braille dot keeps from its neighbors, so one lit dot still reads as a dot.
const dotInset = 1

// brailleDots is where each braille bit sits in its two by four grid.
var brailleDots = [8][2]int{
	{0, 0}, {0, 1}, {0, 2}, {1, 0}, {1, 1}, {1, 2}, {0, 3}, {1, 3},
}

// glyphTwin maps the glyphs the views draw that the bitmap font has no shape for onto one it does.
var glyphTwin = map[rune]rune{
	'…': '.', '—': '-', 'Δ': 'd', '↑': '^', '↓': 'v', '←': '<', '→': '>', '╱': '/',
}

// drawText draws one printable character with the built-in 5x7 font, stretched to fill its cell.
func drawText(img *image.RGBA, x, y int, r rune, ink color.RGBA) {
	glyph, ok := fontGlyphs[r]
	if !ok {
		fillRect(img, x+1, y+2, cellWidth-2, cellHeight-4, ink)
		return
	}
	scaleX, scaleY := cellWidth/fontWidth, cellHeight/fontHeight
	padX, padY := (cellWidth-fontWidth*scaleX)/2, (cellHeight-fontHeight*scaleY)/2
	for row, bits := range glyph {
		for col := range fontWidth {
			if bits&(1<<(fontWidth-1-col)) == 0 {
				continue
			}
			fillRect(img, x+padX+col*scaleX, y+padY+row*scaleY, scaleX, scaleY, ink)
		}
	}
}

// fillRect paints one solid rectangle, clipped to the image.
func fillRect(img *image.RGBA, x, y, w, h int, ink color.RGBA) {
	bounds := img.Bounds()
	for py := max(y, bounds.Min.Y); py < min(y+h, bounds.Max.Y); py++ {
		for px := max(x, bounds.Min.X); px < min(x+w, bounds.Max.X); px++ {
			img.SetRGBA(px, py, ink)
		}
	}
}
