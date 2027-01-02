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

package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gp "github.com/nivanov/ghostplay"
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

var skySnapDir = flag.String("skysnap", "", "folder for PNG pictures of the weather")

// skySnapStrokes are rough pictures of characters on a grid of 5x7 points.
var skySnapStrokes = map[rune]string{
	'|': "20 26", '\\': "00 46", '/': "40 06", '-': "13 33", '_': "06 46", '~': "04 13 34 43", '.': "25 25",
	'\'': "20 21", ':': "22 22,25 25", '*': "12 34,32 14,21 25", '+': "13 33,21 25", '(': "30 12 14 36",
	')': "10 32 34 16", 'o': "13 33 35 15 13", '^': "13 21 33", '<': "31 13 35", '>': "11 33 15",
	'=': "12 32,14 34", '@': "10 30 41 45 16 05 01 10,22 32 33 22", '!': "20 24,26 26", ',': "25 16",
	'0': "10 30 41 45 36 16 05 01 10", '1': "11 20 26,16 36", '3': "00 40 22 43 45 36 06",
}

// skySnap writes the canvas as a PNG, a cell is 8x16 pixels.
func skySnap(t *testing.T, c *gp.Canvas, name string) {
	t.Helper()
	if *skySnapDir == "" {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, c.Width()*8, c.Height()*16))
	for y := range c.Height() {
		for x := range c.Width() {
			px := c.ZPixel(x, y).Px
			bg, _ := px.Bg()
			put := func(i, j int, col gp.Color, a float32) {
				m := gp.MixColors(bg, col, a)
				img.Set(x*8+i, y*16+j, color.RGBA{m.R, m.G, m.B, 255})
			}
			fill := func(x0, y0, w, h int, a float32) {
				for i := range w {
					for j := range h {
						put(x0+i, y0+j, px.Fg, a)
					}
				}
			}
			fill(0, 0, 8, 16, 0)
			switch ch := px.Char; ch {
			case ' ':
			case '▀':
				fill(0, 0, 8, 8, 1)
			case '▄':
				fill(0, 8, 8, 8, 1)
			case '█':
				fill(0, 0, 8, 16, 1)
			case '░':
				fill(0, 0, 8, 16, 0.25)
			case '▒':
				fill(0, 0, 8, 16, 0.5)
			case '▓':
				fill(0, 0, 8, 16, 0.75)
			default:
				g, ok := skySnapStrokes[ch]
				if !ok {
					if g, ok = skyGlyphs[skyUpper(ch)]; !ok {
						g = "12 32 34 14 12"
					}
				}
				for _, s := range strings.Split(g, ",") {
					f := strings.Fields(s)
					for i := 1; i < len(f); i++ {
						x0, y0 := int(f[i-1][0]-'0')+1, int(f[i-1][1]-'0')*2+1
						x1, y1 := int(f[i][0]-'0')+1, int(f[i][1]-'0')*2+1
						for k := range 13 {
							put(x0+(x1-x0)*k/12, y0+(y1-y0)*k/12, px.Fg, 1)
							put(x0+(x1-x0)*k/12, y0+(y1-y0)*k/12+1, px.Fg, 1)
						}
					}
				}
			}
		}
	}
	f, err := os.Create(filepath.Join(*skySnapDir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// skySnapContext is a fake context with a canvas.
type skySnapContext struct {
	gp.SceneObjectContext
	c *gp.Canvas
}

func (x *skySnapContext) Canvas() *gp.Canvas   { return x.c }
func (x *skySnapContext) CameraFrame() gp.Rect { return x.c.Rect() }

// skySnapStage is a stormLook that can be rendered, with stand-ins for the
// things of the field.
type skySnapStage struct {
	look    *stormLook
	shaders []gp.Shader
	w, h    int
	things  func(c *gp.Canvas, v fieldView)
}

func newSkySnapStage(region, w, h int) *skySnapStage {
	k := newStormLook(region)
	return &skySnapStage{look: k, shaders: k.shaders(), w: w, h: h}
}

// frame runs one frame and returns the canvas.
func (s *skySnapStage) frame() *gp.Canvas {
	s.look.update(s.w, s.h)
	ctx := &skySnapContext{c: gp.NewCanvas(gp.MustDim(s.w, s.h), gp.NewPixelBg(' ', gp.NewColor(0, 0, 0), gp.NewColor(0, 0, 0)))}
	s.look.drawBack(ctx.c)
	if s.things != nil {
		s.things(ctx.c, s.look.view)
	}
	s.look.drawFront(ctx.c)
	for _, sh := range s.shaders {
		sh.Render(ctx, ctx.c.Rect(), true)
	}
	return ctx.c
}

func (s *skySnapStage) run(frames int) *gp.Canvas {
	var c *gp.Canvas
	for range max(frames, 1) {
		c = s.frame()
	}
	return c
}

// skySnapThings draws stand-ins of the skiff, creatures, shots and sparks.
func skySnapThings(c *gp.Canvas, v fieldView) {
	art := func(x, y float32, col gp.Color, lines ...string) {
		px, py := v.dot(x, y)
		for j, l := range lines {
			for i, r := range []rune(l) {
				if r != ' ' {
					c.DrawPixel(gp.NewPixel(r, col), int(px)+i-len([]rune(l))/2, int(py)+j, 10)
				}
			}
		}
	}
	for i := range 10 {
		art(float32(14+i*8), 14, skyDrizzlet.color(), " ▄ ", "▀█▀")
		art(float32(14+i*8), 28, skyGustling.color(), "▄▀▄", "▀▄▀")
		if i%2 == 0 {
			art(float32(18+i*8), 42, skyMurk.color(), "▄███▄", " ▀▀▀ ")
		}
	}
	art(48, 70, skySkiff.color(), "    o    ", "    |    ", "▄███████▄", " ▀█████▀ ")
	art(30, 55, skyDanger, "█")
	art(62, 50, skySpark.color(), "*")
	art(48, 52, skySpark.color(), "│")
}
