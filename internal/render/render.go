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
	fontSize = fitFontSize(m, scale, rx, ry, fontSize)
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

type labelBox struct {
	atomIndex int
	left      float64
	top       float64
	right     float64
	bottom    float64
}

func fitFontSize(m *mol.Molecule, scale, rx, ry, fontSize float64) float64 {
	for i := 0; i < 20; i++ {
		cfg := Config{
			Width:       int(rx*scale) + 2*int(fontSize),
			Height:      int(ry*scale) + 2*int(fontSize),
			FontSize:    fontSize,
			ScaleFactor: scale,
		}
		if !hasLabelOverlap(labelBoxes(m, cfg), 2) {
			return fontSize
		}
		fontSize *= 0.9
	}
	return fontSize
}

func hasLabelOverlap(boxes []labelBox, padding float64) bool {
	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			if boxes[i].atomIndex == boxes[j].atomIndex {
				continue
			}
			if boxes[i].left-padding < boxes[j].right &&
				boxes[i].right+padding > boxes[j].left &&
				boxes[i].top-padding < boxes[j].bottom &&
				boxes[i].bottom+padding > boxes[j].top {
				return true
			}
		}
	}
	return false
}

func labelBoxes(m *mol.Molecule, cfg Config) []labelBox {
	boxes := make([]labelBox, 0, m.AtomCount())
	for i := 0; i < m.AtomCount(); i++ {
		atom := m.MustAtom(i + 1)
		if atom.Element == "C" && atom.Charge == 0 && atom.Unpaired == 0 && atom.ShowFlag&mol.ShowFlagExplicit == 0 {
			continue
		}
		x := cfg.TransformX(m, atom.X)
		y := cfg.TransformY(m, atom.Y)
		boxes = append(boxes, centeredLabelBox(i, x, y, textWidth(atom.Element, cfg.FontSize), textHeight(cfg.FontSize)))
	}
	return boxes
}

func centeredLabelBox(atomIndex int, cx, cy, width, height float64) labelBox {
	return labelBox{
		atomIndex: atomIndex,
		left:      cx - width/2,
		top:       cy - height/2,
		right:     cx + width/2,
		bottom:    cy + height/2,
	}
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
	lineWidth := int(math.Max(1, math.Round(cfg.FontSize/12)))
	for i := 1; i <= m.BondCount(); i++ {
		b := m.MustBond(i)
		p1, p2 := m.MustAtom(b.From), m.MustAtom(b.To)
		drawBond(img, cfg, cfg.TransformX(m, p1.X), cfg.TransformY(m, p1.Y), cfg.TransformX(m, p2.X), cfg.TransformY(m, p2.Y), b.Type, b.From-1, b.To-1, lineWidth, black)
	}
}

func drawBond(img *image.RGBA, cfg *Config, x1, y1, x2, y2 float64, typ, idx1, idx2, lineWidth int, c color.RGBA) {
	rad := math.Atan2(y2-y1, x2-x1)
	bx1, by1 := calcLinePointConfined(x1, y1, x2, y2, cfg.LabelLeft[idx1], cfg.LabelRight[idx1], cfg.LabelTop[idx1], cfg.LabelBottom[idx1])
	bx2, by2 := calcLinePointConfined(x2, y2, x1, y1, cfg.LabelLeft[idx2], cfg.LabelRight[idx2], cfg.LabelTop[idx2], cfg.LabelBottom[idx2])
	delta := math.Max(cfg.FontSize/6, float64(lineWidth*2+2))
	dx, dy := math.Sin(rad)*delta, math.Cos(rad)*delta
	switch typ {
	case 1:
		drawLine(img, bx1, by1, bx2, by2, lineWidth, c)
	case 2:
		drawLine(img, bx1+dx/2, by1-dy/2, bx2+dx/2, by2-dy/2, lineWidth, c)
		drawLine(img, bx1-dx/2, by1+dy/2, bx2-dx/2, by2+dy/2, lineWidth, c)
	case 3:
		drawLine(img, bx1, by1, bx2, by2, lineWidth, c)
		drawLine(img, bx1+dx, by1-dy, bx2+dx, by2-dy, lineWidth, c)
		drawLine(img, bx1-dx, by1+dy, bx2-dx, by2+dy, lineWidth, c)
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

func drawLine(img *image.RGBA, x1, y1, x2, y2 float64, lineWidth int, c color.RGBA) {
	if lineWidth < 1 {
		lineWidth = 1
	}
	dx, dy := x2-x1, y2-y1
	half := float64(lineWidth) / 2
	minX := int(math.Floor(math.Min(x1, x2) - half))
	maxX := int(math.Ceil(math.Max(x1, x2) + half))
	minY := int(math.Floor(math.Min(y1, y2) - half))
	maxY := int(math.Ceil(math.Max(y1, y2) + half))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if distanceToSegment(float64(x), float64(y), x1, y1, x2, y2, dx, dy) <= half {
				setPixel(img, x, y, c)
			}
		}
	}
}

func distanceToSegment(px, py, x1, y1, x2, y2, dx, dy float64) float64 {
	lengthSq := dx*dx + dy*dy
	if lengthSq == 0 {
		return math.Hypot(px-x1, py-y1)
	}
	t := ((px-x1)*dx + (py-y1)*dy) / lengthSq
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(x1+t*dx), py-(y1+t*dy))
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
