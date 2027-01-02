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
	"math/rand/v2"
	"runtime"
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
	winScore       = 10
	playerSpeed    = 1.2 // In rows per frame, while a key is held down.
	playerStep     = 1.0 // In rows, for a single key press.
	boostFactor    = 1.5
	npcReactChance = 0.95 // How often the computer moves its paddle.

	popTime  = 20 // Frames for which a new point shines.
	hitTime  = 8  // Frames for which a paddle shines after a hit.
	endDelay = 40 // Frames from the last point to the dialog.
)

// speeds are the speeds of the ball and of the paddle of the computer. Both get faster with each
// point of the player.
type speeds struct{ ball, npc float64 }

var (
	initSpeeds = speeds{ball: 0.9, npc: 0.7}
	speedUp    = speeds{ball: 0.05, npc: 0.06}
)

func init() {
	if runtime.GOOS == "windows" {
		initSpeeds = speeds{ball: 0.8, npc: 0.6}
		speedUp = speeds{ball: 0.045, npc: 0.045}
	}
}

var serveImg = dialogImage("PLAYER 1 READY", lampColor,
	"[Space]   Serve the ball",
	"[Ctrl+A]  Sound on and off",
	"[Ctrl+Q]  FPS overlay",
	"[Q]       Quit",
)

func endImage(title string, color gp.Color, player, npc int) *gp.Image {
	return dialogImage(title, color,
		fmt.Sprintf("You       %d", player),
		fmt.Sprintf("Computer  %d", npc),
		"",
		"[Space]   Continue",
		"[Ctrl+A]  Sound on and off",
		"[Ctrl+Q]  FPS overlay",
		"[Q]       Quit",
	)
}

func scoreImage(score int) *gp.Image {
	return fonts.ANSIShadow().Render(strconv.Itoa(score), white).TrimBg()
}

// blankImage returns an image without pixels, for sprites that draw themselves.
func blankImage(w, h int) *gp.Image { return gp.NewImage(gp.NewArray2D[gp.Pixel](gp.MustDim(w, h))) }

// playScene is the game. It starts over each time it is activated.
type playScene struct {
	*gp.BaseScene
	objs    []gp.SceneObject
	snd     *audio
	speeds  speeds
	playing bool // Whether the ball is moving. If not, the player has to serve, or the game is over.
	over    bool

	player, npc      *paddle
	ball             *ball
	boost            *gp.ImageSprite // Announces a boost.
	serve, won, lost *dialogSprite

	fx     *particles.Effects
	trail  trail
	endAge int // Frames since the end of the game.
}

func newPlayScene(snd *audio) *playScene {
	s := &playScene{
		snd:   snd,
		serve: newDialog(serveImg),
		won:   newDialog(nil),
		lost:  newDialog(nil),
		fx:    particles.NewEffects(),
	}
	s.player = newPaddle(s, "player", "YOU", playerColor, playerMove)
	s.npc = newPaddle(s, "npc", "CPU", npcColor, s.npcMove)
	s.ball = newBall(s)

	boostImg := fonts.Rectangles().Render("boost", white).TrimBg()
	s.boost = gp.NewImageSpriteFunc(boostImg, func(c *gp.Canvas) (x, y int) {
		return (c.Width() - boostImg.Width()) / 2, c.Height() - boostImg.Height() - 2
	}, gp.SpriteOptions{
		ID: "boost",
		Z:  fxZ,
		Shaders: []gp.Shader{gp.ShaderFunc(func(ctx gp.SceneObjectContext, r gp.Rect, _ bool) {
			s.burn(ctx.Canvas(), r)
		})},
	})

	fadeIn := shaders.NewFadeInShader(gp.DurationShaderOptions{
		EntireFrame: true,
		Duration:    time.Second,
		BgPx:        bgPx.WithChar(' '),
		AutoStart:   true,
	})
	look := lookShaders(s.fx, shaders.RGB{R: 0.78, G: 0.78, B: 0.84}, s.addLights)
	s.objs = []gp.SceneObject{
		newQuitSprite(),
		gp.NewKeySprite(func(gp.SceneObjectContext) { s.toggleAudio() }, gp.KeyCtrlA),
		gp.NewCanvasSprite("court", s.drawCourt, nil),
		s.npc,
		s.player,
		s.ball,
		s.boost,
		gp.NewUpdateSprite(s.control),
		gp.NewUpdateSprite(s.animate),
		s.fx.NewSprite("particles"),
		s.serve,
		s.lost,
		s.won,
		gp.NewOffScreenSprite("", append(look, fadeIn)),
	}
	s.BaseScene = gp.NewScene("play", gp.Dim{}, bgPx, s.objs...)

	return s
}

