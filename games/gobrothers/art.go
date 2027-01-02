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

import gp "github.com/nivanov/ghostplay"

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

// The pictures of the brothers, the items, the shots and the lifts.

// brotherColors returns the colors of Pip in the first quest and of Tam in the
// second one. The art uses h hair, s skin, e eye, f scarf, a apron, c shirt,
// r arm, l leg, b boot and t for the flat hat. A map with a t is Tam's, which is how
// drawBrother knows whose head to draw.
func brotherColors(quest int, f form) map[rune]gp.Color {
	m := map[rune]gp.Color{
		'h': hex(0x5b3a29), 's': colorSkin, 'e': colorDark, 'f': hex(0xe4572e),
		'a': hex(0xf3e3c3), 'c': hex(0x9fc4e8), 'r': hex(0x9fc4e8), 'b': colorBoot,
		'l': hex(0x7a5c48), // Trousers of the big ones.
	}
	if quest == 2 {
		m['h'], m['f'], m['a'] = hex(0xb5651d), hex(0x2ec4b6), hex(0xd9c7a7)
		m['c'], m['r'] = hex(0xd6c2ee), colorSkin // Rolled up sleeves.
		m['t'], m['l'] = hex(0x6a5a52), hex(0x4c5078)
	}
	if gp.Uses8BitColors() {
		// The nearest of the 256 colors are pink, olive and gray.
		m['a'] = hex(0xffffd7)
		if quest == 2 {
			m['a'] = hex(0xd7af87)
		} else {
			m['h'] = hex(0x875f00)
		}
	}
	if f == formTinder {
		m['a'] = colorGlow
	}
	return m
}

// playerPose is what the brother is doing.
type playerPose uint8

const (
	poseStand playerPose = iota
	poseRun
	poseJump
	poseSkid
	poseDuck
	poseLost
	poseSwim
	poseClimb
	poseThrow
	poseRope
	poseCount
)

// frames returns the number of pictures of a pose.
func (pose playerPose) frames() int {
	switch pose {
	case poseRun:
		return 3
	case poseSwim, poseClimb:
		return 2
	}
	return 1
}

