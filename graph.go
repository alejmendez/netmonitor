package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"
	"time"
)

var graphBG = color.NRGBA{R: 15, G: 23, B: 39, A: 255}
var graphGrid = color.NRGBA{R: 42, G: 56, B: 77, A: 255}
var graphLine = color.NRGBA{R: 53, G: 210, B: 174, A: 255}
var graphLoss = color.NRGBA{R: 167, G: 48, B: 69, A: 255}
var graphError = color.NRGBA{R: 189, G: 137, B: 38, A: 255}

type Graph struct {
	mu     sync.RWMutex
	data   []Sample
	end    time.Time
	span   time.Duration
	max    float64
	Raster *canvas.Raster
}

func newGraph() *Graph {
	g := &Graph{span: 5 * time.Minute, max: 10, end: time.Now()}
	g.Raster = canvas.NewRaster(g.render)
	g.Raster.SetMinSize(fyne.NewSize(340, 80))
	return g
}
func (g *Graph) Update(samples []Sample, end time.Time, span time.Duration) float64 {
	start := end.Add(-span)
	data := make([]Sample, 0, len(samples))
	m := 10.0
	for _, s := range samples {
		if !s.At.Before(start) && !s.At.After(end) {
			data = append(data, s)
			if s.State == ok && s.MS > m {
				m = s.MS
			}
		}
	}
	m = math.Ceil(m/10) * 10
	g.mu.Lock()
	g.data = data
	g.end = end
	g.span = span
	g.max = m
	g.mu.Unlock()
	g.Raster.Refresh()
	return m
}
func fill(img *image.RGBA, r image.Rectangle, c color.Color) {
	draw.Draw(img, r.Intersect(img.Bounds()), &image.Uniform{C: c}, image.Point{}, draw.Src)
}
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func line(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := -1, -1
	if x0 < x1 {
		sx = 1
	}
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy
	for {
		img.Set(x0, y0, c)
		if x0 == x1 && y0 == y1 {
			break
		}
		e := 2 * err
		if e >= dy {
			err += dy
			x0 += sx
		}
		if e <= dx {
			err += dx
			y0 += sy
		}
	}
}
func (g *Graph) render(w, h int) image.Image {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill(img, img.Bounds(), graphBG)
	for i := 0; i <= 4; i++ {
		y := i * (h - 1) / 4
		line(img, 0, y, w-1, y, graphGrid)
	}
	for i := 0; i <= 6; i++ {
		x := i * (w - 1) / 6
		line(img, x, 0, x, h-1, graphGrid)
	}
	start := g.end.Add(-g.span)
	xFor := func(t time.Time) int { return int(float64(t.Sub(start)) / float64(g.span) * float64(w-1)) }
	yFor := func(v float64) int { return h - 2 - int(math.Min(1, v/g.max)*float64(max(1, h-3))) }
	// Draw outages first; a loss stays visible even with compressed history.
	for _, s := range g.data {
		if s.State == ok {
			continue
		}
		x := xFor(s.At)
		width := max(2, int(float64(time.Second)/float64(g.span)*float64(w)))
		c := graphLoss
		if s.State == probeError {
			c = graphError
		}
		fill(img, image.Rect(x, 0, x+width, h), c)
	}
	var px, py int
	var prev time.Time
	connected := false
	for _, s := range g.data {
		if s.State != ok {
			connected = false
			continue
		}
		x, y := xFor(s.At), yFor(s.MS)
		if connected && s.At.Sub(prev) <= 3*time.Second {
			line(img, px, py, x, y, graphLine)
		}
		fill(img, image.Rect(x, y, x+2, y+2), graphLine)
		px, py, prev, connected = x, y, s.At, true
	}
	return img
}
