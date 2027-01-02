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
	gp "github.com/nivanov/ghostplay"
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

// The size of a boss in characters. Each character has 2 dots, one above the other.
const (
	bossCols = 3 * tileW
	bossRows = 3 * tileH
	bossDotH = 2 * bossRows

	bossFrames     = 4
	bossFrameTicks = 9                           // Frames for which a picture stays.
	bossFlashLeft  = 2 * ticksPerSecond / gp.FPS // Ticks of the white flash after a hit: 2 frames.
)

// bossDots is the picture of a boss. The letters are keys of its palette, and 0 is transparent.
type bossDots [bossDotH][bossCols]byte

// bossPose is what the picture of a boss depends on.
type bossPose struct {
	frame  int // Of the animation, from 0.
	tick   int
	phase  bossPhase
	charge float32 // How much of the warning is over, from 0 to 1.
	lookX  int     // Where the player is, from -1 to 1.
	lookY  int
}

func (d *bossDots) set(x, y int, c byte) {
	if x >= 0 && x < bossCols && y >= 0 && y < bossDotH {
		d[y][x] = c
	}
}

func (d *bossDots) at(x, y int) byte {
	if x >= 0 && x < bossCols && y >= 0 && y < bossDotH {
		return d[y][x]
	}
	return 0
}

func (d *bossDots) rect(x0, y0, x1, y1 int, c byte) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			d.set(x, y, c)
		}
	}
}

// oval fills an ellipse.
func (d *bossDots) oval(cx, cy, rx, ry float32, c byte) {
	for y := range bossDotH {
		for x := range bossCols {
			dx, dy := (float32(x)-cx)/rx, (float32(y)-cy)/ry
			if dx*dx+dy*dy <= 1 {
				d[y][x] = c
			}
		}
	}
}

// ball fills an ellipse that is lit from the upper left, with the letters c, a and b.
func (d *bossDots) ball(cx, cy, rx, ry float32) {
	d.oval(cx, cy, rx, ry, 'b')
	d.oval(cx-0.7, cy-0.8, rx-0.8, ry-0.8, 'a')
	d.oval(cx-rx*0.4, cy-ry*0.45, rx*0.3, ry*0.25, 'c')
}

// block fills a rectangle with a light upper left edge and a dark lower right one.
func (d *bossDots) block(x0, y0, x1, y1 int) {
	d.rect(x0, y0, x1, y1, 'a')
	d.rect(x0, y0, x1, y0, 'c')
	d.rect(x0, y0, x0, y1, 'c')
	d.rect(x1, y0+1, x1, y1, 'b')
	d.rect(x0+1, y1, x1, y1, 'b')
}

func (d *bossDots) line(x0, y0, x1, y1 int, c byte) {
	n := max(abs(x1-x0), abs(y1-y0), 1)
	for i := range n + 1 {
		d.set(x0+rounded(float32((x1-x0)*i)/float32(n)), y0+rounded(float32((y1-y0)*i)/float32(n)), c)
	}
}

