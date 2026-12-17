package media

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestReadImageValidatesActualBytesAndDimensions(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 3, 2))
	source.Set(0, 0, color.RGBA{R: 255, A: 255})
	for _, format := range []string{"png", "jpeg", "gif"} {
		t.Run(format, func(t *testing.T) {
			var data bytes.Buffer
			var err error
			switch format {
			case "png":
				err = png.Encode(&data, source)
			case "jpeg":
				err = jpeg.Encode(&data, source, nil)
			case "gif":
				err = gif.Encode(&data, source, nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			result, err := ReadImage(bytes.NewReader(data.Bytes()))
			if err != nil || result.Width != 3 || result.Height != 2 || result.MimeType != "image/"+format || !bytes.Equal(result.Data, data.Bytes()) {
				t.Fatal(result, err)
			}
		})
	}
	invalid := [][]byte{nil, []byte("<svg onload='alert(1)'></svg>"), []byte("not an image"), bytes.Repeat([]byte{0}, MaxImageBytes+1)}
	var valid bytes.Buffer
	if err := png.Encode(&valid, source); err != nil {
		t.Fatal(err)
	}
	invalid = append(invalid, valid.Bytes()[:35])
	oversized := bytes.Clone(valid.Bytes())
	binary.BigEndian.PutUint32(oversized[16:20], 20000)
	invalid = append(invalid, oversized)
	for i, contents := range invalid {
		if _, err := ReadImage(bytes.NewReader(contents)); err == nil {
			t.Fatalf("accepted invalid input %d", i)
		}
	}
}