// The heads of Pip (wild hair) and Tam (a flat hat on tall hair), facing
// right. The face is at least 2 dots high with one eye, and the last column is
// free, so that a running brother can lean into it. Lost has its own head,
// which faces out of the screen.
var (
	smallHeads = [2][]string{
		{"hhhh  ", " hses ", "hhsss "},
		{" tttt ", "hhses ", " hsss "},
	}
	smallFronts = [2][]string{
		{"hh h h", "hesseh", " ssss "},
		{" tttt ", "hesseh", " ssss "},
	}
	bigHeads = [2][]string{
		{"hhhh  ", " hhhh ", "hhhhh ", " hses ", "hhsss ", "  ss  "},
		{" tttt ", "hhhhh ", "hhhhh ", "hhses ", " hsss ", "  ss  "},
	}
	bigFronts = [2][]string{
		{"hh h h", " hhhhh", "hhhhhh", "hesseh", " ssss ", "  ss  "},
		{" tttt ", "hhhhhh", "hhhhhh", "hesseh", " ssss ", "  ss  "},
	}

	// The tufts of Pip's hair point back and move in a run: the head in each of
	// its pictures.
	smallRunHeads = [3][]string{
		smallHeads[0],
		{"hhh h ", "hhses ", " hsss "},
		{"h hhh ", " hses ", "hhsss "},
	}
	bigRunHeads = [3][]string{
		bigHeads[0],
		{"h hhh ", "hhhhh ", " hhhh ", "hhses ", " hsss ", "  ss  "},
		{"hhh h ", " hhhh ", "hhhhh ", " hses ", "hhsss ", "  ss  "},
	}

	smallBodies = [poseCount][][]string{
		poseStand: {{" faaa ", " caaa ", " b  b "}},
		poseRun: {
			{"  faar", "rcaaa ", "b    b"},
			{"  faa ", "  raa ", "  bb  "},
			{" rfaa ", "  caar", "bb  b "},
		},
		poseJump: {{"rfaaar", " caaab", " b    "}},
		poseSkid: {{"  faa ", " rcaar", "   bbb"}},
		poseDuck: {{"rfaaar", "caaaaa", "bb  bb"}},
		poseLost: {{"rfaaar", " caaa ", "b    b"}},
		poseSwim: {
			{" faar ", "rcaaar", "bb    "},
			{"rfaaa ", " caaar", " bb   "},
		},
		poseClimb: {
			{"rfaa  ", " caaar", "  b b "},
			{" faaar", "rcaaa ", " b b  "},
		},
		poseThrow: {{" faarr", " caaa ", " b  b "}},
		poseRope:  {{" faaar", " caaar", "  bb  "}},
	}
	// The chest and legs of the big ones, 6 rows. The knot of the scarf is at
	// the neck. A run strides and leans forward, a skid leans back.
	bigBodies = [poseCount][][]string{
		poseStand: {{" ffc  ", "rcaaa ", "rcaaa ", " caaaa", " l  l ", " bb bb"}},
		poseRun: {
			{"  ffc ", " rcaar", "rcaaa ", " caaa ", "ll  ll", "b    b"},
			{"  ffc ", " rcaa ", " craaa", " caaa ", "  ll  ", "  bbb "},
			{"  ffc ", "rcaaa ", "  caar", "bcaaa ", "   ll ", "    bb"},
		},
		poseJump: {{" ff  r", "ccaaar", "rcaaa ", " caaaa", " l  bb", "bb    "}},
		poseSkid: {{" ffc  ", "rcaaar", " caaa ", "  caa ", "   l l", "   bbb"}},
		poseLost: {{"rff  r", "ccaacc", " caaa ", " caaa ", " l  l ", "b    b"}},
		poseSwim: {
			{" ff   ", "rcaaar", "rcaaa ", " caaa ", "ll    ", "bb    "},
			{" ffrr ", "rcaar ", " caaa ", " caaaa", " l l  ", "b b   "},
		},
		poseClimb: {
			{" ff  r", "rcaaar", " caaa ", " caaa ", " l  l ", " b    "},
			{" ff   ", "rcaaar", " caaar", " caaa ", " l  l ", "    b "},
		},
		poseThrow: {{" ff   ", " caaar", " caaar", "rcaaa ", " laaa ", " b  b "}},
		poseRope:  {{" ff  r", " caarr", "rcaaar", " caaa ", "  ll  ", "  bb  "}},
	}
)

// brotherArt returns the picture of a brother facing right. Ducking has only
// the small picture.
func brotherArt(pose playerPose, big, tam bool, step int) []string {
	who := 0
	if tam {
		who = 1
	}
	n := pose.frames()
	step = (step%n + n) % n
	heads, fronts, runs, bodies := smallHeads, smallFronts, smallRunHeads, &smallBodies
	if big && pose != poseDuck {
		heads, fronts, runs, bodies = bigHeads, bigFronts, bigRunHeads, &bigBodies
	}
	head := heads[who]
	switch {
	case pose == poseLost:
		head = fronts[who]
	case pose == poseRun && !tam:
		head = runs[step]
	}
	art := make([]string, 0, len(head)+len(bodies[pose][step]))
	for _, line := range head {
		if pose == poseRun {
			line = " " + line[:len(line)-1] // The head leans forward.
		}
		art = append(art, line)
	}
	return append(art, bodies[pose][step]...)
}

// scarfKnot returns where the scarf of a brother is tied, for the picture that
// drawBrother draws with the same arguments: dx dots right of x and dy dots
// below feet (so dy is negative). The long part of the scarf starts there.
func scarfKnot(pose playerPose, big, tam, left bool, step int) (dx, dy int) {
	art := brotherArt(pose, big, tam, step)
	for row, line := range art {
		for col, r := range line {
			if r == 'f' {
				if left {
					col = len(line) - 1 - col
				}
				return col, row - len(art)
			}
		}
	}
	return 3, -len(art) / 2
}

