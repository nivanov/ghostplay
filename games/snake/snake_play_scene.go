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
	"math"
	"slices"
	"strconv"
	"time"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/particles"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

const (
	winScore  = 100
	initSpeed = 0.5   // In cells per frame.
	speedUp   = 0.002 // For each yam.
)

const (
	burnTime    = 14 // Frames from a crash to the first explosion.
	explodeTime = 40 // Frames in which all cells of the snake explode.
	lostDelay   = burnTime + explodeTime + 8
	wonDelay    = 45
)

var yelps = []string{"Yam", "Tasty", "Num", "Okay", "Nice", "Right", "Bam", "Wow", "Yep", "Yes"}

func endImage(title string, color gp.Color, score, size int) *gp.Image {
	return dialogImage(title, color,
		fmt.Sprintf("Yams      %d of %d", score, winScore),
		fmt.Sprintf("Length    %d", size),
		"",
		"[Space]   Continue",
		"[Ctrl+A]  Sound on and off",
		"[Ctrl+Q]  FPS overlay",
		"[Q]       Quit",
	)
}

func scoreImage(score int) *gp.Image {
	return fonts.ANSIRegular().Render(strconv.Itoa(score), white).TrimBg()
}

// playScene is one round of the game. The title scene creates a new one for each round.
type playScene struct {
	*gp.BaseScene
	objs  []gp.SceneObject
	snd   *audio
	score int
	over  bool // Whether the round has ended, with a win or a loss.

	snake   *snake
	yam     *yamSprite
	fx      *particles.Effects
	garden  *garden
	scoreH  int // Rows of the status line.
	digits  *gp.Image
	yelp    *yelp // The last one. It is nil at first.
	pop     int   // Frames for which the score still shines.
	endAge  int   // Frames since the end of the round.
	won     *dialogSprite
	lost    *dialogSprite
	fadeOut *gp.FadeOutShader
}

func newPlayScene(dim gp.Dim, snd *audio) *playScene {
	s := &playScene{
		snd:    snd,
		yam:    newYam(),
		fx:     particles.NewEffects(),
		digits: scoreImage(0),
		won:    newDialog(nil),
		lost:   newDialog(nil),
		fadeOut: gp.NewFadeOutShader(gp.DurationShaderOptions{
			EntireFrame: true,
			Duration:    500 * time.Millisecond,
			BgPx:        bgPx,
			OnFinish:    func(ctx gp.SceneObjectContext) { ctx.DeleteAndSwitchScene("title") },
		}),
	}
	// The field is inside the border, which is 2 columns wide and 1 row high. The score is above it.
	s.scoreH = s.digits.Height()
	field := gp.RectFromPoints(
		gp.Int2{X: 2, Y: s.scoreH + 1}, gp.Int2{X: dim.Width() - 3, Y: dim.Height() - 2},
	)
	s.snake = newSnake(s, dim, field)
	s.garden = newGarden(field)
	s.dropYam()
	look := lookShaders(s.fx, shaders.RGB{R: 0.8, G: 0.8, B: 0.86}, s.addLights)

	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	s.objs = []gp.SceneObject{
		gp.NewOffScreenSprite("", append(look, fadeIn, s.fadeOut)),
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
		gp.NewCanvasSprite("field", func(ctx gp.SceneObjectContext) { s.garden.draw(ctx.Canvas()) }, nil),
		gp.NewCanvasSprite("border", s.drawBorder, nil),
		gp.NewCanvasSprite("hud", s.drawHUD, nil),
		s.snake,
		s.yam,
		gp.NewCanvasSprite("yelp", func(ctx gp.SceneObjectContext) { s.yelp.draw(ctx.Canvas()) }, nil),
		gp.NewUpdateSprite(s.animate),
		s.fx.NewSprite("particles"),
		s.won,
		s.lost,
	}
	s.BaseScene = gp.NewScene("play", dim, bgPx, s.objs...)
	return s
}

// yamSprite is the yam in the field. It is as large as its image, which has no pixels.
type yamSprite struct {
	*gp.ImageSprite
	field gp.Rect
	tick  int
}

func newYam() *yamSprite {
	blank := gp.ImageFromPixels([]gp.Pixel{gp.XRayPixel, gp.XRayPixel})
	return &yamSprite{ImageSprite: gp.NewImageSprite(blank, gp.SpriteOptions{ID: "yam", Z: yamZ})}
}

// Render implements [gp.SceneObject].
func (y *yamSprite) Render(ctx gp.SceneObjectContext) {
	drawYam(ctx.Canvas(), y.field, y.X(), y.Y(), y.tick)
}

