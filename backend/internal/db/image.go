package db

import (
	"bytes"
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

// ProfileMaxSide is the longest edge kept for profile photos.
const ProfileMaxSide = 512

// ProfileJPEGQuality balances clarity vs file size for avatars.
const ProfileJPEGQuality = 82

// ConvertResult describes the on-disk conversion outcome.
type ConvertResult struct {
	Width         int
	Height        int
	OriginalBytes int
	StoredBytes   int
	Path          string
}

// ResizeAndSave decodes src, scales longest side to ProfileMaxSide, writes JPEG to dst.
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
	_, err = writeResizedJPEG(img, dstPath, 0)
	return err
}

// ConvertBytesAndSave decodes raw upload bytes, resizes, and writes a JPEG.
// originalBytes should be the raw upload size (for reporting).
func ConvertBytesAndSave(data []byte, dstPath string) (*ConvertResult, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unsupported or corrupt image (use JPEG, PNG, WebP, or GIF): %w", err)
	}
	res, err := writeResizedJPEG(img, dstPath, len(data))
	if err != nil {
		return nil, err
	}
	return res, nil
}

// ResizeBytesAndSave is kept for seed helpers; prefers ConvertBytesAndSave for uploads.
func ResizeBytesAndSave(data []byte, dstPath string) error {
	_, err := ConvertBytesAndSave(data, dstPath)
	return err
}

func writeResizedJPEG(img image.Image, dstPath string, originalBytes int) (*ConvertResult, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid image size")
	}

	nw, nh := scaleToMax(w, h, ProfileMaxSide)
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)

	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return nil, err
	}
	out, err := os.Create(dstPath)
	if err != nil {
		return nil, err
	}
	defer out.Close()
	if err := jpeg.Encode(out, dst, &jpeg.Options{Quality: ProfileJPEGQuality}); err != nil {
		return nil, err
	}
	info, err := out.Stat()
	if err != nil {
		return nil, err
	}
	stored := int(info.Size())
	return &ConvertResult{
		Width:         nw,
		Height:        nh,
		OriginalBytes: originalBytes,
		StoredBytes:   stored,
		Path:          dstPath,
	}, nil
}

func scaleToMax(w, h, maxSide int) (int, int) {
	if w <= maxSide && h <= maxSide {
		return w, h
	}
	if w >= h {
		return maxSide, max(1, h*maxSide/w)
	}
	return max(1, w*maxSide/h), maxSide
}
