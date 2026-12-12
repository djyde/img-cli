package protocols

import (
	"bytes"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"strings"

	"github.com/djyde/img-cli/internal/gen"
)

// Check local PNG and JPEG headers without fetching URLs or decoding large
// upscaling inputs. Gemini checks the dimensions of other supported formats.
func geminiDimensions(m *gen.Media) (image.Point, error) {
	switch m.MIME() {
	case "image/webp", "image/heic", "image/heif":
		return image.Point{}, nil
	case "image/png", "image/jpeg":
	default:
		return image.Point{}, gen.Usagef("expected a PNG, JPEG, WebP, HEIC, or HEIF image, got %s", m.MIME())
	}
	if !m.Local() {
		return image.Point{}, nil
	}
	b, err := m.Bytes()
	if err != nil {
		return image.Point{}, err
	}
	c, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || "image/"+format != m.MIME() {
		return image.Point{}, gen.Usagef("%s is not a valid %s image", m.Name(), m.MIME())
	}
	if max(c.Width, c.Height) > 8*min(c.Width, c.Height) {
		return image.Point{}, gen.Usagef("%s: aspect ratio must be between 1:8 and 8:1", m.Name())
	}
	return image.Pt(c.Width, c.Height), nil
}

func checkGeminiUpscale(m *gen.Media, size string) error {
	p, err := geminiDimensions(m)
	if err != nil || p == (image.Point{}) {
		return err
	}
	if min(p.X, p.Y) < 16 || max(p.X, p.Y) > 16384 || p.X*p.Y > 8192*8192 {
		return gen.Usagef("%s: upscale needs sides of 16 to 16384 pixels and at most 8192×8192 pixels in total", m.Name())
	}
	// The 8K upsampler needs more than 2048 patches or a 4096px long side.
	patches := ((p.X + 31) / 32) * ((p.Y + 31) / 32)
	if strings.EqualFold(size, "8K") && patches <= 2048 && max(p.X, p.Y) < 4096 {
		return gen.Usagef("%s is too small for 8K; upscale to 2K first", m.Name())
	}
	return nil
}

func checkGeminiMask(in *gen.Input) error {
	if in.Format != "" {
		return gen.Usagef("--mask cannot be combined with --format svg")
	}
	if in.Aspect != "" || in.Size == "4K" || in.Size == "8K" {
		return gen.Usagef("--mask keeps the original dimensions; omit --aspect and use at most --size 2K")
	}
	if in.Mask.MIME() != "image/png" {
		return gen.Usagef("--mask requires a PNG image")
	}
	base, err := checkMaskedImage(in.Refs[0], false)
	if err != nil {
		return err
	}
	mask, err := checkMaskedImage(in.Mask, true)
	if err != nil || base == (image.Point{}) || mask == (image.Point{}) {
		return err
	}
	// For a rotated camera JPEG, Gemini compares the EXIF-oriented size.
	rotated := in.Refs[0].MIME() == "image/jpeg" && base == image.Pt(mask.Y, mask.X)
	if base != mask && !rotated {
		return gen.Usagef("--mask is %dx%d; it must match the first --ref (%dx%d)", mask.X, mask.Y, base.X, base.Y)
	}
	return nil
}

func checkMaskedImage(m *gen.Media, mask bool) (image.Point, error) {
	p, err := geminiDimensions(m)
	if err != nil || p == (image.Point{}) {
		return p, err
	}
	pixels := int64(p.X) * int64(p.Y)
	if pixels < 512*512 || pixels > 2048*2048 {
		return p, gen.Usagef("%s: masked edits require between 512×512 and 2048×2048 pixels in total", m.Name())
	}
	if m.MIME() != "image/png" {
		return p, nil
	}
	b, err := m.Bytes()
	if err != nil {
		return p, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return p, gen.Usagef("%s: %v", m.Name(), err)
	}
	if o, ok := img.(interface{ Opaque() bool }); ok && !o.Opaque() {
		return p, gen.Usagef("%s: masked edits require an opaque base and a black-and-white mask without transparency", m.Name())
	}
	if !mask {
		return p, nil
	}
	for y := range p.Y {
		for x := range p.X {
			if color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y > 127 {
				return p, nil
			}
		}
	}
	return p, gen.Usagef("--mask needs at least one white pixel to edit")
}