// Thornmaw, a carnivorous plant: a big head with jaws, on a stem with vines.
func paintThornmaw(d *bossDots, p bossPose) {
	sway := []int{0, 1, 0, -1}[p.frame]
	gap, tip := []int{2, 3, 4, 3}[p.frame], 8+2*sway // Height of the open mouth, and where the vines end.
	droop := 0
	switch p.phase {
	case bossWarns:
		gap, tip = 1, 2+p.frame%2
	case bossAttacks:
		gap, tip = 6, 13-p.frame%2
	case bossRests:
		gap, tip, droop = 1, 14, 2
	}
	// The vines, with thorns.
	for _, side := range []int{-1, 1} {
		mid := 8
		if side > 0 {
			mid = 9
		}
		d.line(mid+side*2, 14, mid+side*6, 13, 'v')
		d.line(mid+side*6, 13, mid+side*8, tip, 'v')
		d.line(mid+side*5, 14, mid+side*7, 14, 'u')
		d.set(mid+side*9, tip+1, 'w')
		d.set(mid+side*7, tip-1, 'v')
		d.set(mid+side*4, 15, 'u') // Leaves.
		d.set(mid+side*5, 16, 'u')
	}
	d.rect(7, 12, 10, 16, 'v')
	d.rect(10, 12, 10, 16, 'u')
	d.rect(5, 16, 12, 16, 'u')

	cy := float32(7 + droop)
	d.ball(8.5, cy, 5.8, 6.4)
	// Thorns on the head.
	for _, t := range [][2]int{{8, -8}, {9, -8}, {4, -6}, {13, -6}, {2, -2}, {15, -2}} {
		d.set(t[0], int(cy)+t[1]+1, 'u')
	}
	d.set(7+p.frame, int(cy)-5, 'c') // A shine that runs over the head.
	d.set(5, int(cy)-3, 'w')         // Spots.
	d.set(12, int(cy)-4, 'c')
	d.set(12, int(cy)+4, 'c')
	// Eyes above the mouth.
	mouth := int(cy) + 1
	top, bottom := mouth-gap/2-1, mouth+(gap+1)/2
	for _, x := range []int{6, 11} {
		if p.phase == bossRests {
			d.set(x, top-2, 'k')
			d.set(x-1, top-2, 'k')
		} else {
			d.set(x, top-2, 'k')
			d.set(x, top-3, 'g')
		}
	}
	// The mouth with its zigzag teeth.
	for x := 4; x <= 13; x++ {
		edge := 0
		if x < 6 || x > 11 {
			edge = 1
		}
		for y := top + edge; y <= bottom-edge; y++ {
			d.set(x, y, 'k')
		}
		if x%2 == 1 {
			d.set(x, top+edge, 'w')
			if gap > 3 {
				d.set(x, top+edge+1, 'w')
			}
		} else {
			d.set(x, bottom-edge, 'w')
			if gap > 3 {
				d.set(x, bottom-edge-1, 'w')
			}
		}
	}
	if p.phase == bossAttacks || p.phase == bossRests { // The tongue.
		d.rect(7, bottom-2, 10, bottom-1, 'r')
		if p.phase == bossRests {
			d.rect(9, bottom, 10, bottom+2+p.frame%2, 'r')
		}
	}
}

// Slagjaw, a blast furnace: a chimney on an iron body with pipes and a glowing jaw.
func paintSlagjaw(d *bossDots, p bossPose) {
	// Fire and smoke over the chimney.
	flames := [][]int{{7, 2, 8, 1, 10, 2}, {8, 2, 9, 0, 11, 2}, {7, 1, 9, 2, 10, 0}, {6, 2, 8, 0, 9, 1}}[p.frame]
	c := byte('g')
	if p.phase == bossRests {
		c = 's'
	}
	for i := 0; i < len(flames); i += 2 {
		d.rect(flames[i], flames[i+1], flames[i], 2, c)
	}
	if p.phase == bossAttacks || p.phase == bossWarns && p.charge > 0.5 {
		d.rect(7, 0, 10, 2, 'g')
		d.rect(8, 1, 9, 2, 'y')
	}
	d.block(5, 3, 12, 6)
	d.rect(4, 3, 13, 3, 'c')

	d.block(3, 6, 14, 15)
	d.line(2, 8, 2, 15, 'b')
	d.line(15, 8, 15, 15, 'b')
	d.rect(3, 9, 14, 9, 'b') // An iron band.
	for x := 4; x <= 13; x += 3 {
		d.set(x, 9, 'c') // Rivets.
	}
	// Pipes to the sides.
	for _, x := range []int{0, 16} {
		d.block(x, 7, x+1, 13)
		if (p.frame+x/16)%2 == 0 {
			d.set(x+x/16, 6, 's')
			d.set(x, 4+p.frame%2, 's')
		}
	}
	d.rect(2, 11, 2, 12, 'a')
	d.rect(15, 11, 15, 12, 'a')
	d.rect(4, 16, 6, 16, 'b') // Feet.
	d.rect(11, 16, 13, 16, 'b')

	// Eyes.
	eye := byte('y')
	if p.phase == bossRests {
		eye = 'k'
	}
	for _, x := range []int{5, 10} {
		d.rect(x, 7, x+2, 8, 'k')
		d.rect(x, 8, x+2, 8, eye)
		if p.phase != bossRests {
			d.set(x+1+p.lookX, 7, eye)
		}
	}
	// The jaw.
	top := []int{11, 11, 10, 11}[p.frame]
	switch p.phase {
	case bossWarns:
		top = 12 - int(p.charge*2)
	case bossAttacks:
		top = 10
	case bossRests:
		top = 13
	}
	d.rect(4, top, 13, 15, 'k')
	d.rect(5, top+1, 12, 14, 'g')
	if p.phase != bossRests {
		d.rect(6+p.frame%2, top+2, 10+p.frame%2, 13, 'y')
	}
	for x := 5; x <= 12; x += 2 {
		d.set(x, top+1, 'c') // Teeth of iron.
		d.set(x+1, 14, 'c')
	}
	if p.phase == bossAttacks {
		d.rect(7, 12, 10, 13, 'w')
		d.set(5+p.frame, 16, 'y') // Slag drips out.
		d.set(12-p.frame, 17, 'g')
	}
}

