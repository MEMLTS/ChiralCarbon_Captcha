package render

import (
	"image"
	"image/color"
	"testing"

	"chiralcarboncaptcha/internal/mol"
)

func TestCalculateRenderRectShrinksOverlappingElementLabels(t *testing.T) {
	molecule := mol.New(1, []mol.Atom{
		{Element: "O", X: 0, Y: 0},
		{Element: "N", X: 0.2, Y: 0},
		{Element: "C", X: 10, Y: 10},
	}, []mol.Bond{
		{From: 1, To: 2, Type: 1},
		{From: 2, To: 3, Type: 1},
	}, "")
	molecule.InitOnce()

	scale := 720.0 / molecule.RangeX()
	initialFontSize := molecule.AverageBondLength() / 1.8 * scale
	initialFontSize = minFloat(initialFontSize, 720.0/16.0)
	initialCfg := Config{
		Width:       int(molecule.RangeX()*scale) + 2*int(initialFontSize),
		Height:      int(molecule.RangeY()*scale) + 2*int(initialFontSize),
		FontSize:    initialFontSize,
		ScaleFactor: scale,
	}
	if !hasLabelOverlap(labelBoxes(molecule, initialCfg), 2) {
		t.Fatal("test molecule should overlap before font-size fitting")
	}

	cfg, err := CalculateRenderRect(molecule, 720)
	if err != nil {
		t.Fatal(err)
	}
	if hasLabelOverlap(labelBoxes(molecule, cfg), 2) {
		t.Fatalf("element labels still overlap after fitting; fontSize=%f", cfg.FontSize)
	}
}

func TestDrawLineTreatsStrokeAsRenderedWidth(t *testing.T) {
	img := newTestImage(90, 30)

	drawLine(img, 10, 15, 80, 15, 3, color.RGBA{0, 0, 0, 255})

	span := blackVerticalSpan(img, 45)
	if span > 3 {
		t.Fatalf("vertical stroke span = %d, want <= 3", span)
	}
}

func TestDoubleBondKeepsVisibleGap(t *testing.T) {
	img := newTestImage(130, 80)
	cfg := Config{
		FontSize:    36,
		LabelLeft:   make([]float64, 2),
		LabelRight:  make([]float64, 2),
		LabelTop:    make([]float64, 2),
		LabelBottom: make([]float64, 2),
	}

	drawBond(img, &cfg, 20, 40, 110, 40, 2, 0, 1, 3, color.RGBA{0, 0, 0, 255})

	blackRows := blackRowsAt(img, 65)
	if len(blackRows) < 2 {
		t.Fatalf("black row groups = %v, want two bond lines", blackRows)
	}
	if !hasGapBetween(blackRows) {
		t.Fatalf("black rows = %v, want a visible gap between double-bond lines", blackRows)
	}
}

func newTestImage(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fillRect(img, 0, 0, width, height, color.RGBA{255, 255, 255, 255})
	return img
}

func blackVerticalSpan(img *image.RGBA, x int) int {
	rows := blackRowsAt(img, x)
	if len(rows) == 0 {
		return 0
	}
	return rows[len(rows)-1] - rows[0] + 1
}

func blackRowsAt(img *image.RGBA, x int) []int {
	rows := []int{}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		if img.RGBAAt(x, y) == (color.RGBA{0, 0, 0, 255}) {
			rows = append(rows, y)
		}
	}
	return rows
}

func hasGapBetween(rows []int) bool {
	for i := 1; i < len(rows); i++ {
		if rows[i]-rows[i-1] > 1 {
			return true
		}
	}
	return false
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
