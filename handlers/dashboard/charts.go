package dashboard

import (
	"bytes"
	"image/color"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
	"gonum.org/v1/plot/vg/vgsvg"
)

var (
	emerald = color.RGBA{R: 0x06, G: 0x5f, B: 0x46, A: 0xff}
	leaf    = color.RGBA{R: 0x19, G: 0x87, B: 0x54, A: 0xff}
	brick   = color.RGBA{R: 0xdc, G: 0x35, B: 0x45, A: 0xff}
)

func shorten(name string) string {
	runes := []rune(name)
	if len(runes) > 22 {
		return string(runes[:21]) + "…"
	}
	return name
}

func barChart(title string, names []string, values []float64, fill color.Color) (string, error) {
	p := plot.New()
	p.Title.Text = title
	p.Title.TextStyle.Font.Size = vg.Points(13)

	bars, err := plotter.NewBarChart(plotter.Values(values), vg.Points(18))
	if err != nil {
		return "", err
	}
	bars.Horizontal = true
	bars.Color = fill
	bars.LineStyle.Width = 0
	p.Add(bars)
	p.NominalY(names...)

	height := vg.Length(len(names))*vg.Points(30) + vg.Points(70)
	canvas := vgsvg.New(6*vg.Inch, height)
	p.Draw(draw.New(canvas))

	var svg bytes.Buffer
	if _, err := canvas.WriteTo(&svg); err != nil {
		return "", err
	}
	return svg.String(), nil
}

func chartLabels(holdings []Holding, value func(Holding) float64) ([]string, []float64) {
	names := make([]string, 0, len(holdings))
	values := make([]float64, 0, len(holdings))
	for _, holding := range holdings {
		names = append(names, shorten(holding.Item.Name))
		values = append(values, value(holding))
	}
	return names, values
}
