package infrastructure

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"testing"

	"basekarya-backend/pkg/apperror"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/tiff"
)

func encodedImage(t *testing.T, width, height int, encode func(io.Writer, image.Image) error) io.Reader {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{R: 200, G: 40, B: 40, A: 255}), image.Point{}, draw.Src)
	var buf bytes.Buffer
	require.NoError(t, encode(&buf, img))
	return &buf
}

func encodeJPEG(w io.Writer, img image.Image) error { return jpeg.Encode(w, img, nil) }

func TestCompressImage(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		encode        func(io.Writer, image.Image) error
		wantHeight    int
	}{
		{"large PNG", 1600, 1000, png.Encode, 500},
		{"large JPEG", 1000, 1500, encodeJPEG, 1200},
		{"small image", 400, 100, encodeJPEG, 200},
		{"very wide image", 2000, 1, png.Encode, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf, err := compressImage(encodedImage(t, tt.width, tt.height, tt.encode))

			require.NoError(t, err)
			img, err := jpeg.Decode(buf)
			require.NoError(t, err)
			assert.Equal(t, image.Rect(0, 0, 800, tt.wantHeight), img.Bounds())
			r, g, b, _ := img.At(400, 0).RGBA()
			assert.InDelta(t, 200, r>>8, 6)
			assert.InDelta(t, 40, g>>8, 6)
			assert.InDelta(t, 40, b>>8, 6)
		})
	}
}

// Uploads are declared as JPEG or PNG by the client, so the content decides.
func TestCompressImage_RefusesOtherFormats(t *testing.T) {
	formats := map[string]io.Reader{
		"TIFF":  encodedImage(t, 10, 10, func(w io.Writer, img image.Image) error { return tiff.Encode(w, img, nil) }),
		"GIF":   encodedImage(t, 10, 10, func(w io.Writer, img image.Image) error { return gif.Encode(w, img, nil) }),
		"text":  bytes.NewBufferString("not an image"),
		"empty": bytes.NewBuffer(nil),
	}
	for name, r := range formats {
		t.Run(name, func(t *testing.T) {
			_, err := compressImage(r)

			assert.EqualError(t, err, "Format gambar harus JPG atau PNG")
		})
	}
}

func TestCompressImage_CorruptImage(t *testing.T) {
	whole, err := io.ReadAll(encodedImage(t, 100, 100, png.Encode))
	require.NoError(t, err)

	_, err = compressImage(bytes.NewReader(whole[:len(whole)/2]))

	require.NotNil(t, apperror.From(err))
	assert.EqualError(t, err, "Gambar rusak atau tidak bisa dibaca")
}
