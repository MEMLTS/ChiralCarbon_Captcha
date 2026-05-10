package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"

	"chiralcarboncaptcha/internal/mol"
)

type Config struct {
	Width       int
	Height      int
	FontSize    float64
	ScaleFactor float64

	GridCountX int
	GridCountY int
	DrawGrid   bool

	ShownChiralCarbons []int
	LabelTop           []float64
	LabelLeft          []float64
	LabelRight         []float64
	LabelBottom        []float64
}

func (c Config) TransformX(m *mol.Molecule, x float64) float64 {
	return c.FontSize + c.ScaleFactor*(x-m.MinX())
}

func (c Config) TransformY(m *mol.Molecule, y float64) float64 {
	return float64(c.Height) - c.FontSize - c.ScaleFactor*(y-m.MinY())
}

func CalculateRenderRect(m *mol.Molecule, maxSize int) (Config, error) {
	rx, ry := m.RangeX(), m.RangeY()
	if rx == 0 {
		return Config{}, fmt.Errorf("molecule has no X range")
	}
	if ry == 0 {
		return Config{}, fmt.Errorf("molecule has no Y range")
	}
	scale := math.Min(float64(maxSize)/rx, float64(maxSize)/ry)
	fontSize := m.AverageBondLength() / 1.8 * scale
	fontSize = math.Min(fontSize, float64(maxSize)/16.0)
	width := int(rx*scale) + 2*int(fontSize)
	height := int(ry*scale) + 2*int(fontSize)
	return Config{
		Width:       width,
		Height:      height,
		FontSize:    fontSize,
		ScaleFactor: scale,
		GridCountX:  5,
		GridCountY:  3,
		DrawGrid:    true,
	}, nil
}

func MoleculePNG(m *mol.Molecule, cfg Config) ([]byte, error) {
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("width = %d, height = %d", cfg.Width, cfg.Height)
	}
	if cfg.FontSize <= 0 || cfg.ScaleFactor <= 0 {
		return nil, fmt.Errorf("fontSize = %f, scaleFactor = %f", cfg.FontSize, cfg.ScaleFactor)
	}
	img := image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height))
	fillRect(img, 0, 0, cfg.Width, cfg.Height, color.RGBA{255, 255, 255, 255})
	if cfg.DrawGrid && cfg.GridCountX > 0 && cfg.GridCountY > 0 {
		drawGrid(img, cfg)
	}
	drawMolecule(img, m, &cfg)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawGrid(img *image.RGBA, cfg Config) {
	unitX := float64(cfg.Width) / float64(cfg.GridCountX)
	unitY := float64(cfg.Height) / float64(cfg.GridCountY)
	fontSize := math.Min(math.Min(unitX, unitY)/2.0, cfg.FontSize)
	for i := 0; i < cfg.GridCountX; i++ {
		for j := 0; j < cfg.GridCountY; j++ {
			c := color.RGBA{255, 255, 255, 255}
			tc := color.RGBA{160, 160, 160, 255}
			if (i+j)%2 != 0 {
				c = color.RGBA{224, 224, 224, 255}
				tc = color.RGBA{255, 255, 255, 255}
			}
			x, y := int(float64(i)*unitX), int(float64(j)*unitY)
			fillRect(img, x, y, int(math.Ceil(unitX)), int(math.Ceil(unitY)), c)
			drawText(img, string(rune('A'+i))+string(rune('1'+j)), float64(x)+fontSize*0.25, float64(y)+fontSize*0.20, fontSize, tc)
		}
	}
}

