/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ghostplay

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
)

/*
   ______________              ___________________
   __  ____/__  /________________  /___  __ \__  /_____ _____  __
   _  / __ __  __ \  __ \_  ___/  __/_  /_/ /_  /_  __ `/_  / / /
   / /_/ / _  / / / /_/ /(__  )/ /_ _  ____/_  / / /_/ /_  /_/ /
   \____/  /_/ /_/\____//____/ \__/ /_/     /_/  \__,_/ _\__, /
                                                        /____/

                    2D ASCII GAME ENGINE FOR GO
                     (C) 2027 Rowan Games, Inc.
                        All rights reserved.
*/

// Image is a rectangle of pixels. Font strings, sprites, animation frames and video
// frames are all images. Images don't change, so one image can be used in many places.
// Use [Canvas.DrawImage] to draw one.
//
// Create an image in code with [ImageFromLines] or load it with [LoadImage].
type Image struct {
	GameObject
	origin string
	dim    Dim
	pixel  func(x, y int) Pixel
}

const codeOrigin = "code" // The origin of images that are not from a file.

// NewImage returns an image with the pixels of arr. The array is not copied, so don't
// change it afterwards.
func NewImage(arr *Array2D[Pixel]) *Image { return newArrayImage(arr, codeOrigin) }

func newArrayImage(arr *Array2D[Pixel], origin string) *Image {
	return newImage(origin, arr.Dim(), arr.Get)
}

func newImage(origin string, dim Dim, pixel func(x, y int) Pixel) *Image {
	return &Image{NewGameObject(""), origin, dim, pixel}
}

// Origin returns the name of the file that the image was loaded from, or "code".
func (img *Image) Origin() string { return img.origin }

// Dim returns the dimension.
func (img *Image) Dim() Dim { return img.dim }

// Width returns the width.
func (img *Image) Width() int { return img.dim.w }

// Height returns the height.
func (img *Image) Height() int { return img.dim.h }

// Rect returns the rectangle at (0, 0) with the dimension of the image. Use its
// [Rect.Points] to iterate over the pixels.
func (img *Image) Rect() Rect { return Rect{dim: img.dim} }

// Pixel returns the pixel at the given position. It panics if the position is outside
// the image.
func (img *Image) Pixel(x, y int) Pixel { return img.pixel(x, y) }

// String returns the dimension and the origin as text for logs.
func (img *Image) String() string {
	return fmt.Sprintf("Image [dim=%v, origin=%s]", img.dim, img.origin)
}

// Array2D returns a new array with the pixels of the image.
func (img *Image) Array2D() *Array2D[Pixel] {
	arr := NewArray2D[Pixel](img.dim)
	for x, y := range img.Rect().Points() {
		arr.Set(x, y, img.Pixel(x, y))
	}
	return arr
}

// SamePixels reports whether both images have the same dimension and pixels.
func (img *Image) SamePixels(other *Image) bool {
	if img.dim != other.dim {
		return false
	}
	for x, y := range img.Rect().Points() {
		if img.Pixel(x, y) != other.Pixel(x, y) {
			return false
		}
	}
	return true
}

// Skin returns an image with the results of calling f for each pixel and its position.
// The pixels are not stored: f is called each time a pixel is read, for example on each
// frame. To call it only once, use Skin(f).Copy().
func (img *Image) Skin(f func(px Pixel, x, y int) Pixel) *Image {
	return newImage(img.origin, img.dim, func(x, y int) Pixel { return f(img.Pixel(x, y), x, y) })
}

// Copy returns an image with its own copy of the pixels.
func (img *Image) Copy() *Image { return newArrayImage(img.Array2D(), img.origin) }

// CopyRect returns an image with a copy of the pixels inside r. If r is empty or not fully inside
// the image, it returns a copy of the whole image.
func (img *Image) CopyRect(r Rect) *Image { return newArrayImage(img.Array2D().Extract(r), img.origin) }

// Split returns the w x h parts of the image, column by column. It returns an error if w
// or h is not positive or the image can't be split evenly.
func (img *Image) Split(w, h int) ([]*Image, error) {
	arrs, err := img.Array2D().Split(w, h)
	if err != nil {
		return nil, err
	}
	imgs := make([]*Image, len(arrs))
	for i, arr := range arrs {
		imgs[i] = NewImage(arr)
	}
	return imgs, nil
}

