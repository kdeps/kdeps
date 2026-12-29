// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/picture"
)

// noise is a picture that does not get small as a JPEG, like a photo.
func noise(wide, high int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, wide, high))
	seed := uint32(1)
	for i := range img.Pix {
		seed = seed*1664525 + 1013904223
		img.Pix[i] = uint8(seed >> 24)
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	return img
}

func savePicture(t *testing.T, path string, img image.Image) {
	t.Helper()
	var out bytes.Buffer
	switch picture.FormatOf(path) {
	case picture.PNG:
		require.NoError(t, png.Encode(&out, img))
	default:
		require.NoError(t, jpeg.Encode(&out, img, &jpeg.Options{Quality: 95}))
	}
	require.NoError(t, os.WriteFile(path, out.Bytes(), 0o600))
}

func pictureCall(
	t *testing.T, tool func(ctx context.Context, args map[string]any) (string, error), args map[string]any,
) map[string]any {
	t.Helper()
	out, err := tool(t.Context(), args)
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	return got
}

func TestImageRead(t *testing.T) {
	folder := t.TempDir()
	plain := filepath.Join(folder, "plain.png")
	savePicture(t, plain, image.NewGray(image.Rect(0, 0, 1200, 800)))
	got := pictureCall(t, ImageRead, map[string]any{"file_path": plain})
	assert.Equal(t, "png", got["format"])
	assert.InDelta(t, 1200, got["width"], 0)
	assert.InDelta(t, 800, got["height"], 0)
	assert.InDelta(t, 0.96, got["megapixels"], 0)
	assert.Equal(t, plain, got["file_path"])
	assert.NotContains(t, got, "taken")
	assert.NotContains(t, got, "notes")
	assert.NotContains(t, got, "frames")

	photo, err := os.ReadFile(filepath.Join("testdata", "photo.jpg"))
	require.NoError(t, err)
	taken := filepath.Join(folder, "IMG_0001.JPG")
	require.NoError(t, os.WriteFile(taken, photo, 0o600))
	got = pictureCall(t, ImageRead, map[string]any{"file_path": taken})
	assert.Equal(t, "jpeg", got["format"])
	assert.InDelta(t, 48, got["width"], 0, "the phone was held upright")
	assert.InDelta(t, 64, got["height"], 0)
	assert.Equal(t, "2026-12-24T18:30:00+01:00", got["taken"])
	assert.Equal(t, "Apple iPhone 15", got["camera"])
	assert.Equal(t, map[string]any{"latitude": 52.375, "longitude": 4.895, "altitude": 3.5}, got["place"])
	assert.Contains(t, got["notes"].([]any)[0], "image_write makes a copy")

	moving := filepath.Join(folder, "moving.gif")
	frame := image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.Black, color.White})
	var file bytes.Buffer
	require.NoError(t, gif.EncodeAll(&file, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{5, 5}}))
	require.NoError(t, os.WriteFile(moving, file.Bytes(), 0o600))
	got = pictureCall(t, ImageRead, map[string]any{"file_path": moving})
	assert.InDelta(t, 2, got["frames"], 0)

	_, err = ImageRead(t.Context(), map[string]any{})
	require.ErrorContains(t, err, "image_read: file_path is required")
	_, err = ImageRead(t.Context(), map[string]any{"file_path": filepath.Join(folder, "none.png")})
	require.ErrorContains(t, err, "no such file")
	heic := filepath.Join(folder, "IMG_0002.HEIC")
	require.NoError(t, os.WriteFile(heic, []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1"), 0o600))
	_, err = ImageRead(t.Context(), map[string]any{"file_path": heic})
	require.ErrorContains(t, err, "the format of the photos of an iPhone")
}

func TestImageWrite(t *testing.T) {
	folder := t.TempDir()
	source := filepath.Join(folder, "photo.jpg")
	savePicture(t, source, noise(800, 600))
	file := func(name string) string { return filepath.Join(folder, name) }

	got := pictureCall(t, ImageWrite, map[string]any{
		"file_path": file("new/small.png"), "source": source, "width": 200.0,
	})
	assert.Equal(t, "png", got["format"])
	assert.InDelta(t, 200, got["width"], 0)
	assert.InDelta(t, 150, got["height"], 0)
	assert.Equal(
		t,
		map[string]any{
			"format": "jpeg",
			"width":  800.0,
			"height": 600.0,
			"bytes":  got["from"].(map[string]any)["bytes"],
		},
		got["from"],
	)
	assert.NotContains(t, got, "notes")
	info := pictureCall(t, ImageRead, map[string]any{"file_path": file("new/small.png")})
	assert.InDelta(t, 200, info["width"], 0)
	assert.Equal(t, got["bytes"], info["bytes"])

	// The values of a component are texts.
	got = pictureCall(t, ImageWrite, map[string]any{
		"file_path": file("thumb"), "source": source, "format": ".JPG", "width": "100", "height": "100",
		"cover": "true", "grayscale": "true", "quality": "60", "crop": "", "flip": "", "rotate": "",
	})
	assert.Equal(t, "jpeg", got["format"])
	assert.InDelta(t, 100, got["width"], 0)
	assert.InDelta(t, 100, got["height"], 0)

	for _, crop := range []any{
		map[string]any{"left": 100.0, "top": 50.0, "width": 300.0, "height": 200.0},
		`{"left": 100, "top": 50, "width": 300, "height": 200}`,
		"100,50,300,200",
	} {
		got = pictureCall(t, ImageWrite, map[string]any{
			"file_path": file("part.jpg"), "source": source, "crop": crop, "rotate": -90.0, "flip": "Horizontal",
		})
		assert.InDelta(t, 200, got["width"], 0, "the part is turned on its side")
		assert.InDelta(t, 300, got["height"], 0)
	}

	got = pictureCall(t, ImageWrite, map[string]any{
		"file_path": file("fits.jpg"), "source": source, "max_bytes": 30000.0,
	})
	assert.LessOrEqual(t, got["bytes"], 30000.0)
	assert.Less(t, got["width"], 800.0)
	stat, err := os.Stat(file("fits.jpg"))
	require.NoError(t, err)
	assert.InDelta(t, got["bytes"], stat.Size(), 0)

	got = pictureCall(t, ImageWrite, map[string]any{
		"file_path": file("lower.jpg"), "source": source, "max_bytes": 400000.0, "quality": 100.0,
	})
	assert.InDelta(t, 800, got["width"], 0, "a lower quality was enough")
	got = pictureCall(t, ImageWrite, map[string]any{
		"file_path": file("low.jpg"), "source": source, "max_bytes": 60000.0, "quality": 60.0,
	})
	assert.LessOrEqual(t, got["bytes"], 60000.0)
	got = pictureCall(t, ImageWrite, map[string]any{
		"file_path": file("fits.png"), "source": source, "max_bytes": 100000.0,
	})
	assert.LessOrEqual(t, got["bytes"], 100000.0)

	// In place, and larger than it is.
	got = pictureCall(t, ImageWrite, map[string]any{"file_path": source, "source": source, "width": 4000.0})
	assert.InDelta(t, 800, got["width"], 0)
	assert.Contains(t, got["notes"], "A picture is not made larger than it is.")
}

func TestImageWrite_Notes(t *testing.T) {
	folder := t.TempDir()
	photo, err := os.ReadFile(filepath.Join("testdata", "photo.jpg"))
	require.NoError(t, err)
	source := filepath.Join(folder, "photo.jpg")
	require.NoError(t, os.WriteFile(source, photo, 0o600))
	target := filepath.Join(folder, "upright.gif")
	got := pictureCall(t, ImageWrite, map[string]any{"file_path": target, "source": source})
	assert.InDelta(t, 48, got["width"], 0, "the copy is upright")
	assert.InDelta(t, 64, got["height"], 0)
	assert.Equal(t, []any{
		"The new file does not have the notes of the camera: the date, the camera and the place.",
		"A GIF has 256 colours: a photo looks better as JPEG or PNG.",
	}, got["notes"])
	info := pictureCall(t, ImageRead, map[string]any{"file_path": target})
	assert.NotContains(t, info, "place")
	assert.NotContains(t, info, "notes")

	moving := filepath.Join(folder, "moving.gif")
	frame := image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.Black, color.White})
	var file bytes.Buffer
	require.NoError(t, gif.EncodeAll(&file, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{5, 5}}))
	require.NoError(t, os.WriteFile(moving, file.Bytes(), 0o600))
	got = pictureCall(t, ImageWrite, map[string]any{"file_path": filepath.Join(folder, "first.png"), "source": moving})
	assert.Equal(t, []any{"The file has 2 pictures that move. The new file has the first one."}, got["notes"])
}