func drawMolecule(img *image.RGBA, m *mol.Molecule, cfg *Config) {
	black := color.RGBA{0, 0, 0, 255}
	selected := make(map[int]bool, len(cfg.ShownChiralCarbons))
	for _, index := range cfg.ShownChiralCarbons {
		selected[index] = true
	}
	if len(cfg.LabelTop) < m.AtomCount() {
		cfg.LabelTop = make([]float64, m.AtomCount())
		cfg.LabelLeft = make([]float64, m.AtomCount())
		cfg.LabelRight = make([]float64, m.AtomCount())
		cfg.LabelBottom = make([]float64, m.AtomCount())
	}
	for i := 0; i < m.AtomCount(); i++ {
		atom := m.MustAtom(i + 1)
		x := cfg.TransformX(m, atom.X)
		y := cfg.TransformY(m, atom.Y)
		if atom.Element == "C" && atom.Charge == 0 && atom.Unpaired == 0 && atom.ShowFlag&mol.ShowFlagExplicit == 0 {
			cfg.LabelLeft[i], cfg.LabelRight[i], cfg.LabelTop[i], cfg.LabelBottom[i] = 0, 0, 0, 0
			if selected[i+1] {
				r := textWidth("*", cfg.FontSize)/4 + cfg.FontSize/4
				cx, cy := x+2*r, y
				switch atom.SpareSpace {
				case mol.DirectionBottom:
					cx, cy = x, y+2*r
				case mol.DirectionLeft:
					cx, cy = x-2*r, y
				case mol.DirectionTop:
					cx, cy = x, y-2*r
				}
				drawTextCentered(img, "*", cx, cy, cfg.FontSize, black)
			}
			continue
		}
		cfg.LabelLeft[i], cfg.LabelRight[i] = textWidth(atom.Element, cfg.FontSize)/2, textWidth(atom.Element, cfg.FontSize)/2
		cfg.LabelTop[i], cfg.LabelBottom[i] = cfg.FontSize*0.45, cfg.FontSize*0.45
		drawTextCentered(img, atom.Element, x, y, cfg.FontSize, black)
		if selected[i+1] {
			sWidth := textWidth("*", cfg.FontSize)
			drawTextCentered(img, "*", x-cfg.LabelLeft[i]-sWidth/2, y, cfg.FontSize, black)
			cfg.LabelLeft[i] += sWidth
		}
		if atom.Charge != 0 {
			text := "+"
			if atom.Charge > 1 {
				text = fmt.Sprintf("%d+", atom.Charge)
			} else if atom.Charge == -1 {
				text = "-"
			} else if atom.Charge < -1 {
				text = fmt.Sprintf("%d-", -atom.Charge)
			}
			drawTextCentered(img, text, x+cfg.LabelRight[i]+textWidth(text, cfg.FontSize/1.5)/2, y-cfg.FontSize*0.55, cfg.FontSize/1.5, black)
		}
		if atom.HydrogenCount > 0 {
			hx, hy := x+cfg.LabelRight[i]+textWidth("H", cfg.FontSize)/2, y
			switch atom.SpareSpace {
			case mol.DirectionBottom:
				hx, hy = x, y+cfg.FontSize
				cfg.LabelBottom[i] += cfg.FontSize
			case mol.DirectionLeft:
				hx = x - cfg.LabelLeft[i] - textWidth("H", cfg.FontSize)/2
				cfg.LabelLeft[i] += textWidth("H", cfg.FontSize)
			case mol.DirectionTop:
				hx, hy = x, y-cfg.FontSize
				cfg.LabelTop[i] += cfg.FontSize
			default:
				cfg.LabelRight[i] += textWidth("H", cfg.FontSize)
			}
			drawTextCentered(img, "H", hx, hy, cfg.FontSize, black)
			if atom.HydrogenCount > 1 {
				drawTextCentered(img, fmt.Sprintf("%d", atom.HydrogenCount), hx+textWidth("H", cfg.FontSize)*0.55, hy+cfg.FontSize*0.35, cfg.FontSize/2, black)
			}
		}
	}
	stroke := int(math.Max(1, math.Round(cfg.FontSize/12)))
	for i := 1; i <= m.BondCount(); i++ {
		b := m.MustBond(i)
		p1, p2 := m.MustAtom(b.From), m.MustAtom(b.To)
		drawBond(img, cfg, cfg.TransformX(m, p1.X), cfg.TransformY(m, p1.Y), cfg.TransformX(m, p2.X), cfg.TransformY(m, p2.Y), b.Type, b.From-1, b.To-1, stroke, black)
	}
}