// drawBrother draws a brother with the feet on dot row feet. x is the left
// edge of the picture, which is 6 dots wide, and big says if it is 12 or 6
// dots high. step chooses the picture of a run, a swim or a climb.
func drawBrother(p *painter, x, feet int, pose playerPose, big, left bool, step int, colors map[rune]gp.Color) {
	_, tam := colors['t']
	art := brotherArt(pose, big, tam, step)
	p.edged(x, feet-len(art), art, colors, left, false, true)
}

// outline is the edge around actors in one theme. It is chosen once for a world
// and a kind of area, and never from what is behind a dot, so that it is the
// same in every frame and does not flicker.
type outline struct {
	actor, brother gp.Color    // The edge of all actors, and of the brothers.
	behind         [4]gp.Color // Sky and hills.
	soft           bool        // Skin needs a soft edge.
	set            bool
}

// The edges that actors can have. The brothers have a softer one where it is
// enough.
var (
	actorEdges   = []gp.Color{colorEdge, colorRimDim, colorRim}
	brotherEdges = []gp.Color{colorShade, colorEdge, colorRimDim, colorRim}
)

// outlineOf returns the outline for a theme.
func outlineOf(th theme) outline {
	o := outline{behind: [4]gp.Color{th.skyTop, th.skyLow, th.hillFar, th.hillNear}, set: true}
	o.actor, o.brother = bestEdge(actorEdges, o.behind), bestEdge(brotherEdges, o.behind)
	for _, c := range o.behind {
		o.soft = o.soft || distance(colorSkin, c) < 100
	}
	return o
}

// darkOutline is the outline of a picture that has no theme: the cards and the
// ending, which are dark.
var darkOutline = outline{
	actor: colorRimDim, brother: colorRimDim,
	behind: [4]gp.Color{colorDark, colorDark, colorDark, colorDark}, set: true,
}

// bestEdge returns the first edge with a contrast of 3 to all that is behind,
// or the one whose worst contrast is the best.
func bestEdge(edges []gp.Color, behind [4]gp.Color) gp.Color {
	var best gp.Color
	most := 0.0
	for _, e := range edges {
		worst := 21.0
		for _, c := range behind {
			worst = min(worst, contrast(e, c))
		}
		if worst >= 3 {
			return e
		}
		if worst > most {
			best, most = e, worst
		}
	}
	return best
}

// needsEdge reports whether a color can't be seen on some of what is behind.
func (o *outline) needsEdge(c gp.Color) bool {
	for _, b := range o.behind {
		if contrast(c, b) < 3 {
			return true
		}
	}
	return false
}

// actor draws a sprite with the outline of the theme: at the sides and above, at
// the dots that can't be seen on all of its sky and hills.
func (p *painter) actor(x, y int, art []string, colors map[rune]gp.Color, flipX, flipY bool) {
	p.edged(x, y, art, colors, flipX, flipY, false)
}