// drawBorder draws the border around the field. Two lights run around it, and the part next to the head
// of the snake is red.
func (s *playScene) drawBorder(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	w, h := c.Width(), c.Height()-s.scoreH
	length := 2 * (w + 2*h) // In columns, like all distances here.
	start := s.fx.Tick() / 2 * 3 % length
	head := s.snake.cells[0]
	for x, y := range gp.NewRect(0, s.scoreH, gp.MustDim(w, h)).Points() {
		dy := y - s.scoreH
		pos := 0 // Clockwise from the top left corner.
		switch {
		case dy == 0:
			pos = x
		case x >= w-2:
			pos = w + 2*dy
		case dy == h-1:
			pos = w + 2*h + w - x
		case x < 2:
			pos = 2*w + 2*h + 2*(h-dy)
		default:
			continue
		}
		color := shaders.Mix(borderColor, gp.ColorBlack, 0.25*float32((x/4+dy)%2))
		behind := (start - pos + 2*length) % (length / 2) // The lights are on opposite sides.
		color = shaders.Mix(color, yamColor, 0.9-float32(behind)/40)
		dist := max(float32(x-head.X*2), float32(head.X*2-x)) + 2*max(float32(y-head.Y), float32(head.Y-y))
		color = shaders.Mix(color, tongueColor, 1-dist/12)
		c.DrawPixel(gp.NewPixelBg('▀', shaders.Mix(color, white, 0.22), color), x, y, borderZ)
	}
}

// drawHUD draws the score above the field.
func (s *playScene) drawHUD(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	w := c.Width()
	for x, y := range gp.NewRect(0, 0, gp.MustDim(w, s.scoreH)).Points() {
		bg := shaders.Mix(shaders.Mix(dialogColor, bodyColors[1], 0.16), dialogColor, float32(y)/float32(s.scoreH))
		c.DrawPixel(gp.NewPixelBg(' ', bg, bg), x, y, hudZ)
	}
	x0 := (w - s.digits.Width()) / 2
	for x, y := range s.digits.Rect().Points() {
		if px := s.digits.Pixel(x, y); !px.IsXRay() && px.Char != ' ' {
			fg := shaders.Mix(shaders.Gradient(logoColors, float32(y)/float32(s.scoreH)), white, float32(s.pop)/popTime)
			c.DrawPixel(gp.NewPixel(px.Char, fg), x0+x, y, hudZ)
		}
	}
	text := func(str string, fg gp.Color, x, y int) { c.DrawPixels(gp.StyledString(str, fg), x, y, hudZ) }
	text("LENGTH", dimColor, 3, 1)
	text(strconv.Itoa(len(s.snake.cells)), textColor, 11, 1)
	text("SPEED", dimColor, 3, 3)
	text(fmt.Sprintf("x%.2f", s.snake.speed/initSpeed), textColor, 11, 3)

	right := w - 3 - barW
	text("YAMS", dimColor, right, 1)
	goal := fmt.Sprintf("%d / %d", s.score, winScore)
	text(goal, textColor, right+barW-len(goal), 1)
	part := float32(s.score) / winScore * barW
	for i := range barW {
		color := shaders.Mix(dialogColor, white, 0.14)
		if float32(i) < part {
			color = shaders.Gradient(logoColors[1:], float32(i)/barW)
			if (s.fx.Tick()/2-i)%30 == 0 {
				color = shaders.Mix(color, white, 0.6)
			}
		}
		c.DrawPixel(gp.NewPixel('▄', color), right+i, 2, hudZ)
		c.DrawPixel(gp.NewPixel('▀', shaders.Mix(color, gp.ColorBlack, 0.25)), right+i, 3, hudZ)
	}
}

const (
	barW    = 20
	popTime = 14 // In frames.
)

// yelp is a word that flies up where the snake has eaten a yam.
type yelp struct {
	img  *gp.Image
	x, y float32
	age  int
}

const yelpTime = 32 // In frames.

// newYelp returns a random one that fits into the field.
func newYelp(x, y int, field gp.Rect) *yelp {
	img := fonts.Chunky().Render(gp.Rand(yelps)+"!", gp.Rand(yelpColors)).TrimBg()
	return &yelp{
		img: img,
		x:   float32(max(min(x-img.Width()/2, field.XMax()-img.Width()), field.X+1)),
		y:   float32(min(y-img.Height()-1, field.YMax()-img.Height())),
	}
}

func (y *yelp) update() {
	if y != nil {
		y.age++
		y.y -= 0.35 * (1 - float32(y.age)/yelpTime)
	}
}

