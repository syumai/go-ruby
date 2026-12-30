package internal

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"math"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxVariantBytes = 8 << 20

func validDimensions(w, h int) bool {
	return w > 0 && h > 0 && w <= 8192 && h <= 8192 && int64(w)*int64(h) <= 16<<20
}

func variant(q serviceRequest) response {
	bad := response{"error": "invalid or unsupported image transformation"}
	if !validDimensions(q.Width, q.Height) || len(q.Payload) > base64.StdEncoding.EncodedLen(maxVariantBytes) {
		return bad
	}
	data, err := base64.StdEncoding.DecodeString(q.Payload)
	if err != nil || len(data) > maxVariantBytes {
		return bad
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !validDimensions(cfg.Width, cfg.Height) {
		return bad
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return bad
	}
	w, h := q.Width, q.Height
	ratio := math.Min(float64(w)/float64(cfg.Width), float64(h)/float64(cfg.Height))
	switch q.Mode {
	case "resize_to_limit":
		ratio = math.Min(ratio, 1)
	case "resize_to_fit", "resize_and_pad":
	case "resize_to_fill":
		ratio = math.Max(float64(w)/float64(cfg.Width), float64(h)/float64(cfg.Height))
	default:
		return bad
	}
	sw, sh := max(1, int(math.Round(float64(cfg.Width)*ratio))), max(1, int(math.Round(float64(cfg.Height)*ratio)))
	if q.Mode != "resize_to_fill" && q.Mode != "resize_and_pad" {
		w, h = sw, sh
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if q.Format == "jpg" || q.Format == "jpeg" {
		draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	}
	target := image.Rect(0, 0, sw, sh).Add(image.Pt((w-sw)/2, (h-sh)/2))
	draw.ApproxBiLinear.Scale(dst, target, src, src.Bounds(), draw.Over, nil)
	var out bytes.Buffer
	switch q.Format {
	case "png":
		err = png.Encode(&out, dst)
	case "jpg", "jpeg":
		err = jpeg.Encode(&out, dst, &jpeg.Options{Quality: 85})
	default:
		return bad
	}
	if err != nil || out.Len() > maxVariantBytes {
		return bad
	}
	return response{"data": base64.StdEncoding.EncodeToString(out.Bytes())}
}
