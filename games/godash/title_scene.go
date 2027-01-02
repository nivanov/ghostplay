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
	"fmt"
	"strings"
	"time"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/particles"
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

const titleID = "title"

// choice is the start of a game that the player chooses on the title screen.
type choice struct {
	sets   []*caveSet
	set    int // Index in sets.
	cave   int // Index in the caves of the set where a game can start, see [caveSet.starts].
	level  int // From 0.
	column int // What the player changes now, see change.
}

const numColumns = 3

// move goes to the next or the last of the 3 things that can be chosen.
func (c *choice) move(by int) { c.column = (c.column + by + numColumns) % numColumns }

// change changes the current one.
func (c *choice) change(by int) {
	next := func(v, n int) int { return (v + by + n) % n }
	switch c.column {
	case 0:
		c.set = next(c.set, len(c.sets))
		c.cave = min(c.cave, len(c.caveSet().starts())-1)
	case 1:
		c.cave = next(c.cave, len(c.caveSet().starts()))
	case 2:
		c.level = next(c.level, numLevels)
	}
}

func (c *choice) caveSet() *caveSet { return c.sets[c.set] }

// caveIndex returns the index of the cave in the set.
func (c *choice) caveIndex() int { return c.caveSet().starts()[c.cave] }

// demoCave plays by itself on the title screen: flies fly around, boulders come through the slime, and the
// amoeba grows. In the middle there is something to see even in the smallest window.
const demoCave = `[BDCFF]
[cave]
Name=Demo
CaveScheduling=bd1
CaveDelay=6 6 6 6 6
RandSeed=10 11 12 13 14
RandomFill=BOULDER 44 DIAMOND 16 SPACE 24 DIRT 0
SlimePermeabilityC64=31
AmoebaTime=30
[objects]
FillRect=1 1 3 3 STEELWALL SPACE
Point=2 2 INBOX
Point=38 20 OUTBOX
FillRect=9 7 14 13 WALL SPACE
FillRect=11 9 12 11 WALL
Point=10 8 FIREFLYl
Point=13 12 FIREFLYr
FillRect=15 3 19 9 WALL BOULDER
FillRect=15 9 19 19 WALL SPACE
Line=16 9 18 9 SLIME
FillRect=20 8 27 12 DIRT
Raster=21 9 3 2 3 2 DIAMOND
Point=24 10 AMOEBA
FillRect=29 7 34 13 WALL SPACE
FillRect=31 9 32 11 WALL
Point=30 8 BUTTERFLYr
Point=33 12 BUTTERFLYl
Line=20 14 27 14 MAGICWALL
Line=20 7 27 7 WALL
[/objects]
[/cave]
[/BDCFF]
`

const (
	logoH      = 6
	mapRows    = mapH / 2 // The small map has 2 cells in each character.
	panelW     = 80
	promptH    = 1
	demoRow    = 10 // The row in the middle of the demo.
	demoColumn = 21
	demoTime   = 50 * gp.FPS
)

// titleKeys are the keys on the title screen.
var titleKeys = [][2]string{
	{"Arrows WASD", "Move"},
	{"Shift+WASD", "Take without moving"},
	{"Tab", "Step or run mode"},
	{"C", "Stop"},
	{"P  R  N", "Pause, give up, skip"},
	{"Ctrl-A  Q", "Sound, quit"},
}

// titleScene shows the title until the player starts or continues a game.
type titleScene struct {
	*gp.BaseScene
	objs   []gp.SceneObject
	choice choice
	snd    *audio
	game   *game // The last one, or nil.

	logo     *gp.Image
	demo     *caveView
	demoSeed uint32
	demoAge  int
	last     time.Time
	shownAt  int // Tick when the scene was shown.
	screen   gp.Rect
	fadeOut  *gp.FadeOutShader
	isNew    bool // Whether a new game starts after the fade.
	isGone   bool // Whether the logo is gone, because a game starts.

	// The small map of the chosen cave.
	mapOf     mapKey
	small     *cells
	smallSkin *skin
}

// mapKey is a cave and a level.
type mapKey struct{ set, cave, level int }

// titleSprite draws the title screen and moves everything on it.
type titleSprite struct {
	*gp.CanvasSprite
	scene *titleScene
}