// draw lets the color fade into whatever is behind the word.
func (y *yelp) draw(c *gp.Canvas) {
	if y == nil || y.age >= yelpTime {
		return
	}
	part := float32(y.age) / yelpTime
	for dx, dy := range y.img.Rect().Points() {
		px, x, y := y.img.Pixel(dx, dy), floor(y.x)+dx, floor(y.y)+dy
		if px.IsXRay() || px.Char == ' ' || !c.Rect().Contains(x, y) {
			continue
		}
		bg, _ := c.ZPixel(x, y).Px.Bg()
		c.DrawPixel(px.WithFg(shaders.Mix(shaders.Mix(px.Fg, white, 1-4*part), bg, part*part)), x, y, fxZ)
	}
}

// animate moves everything that is only there to be looked at.
func (s *playScene) animate(gp.SceneObjectContext) {
	s.fx.Update()
	s.yam.tick++
	s.yelp.update()
	s.pop = max(s.pop-1, 0)
	sn := s.snake
	if !s.over {
		s.garden.update(sn.cells)
		sn.yams.update(len(sn.cells))
		return
	}
	s.garden.update(nil)
	s.endAge++
	if !sn.dead {
		if s.endAge%16 == 1 {
			f := sn.field
			s.fx.Firework(gp.RandFloat(float32(f.X+4), float32(f.XMax()-4)), float32(f.YMax()), fireColors[1:4], fxZ)
		}
		if s.endAge == wonDelay {
			s.won.show()
		}
		return
	}
	n := len(sn.cells)
	for target := (s.endAge - burnTime) * n / explodeTime; sn.gone < min(target, n); sn.gone++ {
		explodeCell(s.fx, sn.cells[sn.gone], shaders.Gradient(bodyColors, float32(sn.gone)/float32(n)))
		s.fx.Shake(2)
	}
	if s.endAge == lostDelay {
		s.lost.show()
	}
}

func (s *playScene) addLights(m *shaders.LightMap) {
	if s.snake.gone == 0 {
		headLight(m, s.snake.cells[0])
	}
	if s.yam.IsVisible() {
		yamLight(m, s.yam.X(), s.yam.Y(), s.yam.tick)
	}
}

func (s *playScene) OnActivate() {
	if s.snd.on {
		s.startMusic()
	}
}

func (s *playScene) OnDeactivate() { s.stopAudio() }

func (s *playScene) startMusic() { s.snd.music.Loop(2 * time.Second) }

func (s *playScene) stopAudio() {
	for _, snd := range []*gp.Sound{s.snd.music, s.snd.yam, s.snd.won, s.snd.lost} {
		snd.Stop(0)
	}
}

func (s *playScene) toggleAudio() {
	s.snd.on = !s.snd.on
	if s.snd.on {
		s.startMusic()
	} else {
		s.stopAudio()
	}
}

// dropYam moves the yam to a random position in the field.
func (s *playScene) dropYam() {
	f := s.snake.field
	s.yam.field = f
	s.yam.SetXY(gp.RandInt(f.X, f.XMax()-2), gp.RandInt(f.Y, f.YMax()))
	growEffects(s.fx, s.yam.X(), s.yam.Y())
}

// eatYam adds a point. It returns false if this was the last yam.
func (s *playScene) eatYam() bool {
	s.score++
	s.digits = scoreImage(s.score)
	s.pop = popTime
	s.snake.yams = append(s.snake.yams, 0)
	eatEffects(s.fx, s.yam.X(), s.yam.Y())
	if s.score%10 == 0 {
		s.fx.Firework(float32(s.yam.X()), float32(s.yam.Y()), fireColors[1:4], fxZ)
	}
	if s.snd.on {
		s.snd.yam.Replay(0)
	}

	s.yelp = newYelp(s.yam.X(), s.yam.Y(), s.snake.field)

	won := s.score == winScore
	if won {
		s.won.img = endImage("YOU WON", leafColor, s.score, len(s.snake.cells))
		s.endRound(s.snd.won)
	} else {
		s.dropYam()
	}
	return !won
}

// endRound ends the round. The dialog appears later, in animate.
func (s *playScene) endRound(snd *gp.Sound) {
	s.over = true
	s.yam.SetVisible(false)
	s.snd.music.Stop(time.Second)
	if s.snd.on {
		snd.Replay(time.Second)
	}
}

// snake is the sprite of the snake. It moves in cells that are 2 columns wide and 1 row high, so that
// they look like squares.
type snake struct {
	*gp.CanvasSprite
	scene  *playScene
	field  gp.Rect   // Where the snake can move, in characters.
	cells  []gp.Int2 // From the head to the tail.
	x, y   float32   // Exact position of the head.
	dx, dy float32   // How far the head moves on each frame. One of them is 0.
	speed  float32
	ateYam bool // Whether the snake grows on its next step.
	dead   bool

	yams swallowed // Only for the looks.
	gone int       // How many cells have exploded.
}