// edged is actor with the choice of the edge of the brothers. Which dots get an
// edge depends only on the art and the theme. There is none between the left and
// the right end of a row or in a notch of the hair, so that nothing inside a
// picture changes and tufts stay apart.
func (p *painter) edged(x, y int, art []string, colors map[rune]gp.Color, flipX, flipY, brother bool) {
	p.sprite(x, y, art, colors, flipX, flipY)
	o := &p.outline
	if !o.set {
		o = &darkOutline
	}
	edge := o.actor
	if brother {
		edge = o.brother
	}
	// at returns the color of the art at a place on the screen.
	at := func(dx, dy int) (gp.Color, bool) {
		if dy < 0 || dy >= len(art) {
			return gp.Color{}, false
		}
		line := art[dy]
		if flipY {
			line = art[len(art)-1-dy]
		}
		if flipX {
			dx = len(line) - 1 - dx
		}
		if dx < 0 || dx >= len(line) {
			return gp.Color{}, false
		}
		c, ok := colors[rune(line[dx])]
		return c, ok
	}
	// inside reports whether a place is art or between art in its row.
	inside := func(dx, dy int) bool {
		var before, after bool
		if dy < 0 || dy >= len(art) {
			return false
		}
		for i := range len(art[dy]) {
			if _, ok := at(i, dy); ok {
				before, after = before || i <= dx, after || i >= dx
			}
		}
		return before && after
	}
	for dy := range art {
		for dx := range len(art[dy]) {
			c, ok := at(dx, dy)
			if !ok || !o.needsEdge(c) {
				continue
			}
			for _, n := range [3]point{{dx - 1, dy}, {dx + 1, dy}, {dx, dy - 1}} {
				// A notch between two tufts of hair stays open, too.
				above, up := at(n.col, n.row-1)
				below, down := at(n.col, n.row+1)
				if inside(n.col, n.row) || brother && up && down && above == colors['h'] && below == colors['h'] {
					continue
				}
				// Beside skin, a dark dot would read as a nose or a beak.
				left, _ := at(n.col-1, n.row)
				right, _ := at(n.col+1, n.row)
				if n.row == dy && c == colorSkin || left == colorSkin || right == colorSkin {
					if o.soft {
						p.dot(x+n.col, y+n.row, colorSoft)
					}
					continue
				}
				p.dot(x+n.col, y+n.row, edge)
			}
		}
	}
}

// isEdge reports whether a color is one of the edges around actors.
func isEdge(c gp.Color) bool {
	return c == colorShade || c == colorEdge || c == colorRimDim || c == colorRim || c == colorSoft
}

// distance says how unlike two colors are.
func distance(a, b gp.Color) int {
	return abs(int(a.R)-int(b.R)) + abs(int(a.G)-int(b.G)) + abs(int(a.B)-int(b.B))
}

// itemPicture returns the picture of a thing to collect and its colors.
func itemPicture(kind itemKind, ticks int) ([]string, map[rune]gp.Color) {
	switch kind {
	case itemLoaf:
		return []string{"      ", " cccc ", "cdccdc", "cccccc", "bbbbbb", " bbbb "},
			map[rune]gp.Color{'c': hex(0xf0bc70), 'd': hex(0xffe8bc), 'b': hex(0xd08c48)}
	case itemTinder:
		art := []string{"  f   ", " fyf  ", "  ll  ", " jjjj ", " jyyj ", " jjjj "}
		if ticks/8%2 == 1 {
			art = []string{"   f  ", "  fyf ", "  ll  ", " jjjj ", " jyyj ", " jjjj "}
		}
		return art, map[rune]gp.Color{'f': hex(0xff9a2f), 'y': colorCore, 'l': colorStone, 'j': hex(0x9fd8e8)}
	case itemComet:
		m := map[rune]gp.Color{'w': colorWhite, 't': colorGold}
		if ticks/4%2 == 1 {
			m['w'] = colorCore
		}
		return []string{"  w   ", " www  ", "wwwww ", " wwwt ", "  w tt", "     t"}, m
	case itemHeart:
		// A bell in the shape of a heart.
		return []string{" r  r ", "rwrrrr", "rrrrrr", " rrrr ", "  rr  ", "  dd  "},
			map[rune]gp.Color{'r': hex(0xff9ab8), 'w': colorWhite, 'd': colorGold}
	}
	return nil, nil
}

// drawItem draws a thing to collect with the feet on dot row feet.
func drawItem(p *painter, kind itemKind, x, feet, ticks int) {
	art, colors := itemPicture(kind, ticks)
	p.actor(x, feet-len(art), art, colors, false, false)
}