// Permafrost, an ice golem: broad shoulders, big fists and a crown of ice.
func paintPermafrost(d *bossDots, p bossPose) {
	head, fist := 0, []int{9, 8, 9, 10}[p.frame]
	switch p.phase {
	case bossWarns:
		fist = 6 - int(p.charge*5)
	case bossAttacks:
		fist = 12
	case bossRests:
		head, fist = 2, 12
	}
	// Legs.
	d.block(4, 14, 7, 16)
	d.block(10, 14, 13, 16)
	// Body.
	d.block(5, 11, 12, 13)
	d.block(3, 6+head/2, 14, 10+head/2)
	d.rect(4, 5+head/2, 13, 5+head/2, 'c')
	// Arms and fists.
	for _, x := range []int{0, 14} {
		arm := x + 1
		if fist < 6 {
			d.rect(arm, fist+4, arm+1, 8, 'b')
		} else {
			d.rect(arm, 8, arm+1, fist, 'b')
		}
		d.block(x, fist, x+3, fist+4)
		d.set(x+1, fist+2, 'c')
		d.set(x+1+x/14, fist-1, 'c') // Spikes.
	}
	// Head with its crown.
	d.block(6, 2+head, 11, 7+head)
	for _, s := range [][2]int{{6, 2}, {8, 0}, {9, 1}, {11, 2}} {
		d.line(s[0], 1+head, s[0], s[1]+head-p.frame%2*(s[0]%2), 'c')
	}
	d.set(3, 4+head/2, 'c')
	d.set(14, 4+head/2, 'c')
	d.set(3, 3+head/2, 'w')
	eye := byte('g')
	switch p.phase {
	case bossRests:
		eye = 'b'
	case bossWarns, bossAttacks:
		eye = 'w'
	}
	d.rect(6, 4+head, 11, 4+head, 'k')
	d.set(7+p.lookX, 4+head, eye)
	d.set(10+p.lookX, 4+head, eye)
	d.line(7, 6+head, 10, 6+head, 'k')
	// The frozen heart.
	core := byte('g')
	if p.phase == bossAttacks || p.phase == bossWarns && p.frame%2 == 0 {
		core = 'w'
	}
	y := 9 + head/2
	d.rect(8, y-1, 9, y+2, core)
	d.rect(7, y, 10, y+1, core)
	d.set(5+p.frame*2, 13, 'c') // Icicles and glints.
	d.set(12-p.frame*2, 7+head/2, 'w')
	d.outline('k') // The floor and the pillars of the lab are almost as bright.
}

// outline draws a dark edge around the picture.
func (d *bossDots) outline(c byte) {
	old := *d
	filled := func(x, y int) bool { return old.at(x, y) != 0 }
	for y := range bossDotH {
		for x := range bossCols {
			if !filled(x, y) && (filled(x-1, y) || filled(x+1, y) || filled(x, y-1) || filled(x, y+1)) {
				d[y][x] = c
			}
		}
	}
}

