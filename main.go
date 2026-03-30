package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"slices"
	"sort"
	"strconv"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

const (
	whiteKeyWidth  = 40
	whiteKeyHeight = 200
	blackKeyWidth  = 24
	blackKeyHeight = 120
	octaves        = 2
	numWhiteKeys   = octaves * 7
)

type Key struct {
	Fill string
	Stroke string
	StrokeWidth int
	X int
	Y int
	H int
	W int
}

func main() {
	totalWidth := numWhiteKeys * whiteKeyWidth
	totalHeight := whiteKeyHeight

	// 1. Generate the SVG File
	svgFilename := "piano.svg"
	err := generateSVG(svgFilename, totalWidth, totalHeight, []int{1, 2})
	if err != nil {
		fmt.Println("Error generating SVG:", err)
		return
	}
	fmt.Println("Successfully generated piano.svg")

	// 2. Convert SVG to PNG
	pngFilename := "piano.png"
	err = convertSVGToPNG(svgFilename, pngFilename, totalWidth, totalHeight)
	if err != nil {
		fmt.Println("Error converting to PNG:", err)
		return
	}
	fmt.Println("Successfully converted to piano.png")
}

// generateSVG writes raw XML data to create the vector image
func generateSVG(filename string, w, h int, pressed[]int) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	// Write SVG header
	fmt.Fprintf(f, `<svg viewBox="0 0 %d %d" width="%d" height="%d" xmlns="http://www.w3.org/2000/svg">`+"\n", w, h, w, h)
	fmt.Fprintln(f, `  <rect width="100%" height="100%" fill="white"/>`)

	// Draw White Keys
	// Draw Black Keys (Pattern: True means draw a black key after this white key)
	pattern := []bool{true, true, false, true, true, true, false}
	Keys := []Key{}

	for i := 0; i < numWhiteKeys; i++ {
		x := i * whiteKeyWidth
		Keys = append(Keys, Key{Fill: "white", Stroke: "black", StrokeWidth: 1, X: x, Y: 0, H: h, W: whiteKeyWidth})
		if pattern[i%7] {
			x := (i+1)*whiteKeyWidth - (blackKeyWidth / 2)
			Keys = append(Keys, Key{Fill: "black", Stroke: "black", StrokeWidth: 0, X: x, Y: 0, H: blackKeyHeight, W: blackKeyWidth})
		}
	}
	for i := range Keys {
		// Colour pressed key red
		if slices.Contains(pressed, i) {
			Keys[i].Fill = "red"
		}
	}
	sort.Slice(Keys, func(i, j int) bool {
		// Sort so that black key nodes are rendered after white key nodes
		return Keys[i].StrokeWidth > Keys[j].StrokeWidth
	})
	for _, Key := range Keys {
		var strokeWidth string
		if Key.StrokeWidth != 0 {
			strokeWidth = strconv.Itoa(Key.StrokeWidth)
		} else {
			strokeWidth = ""
		}
		fmt.Fprintf(f, `  <rect x="%d" y="%d" width="%d" height="%d" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
			Key.X,
			Key.Y,
			Key.W,
			Key.H,
			Key.Fill,
			Key.Stroke,
			strokeWidth)
	}
	fmt.Fprintln(f, `</svg>`)
	return nil
}

// convertSVGToPNG reads the SVG file and draws it onto a rasterized image.Image
func convertSVGToPNG(svgIn, pngOut string, w, h int) error {
	// Read the SVG
	icon, err := oksvg.ReadIcon(svgIn, oksvg.WarnErrorMode)
	if err != nil {
		return err
	}

	// Set the destination image size to match our piano dimensions
	icon.SetTarget(0, 0, float64(w), float64(h))

	// Create a blank image canvas
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Draw the SVG to the canvas
	gv := rasterx.NewDasher(w, h, rasterx.NewScannerGV(w, h, img, img.Bounds()))
	icon.Draw(gv, 1.0)

	// Save canvas as PNG
	f, err := os.Create(pngOut)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, img)
}