func TestImageWrite_Errors(t *testing.T) {
	folder := t.TempDir()
	source := filepath.Join(folder, "photo.png")
	savePicture(t, source, noise(64, 64))
	text := filepath.Join(folder, "notes.txt")
	require.NoError(t, os.WriteFile(text, []byte("hello"), 0o600))
	target := filepath.Join(folder, "out.jpg")
	for want, args := range map[string]map[string]any{
		"image_write: file_path is required":         {"source": source},
		"source is required":                         {"file_path": target},
		"no such file":                               {"file_path": target, "source": filepath.Join(folder, "none.png")},
		"notes.txt: it is not a picture":             {"file_path": target, "source": text},
		"the name does not say the format":           {"file_path": filepath.Join(folder, "out"), "source": source},
		`the format "psd" is not one of`:             {"file_path": target, "source": source, "format": "psd"},
		"does not write it":                          {"file_path": filepath.Join(folder, "out.webp"), "source": source},
		"cover needs width and height":               {"file_path": target, "source": source, "cover": true, "width": 10.0},
		"rotate is 90, 180 or 270":                   {"file_path": target, "source": source, "rotate": 45.0},
		"flip is horizontal or vertical":             {"file_path": target, "source": source, "flip": "up"},
		"crop is the part to keep":                   {"file_path": target, "source": source, "crop": "1,2,3"},
		`such as {"left": 0`:                         {"file_path": target, "source": source, "crop": "a,b,c,d"},
		`"top": 0, "width": 400`:                     {"file_path": target, "source": source, "crop": "[1]"},
		`"width": 400, "height": 300}`:               {"file_path": target, "source": source, "crop": map[string]any{"left": 1.0}},
		"the part to cut is outside the picture":     {"file_path": target, "source": source, "crop": "500,500,10,10"},
		"the picture does not fit in 10 bytes":       {"file_path": target, "source": source, "max_bytes": 10.0},
		"image_write: " + filepath.Join(folder, "f"): {"file_path": filepath.Join(folder, "f", "o.jpg"), "source": source},
	} {
		if want == "image_write: "+filepath.Join(folder, "f") {
			require.NoError(t, os.WriteFile(filepath.Join(folder, "f"), []byte("a file, not a folder"), 0o600))
		}
		_, err := ImageWrite(t.Context(), args)
		require.ErrorContains(t, err, want)
	}
	assert.NoFileExists(t, target)

	t.Setenv(envWorkspaceRoot, folder)
	outside := filepath.Join(filepath.VolumeName(folder)+string(filepath.Separator), "kdeps-picture-test", "in.png")
	_, err := ImageWrite(t.Context(), map[string]any{"file_path": target, "source": outside})
	require.ErrorContains(t, err, "image_write: ")
	assert.NotContains(t, err.Error(), "no such file")
}