// Update implements [gp.SceneObject].
func (s *titleSprite) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	s.scene.update(ctx)
}

func newTitleScene(ch choice, snd *audio) *titleScene {
	s := &titleScene{choice: ch, snd: snd, logo: fonts.ANSIShadow().Render("GODASH", logoColor).TrimBg()}
	s.demo = newCaveView(newDemoWorld(0), newSkin(demoScheme()))
	s.fadeOut = gp.NewFadeOutShader(gp.DurationShaderOptions{
		EntireFrame: true, Duration: fadeTime, BgPx: bgPx, OnFinish: s.open,
	})
	key := func(f func(), keys ...gp.KeyboardKey) gp.SceneObject {
		return gp.NewKeySprite(func(gp.SceneObjectContext) { f() }, keys...)
	}
	s.objs = []gp.SceneObject{
		&titleSprite{gp.NewCanvasSprite("screen", s.draw, nil), s},
		s.demo.sparks,
		gp.NewOffScreenSprite("shaders", []gp.Shader{newWaveShader(s.demo.fx), s.fadeOut}),
		newQuitSprite(),
		key(s.toggleAudio, gp.KeyCtrlA),
		key(func() { s.choice.move(-1) }, gp.KeyUp, gp.KeyLoW, gp.KeyUpW),
		key(func() { s.choice.move(1) }, gp.KeyDown, gp.KeyLoS, gp.KeyUpS),
		key(func() { s.choice.change(-1) }, gp.KeyLeft, gp.KeyLoA, gp.KeyUpA),
		key(func() { s.choice.change(1) }, gp.KeyRight, gp.KeyLoD, gp.KeyUpD),
		// Not Space: it leads here from the game, and would go right back when it is held down.
		key(func() { s.start(!s.canContinue()) }, gp.KeyEnter),
		key(func() {
			if s.canContinue() {
				s.start(true)
			}
		}, gp.KeyLoN, gp.KeyUpN),
	}
	s.BaseScene = gp.NewScene(titleID, gp.Dim{}, screenPx, s.objs...)
	return s
}

// demoScheme returns the colors of the demo. They fit to the dark blue of the screen.
func demoScheme() scheme {
	s, _ := parseScheme([]string{"00", "a4", "26", "2e", "d4", "66"})
	s.bg = screenColor
	return s
}

func newDemoWorld(seed uint32) *world {
	set, err := parseCaves("demo", demoCave)
	if err != nil {
		panic("godash: " + err.Error()) // The text above is wrong.
	}
	return newWorld(set.caves[0], int(seed%numLevels), seed)
}

// OnActivate implements [gp.Scene].
func (s *titleScene) OnActivate() {
	s.isGone = false
	s.shownAt = s.demo.fx.Tick()
	s.demo.fx.Clear()
	s.startMusic()
}

// OnDeactivate implements [gp.Scene].
func (s *titleScene) OnDeactivate() { s.snd.stop(fadeTime) }

func (s *titleScene) startMusic() { s.snd.loop(s.snd.intro, true, musicFade) }

func (s *titleScene) toggleAudio() {
	s.snd.toggle()
	s.startMusic()
}

// canContinue reports whether the player has left a game that isn't over.
func (s *titleScene) canContinue() bool { return s.game != nil && !s.game.round.isOver() }

// start blows up the logo and starts a new game or continues the last one.
func (s *titleScene) start(isNew bool) {
	if s.isGone {
		return
	}
	s.isGone, s.isNew = true, isNew
	s.fadeOut.Start()
	fx := s.demo.fx
	x0, y0 := s.logoPos()
	cx, cy := float32(x0)+float32(s.logo.Width())/2, float32(y0)+logoH/2
	for x, y := range gp.NewRect(0, 0, s.logo.Dim()).Points() {
		if px := s.logo.Pixel(x, y); px.IsXRay() || px.Char == ' ' {
			continue
		}
		px, py := float32(x0+x)+0.5, float32(y0+y)+0.5
		fx.Add(particles.Particle{
			X: px, Y: py, VX: (px-cx)*0.03 + gp.RandFloat(-0.4, 0.4), VY: (py-cy)*0.08 + gp.RandFloat(-0.4, 0.2), Gravity: 0.03,
			Life: int(gp.RandFloat(12, 26)), Chars: "#@*+.", Colors: fireColors, Z: fxZ,
		})
	}
	fx.Wave(cx, cy, 90, fireLight, 3, 16)
}