// Surge, a transformer: a box with cooling fins, three insulators with coils, and arcs between them.
func paintSurge(d *bossDots, p bossPose) {
	// Insulators with their rings.
	for _, x := range []int{3, 8, 13} {
		top := 3
		if x == 8 {
			top = 2
		}
		d.rect(x, top, x+1, 7, 'r')
		for y := top + 1; y < 7; y += 2 {
			d.rect(x-1, y, x+2, y, 'u')
		}
		knob := byte('c')
		if p.phase == bossWarns && p.frame%2 == 0 || p.phase == bossAttacks {
			knob = 'w'
		}
		d.rect(x, top-1, x+1, top-1, knob)
	}
	d.block(3, 8, 14, 15)
	d.rect(2, 8, 15, 8, 'c')
	for x := 4; x <= 13; x += 2 {
		d.rect(x, 10, x, 14, 'b') // Fins.
	}
	// Side coils.
	for _, x := range []int{0, 15} {
		d.rect(x, 9, x+2, 13, 'r')
		for y := 9; y <= 13; y += 2 {
			d.rect(x, y, x+2, y, 'u')
		}
	}
	d.rect(4, 16, 6, 16, 'b')
	d.rect(11, 16, 13, 16, 'b')
	// The sign with a flash of lightning, which is also its face.
	d.rect(6, 9, 11, 15, 'k')
	bolt := byte('g')
	switch p.phase {
	case bossRests:
		bolt = 'b'
	case bossAttacks:
		bolt = 'w'
	case bossWarns:
		if p.frame%2 == 0 {
			bolt = 'w'
		}
	}
	for y, row := range []string{"...##.", "..##..", ".####.", "...#..", "..#..."} {
		for x, c := range row {
			if c == '#' {
				d.set(6+x+p.lookX, 10+y, bolt)
			}
		}
	}
	// Arcs.
	arc := func(x0, y0, x1, y1 int) {
		n := max(abs(x1-x0), abs(y1-y0))
		for i := range n + 1 {
			jag := int(shaders.Hash(i, p.tick/3+x0*7+y0)*3) - 1
			d.set(x0+(x1-x0)*i/n, y0+(y1-y0)*i/n+jag, []byte{'g', 'w'}[i%2])
		}
	}
	switch p.phase {
	case bossMoves:
		x := []int{4, 9, 4, 9}[p.frame]
		arc(x, 1, x+5, 1)
	case bossWarns:
		arc(4, 1, 9, 1)
		arc(9, 1, 14, 1)
		if p.charge > 0.5 {
			arc(1, 8, 3, 2)
			arc(16, 8, 14, 2)
		}
	case bossAttacks:
		arc(4, 1, 14, 1)
		arc(1, 8, 4, 1)
		arc(16, 8, 13, 1)
		arc(1, 14, 8, 17)
		arc(16, 14, 9, 17)
	case bossRests:
		d.set(2+p.frame, 1, 's')
		d.set(12+p.frame, 2-p.frame/2, 's')
	}
}