// drawShot draws a spark, a spanner or a ring of silence. x and y are the upper
// left dot of its box, which is w by h dots.
func drawShot(p *painter, kind shotKind, x, y, w, h, ticks int) {
	var art []string
	colors := map[rune]gp.Color{'g': colorGlow, 'w': colorWhite, 's': hex(0xd8dce8), 'r': hex(0xe8e0ff)}
	switch kind {
	case shotSpark:
		art = [][]string{{"wg", "gg"}, {"gw", "gg"}, {"gg", "gw"}, {"gg", "wg"}}[ticks/3%4]
	case shotSpanner:
		art = [][]string{
			{"s s", " s ", " s "},
			{"  s", "ss ", " s "},
			{" s ", " s ", "s s"},
			{" s ", " ss", "s  "},
		}[ticks/4%4]
	case shotRing:
		art = [][]string{
			{"  rrrrr  ", "rr     rr", "  rrrrr  "},
			{" rrrrrrr ", "r       r", " rrrrrrr "},
		}[ticks/6%2]
	case shotGone:
		return
	}
	p.actor(x+floorDiv(w-len(art[0]), 2), y+floorDiv(h-len(art), 2), art, colors, false, false)
}

// drawLift draws a platform that is w dots wide with its upper edge on row y.
func drawLift(p *painter, x, y, w int, th theme) {
	h := max(dotOf(liftHeight), 2)
	s := &th.set
	p.fill(x, y, w, h, s.plat)
	p.fill(x, y, w, 1, s.plat.Lighter(0.35))
	p.fill(x, y+1, 1, h-1, colorIron)
	p.fill(x+w-1, y+1, 1, h-1, colorIron)
	for i := 3; i < w-1; i += tileCols {
		p.dot(x+i, y+1, colorDark)
	}
}

var colorRope = hex(0xd9b382)

// drawPulley draws the wheel that the rope of a pair of lifts runs over, with
// its middle at x and its upper edge on row y.
func drawPulley(p *painter, x, y int) {
	p.sprite(x-1, y, []string{" i ", "idi", " i "},
		map[rune]gp.Color{'i': colorStone, 'd': colorDark}, false, false)
}

// drawEntrances marks the flues that can be entered, and draws the ropes and
// pulleys of the lifts that hang in pairs.
func drawEntrances(p *painter, v view, w *world) {
	a := w.here()
	for _, l := range a.def.entrances() {
		drawSoot(p, v.x(l.at.col*tileSize), v.y(l.at.row*tileSize), l.lying)
	}
	for i := range a.lifts {
		l := &a.lifts[i]
		if l.kind != liftPair || l.gone {
			continue
		}
		x, top := v.x(l.x+l.w/2), v.y(l.top)
		p.fill(x, top, 1, v.y(l.y)-top, colorRope)
		if l.other > 0 {
			o := &a.lifts[i+l.other]
			ox := v.x(o.x + o.w/2)
			p.fill(min(x, ox), top, max(x-ox, ox-x), 1, colorRope)
		}
		drawPulley(p, x, top-1)
	}
}

// playerLook returns the pose of the brother and the step of its pictures.
func playerLook(w *world) (playerPose, int) {
	pl := &w.p
	switch {
	case w.status == statusDying:
		return poseLost, 0
	case w.status == statusRope:
		return poseRope, 0
	case w.status == statusVine:
		return poseClimb, floorDiv(pl.y, tileSize/4)
	case pl.ducking:
		return poseDuck, 0
	case w.justThrew():
		return poseThrow, 0
	case !pl.onGround && w.swimming():
		return poseSwim, w.ticks / 12
	case !pl.onGround:
		return poseJump, 0
	case pl.skidding:
		return poseSkid, 0
	case pl.vx != 0:
		return poseRun, floorDiv(pl.x, tileSize/2)
	}
	return poseStand, 0
}

// justThrew reports whether a spark has just left the hand.
func (w *world) justThrew() bool {
	for i := range w.here().shots {
		s := &w.here().shots[i]
		if s.kind == shotSpark && abs(s.midX()-w.p.midX()) < tileSize*3/2 && (s.vx > 0) == (w.p.dir > 0) {
			return true
		}
	}
	return false
}