// ResizeByDim returns an image with the given dimension and this image in its center.
// Pixels that don't fit are cut off, and new pixels are set to bgPx.
func (img *Image) ResizeByDim(dim Dim, bgPx Pixel) *Image {
	return img.resize(dim, (dim.w-img.dim.w)/2, (dim.h-img.dim.h)/2, bgPx)
}

// ResizeByInsets adds rows and columns on each side of the image, or removes them where
// an inset is negative. New pixels are set to bgPx. It returns an error if more is
// removed than there is.
func (img *Image) ResizeByInsets(in Insets, bgPx Pixel) (*Image, error) {
	dim, err := NewDim(img.dim.w+in.Horizontal(), img.dim.h+in.Vertical())
	if err != nil {
		return nil, err
	}
	return img.resize(dim, in.Left, in.Top, bgPx), nil
}

func (img *Image) resize(dim Dim, left, top int, bgPx Pixel) *Image {
	arr := NewFilledArray2D(dim, bgPx)
	for x, y := range arr.Rect().Intersect(Rect{left, top, img.dim}).Points() {
		arr.Set(x, y, img.Pixel(x-left, y-top))
	}
	return newArrayImage(arr, img.origin)
}

// Trim returns an image without the outer rows and columns that have only blank pixels.
// An image with only blank pixels is not trimmed.
func (img *Image) Trim(isBlank func(Pixel) bool) *Image {
	return newArrayImage(img.Array2D().Trim(isBlank), img.origin)
}

// Antialias returns an image with smoother edges. It works only for solid ASCII art, where
// shapes are filled with one character:
//
//	  xx             db
//	 xxxx           dxxb
//	xxxxxx   ===>  dxxxxb
//	 xxxx           YxxF
//	  xx             YF
func (img *Image) Antialias(isBlank func(Pixel) bool) *Image {
	arr := img.Array2D()
	return newArrayImage(arr.Map(func(px Pixel, x, y int) Pixel {
		return aaPixel(px, x, y, func(x, y int) bool {
			return arr.Rect().Contains(x, y) && !isBlank(arr.Get(x, y))
		})
	}), img.origin)
}

// aaPixel returns the pixel that replaces px at the given position when antialiasing.
// isSolid must return false outside the area with pixels.
func aaPixel(px Pixel, x, y int, isSolid func(x, y int) bool) Pixel {
	if !isSolid(x, y) {
		return px
	}
	return px.WithChar(aaChar(px.Char, isSolid(x, y-1), isSolid(x-1, y), isSolid(x, y+1), isSolid(x+1, y)))
}

// ReplaceBg returns an image with the background pixels replaced by newPx. A pixel is in
// the background if isBg returns true for it and it is at the edge of the image, next to a
// pixel equal to newPx, or next to another background pixel. Diagonal neighbors don't
// count, and areas that are enclosed by other pixels stay unchanged.
func (img *Image) ReplaceBg(isBg func(Pixel) bool, newPx Pixel) *Image {
	arr := img.Array2D()
	r := arr.Rect()
	neighbors := func(x, y int) [4]Int2 { return [4]Int2{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} }

	var todo []Int2 // Positions that are in the background if isBg returns true.
	for x, y := range r.Points() {
		for _, p := range neighbors(x, y) {
			if !r.Contains(p.X, p.Y) || arr.Get(p.X, p.Y) == newPx {
				todo = append(todo, Int2{x, y})
				break
			}
		}
	}
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if !r.Contains(p.X, p.Y) {
			continue
		}
		if px := arr.Get(p.X, p.Y); px == newPx || !isBg(px) {
			continue
		}
		arr.Set(p.X, p.Y, newPx)
		for _, n := range neighbors(p.X, p.Y) {
			todo = append(todo, n)
		}
	}
	return newArrayImage(arr, img.origin)
}

// TrimBg returns an image with a transparent background. Spaces are background pixels, see
// [Image.ReplaceBg]. The dimension stays the same.
func (img *Image) TrimBg() *Image {
	return img.ReplaceBg(func(px Pixel) bool { return px.Char == ' ' }, XRayPixel)
}