// The Hollow, an eye in the void, with lashes and wisps around it.
func paintHollow(d *bossDots, p bossPose) {
	const cx, cy = 8.5, 8.5
	// Wisps that circle around it.
	for i := range 6 {
		a := float32(i)*1.047 + float32(p.frame)*0.26
		x, y := cx+8.3*cos(a), cy+8*sin(a)
		d.set(rounded(x), rounded(y), 'v')
		d.set(rounded(x-sin(a)), rounded(y+cos(a)), 'u')
	}
	// Tendrils above and below, and to the sides.
	s := []int{0, 1, 0, -1}[p.frame]
	d.line(8, 0, 9+s, 4, 'v')
	d.line(5-s, 2, 6, 4, 'u')
	d.line(12+s, 2, 11, 4, 'u')
	d.line(9, 17, 8-s, 13, 'v')
	d.line(5+s, 15, 6, 13, 'u')
	d.line(12-s, 15, 11, 13, 'u')
	d.line(0, 8+s, 3, 9, 'v')
	d.line(17, 9-s, 14, 8, 'v')

	d.oval(cx, cy, 8.2, 6.4, 'b')
	d.oval(cx, cy, 7.2, 5.4, 'a')
	ix, iy := cx+float32(2*p.lookX), cy+float32(p.lookY)
	iris, pupil := float32(4.2), float32(2.1)
	switch p.phase {
	case bossWarns:
		pupil = 2.1 - 1.3*p.charge
	case bossAttacks:
		iris, pupil = 4.9, 3
	case bossRests:
		iris = 3.6
	}
	d.oval(ix, iy, iris, iris, 'g')
	d.oval(ix, iy, iris-1, iris-1, 'r')
	d.oval(ix, iy, max(pupil*0.6, 0.8), pupil, 'k')
	d.set(int(ix-1.5), int(iy-1.5), 'w')
	// Veins.
	for _, v := range [][2]int{{2, 7}, {3, 8}, {15, 10}, {14, 9}, {4, 11}, {13, 5}} {
		if d.at(v[0], v[1]) == 'a' {
			d.set(v[0], v[1], 's')
		}
	}
	// The lids.
	lid := 0
	switch p.phase {
	case bossMoves:
		lid = []int{0, 0, 0, 1}[p.frame]
	case bossWarns:
		lid = int(p.charge * 3)
	case bossRests:
		lid = 4
	}
	if lid > 0 {
		for y := range bossDotH {
			for x := 1; x <= 16; x++ {
				bend := abs(2*x-17) / 6
				isLid := y < 3+lid+bend || y > 14-lid/2-bend
				if c := d[y][x]; isLid && c != 0 && c != 'v' && c != 'u' {
					d[y][x] = 'b'
					if y == 2+lid+bend {
						d[y][x] = 'c'
					}
				}
			}
		}
	}
}

// bossLooks are the pictures of the bosses of the 5 worlds, with their colors: a the main one, b and c its
// dark and light shade, g a glow, and the others for details.
var bossLooks = [numWorlds + 1]struct {
	paint func(*bossDots, bossPose)
	pal   map[byte]int
}{
	1: {paintThornmaw, map[byte]int{'a': 0xe8467a, 'b': 0x9c2458, 'c': 0xff9ab8, 'g': 0xffe85a, 'r': 0xff8a9a, 'v': 0x6fd03c, 'u': 0x3c8c2c, 'w': 0xfffbe8, 'k': 0x2a0614}},
	2: {paintSlagjaw, map[byte]int{'a': 0x9a8e9c, 'b': 0x5e5262, 'c': 0xd8ccd4, 'g': 0xff7a1e, 'y': 0xffd84a, 's': 0x77707c, 'w': 0xfffbe0, 'k': 0x14080a}},
	3: {paintPermafrost, map[byte]int{'a': 0x86d0f4, 'b': 0x4486bc, 'c': 0xd8f6ff, 'g': 0x4affd8, 'w': 0xffffff, 'k': 0x0c2440}},
	4: {paintSurge, map[byte]int{'a': 0xf0b428, 'b': 0x9c6a14, 'c': 0xffe28a, 'g': 0x4ef4ff, 'r': 0xb8c0d8, 'u': 0xe0703c, 's': 0x8a86a0, 'w': 0xffffff, 'k': 0x120e26}},
	5: {paintHollow, map[byte]int{'a': 0xd8ccf4, 'b': 0x7048b0, 'c': 0xb08cf0, 'g': 0xff6ad5, 'r': 0x9a4cff, 's': 0xe0609c, 'v': 0x9a6cff, 'u': 0x5c3ca0, 'w': 0xffffff, 'k': 0x07030f}},
}

// bossPose returns how the boss looks now.
func (s *arenaSprite) bossPose() bossPose {
	w, tick := s.view.world, s.view.tick
	b, p := &w.extras.boss, &w.player
	pose := bossPose{frame: tick / bossFrameTicks % bossFrames, tick: tick, phase: b.phase}
	if b.phase == bossWarns {
		total := bossWarnTicks
		if w.isBossFast() {
			total = bossFastWarnTicks
		}
		pose.charge = min(max(1-float32(b.left)/float32(total), 0), 1)
	}
	// It looks along an axis only if the player is far enough from it on that one.
	if d := 16*(p.x-b.x) + p.u - b.u; abs(d) > 20 {
		pose.lookX = sign(d)
	}
	if d := 16*(p.y-b.y) + p.v - b.v; abs(d) > 20 {
		pose.lookY = sign(d)
	}
	return pose
}

