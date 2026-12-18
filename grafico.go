package main

import (
	"fmt"
	"strings"
)

type Bar struct {
	Label   string
	Value   float64
	Display string
}

// GraficoSVG renders the demo chart deterministically (byte-for-byte).
func GraficoSVG() string {
	bars := ChartBars()
	const w, h = 760, 380
	maxv := 1.0
	for _, b := range bars {
		if b.Value > maxv {
			maxv = b.Value
		}
	}
	bw := float64(w-80) / float64(len(bars))
	var sb strings.Builder
	fmt.Fprintf(&sb, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" width=\"%d\" height=\"%d\">\n", w, h, w, h)
	fmt.Fprintf(&sb, "<rect width=\"%d\" height=\"%d\" rx=\"18\" fill=\"#04121a\"/>\n", w, h)
	fmt.Fprintf(&sb, "<text x=\"40\" y=\"42\" fill=\"#f4f6fb\" font-family=\"sans-serif\" font-size=\"19\" font-weight=\"700\">Charge level along the route (demo trip)</text>\n")
	for i, b := range bars {
		bh := b.Value / maxv * 240
		if bh < 4 {
			bh = 4
		}
		x := 40 + float64(i)*bw + 8
		y := 320 - bh
		color := "#22d3ee"
		if i%2 == 1 {
			color = "#818cf8"
		}
		fmt.Fprintf(&sb, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"8\" fill=\"%s\"/>\n", x, y, bw-16, bh, color)
		fmt.Fprintf(&sb, "<text x=\"%.1f\" y=\"%.1f\" fill=\"#22d3ee\" font-family=\"sans-serif\" font-size=\"14\" font-weight=\"700\" text-anchor=\"middle\">%s</text>\n", x+(bw-16)/2, y-8, b.Display)
		fmt.Fprintf(&sb, "<text x=\"%.1f\" y=\"344\" fill=\"#a7b0c2\" font-family=\"sans-serif\" font-size=\"13\" text-anchor=\"middle\">%s</text>\n", x+(bw-16)/2, b.Label)
	}
	sb.WriteString("</svg>\n")
	return sb.String()
}
