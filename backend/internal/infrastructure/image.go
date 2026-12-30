package infrastructure

import (
	"bufio"
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"

	"golang.org/x/image/draw"

	"basekarya-backend/pkg/apperror"
)

const (
	uploadedImageWidth   = 800
	uploadedImageQuality = 75
)

// compressImage scales a JPEG or PNG to the upload width and returns it as JPEG.
func compressImage(r io.Reader) (*bytes.Buffer, error) {
	src, err := decodeImage(r)
	if err != nil {
		return nil, err
	}

	size := src.Bounds().Size()
	if size.X == 0 || size.Y == 0 {
		return nil, apperror.BadRequest("Gambar kosong")
	}
	height := max(1, int(math.Round(float64(uploadedImageWidth)*float64(size.Y)/float64(size.X))))
	dst := image.NewRGBA(image.Rect(0, 0, uploadedImageWidth, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: uploadedImageQuality}); err != nil {
		return nil, err
	}
	return &buf, nil
}

// decodeImage picks the decoder itself. image.Decode would accept every format that any
// package in the program registers.
func decodeImage(r io.Reader) (image.Image, error) {
	const sniffLen = 512
	buffered := bufio.NewReaderSize(r, sniffLen)
	header, err := buffered.Peek(sniffLen)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	switch format := http.DetectContentType(header); format {
	case "image/jpeg":
		return readImage(jpeg.Decode(buffered))
	case "image/png":
		return readImage(png.Decode(buffered))
	default:
		return nil, apperror.BadRequest("Format gambar harus JPG atau PNG")
	}
}

func readImage(img image.Image, err error) (image.Image, error) {
	if err != nil {
		return nil, apperror.BadRequest("Gambar rusak atau tidak bisa dibaca")
	}
	return img, nil
}