func drawBond(img *image.RGBA, cfg *Config, x1, y1, x2, y2 float64, typ, idx1, idx2, stroke int, c color.RGBA) {
	rad := math.Atan2(y2-y1, x2-x1)
	bx1, by1 := calcLinePointConfined(x1, y1, x2, y2, cfg.LabelLeft[idx1], cfg.LabelRight[idx1], cfg.LabelTop[idx1], cfg.LabelBottom[idx1])
	bx2, by2 := calcLinePointConfined(x2, y2, x1, y1, cfg.LabelLeft[idx2], cfg.LabelRight[idx2], cfg.LabelTop[idx2], cfg.LabelBottom[idx2])
	delta := cfg.FontSize / 6
	dx, dy := math.Sin(rad)*delta, math.Cos(rad)*delta
	switch typ {
	case 1:
		drawLine(img, bx1, by1, bx2, by2, stroke, c)
	case 2:
		drawLine(img, bx1+dx/2, by1-dy/2, bx2+dx/2, by2-dy/2, stroke, c)
		drawLine(img, bx1-dx/2, by1+dy/2, bx2-dx/2, by2+dy/2, stroke, c)
	case 3:
		drawLine(img, bx1, by1, bx2, by2, stroke, c)
		drawLine(img, bx1+dx, by1-dy, bx2+dx, by2-dy, stroke, c)
		drawLine(img, bx1-dx, by1+dy, bx2-dx, by2+dy, stroke, c)
	}
}

func calcLinePointConfined(x, y, x2, y2, left, right, top, bottom float64) (float64, float64) {
	w := left
	if x2 > x {
		w = right
	}
	h := bottom
	if y2 < y {
		h = top
	}
	k := math.Atan2(h, w)
	sigx, sigy := math.Copysign(1, x2-x), math.Copysign(1, y2-y)
	absRad := math.Atan2(math.Abs(y2-y), math.Abs(x2-x))
	if absRad > k {
		return x + sigx*h/math.Tan(absRad), y + sigy*h
	}
	return x + sigx*w, y + sigy*w*math.Tan(absRad)
}

func drawTextCentered(img *image.RGBA, text string, cx, cy, size float64, c color.RGBA) {
	drawText(img, text, cx-textWidth(text, size)/2, cy-textHeight(size)/2, size, c)
}

func drawText(img *image.RGBA, text string, x, y, size float64, c color.RGBA) {
	scale := int(math.Max(1, math.Round(size/8)))
	cursor := int(math.Round(x))
	top := int(math.Round(y))
	for _, r := range strings.ToUpper(text) {
		g, ok := glyphs[r]
		if !ok {
			g = glyphs[' ']
		}
		for row, bits := range g {
			for col, bit := range bits {
				if bit == '1' {
					fillRect(img, cursor+col*scale, top+row*scale, scale, scale, c)
				}
			}
		}
		cursor += 6 * scale
	}
}

func textWidth(text string, size float64) float64 {
	scale := math.Max(1, math.Round(size/8))
	return float64(len([]rune(text))) * 6 * scale
}

func textHeight(size float64) float64 {
	scale := math.Max(1, math.Round(size/8))
	return 7 * scale
}

func drawLine(img *image.RGBA, x1, y1, x2, y2 float64, stroke int, c color.RGBA) {
	dx, dy := x2-x1, y2-y1
	steps := int(math.Max(math.Abs(dx), math.Abs(dy)))
	if steps == 0 {
		fillCircle(img, int(math.Round(x1)), int(math.Round(y1)), stroke, c)
		return
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(math.Round(x1 + dx*t))
		y := int(math.Round(y1 + dy*t))
		fillCircle(img, x, y, stroke, c)
	}
}

func fillCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	if r < 1 {
		r = 1
	}
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r {
				setPixel(img, x, y, c)
			}
		}
	}
}

func fillRect(img *image.RGBA, x, y, w, h int, c color.RGBA) {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			setPixel(img, xx, yy, c)
		}
	}
}

func setPixel(img *image.RGBA, x, y int, c color.RGBA) {
	if !(image.Point{X: x, Y: y}.In(img.Bounds())) {
		return
	}
	img.SetRGBA(x, y, c)
}