// crack adds the damage: dark cracks with a glow next to them, and a piece that is missing.
func (d *bossDots) crack() {
	for _, path := range [][]int{{4, 3, 7, 6, 6, 8, 8, 11, 7, 14}, {14, 6, 11, 8, 13, 11, 11, 13}} {
		for i := 0; i+3 < len(path); i += 2 {
			x0, y0, x1, y1 := path[i], path[i+1], path[i+2], path[i+3]
			n := max(abs(x1-x0), abs(y1-y0))
			for j := range n + 1 {
				x, y := x0+(x1-x0)*j/n, y0+(y1-y0)*j/n
				if d.at(x, y) != 0 {
					d.set(x, y, 'K')
					if j%2 == 1 && d.at(x+1, y) != 0 {
						d.set(x+1, y, 'E')
					}
				}
			}
		}
	}
	for y := range 7 {
		for x := 11 + y/2; x < bossCols; x++ {
			if y >= 2 && x >= 13 {
				d[y][x] = 0
			}
		}
	}
}

// shatter breaks the picture into pieces that fly apart. part goes from 0 to 1.
func (d *bossDots) shatter(part float32) {
	old := *d
	*d = bossDots{}
	for y := range bossDotH {
		for x := range bossCols {
			cx, cy := x/3, y/3
			if old[y][x] == 0 || shaders.Hash(cx, cy+900) < part*1.15-0.15 {
				continue
			}
			dx := rounded(float32(cx*3-8) * part * (0.4 + shaders.Hash(cx, cy)))
			dy := rounded(float32(cy*3-8)*part*0.6 + 9*part*part*shaders.Hash(cy, cx))
			d.set(x+dx, y+dy, old[y][x])
		}
	}
}

// At the start of a fight, the boss falls into the arena.
const (
	bossLandTime = introDone - 8
	bossFallTime = 20
)

// drawBoss draws the boss with its shadow, and the place to which it jumps.
func (s *arenaSprite) drawBoss(c *gp.Canvas) {
	w, tick := s.view.world, s.view.tick
	b := &w.extras.boss
	if b.world == 0 || w.isBossGone() {
		return
	}
	if b.jump > 0 && b.jumpTo > 0 {
		x, y := s.actorPos(placeAt(w.xy(b.jumpTo)))
		s.drawJumpFlash(c, x-tileW, y-tileH)
	}
	x, y := s.actorPos(b.place)
	x, y = x-tileW, y-tileH

	var d bossDots
	look := &bossLooks[b.world]
	pose := s.bossPose()
	isDying := b.dying > 0
	if isDying {
		pose.phase = bossRests
	}
	look.paint(&d, pose)
	if b.health*2 <= b.rules().health {
		d.crack()
	}
	if isDying {
		d.shatter(1 - float32(b.dying)/bossDeathTicks)
	} else {
		s.drawBossShadow(c, x, y)
		if left := bossLandTime - s.intro; left > bossFallTime {
			return // Its shadow comes first.
		} else if left > 0 {
			y -= left * left / 12
		}
	}

	pal := artPalette{'K': ink, 'E': fireColors[2+tick/6%2]}
	for k, v := range look.pal {
		pal[k] = hex(v)
	}
	isHit := b.hurt > bossHurtTicks-bossFlashLeft && !s.view.isCalm
	tint := func(c gp.Color) gp.Color {
		switch {
		case isHit:
			return white
		case isDying && b.dying/6%2 == 0:
			return mix(c, fireColors[2], 0.4)
		case b.hurt > 0 && b.hurt/6%2 == 0:
			return mix(c, white, 0.5)
		case pose.phase == bossWarns:
			return mix(c, white, 0.3*pose.charge*float32(tick/4%2))
		case pose.phase == bossRests:
			return c.Darker(0.14)
		}
		return c
	}
	// It floats: one dot up or down.
	bob := 0
	if !isDying && b.phase != bossRests && tick/20%2 == 1 {
		bob = 1
	}
	dot := func(col, row int) (gp.Color, bool) {
		key := d.at(col, row+bob)
		if key == 0 {
			return gp.Color{}, false
		}
		return tint(pal[key]), true
	}
	for dy := range bossRows {
		for dx := range bossCols {
			if !s.clip.Contains(x+dx, y+dy) {
				continue
			}
			top, hasTop := dot(dx, 2*dy)
			bottom, hasBottom := dot(dx, 2*dy+1)
			var px gp.Pixel
			switch {
			case hasTop && hasBottom && top == bottom:
				px = gp.NewPixelBg(' ', top, top)
			case hasTop && hasBottom:
				px = gp.NewPixelBg('▀', top, bottom)
			case hasTop:
				px = gp.NewPixel('▀', top)
			case hasBottom:
				px = gp.NewPixel('▄', bottom)
			default:
				continue
			}
			c.DrawPixel(px, x+dx, y+dy, bossZ)
		}
	}
	if b.health*2 <= b.rules().health && !isDying { // Smoke comes out of the damage.
		for i := range 3 {
			age := (tick/5 + i*3) % 9
			s.drawText(c, []string{"▓", "▒", "░"}[age/3], smokeColors[0], x+4+i*3+age/4, y+3-age/3, bossZ)
		}
	}
	if pose.phase == bossWarns { // Sparks go into it while it charges.
		for i := range 6 {
			a, r := float32(i)*1.047+0.5, 1-float32((tick+i*5)%18)/18
			s.drawText(c, "*", lampColor, x+9+rounded(8.4*r*cos(a)), y+4+rounded(4*r*sin(a)), bossZ)
		}
	}
	if pose.phase == bossRests && !isDying {
		s.drawText(c, []string{"z", "Z"}[tick/20%2], dimColor, x+14+tick/20%2, y+1-tick/20%2, bossZ)
	}
}