// newSnake returns a snake in the center that moves right or down.
func newSnake(scene *playScene, dim gp.Dim, field gp.Rect) *snake {
	s := &snake{
		CanvasSprite: gp.NewCanvasSprite("snake", nil, nil),
		scene:        scene,
		field:        field,
		speed:        initSpeed,
	}
	x, y := (dim.Width()-1)/2/2, (dim.Height()-1)/2
	for i := 5; i >= 0; i-- {
		s.cells = append(s.cells, gp.Int2{X: x + i, Y: y})
	}
	s.x, s.y = float32(s.cells[0].X), float32(s.cells[0].Y)
	if gp.CoinFlip() {
		s.dx = s.speed
	} else {
		s.dy = s.speed
	}
	return s
}

func (s *snake) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)
	sc := s.scene
	switch {
	case sc.over:
		if ctx.IsKeyPressed(gp.KeySpace) && !sc.fadeOut.IsActive() {
			sc.snd.won.Stop(500 * time.Millisecond)
			sc.snd.lost.Stop(500 * time.Millisecond)
			sc.fadeOut.Start()
		}
	case s.hasCrashed():
		s.dead = true
		sc.lost.img = endImage("YOU LOST", tongueColor, sc.score, len(s.cells))
		sc.endRound(sc.snd.lost)
		x, y := float32(s.cells[0].X*2)+1, float32(s.cells[0].Y)+0.5
		sc.fx.Shake(12)
		sc.fx.Flash(x, y, 50, shaders.ToRGB(tongueColor).Scale(1.4), 16)
		sc.fx.Wave(x, y, 60, shaders.ToRGB(tongueColor), 2, 20)
	default:
		s.move()
		s.turn(ctx)
	}
}

// hasCrashed reports whether the head is on the body or on the border.
func (s *snake) hasCrashed() bool {
	if slices.Contains(s.cells[1:], s.cells[0]) {
		return true
	}
	// x is the left column of the head. The exact position can be half a cell before the drawn one.
	x, y := round(s.x*2), round(s.y)
	return x < s.field.X-1 || x > s.field.XMax()-1 || y < s.field.Y || y > s.field.YMax()
}

func (s *snake) move() {
	s.x += s.dx
	s.y += s.dy
	head, yam := s.cells[0], s.scene.yam
	if d := yam.X() - head.X*2; yam.Y() == head.Y && -1 <= d && d <= 1 {
		s.speed += speedUp
		if s.scene.eatYam() {
			s.ateYam = true
		}
	}
	next := gp.Int2{X: round(s.x), Y: round(s.y)}
	if next == head {
		return
	}
	if !s.ateYam {
		s.cells = s.cells[:len(s.cells)-1]
	}
	s.ateYam = false
	s.cells = slices.Insert(s.cells, 0, next)
}

// turn turns the snake if the player has pressed a key. It can't go back.
func (s *snake) turn(ctx gp.SceneObjectContext) {
	ev, ok := ctx.KeyboardEvent()
	if !ok {
		return
	}
	switch ev.Key {
	case gp.KeyLoW, gp.KeyUp:
		if s.dy == 0 {
			s.dx, s.dy = 0, -s.speed
		}
	case gp.KeyLoS, gp.KeyDown:
		if s.dy == 0 {
			s.dx, s.dy = 0, s.speed
		}
	case gp.KeyLoA, gp.KeyLeft:
		if s.dx == 0 {
			s.dx, s.dy = -s.speed, 0
		}
	case gp.KeyLoD, gp.KeyRight:
		if s.dx == 0 {
			s.dx, s.dy = s.speed, 0
		}
	}
}

// Render implements [gp.SceneObject].
func (s *snake) Render(ctx gp.SceneObjectContext) {
	look := snakeLook{tick: s.scene.fx.Tick(), yams: s.yams, isDead: s.dead, gone: s.gone, isParty: s.scene.over && !s.dead}
	switch {
	case s.dx > 0:
		look.dir.X = 1
	case s.dx < 0:
		look.dir.X = -1
	case s.dy < 0:
		look.dir.Y = -1
	default:
		look.dir.Y = 1
	}
	if s.dead {
		look.tick = s.scene.endAge
	}
	drawSnake(ctx.Canvas(), s.field, s.cells, look)
}

func round(f float32) int { return int(math.Round(float64(f))) }
