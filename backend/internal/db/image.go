package db

import (
	"fmt"
	"image"
	"image/jpeg"
	_ "image/gif"
	_ "image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const maxSide = 512

// ResizeAndSave decodes src, scales longest side to maxSide, writes JPEG to dst.
func ResizeAndSave(srcPath, dstPath string) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return fmt.Errorf("decode image: %w", err)
	}
	return writeResizedJPEG(img, dstPath)
}

// ResizeBytesAndSave decodes raw upload bytes and writes resized JPEG.
func ResizeBytesAndSave(data []byte, dstPath string) error {
	tmp, err := os.CreateTemp("", "upload-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	return ResizeAndSave(tmpName, dstPath)
}

func writeResizedJPEG(img image.Image, dstPath string) error {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid image size")
	}
	nw, nh := w, h
	if w >= h && w > maxSide {
		nw = maxSide
		nh = h * maxSide / w
	} else if h > w && h > maxSide {
		nh = maxSide
		nw = w * maxSide / h
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer out.Close()
	return jpeg.Encode(out, dst, &jpeg.Options{Quality: 80})
}