// open goes to the game.
func (s *titleScene) open(ctx gp.SceneObjectContext) {
	if s.isNew {
		if s.game != nil && s.game.scene != nil {
			ctx.DeleteScene(s.game.scene.ID())
		}
		s.game = newGame(s.choice.caveSet(), s.choice.caveIndex(), s.choice.level, s.snd)
	}
	if s.game.scene == nil {
		ctx.AddScene(s.game.newScene())
	}
	ctx.SwitchScene(s.game.scene.ID())
}

// demoRows returns how many rows of the demo are visible, in cells.
func (s *titleScene) demoRows() int {
	return min((s.screen.Height()-logoH-mapRows-promptH-3*s.gap())/cellH, mapH-2)
}

// gap returns the number of empty rows above and below the logo and below the demo.
func (s *titleScene) gap() int {
	if s.screen.Height() < 28 {
		return 0
	}
	return 1
}

// top returns the row of the logo.
func (s *titleScene) top() int {
	return max((s.screen.Height()-logoH-s.demoRows()*cellH-mapRows-promptH-3*s.gap())/2, 0) + s.gap()
}

func (s *titleScene) logoPos() (x, y int) { return (s.screen.Width() - s.logo.Width()) / 2, s.top() }

// placeDemo shows as much of the demo as there is space for.
func (s *titleScene) placeDemo() {
	w, h := min(s.screen.Width()/cellW, mapW), s.demoRows()
	left := min(max(demoColumn-w/2, 0), mapW-w)
	top := min(max(demoRow-h/2, 0), mapH-h)
	s.demo.world.cave.visible = [4]int{left, top, left + w - 1, top + h - 1}
	sp := s.demo.sprite
	sp.x0, sp.y0 = (s.screen.Width()-w*cellW)/2, s.top()+logoH+s.gap()
	sp.clip = gp.NewRect(sp.x0, sp.y0, gp.MustDim(w*cellW, h*cellH))
	s.demo.frame = sp.clip
}

// update moves everything on the screen.
func (s *titleScene) update(ctx gp.SceneObjectContext) {
	d := s.demo
	s.screen = ctx.Canvas().Rect()
	s.placeDemo()
	d.fx.Update()
	d.sprite.tick++
	s.demoAge++
	now := ctx.FrameStart()
	delta := now.Sub(s.last)
	s.last = now
	d.sprite.covered = max(1-float32(s.demoAge)/uncoverTime, float32(s.demoAge-demoTime)/coverTime, 0)
	if s.demoAge > demoTime+coverTime {
		s.demoSeed++
		s.demoAge = 0
		d.setWorld(newDemoWorld(s.demoSeed))
		s.placeDemo()
	}
	if s.demoAge > startTime && d.runTick(delta, func() action { return action{} }) {
		for _, e := range d.world.events {
			if e.kind != evBorn && e.kind != evTimeout {
				d.showEffects(ctx, e)
			}
		}
		d.fx.Waves().LimitShake(0) // It would also shake the text.
	}
	d.animate(false)
	if x, y := s.logoPos(); !s.isGone && chance(0.15) {
		d.fx.Sparkle(float32(x)+gp.RandFloat(0, float32(s.logo.Width())), float32(y)+gp.RandFloat(0, logoH), []gp.Color{white, fireColors[2], logoColor}, fxZ)
	}
}

