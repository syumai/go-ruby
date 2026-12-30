package internal

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"
)

func TestVariants(t *testing.T) {
	var src bytes.Buffer
	if err := png.Encode(&src, image.NewRGBA(image.Rect(0, 0, 4, 2))); err != nil {
		t.Fatal(err)
	}
	q := serviceRequest{Width: 8, Height: 8, Payload: base64.StdEncoding.EncodeToString(src.Bytes())}
	for _, format := range []string{"png", "jpeg"} {
		q.Format = format
		for mode, want := range map[string]image.Point{
			"resize_to_fit": {8, 4}, "resize_to_limit": {4, 2}, "resize_to_fill": {8, 8}, "resize_and_pad": {8, 8},
		} {
			q.Mode = mode
			got := variant(q)
			data, err := base64.StdEncoding.DecodeString(got["data"].(string))
			if err != nil {
				t.Fatal(err)
			}
			im, codec, err := image.Decode(bytes.NewReader(data))
			if err != nil || codec != format || im.Bounds().Size() != want {
				t.Fatalf("%s %s: %v", format, mode, err)
			}
		}
	}
	q.Width = 100000
	if variant(q)["error"] == nil {
		t.Fatal("accepted oversized output")
	}
	q.Width = 2
	q.Payload = "AAA="
	if variant(q)["error"] == nil {
		t.Fatal("accepted malformed image")
	}
}
