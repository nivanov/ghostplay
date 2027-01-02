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
	"fmt"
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

// Pictures of the game, to look at it without a terminal:
//
//	go test ./games/gobrothers -run Snap -snap /tmp/pictures -snaplevel 1-1 -snapsize 96x41 -snaptick 600
//
// It writes the screens title, card, play, pause, gameover and ending, gallery
// with enemies and tiles in a room, and sheets of all pictures and of the tiles
// of each world (art_test.go), each as name.txt (the
// characters) and name.png (a character is 6x12 pixels, so that a dot is
// square). The folder should be given as an absolute path. play shows the level
// after -snaptick ticks of its recorded win, or of a run to the right if there
// is no win or it is shorter.
var (
	snapDir   = flag.String("snap", "", "write pictures into this `folder`")
	snapLevel = flag.String("snaplevel", "1-1", "the `level` of the pictures")
	snapSize  = flag.String("snapsize", "96x41", "the terminal `size`")
	snapTick  = flag.Int("snaptick", 600, "the `tick` of the picture of play")
	snapQuest = flag.Int("snapquest", 1, "the `quest`")
)

func TestSnap(t *testing.T) {
	if *snapDir == "" {
		t.Skip("runs only with -snap")
	}
	var w, h int
	if _, err := fmt.Sscanf(*snapSize, "%dx%d", &w, &h); err != nil {
		t.Fatalf("-snapsize %q: %v", *snapSize, err)
	}
	at, err := parseStage(*snapLevel)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(*snapDir, 0o755); err != nil {
		t.Fatal(err)
	}
	g := newGame(openSave(""), silence{})
	g.seed = func() uint64 { return 1 }
	c := newContext(t, g, w, h)
	c.wait(20)
	writeSnap(t, c, "title")

	if !g.begin(*snapQuest, at) {
		t.Fatalf("no level %s", at.id())
	}
	c.cur = g.play.screen
	c.wait(1)
	writeSnap(t, c, "card")

	c.waitFor("play", c.playing)
	g.play.fx.iris = iris{} // No circle over the picture.
	world := g.play.w
	win, err := loadWin(at.id(), *snapQuest)
	if err == nil {
		// The seed of the win, so that it plays the same.
		lv, _ := loadLevel(at.id())
		world = newWorld(lv, win.seed, newPlayerState(), *snapQuest)
		g.play.w = world
	}
	for i := range *snapTick {
		in := action{dir: 1, run: true}
		if i < len(win.actions) {
			in = win.actions[i]
		}
		world.tick(in)
	}
	g.play.paused = true
	c.wait(1)
	writeSnap(t, c, "pause")
	g.play.paused = false
	g.play.phase, g.play.wait = phaseDeath, 100 // The world stands still.
	c.wait(1)
	writeSnap(t, c, "play")

	c.cur, g.over.age = g.over.screen, 0
	c.wait(30)
	writeSnap(t, c, "gameover")
	c.cur, g.ending.age = g.ending.screen, 0
	c.wait(100)
	writeSnap(t, c, "ending")

	g.load = func(stage) (*level, error) { return galleryLevel(t), nil }
	g.begin(*snapQuest, at)
	c.cur = g.play.screen
	c.waitFor("play", c.playing)
	fillGallery(g.play.w)
	g.play.fx.iris = iris{}
	g.play.phase, g.play.wait = phaseDeath, 100
	c.wait(1)
	writeSnap(t, c, "gallery")
	writeSheets(t, *snapDir)
}

// galleryLevel is a room of one view with all tiles.
func galleryLevel(t testing.TB) *level {
	t.Helper()
	all := []string{
		"                ",
		" #XB=I?Pyo^!|   ",
		" #              ",
		"                ",
		"     []    u    ",
		"     ()         ",
		"                ",
		"                ",
		"                ",
		"                ",
		"  @            |",
		"################",
		"################",
	}
	lv, err := parseLevel("levels/1-1.txt", "name: Gallery\nkind: surface\ntime: 400\n\nmap:\n"+strings.Join(all, "\n")+"\n")
	if err != nil {
		t.Fatal(err)
	}
	return lv
}

// fillGallery puts one of each enemy, item and shot into the room.
func fillGallery(w *world) {
	a := w.here()
	a.enemies = nil
	for k := range enemyKindCount {
		col, row := 1+int(k)%5*3, 3+int(k)/5*3
		if row > 10 {
			row = 10
		}
		e := w.newEnemy(spawn{kind: k, at: point{col, row}})
		e.kind, e.state = k, stateWalking
		a.enemies = append(a.enemies, e)
	}
	for i, s := range []enemyState{stateAsleep, stateShell, stateSquashed} {
		kind := enemyRolySlate
		if s == stateSquashed {
			kind = enemyClod
		}
		e := w.newEnemy(spawn{kind: kind, at: point{12 + i, 10}})
		e.state = s
		a.enemies = append(a.enemies, e)
	}
	for i := itemLoaf; i <= itemHeart; i++ {
		it := item{kind: i}
		it.w, it.h = itemWidth, itemHeight
		it.x, it.y = (8+int(i))*tileSize, 9*tileSize
		a.items = append(a.items, it)
	}
	for i := shotSpark; i <= shotRing; i++ {
		s := shot{kind: i}
		s.w, s.h = sparkSize, sparkSize
		if i == shotRing {
			s.w, s.h = ringWidth, ringHeight
		}
		s.x, s.y = (8+2*int(i))*tileSize, 7*tileSize
		a.shots = append(a.shots, s)
	}
}

// writeSnap writes what is on the screen as text and as a picture.
func writeSnap(t *testing.T, c *testContext, name string) {
	t.Helper()
	const cw, ch = 6, 12
	w, h := c.term.Width(), c.term.Height()
	img := image.NewRGBA(image.Rect(0, 0, w*cw, h*ch))
	rgb := func(col gp.Color) color.RGBA { return color.RGBA{col.R, col.G, col.B, 255} }
	var text strings.Builder
	for y := range h {
		for x := range w {
			px := c.canvas.ZPixel(x, y).Px
			bg, _ := px.Bg()
			text.WriteRune(px.Char)
			for dy := range ch {
				for dx := range cw {
					col := bg
					switch {
					case px.Char == '▀':
						if dy < ch/2 {
							col = px.Fg
						}
					case px.Char != ' ' && dy >= 1 && dy < 11:
						if glyphDot(px.Char, dx/2, (dy-1)/2) {
							col = px.Fg
						}
					}
					img.SetRGBA(x*cw+dx, y*ch+dy, rgb(col))
				}
			}
		}
		text.WriteByte('\n')
	}
	if err := os.WriteFile(filepath.Join(*snapDir, name+".txt"), []byte(text.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(*snapDir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