func (s *playScene) OnActivate() {
	s.playing, s.over = false, false
	s.speeds = initSpeeds
	s.player.setScore(0)
	s.npc.setScore(0)
	s.setBoost(false)
	s.fx.Clear()
	s.trail.clear()
	for _, d := range []*dialogSprite{s.serve, s.won, s.lost} {
		d.SetVisible(false)
	}
	if s.snd.on {
		s.startMusic()
	}
}

func (s *playScene) OnDeactivate() { s.stopAudio() }

func (s *playScene) startMusic() { s.snd.music.Loop(2 * time.Second) }

func (s *playScene) stopAudio() {
	a := s.snd
	for _, snd := range []*gp.Sound{a.music, a.paddle, a.wall, a.miss, a.boost, a.won, a.lost} {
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

// control waits for Space while the ball is not moving.
func (s *playScene) control(ctx gp.SceneObjectContext) {
	space := ctx.IsKeyPressed(gp.KeySpace)
	switch {
	case s.playing:
	case s.over:
		if space {
			ctx.SwitchScene("title")
		}
	default:
		// This is done on each frame, because the size of the terminal can change.
		c := ctx.Canvas()
		y := c.Height()/2 - s.player.Image().Height()/2
		s.player.moveTo(0, y)
		s.npc.moveTo(c.Width()-s.npc.Image().Width(), y)
		s.ball.moveTo(c.Width()-s.npc.Image().Width()-ballW-3, c.Height()/2)
		s.serve.show()
		if space {
			s.serve.SetVisible(false)
			s.ball.angle = randServeAngle()
			s.playing = true
			s.snd.play(s.snd.paddle)
		}
	}
}

// setBoost turns the boost of the ball on or off.
func (s *playScene) setBoost(on bool) {
	s.ball.isBoosted = on
	s.boost.SetVisible(on)
	if on {
		s.snd.play(s.snd.boost)
	} else {
		s.snd.boost.Stop(0)
	}
}

// addPoint gives a point to p, which is the player or the computer.
func (s *playScene) addPoint(p *paddle) {
	s.playing = false
	s.setBoost(false)
	s.snd.play(s.snd.miss)
	p.setScore(p.score + 1)
	p.pop = popTime
	x := float32(s.ball.X()) + ballW/2.0
	missEffects(s.fx, x, float32(s.ball.Y())+ballH/2.0, p.color)
	if p == s.player {
		s.speeds.ball += speedUp.ball
		s.speeds.npc += speedUp.npc
	}
	if p.score < winScore {
		return
	}

	s.over = true
	s.endAge = 0
	s.lost.img = endImage("YOU LOST", lostColor, s.player.score, s.npc.score)
	s.won.img = endImage("YOU WON", winColor, s.player.score, s.npc.score)
	snd := s.snd.lost
	if p == s.player {
		snd = s.snd.won
	}
	s.snd.music.Stop(500 * time.Millisecond)
	if s.snd.on {
		snd.Replay(3 * time.Second)
	}
}

// animate moves everything that is only there to be looked at, and shows the dialog at the end.
func (s *playScene) animate(ctx gp.SceneObjectContext) {
	s.fx.Update()
	for _, p := range []*paddle{s.player, s.npc} {
		p.hit, p.pop = max(p.hit-1, 0), max(p.pop-1, 0)
	}
	if !s.playing {
		s.trail.clear()
	} else {
		s.trail.add(float32(s.ball.X()), float32(s.ball.Y()))
		if s.ball.isBoosted {
			boostEffects(s.fx, s.ball.X(), s.ball.Y())
		}
	}
	if !s.over {
		return
	}
	s.endAge++
	hasWon := s.player.score >= winScore
	if hasWon && s.endAge%14 == 1 {
		c := ctx.Canvas()
		s.fx.Firework(gp.RandFloat(0.1, 0.9)*float32(c.Width()), float32(c.Height()-1), fireColors[1:4], fxZ)
	}
	if s.endAge >= endDelay {
		if hasWon {
			s.won.show()
		} else {
			s.lost.show()
		}
	}
}

func (s *playScene) addLights(m *shaders.LightMap) {
	if !s.over {
		ballLight(m, s.ball.X(), s.ball.Y(), s.ball.isBoosted)
	}
	for _, p := range []*paddle{s.player, s.npc} {
		paddleLight(m, p.X(), p.Y(), p.color, p.shine())
	}
}

// drawCourt draws everything that is behind the ball.
func (s *playScene) drawCourt(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	drawCourt(c, s.fx.Tick())
	s.player.drawScore(c, c.Width()/5)
	s.npc.drawScore(c, c.Width()-c.Width()/5)
	s.trail.draw(c, s.ball.isBoosted)
}

// burn gives the characters in r, which are the word for a boost, the colors of a fire that moves up.
func (s *playScene) burn(c *gp.Canvas, r gp.Rect) {
	for x, y := range r.Intersect(c.Rect()).Points() {
		if zpx := c.ZPixel(x, y); s.ball.isBoosted && zpx.Z == fxZ && zpx.Px.Char != ' ' {
			heat := shaders.Noise(float32(x)*0.35, float32(y)*0.6+float32(s.fx.Tick())*0.25)
			c.DrawPixel(zpx.Px.WithFg(shaders.Gradient(fireColors[:4], heat*1.1)), x, y, fxZ)
		}
	}
}

// playerMove returns how many rows the player moves the paddle on this frame.
func playerMove(ctx gp.SceneObjectContext) float64 {
	ev, ok := ctx.KeyboardEvent()
	if !ok {
		return 0
	}
	dy := playerStep
	if ev.IsRepeated() {
		dy = playerSpeed
	}
	switch ev.Key {
	case gp.KeyLoW, gp.KeyUp:
		return -dy
	case gp.KeyLoS, gp.KeyDown:
		return dy
	default:
		return 0
	}
}

// npcMove returns how many rows the computer moves its paddle on this frame. It follows the ball, but
// sometimes it is too slow.
func (s *playScene) npcMove(gp.SceneObjectContext) float64 {
	if rand.Float64() >= npcReactChance {
		return 0
	}
	ballY := float64(s.ball.Y())
	switch {
	case s.npc.y > ballY:
		return -s.speeds.npc
	case s.npc.y+float64(s.npc.Image().Height()/2) < ballY:
		return s.speeds.npc
	default:
		return 0
	}
}

// paddle is the paddle of the player or of the computer, with its score.
type paddle struct {
	*gp.ImageSprite
	scene *playScene
	y     float64                                 // Exact position.
	move  func(ctx gp.SceneObjectContext) float64 // Returns how many rows it moves.
	color gp.Color
	name  string
	hit   int // Frames for which it still shines from the last hit.

	score  int
	digits *gp.Image
	pop    int // Frames for which the score still shines.
}

func newPaddle(scene *playScene, id, name string, color gp.Color, move func(gp.SceneObjectContext) float64) *paddle {
	return &paddle{
		ImageSprite: gp.NewImageSprite(blankImage(1, paddleH), gp.SpriteOptions{ID: id}),
		scene:       scene,
		move:        move,
		color:       color,
		name:        name,
		digits:      scoreImage(0),
	}
}

func (p *paddle) setScore(score int) {
	p.score = score
	p.digits = scoreImage(score)
}

// shine returns how much the paddle shines from the last hit, from 0 to 1.
func (p *paddle) shine() float32 { return float32(p.hit) / hitTime }

// Render implements [gp.SceneObject].
func (p *paddle) Render(ctx gp.SceneObjectContext) {
	drawPaddle(ctx.Canvas(), p.X(), p.Y(), p.color, p.shine())
}

// drawScore draws the score with the name below it, and a dot for each point that is needed to win. x is the
// center.
func (p *paddle) drawScore(c *gp.Canvas, x int) {
	pop := float32(p.pop) / popTime
	x0 := x - p.digits.Width()/2
	for dx, dy := range p.digits.Rect().Points() {
		px := p.digits.Pixel(dx, dy)
		if px.IsXRay() || px.Char == ' ' {
			continue
		}
		fg := shaders.Mix(p.color, white, 0.35-0.1*float32(dy))
		if px.Char != '█' {
			fg = shaders.Mix(fg, nightColor, 0.55)
		}
		c.DrawPixel(px.WithFg(shaders.Mix(shaders.Mix(fg, nightColor, 0.25), white, pop)), x0+dx, 2+dy, scoreZ)
	}
	y := 2 + p.digits.Height()
	label := p.name
	if p.score == winScore-1 && !p.scene.over {
		label = "MATCH POINT"
	}
	c.DrawPixels(gp.StyledString(label, shaders.Mix(textColor, p.color, 0.5)), x-len(label)/2, y, scoreZ)
	for i := range winScore {
		px := gp.NewPixel('.', dimColor)
		if i < p.score {
			px = gp.NewPixel('■', shaders.Mix(p.color, white, 0.2))
			if i == p.score-1 {
				px = px.WithFg(shaders.Mix(px.Fg, white, pop))
			}
		}
		c.DrawPixel(px, x-winScore/2+i, y+1, scoreZ)
	}
}

func (p *paddle) Update(ctx gp.SceneObjectContext) {
	c, img := ctx.Canvas(), p.Image()
	if p == p.scene.npc {
		p.SetX(c.Width() - img.Width()) // The size of the terminal can change.
	}
	if p.scene.playing {
		p.y = min(max(p.y+p.move(ctx), 0), float64(c.Height()-img.Height()))
		p.SetY(round(p.y))
	}
}

func (p *paddle) moveTo(x, y int) {
	p.SetXY(x, y)
	p.y = float64(y)
}

// hits reports whether the paddle is at the height of a ball at y.
func (p *paddle) hits(y float64) bool {
	return y > float64(p.Y()-ballH) && y < float64(p.Y()+p.Image().Height())
}

// hitsWithEdge reports whether the paddle hits a ball at y with its upper or lower end.
func (p *paddle) hitsWithEdge(y float64) bool {
	top, bottom := p.Y()-ballH, p.Y()+p.Image().Height()
	switch round(y) {
	case top, top + 1, bottom - 1, bottom:
		return true
	}
	return false
}

// ball is the sprite of the ball.
type ball struct {
	*gp.ImageSprite
	scene *playScene
	x, y  float64 // Exact position. It can be outside the screen.
	angle int     // Direction in degrees. 0 is to the right and 90 is up.

	isBoosted bool
}

func newBall(scene *playScene) *ball {
	return &ball{
		ImageSprite: gp.NewImageSprite(blankImage(ballW, ballH), gp.SpriteOptions{ID: "ball"}),
		scene:       scene,
	}
}

// Render implements [gp.SceneObject].
func (b *ball) Render(ctx gp.SceneObjectContext) {
	if !b.scene.over { // It has exploded.
		drawBall(ctx.Canvas(), b.X(), b.Y(), b.isBoosted, b.scene.fx.Tick())
	}
}

// randServeAngle returns a direction to the left, up or down.
func randServeAngle() int {
	if gp.CoinFlip() {
		return gp.RandInt(135, 160)
	}
	return gp.RandInt(200, 225)
}

func (b *ball) moveTo(x, y int) {
	b.SetXY(x, y)
	b.x, b.y = float64(x), float64(y)
}

func (b *ball) Update(ctx gp.SceneObjectContext) {
	s := b.scene
	if !s.playing {
		return
	}
	c := ctx.Canvas()
	w, h := float64(c.Width()), float64(c.Height())
	speed := w / h * 1.1 * s.speeds.ball
	if b.isBoosted {
		speed *= boostFactor
	}
	sin, cos := math.Sincos(float64(b.angle) * math.Pi / 180)
	dx, dy := cos*speed, -sin*speed*0.7
	b.x += dx
	b.y += dy

	xMax, yMax := w-ballW, h-ballH
	paddleW := float64(s.player.Image().Width())
	switch {
	case b.x < 1 && s.player.hits(b.y):
		b.bounceOff(ctx, s.player, paddleW)
	case b.x > xMax-1 && s.npc.hits(b.y):
		b.bounceOff(ctx, s.npc, xMax-paddleW-2)
	case b.y < 0 && dy < 0 || b.y > yMax && dy > 0:
		b.angle = -b.angle
		if dy < 0 {
			wallEffects(s.fx, float32(b.x)+ballW/2.0, 0.5, 1)
		} else {
			wallEffects(s.fx, float32(b.x)+ballW/2.0, float32(h)-0.5, -1)
		}
		s.snd.play(s.snd.wall)
	case b.x < 0:
		s.addPoint(s.npc)
	case b.x > w-1:
		s.addPoint(s.player)
	}
	b.SetXY(round(min(max(b.x, 0), xMax)), round(min(max(b.y, 0), yMax)))
}

// bounceOff sends the ball back from p. x is its new position.
func (b *ball) bounceOff(ctx gp.SceneObjectContext, p *paddle, x float64) {
	b.x = x
	b.angle = 180 - b.angle + gp.RandInt(-5, 5)
	b.scene.setBoost(p.hitsWithEdge(b.y))
	b.scene.snd.play(b.scene.snd.paddle)
	p.hit = hitTime
	side, dir := float32(1), float32(1)
	if p == b.scene.npc {
		side, dir = float32(ctx.Canvas().Width()-1), -1
	}
	hitEffects(b.scene.fx, side, float32(b.y)+ballH/2.0, dir, p.color, b.isBoosted)
}

func round(f float64) int { return int(math.Round(f)) }
