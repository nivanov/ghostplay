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

// Command heldkeys moves a ship while a key is held, and shows which keys are down. Run it in a
// terminal of at least 80x24. Left and Right or A and D move the ship, Space fires, and Q or Ctrl-C
// exits:
//
//	go run ./examples/heldkeys
//
// This needs a terminal with the Kitty keyboard protocol, such as iTerm2, kitty, Ghostty or WezTerm.
// In others the ship flies until the other direction or Down is pressed.
package main

import (
	"fmt"
	"os"
	"strings"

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

const (
	sceneW, sceneH = 80, 24
	shipImg        = "<=A=>"
	shipY          = 18
	shotEvery      = 5 // Frames between two shots while Space is down.
)

var (
	bgPx      = gp.NewPixelBg(' ', gp.ColorGray2, gp.ColorBlack)
	moveKeys  = []gp.KeyboardKey{gp.KeyLeft, gp.KeyLoA, gp.KeyRight, gp.KeyLoD}
	shownKeys = append([]gp.KeyboardKey{gp.KeyUp, gp.KeyDown, gp.KeyLoW, gp.KeyLoS, gp.KeySpace}, moveKeys...)
)

type shot struct{ x, y int }

// ship is the ship with its shots and the text on the screen.
type ship struct {
	*gp.CanvasSprite
	x, dx    int
	shots    []shot
	cooldown int // Frames until the next shot.
}

func newShip() *ship {
	return &ship{CanvasSprite: gp.NewCanvasSprite("ship", nil, nil), x: (sceneW - len(shipImg)) / 2}
}

func (s *ship) Update(ctx gp.SceneObjectContext) {
	s.CanvasSprite.Update(ctx)

	fire := false
	if ctx.HasKeyReleases() {
		// The last key wins, so the ship never stops while both directions are down.
		key, ok := ctx.LastKeyDown(moveKeys...)
		s.dx = 0
		if ok {
			s.dx = direction(key)
		}
		fire = ctx.IsKeyDown(gp.KeySpace)
	} else if ev, ok := ctx.KeyboardEvent(); ok {
		if dx := direction(ev.Key); dx != 0 {
			s.dx = dx
		}
		if ev.Key == gp.KeyDown {
			s.dx = 0
		}
		fire = ev.Key == gp.KeySpace
	}

	s.x = min(max(s.x+s.dx, 0), sceneW-len(shipImg))
	s.cooldown = max(s.cooldown-1, 0)
	if fire && s.cooldown == 0 {
		s.shots = append(s.shots, shot{s.x + len(shipImg)/2, shipY})
		s.cooldown = shotEvery
	}
	var flying []shot
	for _, sh := range s.shots {
		if sh.y--; sh.y > 4 {
			flying = append(flying, sh)
		}
	}
	s.shots = flying
}

// direction returns -1 for left, 1 for right and 0 for other keys.
func direction(key gp.KeyboardKey) int {
	switch key {
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		return -1
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		return 1
	}
	return 0
}

func (s *ship) Render(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	text := func(y int, str string, color gp.Color) { c.DrawPixels(gp.StyledString(str, color), 2, y, 1) }
	if ctx.HasKeyReleases() {
		var down []string
		for _, key := range shownKeys {
			if ctx.IsKeyDown(key) {
				down = append(down, key.ID())
			}
		}
		text(1, "This terminal reports key releases. Hold Left and Right together.", gp.ColorLime)
		text(2, "Down: "+strings.Join(down, " "), gp.ColorWhite)
	} else {
		text(1, "This terminal doesn't report key releases.", gp.ColorOrange1)
		text(2, "The ship flies until the other direction or Down is pressed.", gp.ColorWhite)
	}
	text(sceneH-2, "[Left/Right] Move  [Space] Fire  [Q] Quit", gp.ColorSteelBlue1)

	for _, sh := range s.shots {
		c.DrawPixel(gp.NewPixel('|', gp.ColorOrange1), sh.x, sh.y, 1)
	}
	c.DrawPixels(gp.StyledString(shipImg, gp.ColorWhite), s.x, shipY, 2)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "heldkeys:", err)
		os.Exit(1)
	}
}

func run() error {
	info := gp.NewGameInfo("Held Keys Example")
	info.MinDim = gp.MustDim(sceneW, sceneH)
	info.KeyReleases = true
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()
	return eng.StartGame(gp.NewScene("scene", info.MinDim, bgPx,
		newShip(),
		gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC),
	))
}