func (s *titleScene) draw(ctx gp.SceneObjectContext) {
	c, d := ctx.Canvas(), s.demo
	d.sprite.Render(ctx)
	d.light.shade(c, d.frame, 1, 0, 0)
	if x, y := s.logoPos(); !s.isGone {
		drawLogo(c, s.logo, x, y, d.fx.Tick()-s.shownAt)
	}
	y0 := s.top() + logoH + s.demoRows()*cellH + 2*s.gap()
	x0 := (s.screen.Width() - panelW) / 2
	s.drawChoice(c, x0+2, y0)
	s.drawMap(c, x0+panelW-mapW-1, y0)

	prompt := "Press ENTER to start"
	if s.canContinue() {
		prompt = "Press ENTER to continue the game or N to start a new one"
	}
	blink := 0.5 + 0.5*sin(float32(d.fx.Tick())*0.2)
	c.DrawPixels(gp.StyledString(prompt, gp.MixColors(dimColor, lampColor, blink)), (s.screen.Width()-len(prompt))/2, y0+mapRows, dialogZ)
}

// drawChoice draws what the player can choose, and the keys.
func (s *titleScene) drawChoice(c *gp.Canvas, x, y int) {
	text := func(str string, fg gp.Color, dx, dy int) { c.DrawPixels(gp.StyledString(str, fg), x+dx, y+dy, dialogZ) }
	set, i := s.choice.caveSet(), s.choice.caveIndex()
	_, name, ok := strings.Cut(set.caves[i].name, ": ") // Without the letter of the cave.
	if !ok {
		name = set.caves[i].name
	}
	rows := [numColumns][3]string{
		{"Game", set.name[max(len(set.name)-1, 0):], ""},
		{"Cave", set.label(i), name},
		{"Level", fmt.Sprint(s.choice.level + 1), fmt.Sprintf("%d diamonds, %d s", set.caves[i].diamonds[s.choice.level], set.caves[i].time[s.choice.level])},
	}
	if len(s.choice.sets) == 1 {
		rows[0][1], rows[0][2] = "1", set.name
	}
	for j, r := range rows {
		label, value := dimColor, textColor
		if j == s.choice.column {
			label, value = lampColor, lampColor
			text("<", lampColor, 7, j)
			text(">", lampColor, 13, j)
		}
		text(r[0], label, 0, j)
		text(fmt.Sprintf("%2s", r[1]), value, 9, j)
		if runes := []rune(r[2]); len(runes) > 20 {
			r[2] = string(runes[:20])
		}
		text(r[2], textColor, 16, j)
	}
	for j, k := range titleKeys {
		text(k[0], lampColor, 0, numColumns+1+j)
		text(k[1], textColor, 16, numColumns+1+j)
	}
	last := "Inspired by Boulder Dash (1984)"
	if !s.snd.isOn() {
		last = "Sound off"
	}
	text(last, dimColor, 0, mapRows-1)
}

// drawMap draws a small map of the chosen cave in its colors.
func (s *titleScene) drawMap(c *gp.Canvas, x0, y0 int) {
	set, i := s.choice.caveSet(), s.choice.caveIndex()
	if want := (mapKey{s.choice.set, i, s.choice.level}); s.mapOf != want || s.small == nil {
		s.mapOf = want
		s.small, _ = set.caves[i].build(s.choice.level)
		s.smallSkin = newSkin(set.scheme(i))
	}
	color := func(x, y int) gp.Color { return s.smallSkin.mapColor(s.small[y*mapW+x], s.demo.fx.Tick()) }
	for y := range mapRows {
		for x := range mapW {
			c.DrawPixel(gp.NewPixelBg('▀', color(x, 2*y), color(x, 2*y+1)), x0+x, y0+y, dialogZ)
		}
	}
}

// mapColor returns the color of an element on the small map.
func (k *skin) mapColor(e element, tick int) gp.Color {
	blink := func(c gp.Color) gp.Color { return gp.MixColors(k.bg, c, 0.6+0.4*sin(float32(tick)*0.2)) }
	switch {
	case e == elSpace:
		return k.bg
	case e == elDirt:
		return k.dirtBg[0]
	case e == elSteel:
		return k.steelBg
	case e.isBoulder():
		return gp.MixColors(k.c2, k.c3, 0.35)
	case e.isDiamond():
		return k.c3.Lighter(0.5)
	case e.isFirefly() || e.isButterfly():
		return blink(k.c3)
	case e == elAmoeba:
		return k.amoeba
	case e == elSlime:
		return k.slime
	case e == elInbox:
		return blink(minerColor)
	case e == elExitClosed:
		return blink(exitColor)
	default:
		return k.wallBg
	}
}
