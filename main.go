package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	//"io"
	"net/http"
	//"net/url"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

type QueryStrMap struct {
	Keys string  `json:"keys"`
}

const (
	whiteKeyWidth  = 40
	whiteKeyHeight = 200
	blackKeyWidth  = 24
	blackKeyHeight = 120
	octaves        = 2
	numWhiteKeys   = octaves * 7
	http_protocol = "http"
	hostname = "localhost"
	http_port = 8080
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

func keys_page(totalWidth int, totalHeight int, keys []int, w http.ResponseWriter, r *http.Request) {
	// Set header to HTML
	w.Header().Set("Content-Type", "text/html")

	keys_qs_b, err := json.Marshal(keys)

	var keys_qs string
	
	if err != nil {
	}
	keys_qs = string(keys_qs_b)

	// Write basic HTML wrapper
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
    <title>Piano SVG</title>
    <meta property="og:image" content="%s://%s:%d/image.png?keys=%s" />
	<!--meta property="og:image:secure_url" content="https://www.example.com/image.jpg" /-->
	<meta property="og:image:width" content="%d" />
	<meta property="og:image:height" content="%d" />
	<meta property="og:image:alt" content="Description of the image for accessibility" />
    <style>
        body { font-family: sans-serif; display: flex; flex-direction: column; align-items: center; justify-content: center; height: 100vh; background: #f0f0f0; }
        .container { background: white; padding: 20px; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
    </style>
</head>
<body>
    <div class="container">
        <h1>Piano Layout</h1>`, http_protocol, hostname, http_port, keys_qs, totalWidth, totalHeight)

	// Generate SVG directly into the HTTP response writer

	svg_content := writeSVG(totalWidth, totalHeight, keys)

	fmt.Fprintln(w, svg_content)

	fmt.Fprint(w, `
    			</div>
			</body>
		</html>`)
}

func svgHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Your SVG data
	svgData := `
	<svg height="100" width="100">
	  <circle cx="50" cy="50" r="40" stroke="black" stroke-width="3" fill="blue" />
	  <text x="30" y="55" fill="white">Go</text>
	</svg>`

	// 2. Parse SVG from string memory
	icon, err := oksvg.ReadIconStream(strings.NewReader(svgData))
	if err != nil {
		http.Error(w, "Failed to parse SVG", http.StatusInternalServerError)
		return
	}

	// 3. Setup canvas size
	width, height := int(icon.ViewBox.W), int(icon.ViewBox.H)
	icon.SetTarget(0, 0, float64(width), float64(height))
	rgba := image.NewRGBA(image.Rect(0, 0, width, height))

	// 4. Rasterize (Draw) the SVG into the RGBA image
	dasher := rasterx.NewDasher(width, height, rasterx.NewScannerGV(width, height, rgba, rgba.Bounds()))
	icon.Draw(dasher, 1.0)

	// 5. Set HTTP Headers
	// This tells the browser to treat the data as a PNG image
	w.Header().Set("Content-Type", "image/png")

	// 6. Encode and Write directly to the ResponseWriter
	// Instead of os.Create, we pass 'w' (the HTTP stream)
	err = png.Encode(w, rgba)
	if err != nil {
		http.Error(w, "Failed to encode PNG", http.StatusInternalServerError)
		return
	}
}

func keys_image(totalWidth int, totalHeight int, keys []int, w http.ResponseWriter, r *http.Request) {
	svgData :=  writeSVG(totalWidth, totalHeight, keys)
	icon, err := oksvg.ReadIconStream(strings.NewReader(svgData))
	if err != nil {
		http.Error(w, "Failed to parse SVG", http.StatusInternalServerError)
		return
	}

	// 3. Setup canvas size
	width, height := int(icon.ViewBox.W), int(icon.ViewBox.H)
	icon.SetTarget(0, 0, float64(width), float64(height))
	rgba := image.NewRGBA(image.Rect(0, 0, width, height))

	// 4. Rasterize (Draw) the SVG into the RGBA image
	dasher := rasterx.NewDasher(width, height, rasterx.NewScannerGV(width, height, rgba, rgba.Bounds()))
	icon.Draw(dasher, 1.0)

	// 5. Set HTTP Headers
	// This tells the browser to treat the data as a PNG image
	w.Header().Set("Content-Type", "image/png")

	// 6. Encode and Write directly to the ResponseWriter
	// Instead of os.Create, we pass 'w' (the HTTP stream)
	err = png.Encode(w, rgba)
	if err != nil {
		http.Error(w, "Failed to encode PNG", http.StatusInternalServerError)
		return
	}
}

func main() {
	http.HandleFunc("/", wrap_image_handler(keys_page))
	http.HandleFunc("/image.png", wrap_image_handler(keys_image))

	fmt.Printf("Server starting at %s://%s:%d\n", http_protocol, hostname, http_port)
	err := http.ListenAndServe(fmt.Sprintf(":%d", http_port), nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func wrap_image_handler(f func (int, int, []int, http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	totalWidth := numWhiteKeys * whiteKeyWidth
	totalHeight := whiteKeyHeight

	return func(w http.ResponseWriter, r *http.Request) {	
		params := r.URL.Query()
		keys_str := params.Get("keys")

		// keys = strings.Split(keys_str)
		var keys []int
		json_err := json.Unmarshal([]byte(keys_str), &keys)

		if json_err == nil {
			f(totalWidth, totalHeight, keys, w, r)
		} else {
			f(totalWidth, totalHeight, []int{}, w, r)
		}
	}
}

// writeSVG writes the SVG XML data to the provided io.Writer
func writeSVG(width, height int, pressed []int) string {
	// Write SVG header
	svg_content := fmt.Sprintf(`<svg viewBox="0 0 %d %d" width="%d" height="%d" xmlns="http://www.w3.org/2000/svg">`+"\n", width, height, width, height)
	svg_content += `  <rect width="100%" height="100%" fill="white"/>`

	pattern := []bool{true, true, false, true, true, true, false}
	keys := []Key{}

	// Calculate positions
	for i := 0; i < numWhiteKeys; i++ {
		x := i * whiteKeyWidth
		keys = append(keys, Key{Fill: "white", Stroke: "black", StrokeWidth: 1, X: x, Y: 0, H: height, W: whiteKeyWidth})
		if pattern[i%7] {
			bx := (i+1)*whiteKeyWidth - (blackKeyWidth / 2)
			keys = append(keys, Key{Fill: "black", Stroke: "black", StrokeWidth: 0, X: bx, Y: 0, H: blackKeyHeight, W: blackKeyWidth})
		}
	}

	// Apply colors to pressed keys
	for i := range keys {
		if slices.Contains(pressed, i) {
			keys[i].Fill = "red"
		}
	}

	// Sort so black keys (StrokeWidth 0) are drawn last (on top)
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].StrokeWidth > keys[j].StrokeWidth
	})

	// Render keys
	for _, k := range keys {
		svg_content += fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
			k.X, k.Y, k.W, k.H, k.Fill, k.Stroke)
	}

	svg_content += `</svg>`
	return svg_content
}

func main2() {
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
