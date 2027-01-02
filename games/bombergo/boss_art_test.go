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

// bossArtView shows a boss fight without a scene. The boss has its full health.
func bossArtView(world int) *arenaView {
	stage := 10 * world
	v := newArenaView(newBossWorld(normalRules, stage, powersAt(normalRules, stage), 1, 0), false)
	v.sprite.intro = introDone
	v.sprite.clip = gp.NewRect(0, 0, gp.MustDim(v.world.w*tileW, v.world.h*tileH))
	return v
}

// bossArtDraw draws only the boss on an empty canvas.
func bossArtDraw(v *arenaView) *gp.Canvas {
	c := gp.NewCanvas(gp.MustDim(v.world.w*tileW, v.world.h*tileH), bgPx)
	v.sprite.drawBoss(c)
	return c
}

// bossArtBox returns the 18x9 characters around the boss, and fails if something is drawn outside of them.
func bossArtBox(t *testing.T, v *arenaView, c *gp.Canvas) (box [bossRows][bossCols]gp.Pixel) {
	t.Helper()
	x0, y0 := v.sprite.actorPos(v.world.extras.boss.place)
	x0, y0 = x0-tileW, y0-tileH
	for y := range v.world.h * tileH {
		for x := range v.world.w * tileW {
			px := c.ZPixel(x, y).Px
			switch isInside := x >= x0 && x < x0+bossCols && y >= y0 && y < y0+bossRows; {
			case isInside:
				box[y-y0][x-x0] = px
			case c.ZPixel(x, y).Z == bossZ:
				t.Errorf("world %d: drawn outside of the boss at %d, %d", v.look.world, x, y)
			}
		}
	}
	return box
}

// bossArtShape returns which characters of the box the boss covers.
func bossArtShape(box [bossRows][bossCols]gp.Pixel) (shape [bossRows][bossCols]bool, count int) {
	for y, row := range box {
		for x, px := range row {
			if shape[y][x] = px.Char == '▀' || px.Char == '▄'; !shape[y][x] {
				bg, _ := px.Bg()
				shape[y][x] = px.Char == ' ' && bg.RGB() != 0
			}
			if shape[y][x] {
				count++
			}
		}
	}
	return shape, count
}

func TestBossArtFramesAndPoses(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		v := bossArtView(world)
		for _, phase := range []bossPhase{bossMoves, bossWarns, bossAttacks, bossRests} {
			v.world.extras.boss.phase = phase
			frames := map[[bossRows][bossCols]gp.Pixel]bool{}
			for f := range bossFrames {
				v.tick = f * bossFrameTicks
				box := bossArtBox(t, v, bossArtDraw(v))
				if _, n := bossArtShape(box); n < 60 {
					t.Errorf("world %d, phase %d: only %d characters", world, phase, n)
				}
				frames[box] = true
			}
			if len(frames) < bossFrames {
				t.Errorf("world %d, phase %d: %d different frames", world, phase, len(frames))
			}
		}
	}
}

func TestBossArtOutlinesDiffer(t *testing.T) {
	var shapes [numWorlds + 1][bossRows][bossCols]bool
	for world := 1; world <= numWorlds; world++ {
		v := bossArtView(world)
		shapes[world], _ = bossArtShape(bossArtBox(t, v, bossArtDraw(v)))
		for other := 1; other < world; other++ {
			differ := 0
			for y := range bossRows {
				for x := range bossCols {
					if shapes[world][y][x] != shapes[other][y][x] {
						differ++
					}
				}
			}
			if differ < 15 {
				t.Errorf("bosses %d and %d differ in only %d characters", world, other, differ)
			}
		}
	}
}

