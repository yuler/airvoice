//go:build ignore

// gen_bundle packs plugins/omarchy/ and a 256x256 PNG app icon into bundle.zip
// so Linux CLI builds embed a single deterministic archive without duplicating
// source files in git.
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type entry struct {
	zipPath string
	data    []byte
	mode    fs.FileMode
}

func main() {
	repoRoot := filepath.Join("..", "..")
	pluginSrc := filepath.Join(repoRoot, "plugins", "omarchy")
	iconSrc := filepath.Join(repoRoot, "desktop", "resources", "icon.png")

	var entries []entry
	err := filepath.WalkDir(pluginSrc, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(pluginSrc, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Python bytecode caches are local artifacts, never plugin content.
			if d.Name() == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(rel, ".pyc") {
			return nil
		}
		if rel == "README.md" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if strings.HasSuffix(rel, ".py") || strings.HasSuffix(rel, ".sh") {
			mode = 0o755
		}
		entries = append(entries, entry{
			zipPath: "plugin/" + filepath.ToSlash(rel),
			data:    data,
			mode:    mode,
		})
		return nil
	})
	if err != nil {
		fatalf("walk %s: %v", pluginSrc, err)
	}

	iconPNG, err := buildIcon256(iconSrc)
	if err != nil {
		fatalf("build icon %s: %v", iconSrc, err)
	}
	entries = append(entries, entry{
		zipPath: "airvoice.png",
		data:    iconPNG,
		mode:    0o644,
	})

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].zipPath < entries[j].zipPath
	})

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fixedTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	for _, e := range entries {
		hdr := &zip.FileHeader{
			Name:     e.zipPath,
			Method:   zip.Deflate,
			Modified: fixedTime,
		}
		hdr.SetMode(e.mode)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			fatalf("create zip header %s: %v", e.zipPath, err)
		}
		if _, err := w.Write(e.data); err != nil {
			fatalf("write zip entry %s: %v", e.zipPath, err)
		}
	}
	if err := zw.Close(); err != nil {
		fatalf("close zip: %v", err)
	}

	tmp := "bundle.zip.tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		fatalf("write %s: %v", tmp, err)
	}
	if err := os.Rename(tmp, "bundle.zip"); err != nil {
		_ = os.Remove(tmp)
		fatalf("rename %s -> bundle.zip: %v", tmp, err)
	}
}

func buildIcon256(srcPath string) ([]byte, error) {
	f, err := os.Open(srcPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	src, err := png.Decode(f)
	if err != nil {
		return nil, err
	}

	const size = 256
	b := src.Bounds()
	if b.Dx() == size && b.Dy() == size {
		return os.ReadFile(srcPath)
	}

	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	srcW, srcH := b.Dx(), b.Dy()
	for y := 0; y < size; y++ {
		y0 := b.Min.Y + y*srcH/size
		y1 := b.Min.Y + (y+1)*srcH/size
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < size; x++ {
			x0 := b.Min.X + x*srcW/size
			x1 := b.Min.X + (x+1)*srcW/size
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var rSum, gSum, bSum, aSum, count uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					c := color.NRGBAModel.Convert(src.At(sx, sy)).(color.NRGBA)
					rSum += uint64(c.R)
					gSum += uint64(c.G)
					bSum += uint64(c.B)
					aSum += uint64(c.A)
					count++
				}
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(rSum / count),
				G: uint8(gSum / count),
				B: uint8(bSum / count),
				A: uint8(aSum / count),
			})
		}
	}

	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gen_bundle: "+format+"\n", args...)
	os.Exit(1)
}
