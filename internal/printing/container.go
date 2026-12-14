package printing

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/math/fixed"

	"openscale/internal/domain"
)

// rasterizeContainer draws a barcode-free empty-container tare label showing only
// "Emballage" and the gross weight in whole grams (issue #88, ADR-067).
func (r *Rasterizer) rasterizeContainer(g *domain.Template, label domain.Label, width, height int) (*image.Gray, error) {
	if label.GrossWeight <= 0 {
		return nil, fmt.Errorf("printing: Rasterize: poids de contenant invalide (%d g)", label.GrossWeight)
	}

	r.fonts.drawing.Lock()
	defer r.fonts.drawing.Unlock()

	img := image.NewGray(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.Gray{Y: 0xFF}), image.Point{}, draw.Src)

	printW, printH := containerPrintableUM(g)
	printWDots := roundDots(g.Media, printW)
	marginDots := roundDots(g.Media, min(domain.Micrometers(1_500), printW/10))
	left := max(0, marginDots+g.OffsetXDots)
	right := min(width, printWDots-marginDots+g.OffsetXDots)
	if right <= left {
		return nil, fmt.Errorf("printing: Rasterize: largeur imprimable insuffisante pour l'étiquette contenant (%d dots)", right-left)
	}
	maxWidth := fixed.I(right - left)
	desiredCenter := fixed.I(printWDots/2 + g.OffsetXDots)

	headerNominal, headerFloor := min(printH*22/100, domain.Micrometers(5_500)), domain.Micrometers(domain.MinFontSizeUM)
	if err := r.drawCenteredContainerLine(img, g, "container_header", "Emballage", false, false,
		headerNominal, headerFloor, roundDots(g.Media, printH*34/100)+g.OffsetYDots, left, right, desiredCenter, maxWidth); err != nil {
		return nil, err
	}

	weightNominal, weightFloor := min(printH*42/100, domain.Micrometers(10_500)), domain.Micrometers(domain.MinFontSizeUM)
	weightText := fmt.Sprintf("%d g", label.GrossWeight)
	if err := r.drawCenteredContainerLine(img, g, "container_weight", weightText, true, true,
		weightNominal, weightFloor, roundDots(g.Media, printH*80/100)+g.OffsetYDots, left, right, desiredCenter, maxWidth); err != nil {
		return nil, err
	}

	applyThreshold(img, img.Bounds(), textThreshold(g))
	return img, nil
}

// containerPrintableUM resolves the printable bounds in micrometres, falling back
// to the full media dimensions when Printable* fields are unset.
func containerPrintableUM(g *domain.Template) (domain.Micrometers, domain.Micrometers) {
	w, h := g.PrintableWidthUM, g.PrintableHeightUM
	if w <= 0 {
		w = g.Media.WidthUM
	}
	if h <= 0 {
		h = g.Media.HeightUM
	}
	return w, h
}

// drawCenteredContainerLine fits text within maxWidth and draws it horizontally centered,
// clamping penX inside [left, right] and refusing or logging truncation cleanly.
func (r *Rasterizer) drawCenteredContainerLine(dst *image.Gray, g *domain.Template, fieldLabel, text string,
	bold, failOnTruncate bool, nominal, floor domain.Micrometers, baseline, left, right int,
	desiredCenter, maxWidth fixed.Int26_6) error {
	if maxWidth <= 0 {
		maxWidth = fixed.I(1)
	}
	if nominal < floor {
		floor = nominal
	}
	elem := domain.Element{
		Font:          string(Carlito),
		Bold:          bold,
		FontSizeUM:    nominal,
		MinFontSizeUM: floor,
	}
	p, err := r.place(g, elem, text, maxWidth)
	if err != nil {
		return err
	}
	if p.truncated {
		if failOnTruncate {
			return fmt.Errorf("printing: Rasterize: le poids de contenant %q ne tient pas dans %d dots sans troncature",
				text, right-left)
		}
		r.anomaly(codeFieldTruncated,
			fmt.Sprintf("le champ %q ne tient pas dans sa boîte, il a été tronqué", fieldLabel),
			fmt.Sprintf("« %s » réduit de %d à %d µm puis coupé à « %s » pour %d dots",
				text, elem.FontSizeUM, p.sizeUM, p.text, right-left))
	}
	if len(p.missing) > 0 {
		r.anomaly(codeGlyphMissing,
			fmt.Sprintf("des caractères du champ %q ne sont dans aucune police embarquée", fieldLabel),
			fmt.Sprintf("« %s » : %s", text, describeRunes(p.missing)))
	}
	penX := desiredCenter - p.width/2
	leftFixed := fixed.I(left)
	maxPenX := fixed.I(right) - p.width
	if penX > maxPenX {
		penX = maxPenX
	}
	if penX < leftFixed {
		penX = leftFixed
	}
	drawRuns(dst, p.runs, penX, baseline)
	return nil
}