// drawBossShadow darkens the ground below the boss.
func (s *arenaSprite) drawBossShadow(c *gp.Canvas, x, y int) {
	for dy := bossRows - 3; dy < bossRows; dy++ {
		in := []int{3, 1, 3}[dy-bossRows+3]
		for dx := in; dx < bossCols-in; dx++ {
			if !s.clip.Contains(x+dx, y+dy) {
				continue
			}
			if old := c.ZPixel(x+dx, y+dy); old.Z < bombZ {
				c.DrawPixel(old.Px.WithDarkerBg(0.55).WithDarkerFg(0.55), x+dx, y+dy, old.Z)
			}
		}
	}
}

// drawJumpFlash marks the place to which the boss jumps soon: its 3x3 tiles flash, with a frame at the
// corners.
func (s *arenaSprite) drawJumpFlash(c *gp.Canvas, x, y int) {
	isLit := s.view.tick/4%2 == 0
	for dy := range bossRows {
		for dx := range bossCols {
			if !s.clip.Contains(x+dx, y+dy) {
				continue
			}
			isBody := dx >= tileW && dx < 2*tileW || dy >= tileH && dy < 2*tileH
			old := c.ZPixel(x+dx, y+dy)
			p, z := old.Px, old.Z
			if isBody {
				part := float32(0.2)
				if isLit {
					part = 0.55
				}
				bg, _ := p.Bg()
				p = p.WithBg(mix(bg, s.view.look.glow, part))
			}
			ex, ey := min(dx, bossCols-1-dx), min(dy, bossRows-1-dy)
			if ex == 0 && ey < 2 || ey == 0 && ex < 4 {
				ch := '│'
				if ey == 0 {
					ch = '─'
				}
				p, z = p.WithChar(ch).WithFg(mix(s.view.look.glow, white, 0.5)), bossZ
			}
			c.DrawPixel(p, x+dx, y+dy, z)
		}
	}
}

// strikeStyle is the look of a tile where an attack strikes: a bright ground with darker shapes on it.
type strikeStyle struct {
	ground, core, shape gp.Color
	chars               []rune
	light               shaders.RGB
}