// StitchBelow returns an image with other below this image. Both start at the left side.
// Empty space and transparent pixels are set to bgPx, and pixels without a background
// color get the one of bgPx.
func (img *Image) StitchBelow(other *Image, bgPx Pixel) *Image {
	dim := Dim{max(img.dim.w, other.dim.w), img.dim.h + other.dim.h}
	return stitch(img, other, Int2{0, img.dim.h}, dim, bgPx)
}

// StitchRight returns an image with other to the right of this image. Both start at the
// top. It uses bgPx in the same way as [Image.StitchBelow].
func (img *Image) StitchRight(other *Image, bgPx Pixel) *Image {
	dim := Dim{img.dim.w + other.dim.w, max(img.dim.h, other.dim.h)}
	return stitch(img, other, Int2{img.dim.w, 0}, dim, bgPx)
}

// VertImage returns an image with the given images below each other, from top to bottom. All of
// them start at the left side, and empty space is transparent. It panics if there are no images.
// See [Image.StitchBelow].
func VertImage(imgs ...*Image) *Image { return stitchAll(imgs, (*Image).StitchBelow) }

// HorImage returns an image with the given images next to each other, from left to right. All of
// them start at the top, and empty space is transparent. It panics if there are no images. See
// [Image.StitchRight].
func HorImage(imgs ...*Image) *Image { return stitchAll(imgs, (*Image).StitchRight) }

func stitchAll(imgs []*Image, stitch func(img, other *Image, bgPx Pixel) *Image) *Image {
	if len(imgs) == 0 {
		panic("ghostplay: at least one image is needed")
	}
	res := imgs[0]
	for _, img := range imgs[1:] {
		res = stitch(res, img, XRayPixel)
	}
	return res
}

func stitch(img, other *Image, otherPos Int2, dim Dim, bgPx Pixel) *Image {
	// This does not use a canvas, because a canvas can't have a transparent background.
	arr := NewFilledArray2D(dim, bgPx)
	draw := func(img *Image, pos Int2) {
		for x, y := range img.Rect().Points() {
			if px := img.Pixel(x, y); !px.IsXRay() {
				arr.Set(pos.X+x, pos.Y+y, withDefaultBg(px, bgPx))
			}
		}
	}
	draw(img, Int2{})
	draw(other, otherPos)
	return NewImage(arr)
}

// withDefaultBg returns px with the background color of bgPx if px has none.
func withDefaultBg(px, bgPx Pixel) Pixel {
	if bg, ok := bgPx.Bg(); ok && !px.hasBg {
		return px.WithBg(bg)
	}
	return px
}

