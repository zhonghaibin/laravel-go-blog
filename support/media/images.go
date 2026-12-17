package media

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"app/lang"
)

const MaxImageBytes = 5 << 20
const MaxPixels = 24_000_000

type Image struct {
	Data                []byte
	Width, Height       int
	Extension, MimeType string
}

func ReadImage(reader io.Reader) (Image, error) {
	data, err := io.ReadAll(io.LimitReader(reader, MaxImageBytes+1))
	if err != nil {
		return Image{}, err
	}
	if len(data) == 0 || len(data) > MaxImageBytes {
		return Image{}, fmt.Errorf("%s", lang.Text("albums.image_size"))
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > 10000 || config.Height > 10000 || int64(config.Width)*int64(config.Height) > MaxPixels {
		return Image{}, fmt.Errorf("%s", lang.Text("albums.image_invalid"))
	}
	result := Image{Data: data, Width: config.Width, Height: config.Height}
	switch format {
	case "jpeg":
		result.Extension, result.MimeType = "jpg", "image/jpeg"
	case "png":
		result.Extension, result.MimeType = "png", "image/png"
	case "gif":
		result.Extension, result.MimeType = "gif", "image/gif"
	default:
		return Image{}, fmt.Errorf("%s", lang.Text("albums.image_invalid"))
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		return Image{}, fmt.Errorf("%s", lang.Text("albums.image_invalid"))
	}
	return result, nil
}