var strikeStyles = [numBossAttackKinds + 1]strikeStyle{
	attackRoots: {hex(0xb8e83c), hex(0xf4ffa0), hex(0x1e4a10), []rune(`\|/Y{}()^`), shaders.RGB{R: 0.3, G: 0.45, B: 0.12}},
	attackSlag:  {hex(0xff8a1e), hex(0xfff0a0), hex(0x8a1a0c), []rune("*%@o.'"), shaders.RGB{R: 0.6, G: 0.33, B: 0.09}},
	attackRay:   {hex(0x9ce8ff), hex(0xffffff), hex(0x1c6ca8), []rune(`*<>X+'`), shaders.RGB{R: 0.25, G: 0.4, B: 0.5}},
	attackRing:  {hex(0x3cf0ff), hex(0xfffca0), hex(0x14306a), []rune(`z~N/\Z`), shaders.RGB{R: 0.12, G: 0.42, B: 0.5}},
}

// The last boss has the shapes of all attacks, in violet.
var voidStrikes = func() [numBossAttackKinds + 1]strikeStyle {
	styles := strikeStyles
	for i, c := range [...][3]int{{0xc078ff, 0xf4d8ff, 0x32085c}, {0xff5ad0, 0xffe0f6, 0x5c0848}, {0xd0b8ff, 0xffffff, 0x40208c}, {0xa890ff, 0xffd0ff, 0x1c0a50}} {
		s := &styles[i+1]
		s.ground, s.core, s.shape = hex(c[0]), hex(c[1]), hex(c[2])
		s.light = shaders.ToRGB(s.ground).Scale(0.5)
	}
	return styles
}()

// strikeStyle returns the look of the attack that strikes now.
func (v *arenaView) strikeStyle() *strikeStyle {
	b := &v.world.extras.boss
	a := min(max(b.attack, attackRoots), attackRing)
	if b.world == 5 {
		return &voidStrikes[a]
	}
	return &strikeStyles[a]
}

// strikeLight returns the light of a tile where an attack strikes.
func (v *arenaView) strikeLight() shaders.RGB { return v.strikeStyle().light }

// drawStrike draws a tile where an attack strikes now. It kills, so all of it is bright.
func (s *arenaSprite) drawStrike(c *gp.Canvas, i, px, py int) {
	v := s.view
	st, a := v.strikeStyle(), v.world.extras.boss.attack
	tick := v.tick
	x, y := v.world.xy(i)
	for dy := range tileH {
		for dx := range tileW {
			ax, ay := x*tileW+dx, y*tileH+dy
			// How close it is to the middle of the tile, from 0 to 1.
			mid := 1 - (max(float32(dx)-2.5, 2.5-float32(dx))/2.5+float32(abs(dy-1)))/2
			heat, ch := mid, ' '
			pick := func(n float32) { ch = st.chars[int(n*997)%len(st.chars)] }
			switch a {
			case attackSlag: // Slag splashes and bubbles.
				heat = mid + 0.7*shaders.Noise(float32(ax)*0.7, float32(ay)+float32(tick)*0.25) - 0.35
				if n := shaders.Hash(ax+tick/4*31, ay); n < 0.25 {
					pick(n * 4)
				}
			case attackRay: // Splinters of ice rush away from the boss.
				dirX, dirY := v.world.extras.boss.dir.delta()
				n := shaders.Hash(ax-dirX*tick, ay-dirY*(tick/2))
				heat = 0.2 + 0.8*n
				if n < 0.22 {
					pick(n * 4.5)
				}
			case attackRing: // It crackles.
				n := shaders.Hash(ax+tick/2*17, ay+tick/2*5)
				heat = mid*0.5 + 0.6*n
				if n < 0.45 {
					pick(n * 2)
				}
			default: // Roots break out of the ground, from below.
				root := (dx + x + []int{0, 1, 0}[(dy+tick/4)%3]) % 3
				heat = 0.3 * mid
				if root == 0 {
					ch = st.chars[(dy+x+dx)%len(st.chars)]
				} else if dy == 0 && shaders.Hash(ax, tick/4) < 0.5 {
					ch = '^'
				} else {
					heat += 0.4
				}
			}
			bg := mix(st.ground, st.core, min(max(heat, 0), 1))
			s.pixel(c, gp.NewPixelBg(ch, st.shape, bg), px+dx, py+dy, 0)
		}
	}
}