// Characters that are replaced when an image is flipped.
var (
	horFlips = flipMap("{}", `/\`, `7\`, "<>", "()", "[]", "`'", "''", "eg", "JL", "qp", "db", `\/`)
	verFlips = flipMap("--", "_-", "`.", "..", `",`, ",'", "',", `/\`, "ae", "bp", "V^", "MW", "96", "Pd", "zs")
)

// flipMap returns a map with the characters of each pair in both directions. If a
// character is in several pairs, those where it is first take precedence, then those that
// come earlier.
func flipMap(pairs ...string) map[rune]rune {
	m := map[rune]rune{}
	add := func(from, to byte) {
		if _, ok := m[rune(from)]; !ok {
			m[rune(from)] = rune(to)
		}
	}
	for _, p := range pairs {
		add(p[0], p[1])
	}
	for _, p := range pairs {
		add(p[1], p[0])
	}
	return m
}

// HorFlip returns the image flipped from left to right. Characters such as '(' and '/' are
// replaced by their mirrored ones. Like [Image.Skin], it doesn't store the pixels.
func (img *Image) HorFlip() *Image {
	return newImage(img.origin, img.dim, func(x, y int) Pixel {
		return flipPixel(img.Pixel(img.dim.w-1-x, y), horFlips)
	})
}

// VerFlip returns the image flipped upside down. Characters such as 'V' and '/' are
// replaced by their mirrored ones. Like [Image.Skin], it doesn't store the pixels.
func (img *Image) VerFlip() *Image {
	return newImage(img.origin, img.dim, func(x, y int) Pixel {
		return flipPixel(img.Pixel(x, img.dim.h-1-y), verFlips)
	})
}

func flipPixel(px Pixel, flips map[rune]rune) Pixel {
	if ch, ok := flips[px.Char]; ok {
		return px.WithChar(ch)
	}
	return px
}

// SaveRexXP saves the image to a file in the REXPaint XP format. The format has no
// transparency: pixels without a background color get bg, and transparent pixels are
// saved as spaces. A background color of RGB(255, 0, 255) means no background in this
// format, so it is lost when the image is loaded.
//
// See https://www.gridsagegames.com/rexpaint
func (img *Image) SaveRexXP(path string, bg Color) error {
	le := binary.LittleEndian
	data := le.AppendUint32(nil, 0xFFFFFFFF) // Version -1 is for REXPaint 1.60.
	data = le.AppendUint32(data, 1)          // Number of layers.
	data = le.AppendUint32(data, uint32(img.dim.w))
	data = le.AppendUint32(data, uint32(img.dim.h))
	for x, y := range img.Rect().PointsByColumn() {
		px := withDefaultBg(img.Pixel(x, y), Pixel{}.WithBg(bg))
		if px.IsXRay() {
			px.Char = ' '
		}
		data = le.AppendUint32(data, uint32(px.Char))
		data = append(data, px.Fg.R, px.Fg.G, px.Fg.B, px.bg.R, px.bg.G, px.bg.B)
	}
	return os.WriteFile(path, gzipBytes(data), 0o644)
}

// SaveRexCSV saves the image to a file in the REXPaint CSV format. Pixels without a
// background color get bg.
//
// See https://www.gridsagegames.com/rexpaint
func (img *Image) SaveRexCSV(path string, bg Color) error {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "GhostPlay image [%dx%d, origin=%s, bg=%s]\n", img.dim.w, img.dim.h, img.origin, bg.Hex())
	for x, y := range img.Rect().Points() {
		px := withDefaultBg(img.Pixel(x, y), Pixel{}.WithBg(bg))
		fmt.Fprintf(&buf, "%d,%d,%d,%s,%s\n", x, y, px.Char, px.Fg.Hex(), px.bg.Hex())
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// SaveTxt saves the characters of the image to a text file, without the colors.
func (img *Image) SaveTxt(path string) error {
	var buf bytes.Buffer
	for y := range img.dim.h {
		for x := range img.dim.w {
			buf.WriteRune(img.Pixel(x, y).Char)
		}
		buf.WriteByte('\n')
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// LoadImage loads an image from a file in fsys, which can be an [embed.FS] or, for a folder
// on disk, [os.DirFS]. The format depends on the file extension:
//   - .xp is the REXPaint XP format
//   - .csv is the REXPaint CSV format
//   - .txt is plain text, and all pixels are white
//
// To change the pixels, for example to remove the background color, use [Image.Skin].
func LoadImage(fsys fs.FS, name string) (*Image, error) {
	var parse func([]byte) (*Array2D[Pixel], error)
	switch ext := path.Ext(name); ext {
	case ".xp":
		parse = parseRexXP
	case ".csv":
		parse = parseRexCSV
	case ".txt":
		parse = parseTxt
	default:
		return nil, fmt.Errorf("load image %s: unsupported extension %q, must be .xp, .csv or .txt", name, ext)
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("load image: %w", err)
	}
	arr, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("load image %s: %w", name, err)
	}
	return newArrayImage(arr, name), nil
}

// parseRexXP merges all layers into one. The result has the size of the first layer.
func parseRexXP(data []byte) (*Array2D[Pixel], error) {
	const pixelSize = 10
	errShort := errors.New("file is too short")

	data, err := gunzipBytes(data)
	if err != nil {
		return nil, err
	}
	if len(data) < 8 {
		return nil, errShort
	}
	le := binary.LittleEndian
	layers := int32(le.Uint32(data[4:])) // The first 4 bytes are the version.
	if layers <= 0 {
		return nil, errors.New("file has no layers")
	}
	data = data[8:]

	var res *Array2D[Pixel]
	for range layers {
		if len(data) < 8 {
			return nil, errShort
		}
		w, h := int(int32(le.Uint32(data))), int(int32(le.Uint32(data[4:])))
		data = data[8:]
		dim, err := NewDim(w, h)
		if err != nil {
			return nil, err
		}
		if h > 0 && w > len(data)/pixelSize/h {
			return nil, errShort
		}
		if res == nil {
			res = NewArray2D[Pixel](dim)
		} else if !dim.LessOrEqual(res.Dim()) {
			return nil, fmt.Errorf("layer %v is larger than the first layer %v", dim, res.Dim())
		}
		for x, y := range (Rect{dim: dim}).PointsByColumn() {
			px := NewPixel(rune(le.Uint32(data)), Color{data[4], data[5], data[6]})
			// REXPaint uses this color for a transparent background.
			if bg := (Color{data[7], data[8], data[9]}); bg != (Color{255, 0, 255}) {
				px = px.WithBg(bg)
			}
			if !px.IsXRay() {
				res.Set(x, y, px)
			}
			data = data[pixelSize:]
		}
	}
	return res, nil
}

func parseRexCSV(data []byte) (*Array2D[Pixel], error) {
	lines := fileLines(data)
	if len(lines) < 2 { // The first line is a header.
		return nil, errors.New("file has no pixels")
	}
	pxs := make([]PosPixel, 0, len(lines)-1)
	for i, line := range lines[1:] {
		px, err := parseRexCSVLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+2, err)
		}
		pxs = append(pxs, px)
	}
	return Array2DFromPosPixels(pxs)
}

func parseRexCSVLine(line string) (PosPixel, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 5 {
		return PosPixel{}, fmt.Errorf("found %d values, must be 5", len(parts))
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	x, err1 := strconv.Atoi(parts[0])
	y, err2 := strconv.Atoi(parts[1])
	ch, err3 := strconv.ParseInt(parts[2], 10, 32)
	fg, err4 := ParseColor(parts[3])
	bg, err5 := ParseColor(parts[4])
	return PosPixel{NewPixelBg(rune(ch), fg, bg), x, y}, errors.Join(err1, err2, err3, err4, err5)
}

func parseTxt(data []byte) (*Array2D[Pixel], error) {
	return Array2DFromLines(fileLines(data)...).Map(func(ch rune, _, _ int) Pixel {
		return NewPixel(ch, ColorWhite)
	}), nil
}

// fileLines splits the content of a file into lines. Unlike [splitLines], it keeps empty
// lines at the end.
func fileLines(data []byte) []string {
	s := strings.TrimSuffix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

const previewMargin = 4 // Around the image, on each side.

var (
	previewBgPx    = NewPixelBg('.', ColorGray2, ColorGray1)
	previewOptions = SpriteOptions{X: previewMargin, Y: previewMargin}
)

// PreviewImage shows img in the terminal until Q or Ctrl-C is pressed. Like a game, it can be called
// only once per process. See [NewEngine] and [PreviewAnimation].
func PreviewImage(img *Image) error { return PreviewImageBg(img, previewBgPx) }

// PreviewImageBg is like [PreviewImage] with another background pixel.
func PreviewImageBg(img *Image, bgPx Pixel) error {
	return preview("Image Preview", img.Dim(), bgPx, NewImageSprite(img, previewOptions))
}

// preview plays a game that shows only the given objects. They are in an area with the size dim, whose
// top left corner is the position in previewOptions.
func preview(name string, dim Dim, bgPx Pixel, objs ...SceneObject) error {
	info := NewGameInfo(name)
	if bg, ok := bgPx.Bg(); ok {
		info.TermBg = bg
	}
	eng, err := NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()
	return eng.StartGame(newPreviewScene(dim, bgPx, objs...))
}

func newPreviewScene(dim Dim, bgPx Pixel, objs ...SceneObject) *BaseScene {
	margins := MustDim(2*previewMargin, 2*previewMargin)
	quit := NewKeySprite(SceneObjectContext.ExitGame, KeyLoQ, KeyUpQ, KeyCtrlC)
	return NewScene("preview", dim.Add(margins), bgPx, append(objs, quit)...)
}