func TestBossArtStates(t *testing.T) {
	tests := []struct {
		name string
		set  func(b *boss, v *arenaView)
	}{
		{"damaged", func(b *boss, _ *arenaView) { b.health = b.rules().health / 2 }},
		{"hit", func(b *boss, _ *arenaView) { b.hurt = bossHurtTicks }},
		{"blinking", func(b *boss, v *arenaView) { b.hurt, v.tick = 12, 0 }},
		{"dying", func(b *boss, _ *arenaView) { b.dying = bossDeathTicks / 2 }},
		{"looking left", func(b *boss, v *arenaView) { v.world.player.place = placeAt(1, b.y) }},
	}
	for world := 1; world <= numWorlds; world++ {
		for _, tc := range tests {
			v := bossArtView(world)
			v.world.player.place = placeAt(v.world.w-2, v.world.extras.boss.y)
			before := bossArtBox(t, v, bossArtDraw(v))
			tc.set(&v.world.extras.boss, v)
			// Thornmaw and Permafrost look at the player only with small eyes, the others have to change too.
			if bossArtBox(t, v, bossArtDraw(v)) == before && !(tc.name == "looking left" && world == 1) {
				t.Errorf("world %d, %s: the picture is the same", world, tc.name)
			}
		}
		v := bossArtView(world)
		v.world.extras.boss.dying = 1
		if _, n := bossArtShape(bossArtBox(t, v, bossArtDraw(v))); n > 0 {
			t.Errorf("world %d: a boss that is gone is drawn", world)
		}
	}
}

func TestBossArtJumpFlash(t *testing.T) {
	v := bossArtView(4)
	b := &v.world.extras.boss
	b.jumpTo, b.jump = v.world.cell(3, 3), bossFlashTicks
	c := bossArtDraw(v)
	x, y := v.sprite.actorPos(placeAt(3, 3))
	if ch := c.ZPixel(x-tileW, y-tileH).Px.Char; ch != '─' {
		t.Errorf("no frame at the next place: %q", ch)
	}
}

func TestBossArtClipAndEdges(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		v := bossArtView(world)
		b := &v.world.extras.boss
		v.sprite.clip = gp.NewRect(0, 0, gp.MustDim(4, 2))
		b.jumpTo, b.jump, b.phase = v.world.cell(8, 5), bossFlashTicks, bossWarns
		b.hurt, b.health = bossHurtTicks, 1
		c := bossArtDraw(v)
		for y := range v.world.h * tileH {
			for x := range v.world.w * tileW {
				if !v.sprite.clip.Contains(x, y) && c.ZPixel(x, y).Px != bgPx {
					t.Fatalf("world %d: drawn outside of the clip at %d, %d", world, x, y)
				}
			}
		}
		// Outside of the canvas and at its corners.
		v.sprite.clip = c.Rect()
		for _, p := range []place{placeAt(0, 0), placeAt(v.world.w-1, v.world.h-1)} {
			b.place, b.dying = p, 0
			bossArtDraw(v)
			b.dying = 30
			bossArtDraw(v)
			v.sprite.drawStrike(c, v.world.cellOf(p), -3, -1)
		}
	}
}

func TestBossArtStrikesAreBright(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		for a := attackRoots; a <= attackRing; a++ {
			v := bossArtView(world)
			v.world.extras.boss.attack = a
			for tick := range 40 {
				v.tick = tick
				c := gp.NewCanvas(gp.MustDim(v.world.w*tileW, v.world.h*tileH), bgPx)
				v.sprite.drawStrike(c, v.world.cell(3, 3), 0, 0)
				for y := range tileH {
					for x := range tileW {
						bg, _ := c.ZPixel(x, y).Px.Bg()
						for _, floor := range v.look.floor {
							if got := contrast(bg, floor); got < minContrast {
								t.Fatalf("world %d, attack %d: contrast %.1f to the floor at %d, %d", world, a, got, x, y)
							}
						}
					}
				}
			}
			if l := v.strikeLight(); max(l.R, l.G, l.B) < 0.3 {
				t.Errorf("world %d, attack %d: light %v is weak", world, a, l)
			}
		}
	}
}

func TestBossArtContrast(t *testing.T) {
	for world := 1; world <= numWorlds; world++ {
		for _, key := range []byte{'a', 'c'} {
			for _, floor := range looks[world].floor {
				if got := contrast(hex(bossLooks[world].pal[key]), floor); got < minContrast {
					t.Errorf("world %d, color %c: contrast %.1f to the floor", world, key, got)
				}
			}
		}
	}
}
