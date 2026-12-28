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
// Command animation shows a player with film strip and time-based animations, and sounds that are
// played in sync with them. Run it in a terminal of at least 100x40, move with the arrow keys or
// W, A, S and D, and press Q to exit:
//
//	go run ./examples/animation
package main

import (
	"embed"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/scenes"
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

//go:embed bg0.wav step.wav hop.wav
var sounds embed.FS

var (
	bgPx = ghostplay.NewPixelBg('.', ghostplay.ColorGray2, ghostplay.ColorGray1)

	// 8 frames of 6x3 pixels.
	rightArt = `
		|  _ o
		|   /\
		|  | \
		|------
		|
		|  ,\o
		| /)|
		|------
		| __|
		|   \o
		|   ( \
		|------
		|  \ /
		|   |
		|  /o\
		|------
		|   |__
		| o/
		|/ )
		|------
		|
		| o/_
		| | (\
		|------
		| o _
		| /\
		| / |
		|------
`
	// 5 frames of 5x3 pixels.
	idleArt = `
		|   o
		|  /|\
		|  / \
		|------
		|   o
		|  /|'
		|  / \
		|------
		|   o-
		|  /|
		|  / \
		|------
		|  -o
		|   |\
		|  / \
		|------
		|   o
		|  '|\
		|  / \
		|------
`
	// 4 frames of 5x3 pixels.
	vertArt = `
		|   o/
		|  /|
		|  / \
		|------
		|   o)
		|  /|
		|  ( \
		|------
		|  (o
		|   |\
		|  / )
		|------
		|  \o
		|   |\
		|  / \
		|------
`
	helpLines = []string{
		"                    UP",
		"               .----..----.",
		"               | /\\ || w  |",
		"    LEFT       `----'`----'       RIGHT",
		".----..----.                  .----..----.",
		"| <- || a  |                  | -> || d  |",
		"`----'`----'                  `----'`----'",
		"                   DOWN",
		"               .----..----.",
		"               | \\/ || s  |",
		"               `----'`----'",
	}
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "animation:", err)
		os.Exit(1)
	}
}

func run() error {
	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("Animation Example"))
	if err != nil {
		return err
	}
	defer eng.Close()

	dim := ghostplay.MustDim(100, 40)
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    500 * time.Millisecond,
		BgPx:        bgPx,
		AutoStart:   true,
	})
	fadeOut := ghostplay.NewFadeOutShader(ghostplay.DurationShaderOptions{
		EntireFrame: true,
		Duration:    300 * time.Millisecond,
		BgPx:        bgPx,
		OnFinish:    ghostplay.SceneObjectContext.ExitGame,
	})
	p, err := newPlayer([]ghostplay.Shader{fadeIn, fadeOut})
	if err != nil {
		return err
	}
	help := ghostplay.ImageFromLines(helpLines, helpSkin).TrimBg()
	return eng.StartGame(
		scenes.NewFadeShimmerLogoScene("logo", scenes.FadeShimmerLogoOptions{
			Dim:  dim,
			BgPx: bgPx,
			Colors: []ghostplay.Color{
				ghostplay.ColorOrange1, ghostplay.ColorSteelBlue1, ghostplay.ColorDarkOrange,
				ghostplay.ColorWhite, ghostplay.ColorLightCoral,
			},
			NextScene: "scene",
		}),
		ghostplay.NewScene("scene", dim, bgPx,
			p,
			ghostplay.NewImageSprite(help, ghostplay.SpriteOptions{X: 28, Y: 28}),
			ghostplay.NewKeySprite(
				func(ghostplay.SceneObjectContext) { fadeOut.Start() }, ghostplay.KeyLoQ, ghostplay.KeyUpQ,
			),
			ghostplay.NewKeySprite(ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyCtrlC),
		),
	)
}

// player is the sprite that the user moves around.
type player struct {
	*ghostplay.AnimationSprite
	x, y    float32 // Floats make the movement smoother.
	bg, hop *ghostplay.Sound
}

