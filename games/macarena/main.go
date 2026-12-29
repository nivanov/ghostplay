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

// Command macarena shows five stick figures that dance the Macarena. Run it in a terminal of at
// least 100x23:
//
//	go run ./games/macarena
//
// The keys 1 to 5 make a figure start and stop dancing, and Q exits.
package main

import (
	"embed"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/fonts"
	"github.com/nivanov/ghostplay/prefabs/images/ani"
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

//go:embed sounds/macarena.wav
var assets embed.FS

const (
	frameDur = time.Second / 5 // Duration of one frame of a dance.
	idleID   = "idle"
	danceID  = "dance"
)

var (
	blueBlack = ghostplay.NewColor(0, 0, 15)
	bgPx      = ghostplay.NewPixelBg(' ', blueBlack, blueBlack)
	shimmers  = slices.Concat(ghostplay.ColorsX11Oranges, ghostplay.ColorsX11Blues)
	sceneDim  = ghostplay.MustDim(100, 23)
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "macarena:", err)
		os.Exit(1)
	}
}

func run() error {
	// The sound is loaded before the game starts, because that takes longer than a frame.
	music, err := ghostplay.LoadSound(assets, "sounds/macarena.wav") // https://freesound.org
	if err != nil {
		return err
	}
	dance, err := newDanceScene(music)
	if err != nil {
		return err
	}

	eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("ASCII Macarena"))
	if err != nil {
		return err
	}
	defer eng.Close()

	return eng.StartGame(
		scenes.NewSlideShimmerLogoScene("logo", scenes.SlideShimmerLogoOptions{
			Dim:       sceneDim,
			BgPx:      bgPx,
			Colors:    shimmers,
			NextScene: dance.ID(),
		}),
		dance,
	)
}

// newDanceScene returns the dance floor.
func newDanceScene(music *ghostplay.Sound) (*ghostplay.BaseScene, error) {
	const x, y = 34, 13

	beat := shaders.NewBeatShader(music, shaders.BeatOptions{})
	title := fonts.BigMoneyNE().WithFullWidth().Render("MACARENA", ghostplay.ColorRed3A).TrimBg().
		Skin(func(px ghostplay.Pixel, _, _ int) ghostplay.Pixel {
			return px.WithFg(shimmers[rand.IntN(len(shimmers))])
		}).Copy()

	objs := []ghostplay.SceneObject{
		ghostplay.NewCenteredImageSprite(title, ghostplay.CenterHor, ghostplay.SpriteOptions{
			Y:       3,
			Shaders: []ghostplay.Shader{beat},
		}),
	}
	for i, d := range []struct {
		img  *ghostplay.Image
		h, y int // Height of a frame, and position of the top side.
		key  ghostplay.KeyboardKey
	}{
		{ani.Macarena1, 3, y, ghostplay.Key1},
		{ani.Macarena2, 3, y, ghostplay.Key2},
		{ani.Macarena3, 4, y - 1, ghostplay.Key3},
		{ani.Macarena4, 3, y, ghostplay.Key4},
		{ani.Macarena5, 3, y, ghostplay.Key5},
	} {
		frames, err := d.img.TrimBg().Split(3, d.h)
		if err != nil {
			return nil, err
		}
		objs = append(objs, newDancer(fmt.Sprint(i+1), frames, x+7*i, d.y, d.key))
	}

	start := &starter{ghostplay.NewOffScreenSprite("", nil), music, beat}
	objs = append(objs,
		ghostplay.NewLabelSprite("[1]    [2]    [3]    [4]    [5]", ghostplay.ColorDarkCyan,
			ghostplay.LabelOptions{}, ghostplay.SpriteOptions{X: x, Y: 18}),
		ghostplay.NewKeySprite(
			ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ, ghostplay.KeyCtrlC,
		),
		start,
	)
	return ghostplay.NewScene("danceFloor", sceneDim, bgPx, objs...), nil
}

// dancer is a stick figure that starts and stops dancing when its key is pressed.
type dancer struct {
	*ghostplay.AnimationSprite
	key ghostplay.KeyboardKey
}

func newDancer(id string, frames []*ghostplay.Image, x, y int, key ghostplay.KeyboardKey) *dancer {
	idle := frames[0].Skin(func(px ghostplay.Pixel, _, _ int) ghostplay.Pixel {
		return px.WithFg(ghostplay.ColorGray5)
	})
	fadeIn := shaders.NewFadeInShader(ghostplay.DurationShaderOptions{
		Duration:  time.Second,
		BgPx:      bgPx,
		AutoStart: true,
	})
	return &dancer{
		AnimationSprite: ghostplay.NewAnimationSprite(
			[]ghostplay.Animation{
				ghostplay.NewFilmStrip(idleID, frameDur, ghostplay.LoopForward, idle),
				ghostplay.NewFilmStrip(danceID, frameDur, ghostplay.LoopForward, frames...),
			},
			idleID,
			ghostplay.SpriteOptions{ID: "spr-" + id, X: x, Y: y, Shaders: []ghostplay.Shader{fadeIn}},
		),
		key: key,
	}
}

// Update toggles between dancing and idling.
func (d *dancer) Update(ctx ghostplay.SceneObjectContext) {
	d.AnimationSprite.Update(ctx)
	if e, ok := ctx.KeyboardEvent(); ok && e.Key == d.key {
		if d.Animation().ID() == idleID {
			d.ChangeNow(danceID)
		} else {
			d.ChangeNow(idleID)
		}
	}
}

// starter starts the music and the beat of the title with the scene.
type starter struct {
	*ghostplay.OffScreenSprite
	music *ghostplay.Sound
	beat  *shaders.BeatShader
}

// OnStart implements [ghostplay.SceneObject].
func (s *starter) OnStart() {
	s.music.Loop(1500 * time.Millisecond)
	s.beat.Start()
}
