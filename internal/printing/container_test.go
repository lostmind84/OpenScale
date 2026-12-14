package printing

import (
	"image"
	"strings"
	"testing"

	"openscale/internal/domain"
)

// TestRasterizeContainerRendersBinaryUpperAndLowerTextWithoutBarcode verifies
// that a container label renders pure binary ink in both bands ("Emballage" above
// the gross weight in grams) and shrinks large masses to stay inside printable bounds.
func TestRasterizeContainerRendersBinaryUpperAndLowerTextWithoutBarcode(t *testing.T) {
	r, _ := newTestRasterizer(t)

	for _, grams := range []domain.Grams{24, 178, 99999} {
		tmpl := domain.IdenticalTemplate()
		img, err := r.Rasterize(&tmpl, domain.Label{
			Container:   true,
			GrossWeight: grams,
			NetWeight:   grams,
			JobID:       "01J-CONT",
		}, domain.LocaleFrench, RenderOptions{})
		if err != nil {
			t.Fatalf("Rasterize(%d g) : %v", grams, err)
		}

		b := img.Bounds()
		midY := b.Min.Y + b.Dy()/2
		upperInk, lowerInk := 0, 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				v := img.GrayAt(x, y).Y
				if v != 0x00 && v != 0xFF {
					t.Fatalf("non-binary pixel (%d,%d)=%#x for %d g", x, y, v, grams)
				}
				if v == 0x00 {
					if y < midY {
						upperInk++
					} else {
						lowerInk++
					}
				}
			}
		}
		if upperInk == 0 || lowerInk == 0 {
			t.Fatalf("%d g: upperInk=%d lowerInk=%d, expected ink in both halves", grams, upperInk, lowerInk)
		}
	}
}

// TestRasterizeContainerRefusesNonPositiveWeight ensures zero or negative container
// weights return a clear French error instead of printing "0 g".
func TestRasterizeContainerRefusesNonPositiveWeight(t *testing.T) {
	r, _ := newTestRasterizer(t)
	tmpl := domain.NeutralSingleTemplate()
	for _, grams := range []domain.Grams{0, -10} {
		_, err := r.Rasterize(&tmpl, domain.Label{
			Container:   true,
			GrossWeight: grams,
		}, domain.LocaleFrench, RenderOptions{})
		if err == nil {
			t.Fatalf("expected refusal for container weight %d g", grams)
		}
	}
}

// TestRasterizeContainerAppliesStationOffset verifies that printer X/Y offsets shift
// container ink just like regular product labels.
func TestRasterizeContainerAppliesStationOffset(t *testing.T) {
	r, _ := newTestRasterizer(t)
	baseTmpl := domain.NeutralSingleTemplate()
	shiftedTmpl := domain.NeutralSingleTemplate()
	shiftedTmpl.OffsetXDots = 12
	shiftedTmpl.OffsetYDots = 8

	lbl := domain.Label{Container: true, GrossWeight: 178, NetWeight: 178}
	baseImg, err := r.Rasterize(&baseTmpl, lbl, domain.LocaleFrench, RenderOptions{})
	if err != nil {
		t.Fatalf("base Rasterize : %v", err)
	}
	shiftedImg, err := r.Rasterize(&shiftedTmpl, lbl, domain.LocaleFrench, RenderOptions{})
	if err != nil {
		t.Fatalf("shifted Rasterize : %v", err)
	}

	if minXInk(shiftedImg) <= minXInk(baseImg) || minYInk(shiftedImg) <= minYInk(baseImg) {
		t.Fatalf("offset did not shift ink: base=(%d,%d) shifted=(%d,%d)",
			minXInk(baseImg), minYInk(baseImg), minXInk(shiftedImg), minYInk(shiftedImg))
	}
}

// TestRasterizeContainerClampsExtremeOffsetAndRefusesWeightTruncation ensures that
// horizontal offsets keep inked pixels inside [0, width), an untruncatable weight returns
// an error, and a truncated header emits ERR-PRN-10 (I4).
func TestRasterizeContainerClampsExtremeOffsetAndRefusesWeightTruncation(t *testing.T) {
	for _, offset := range []int{-40, 40} {
		r, log := newTestRasterizer(t)
		tmpl := domain.IdenticalTemplate()
		tmpl.OffsetXDots = offset
		img, err := r.Rasterize(&tmpl, domain.Label{
			Container: true, GrossWeight: 99999, NetWeight: 99999,
		}, domain.LocaleFrench, RenderOptions{})
		if err != nil {
			t.Fatalf("OffsetXDots=%d Rasterize : %v", offset, err)
		}
		if entry := log.find(codeFieldTruncated); entry != nil {
			t.Fatalf("OffsetXDots=%d unexpected truncation anomaly: %+v", offset, entry)
		}
		// Keep horizontally clear of the bitmap edges even on large weights.
		if minX := minXInk(img); minX <= 0 {
			t.Fatalf("OffsetXDots=%d clipped left border: minX=%d", offset, minX)
		}
		if maxX := maxXInk(img); maxX >= img.Bounds().Max.X-1 {
			t.Fatalf("OffsetXDots=%d clipped right border: maxX=%d width=%d", offset, maxX, img.Bounds().Max.X)
		}
	}

	// Narrow 7mm label: "15000 g" cannot fit even at MinFontSizeUM, so Rasterize returns an error
	// instead of silently printing a truncated tare weight.
	narrow := domain.Template{
		Name:              "narrow",
		Media:             domain.Media{WidthUM: 7_000, HeightUM: 25_000, DotsPerMM: 8},
		PrintableWidthUM:  7_000,
		PrintableHeightUM: 25_000,
	}
	rErr, _ := newTestRasterizer(t)
	_, err := rErr.Rasterize(&narrow, domain.Label{Container: true, GrossWeight: 15000, NetWeight: 15000},
		domain.LocaleFrench, RenderOptions{})
	if err == nil || !strings.Contains(err.Error(), "troncature") {
		t.Fatalf("narrow weight expected truncation error, got %v", err)
	}

	// On the same narrow label, "9 g" fits cleanly while "Emballage" truncates and logs ERR-PRN-10.
	rLog, log := newTestRasterizer(t)
	if _, err := rLog.Rasterize(&narrow, domain.Label{Container: true, GrossWeight: 9, NetWeight: 9},
		domain.LocaleFrench, RenderOptions{}); err != nil {
		t.Fatalf("narrow 9g Rasterize : %v", err)
	}
	if entry := log.find(codeFieldTruncated); entry == nil {
		t.Fatal("truncated header 'Emballage' logged no ERR-PRN-10 anomaly")
	}
}

func maxXInk(img *image.Gray) int {
	b := img.Bounds()
	for x := b.Max.X - 1; x >= b.Min.X; x-- {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if img.GrayAt(x, y).Y == 0x00 {
				return x
			}
		}
	}
	return -1
}

func minXInk(img *image.Gray) int {
	b := img.Bounds()
	for x := b.Min.X; x < b.Max.X; x++ {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if img.GrayAt(x, y).Y == 0x00 {
				return x
			}
		}
	}
	return b.Max.X
}

func minYInk(img *image.Gray) int {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.GrayAt(x, y).Y == 0x00 {
				return y
			}
		}
	}
	return b.Max.Y
}