func newPlayer(shds []ghostplay.Shader) (*player, error) {
	var bg, step, hop *ghostplay.Sound
	for name, snd := range map[string]**ghostplay.Sound{"bg0.wav": &bg, "step.wav": &step, "hop.wav": &hop} {
		s, err := ghostplay.LoadSound(sounds, name)
		if err != nil {
			return nil, err
		}
		*snd = s
	}

	right, err := frames(rightArt, 6)
	if err != nil {
		return nil, err
	}
	left := make([]*ghostplay.Image, len(right))
	for i, img := range right {
		left[i] = img.HorFlip()
	}
	idle, err := frames(idleArt, 5)
	if err != nil {
		return nil, err
	}
	vert, err := frames(vertArt, 5)
	if err != nil {
		return nil, err
	}

	const d = 150 * time.Millisecond
	anis := []ghostplay.Animation{
		// In a film strip all frames are shown for the same time.
		ghostplay.NewFilmStrip("right", d, ghostplay.LoopForward, right...),
		ghostplay.NewFilmStrip("left", d, ghostplay.LoopForward, left...),
		// In a time-based animation each frame has its own duration.
		ghostplay.NewTimeBasedAnimation("idle", ghostplay.LoopForward,
			ghostplay.TimedImage{Image: idle[0], Duration: time.Second},
			ghostplay.TimedImage{Image: idle[1], Duration: 100 * time.Millisecond},
			ghostplay.TimedImage{Image: idle[2], Duration: time.Second},
			ghostplay.TimedImage{Image: idle[3], Duration: time.Second},
			ghostplay.TimedImage{Image: idle[4], Duration: 100 * time.Millisecond},
		),
		ghostplay.NewFilmStrip("vert", d, ghostplay.LoopForward, vert...),
	}
	p := &player{
		AnimationSprite: ghostplay.NewAnimationSprite(
			anis, "idle", ghostplay.SpriteOptions{ID: "player", X: 45, Y: 19, Shaders: shds},
		),
		x:   45,
		y:   19,
		bg:  bg,
		hop: hop,
	}
	// Play a sound in sync with the frames.
	p.SetOnKeyFrameChange("vert", func(ghostplay.Animation, ghostplay.SceneObjectContext) { step.Play(0) })
	return p, nil
}

// frames splits art into images of the width w and the height 3. Lines of dashes only separate
// the frames in the source.
func frames(art string, w int) ([]*ghostplay.Image, error) {
	lines := slices.DeleteFunc(ghostplay.ArtLines(art), func(s string) bool { return strings.HasSuffix(s, "------") })
	return ghostplay.ImageFromLines(ghostplay.PadLines(lines, w), skin).Split(w, 3)
}

func skin(ch rune, _, _ int) ghostplay.Pixel {
	switch ch {
	case ' ':
		return ghostplay.XRayPixel
	case 'o':
		return ghostplay.NewPixel(ch, ghostplay.ColorLightCoral)
	}
	return ghostplay.NewPixel(ch, ghostplay.ColorWhite)
}

func helpSkin(ch rune, _, _ int) ghostplay.Pixel {
	if unicode.IsUpper(ch) {
		return ghostplay.NewPixel(ch, ghostplay.ColorDarkOrange)
	}
	return ghostplay.NewPixel(unicode.ToUpper(ch), ghostplay.ColorSteelBlue1)
}

// OnStart starts the background music at 20% volume with a fade in.
func (p *player) OnStart() {
	p.bg.SetVolume(0.2)
	p.bg.Loop(1500 * time.Millisecond)
}

func (p *player) Update(ctx ghostplay.SceneObjectContext) {
	p.AnimationSprite.Update(ctx)

	// Demo of log snapshots: the rendering stats are logged every 2 seconds.
	if ctx.Frame()%60 == 0 {
		if stats, ok := ctx.RenderStats(); ok {
			ctx.Log().Snapshot(stats)
		}
	}

	e, ok := ctx.KeyboardEvent()
	if !ok {
		p.Change("idle") // Waits for the current animation to complete.
		return
	}
	// A new key press moves a whole character, so that the first press is not lost. A repeated
	// one moves less, which is smoother.
	step := func(repeated float32) float32 {
		if e.IsRepeated() {
			return repeated
		}
		return 1
	}
	switch e.Key {
	case ghostplay.KeyLoA, ghostplay.KeyLeft:
		p.move(ctx, -step(0.35), 0)
	case ghostplay.KeyLoD, ghostplay.KeyRight:
		p.move(ctx, step(0.35), 0)
	case ghostplay.KeyLoW, ghostplay.KeyUp:
		p.move(ctx, 0, -step(0.3))
	case ghostplay.KeyLoS, ghostplay.KeyDown:
		p.move(ctx, 0, step(0.3))
	}
}

// move changes the animation at once and moves the player.
func (p *player) move(ctx ghostplay.SceneObjectContext, dx, dy float32) {
	switch {
	case dx != 0:
		if dx < 0 {
			p.ChangeNow("left")
		} else {
			p.ChangeNow("right")
		}
		p.x += dx
		if dx == 1 || dx == -1 || ctx.Frame()%6 == 0 {
			p.hop.Play(0)
		}
	case dy != 0:
		p.ChangeNow("vert")
		p.y += dy
	}
	p.SetX(round(p.x))
	p.SetY(round(p.y))
}

func round(f float32) int { return int(math.Floor(float64(f) + 0.5)) }
