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
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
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

// The checks of the level files. How to use them is at the top of
// wins_test.go.

// tableRow is a row of the table of levels.
type tableRow struct {
	id, name     string
	kind         levelKind
	tiles, timer int
	enemies      string
}

// levelTable is a second copy of the table of levels in spec.md. Burrs come
// from the Magpie and kettles from mortars, so only those are listed.
var levelTable = []tableRow{
	{"1-1", "Morning Bell", kindSurface, 190, 400, "Clod, Roly"},
	{"1-2", "Haystacks", kindTreetops, 160, 300, "Roly, Skip"},
	{"1-3", "Cellar Door", kindUnderground, 180, 400, "Clod, Roly, eel"},
	{"1-4", "Dimmer's Keep", kindCastle, 150, 300, "Sparkwheel"},
	{"2-1", "Tidewall", kindSurface, 200, 400, "Clod, Roly, Skip, eel"},
	{"2-2", "Herring Row", kindSurface, 200, 300, "Roly, Clod"},
	{"2-3", "Sunken Chapel", kindWater, 170, 400, "jelly, dart"},
	{"2-4", "Brine's Keep", kindCastle, 150, 300, "Sparkwheel, Ember"},
	{"3-1", "Rooftops", kindTreetops, 170, 300, "Roly, Skip"},
	{"3-2", "Lantern Street", kindSurface, 200, 400, "Clod, Roly, mortar"},
	{"3-3", "Thieves' Cellar", kindUnderground, 190, 400, "Tinker, Roly"},
	{"3-4", "Gloam's Keep", kindCastle, 180, 400, "Sparkwheel, Ember"},
	{"4-1", "Root Cellar", kindUnderground, 200, 400, "Roly, beetle, eel"},
	{"4-2", "Canopy", kindTreetops, 170, 300, "Skip, Tinker"},
	{"4-3", "Magpie Orchard", kindSurface, 220, 400, "Magpie, eel"},
	{"4-4", "Thresher's Keep", kindCastle, 160, 300, "Sparkwheel, eel"},
	{"5-1", "Under the Ice", kindWater, 180, 400, "jelly, dart"},
	{"5-2", "White Morning", kindSurface, 210, 300, "Roly, Skip, Clod"},
	{"5-3", "Kettle Pass", kindTreetops, 180, 400, "mortar, beetle"},
	{"5-4", "Rime's Keep", kindCastle, 150, 300, "long Sparkwheel, Ember"},
	{"6-1", "Flue Maze", kindSurface, 220, 400, "eel, beetle, Roly"},
	{"6-2", "Counterweight", kindUnderground, 180, 300, "beetle, mortar"},
	{"6-3", "Night Shift", kindTreetops, 190, 300, "Tinker, Roly"},
	{"6-4", "Slagg's Keep", kindCastle, 190, 400, "Sparkwheel, Ember"},
	{"7-1", "Storm Bridge", kindTreetops, 220, 300, "dart, Skip"},
	{"7-2", "Gun Coast", kindSurface, 200, 400, "mortar, Tinker, Skip"},
	{"7-3", "The Wreck", kindWater, 190, 400, "jelly, dart"},
	{"7-4", "Gale's Keep", kindCastle, 170, 300, "Ember, long Sparkwheel"},
	{"8-1", "Broken Stairs", kindTreetops, 210, 400, "mortar, Skip"},
	{"8-2", "The Quiet Road", kindSurface, 230, 300, "Clod, Roly, beetle"},
	{"8-3", "Last Watch", kindUnderground, 220, 400, "Tinker, Magpie, beetle"},
	{"8-4", "The Hush", kindCastle, 230, 400, "Sparkwheel, Ember, jelly, dart"},
}

// families gives each character of an enemy the name that the table uses.
var families = map[enemyKind]string{
	enemyClod: "Clod", enemyRolyAmber: "Roly", enemyRolySlate: "Roly", enemySkipAmber: "Skip",
	enemySkipSlate: "Skip", enemyBeetle: "beetle", enemyEel: "eel", enemyTinker: "Tinker", enemyMortar: "mortar",
	enemyMagpie: "Magpie", enemyJelly: "jelly", enemyDartSlate: "dart", enemyDartAmber: "dart",
	enemyEmber: "Ember", enemyWheel: "Sparkwheel", enemyWheelLong: "long Sparkwheel",
	enemyWarden: "Warden",
}

// mapFile is a level with its map, for the checks.
type mapFile struct {
	report func(string) // Gets each broken rule.
	lv     *level
	m      *areaDef
}

// fail reports a broken rule at a column of the map.
func (f *mapFile) fail(col int, format string, args ...any) {
	where := ""
	if f.m != f.lv.areas[0] {
		where = " (room " + f.m.name + ")"
	}
	f.report(fmt.Sprintf("levels/%s.txt: column %d%s: %s", f.lv.id, col, where, fmt.Sprintf(format, args...)))
}

func (f *mapFile) tile(col, row int) tile {
	return (&area{def: f.m, tiles: f.m.tiles}).tileAt(col, row)
}

// footing reports whether there is something to stand on or to swim in, in a
// column: ground, a lift, the way of a kettle or water.
func (f *mapFile) footing(col int) bool {
	if f.m.kind == kindWater {
		return true
	}
	// The solid rows at the top are a ceiling, which nobody stands on. A wall
	// from the top to the bottom is none.
	top := 0
	for top < rows && f.tile(col, top).solid() {
		top++
	}
	if top == rows {
		return true
	}
	for row := top; row < rows; row++ {
		if f.tile(col, row).solid() {
			return true
		}
	}
	for _, l := range f.m.lifts {
		from, to := l.at.col, l.at.col+l.width
		switch l.kind {
		case liftHorizontal:
			from, to = from+min(l.distance, 0), to+max(l.distance, 0)
		case liftPair:
			if col >= l.other.col && col < l.other.col+l.width {
				return true
			}
		}
		if col >= from && col < to {
			return true
		}
	}
	for _, w := range f.m.waters {
		if col >= w.from && col <= w.to {
			return true
		}
	}
	for c := col - 16; c <= col+16; c++ {
		for row := range rows {
			if c >= 0 && c < f.m.width && f.tile(c, row) == tileMortar {
				return true
			}
		}
	}
	return false
}

// gaps returns the stretches of columns without footing.
func (f *mapFile) gaps() (all [][2]int) {
	for col := 0; col < f.m.width; col++ {
		if f.footing(col) {
			continue
		}
		from := col
		for col < f.m.width && !f.footing(col) {
			col++
		}
		all = append(all, [2]int{from, col})
	}
	return all
}

// Rule 1: gaps and the height of blocks.
func (f *mapFile) checkJumps() {
	for _, g := range f.gaps() {
		switch n := g[1] - g[0]; {
		case n > 7:
			f.fail(g[0], "a gap of %d tiles, more than 7", n)
		case n > 4 && !f.runUp(g[0]):
			f.fail(g[0], "a gap of %d tiles needs 5 free tiles before it for the run", n)
		}
	}
	if f.m.kind == kindWater {
		return
	}
	for row := range rows {
		for col := range f.m.width {
			if !f.tile(col, row).full() {
				continue
			}
			for below := row + 1; below < rows; below++ {
				if f.tile(col, below).solid() {
					if below-row != 4 {
						f.fail(col, "the block in row %d is %d rows above where the player stands, not 4", row, below-row)
					}
					break
				}
			}
		}
	}
}

// runUp reports whether the 5 columns before a gap are flat and free.
func (f *mapFile) runUp(gap int) bool {
	for row := 1; row < rows; row++ {
		ok := true
		for col := gap - 5; col < gap; col++ {
			ok = ok && col >= 0 && f.tile(col, row).solid() && !f.tile(col, row-1).solid()
		}
		if ok {
			return true
		}
	}
	return false
}

// Rule 2: a safe start, and the first enemy of a new kind is alone. That a
// mistake there costs no life has to be seen by the author.
func (f *mapFile) checkStart(first map[string]string) {
	for _, s := range f.m.spawns {
		if s.at.col < 10 {
			f.fail(s.at.col, "an enemy in the first 10 tiles")
		}
	}
	for _, g := range f.gaps() {
		if g[0] < 10 {
			f.fail(g[0], "a gap in the first 10 tiles")
		}
	}
	for col := range 10 {
		for row := range rows {
			if f.tile(col, row) == tileBronze {
				f.fail(col, "molten bronze in the first 10 tiles")
			}
		}
	}
	checked := map[string]bool{}
	spawns := slices.Clone(f.m.spawns)
	slices.SortFunc(spawns, func(a, b spawn) int { return cmp.Compare(a.at.col, b.at.col) })
	for i, s := range spawns {
		name := families[s.kind]
		if s.quest2 || checked[name] || first[name] != f.lv.id || s.kind == enemyWarden {
			continue
		}
		checked[name] = true
		for j, o := range spawns {
			if j != i && !o.quest2 && abs(o.at.col-s.at.col) <= 5 {
				f.fail(s.at.col, "the first %s of the game is not alone, another enemy is in column %d", name, o.at.col)
				break
			}
		}
		if s.kind == enemyEmber {
			continue // It lives in the bronze of a gap.
		}
		for _, g := range f.gaps() {
			if s.at.col >= g[0]-3 && s.at.col < g[1]+3 {
				f.fail(s.at.col, "the first %s of the game is at a gap", name)
			}
		}
	}
}

// Rule 5: power-ups and chimes.
func (f *mapFile) checkThings() {
	var power []int
	chimes := 0
	for ai, a := range f.lv.areas {
		for i, t := range a.tiles {
			switch t {
			case tileChime, tileDrumChime, tileHiddenChime, tileBrickMany:
				chimes++
			case tileDrumPower, tileBrickPower, tileBrickComet:
				col := i % a.width
				if ai == 0 {
					power = append(power, col)
				}
			}
		}
	}
	slices.Sort(power)
	if chimes < 20 || chimes > 60 {
		f.fail(0, "%d chimes, not 20 to 60", chimes)
	}
	if len(power) < 1 || len(power) > 3 {
		f.fail(0, "%d power-ups on the map, not 1 to 3", len(power))
		return
	}
	if power[0] >= 40 {
		f.fail(power[0], "the first power-up is not in the first 40 tiles")
	}
	if f.m.hasHalf && power[len(power)-1] <= f.m.halfway.col {
		f.fail(f.m.halfway.col, "no power-up after the halfway point")
	}
}

// Rule 8: the halfway point.
func (f *mapFile) checkHalfway() {
	none := f.m.kind == kindCastle || f.lv.world == 8
	switch h := f.m.halfway; {
	case none && f.m.hasHalf:
		f.fail(h.col, "castles and world 8 have no halfway point")
	case none:
	case !f.m.hasHalf:
		f.fail(f.m.width/2, "no halfway point ':'")
	default:
		if p := 100 * h.col / f.m.width; p < 45 || p > 60 {
			f.fail(h.col, "the halfway point is at %d%% of the length, not 45 to 60%%", p)
		}
		if !f.tile(h.col, h.row+1).solid() {
			f.fail(h.col, "the halfway point is not on the ground")
		}
		for _, s := range f.m.spawns {
			if abs(s.at.col-h.col) <= 4 {
				f.fail(h.col, "an enemy in column %d is too near to the halfway point", s.at.col)
			}
		}
	}
}

// A loop sets everything back by its length, so the map has to look the same
// around both of its ends, as far as the view reaches: 7 columns before to 9
// after. Nothing in the part can be collected, and nothing there moves on its
// own, because it is not set back.
func (f *mapFile) checkLoops() {
	const before, after = 7, 9
	for _, l := range f.m.loops {
		if l.from < before {
			f.fail(l.from, "the loop of %s starts before column %d", f.m.name, before)
			continue
		}
		for d := -before; d <= after; d++ {
			if !f.sameColumn(l.from+d, l.to+d) {
				f.fail(l.from+d, "the loop of %s looks different in column %d", f.m.name, l.to+d)
				break
			}
		}
		for col := l.from; col < l.to; col++ {
			for row := range rows {
				if t := f.tile(col, row); t == tileChime || t.full() {
					f.fail(col, "a chime, a drum or a full brick inside of a loop of %s", f.m.name)
				}
			}
		}
		for _, d := range f.m.lifts {
			lo, hi := d.at.col, d.at.col+d.width
			switch d.kind {
			case liftHorizontal:
				lo, hi = lo+min(d.distance, 0), hi+max(d.distance, 0)
			case liftPair:
				lo, hi = min(lo, d.other.col), max(hi, d.other.col+d.width)
			}
			if lo < l.to && hi > l.from {
				f.fail(lo, "a lift inside of a loop of %s", f.m.name)
			}
		}
	}
}

// sameColumn reports whether two columns have the same tiles and enemies.
func (f *mapFile) sameColumn(a, b int) bool {
	for row := range rows {
		if f.tile(a, row) != f.tile(b, row) {
			return false
		}
	}
	at := func(col int) (all []spawn) {
		for _, s := range f.m.spawns {
			if s.at.col == col {
				s.at.col = 0
				all = append(all, s)
			}
		}
		return all
	}
	return slices.Equal(at(a), at(b))
}

// free reports whether the cells of two columns are not solid in the rows from
// <= row < to of an area. Rows outside of it are free.
func free(a *areaDef, col, width, from, to int) bool {
	for row := max(from, 0); row < min(to, rows); row++ {
		for c := col; c < col+width; c++ {
			if c < 0 || c >= a.width || a.tiles[row*a.width+c].solid() {
				return false
			}
		}
	}
	return true
}

func (f *mapFile) breakable(col, row int) bool {
	return row < 0 || !f.tile(col, row).solid() || f.tile(col, row) == tileBrick
}

// Each flue and warp can be stood at, and each vine can grow to the top.
func (f *mapFile) checkEntrances() {
	for _, l := range f.m.links {
		col, row := l.at.col, l.at.row
		switch {
		case l.kind == linkBack:
		case l.kind == linkVine:
			if !free(f.m, col, 1, 0, row) {
				f.fail(col, "the vine of %s runs into something above it", f.m.name)
			}
		case l.lying:
			if !free(f.m, col-1, 1, row, row+2) {
				f.fail(col, "the mouth of a lying flue in %s is closed by a wall", f.m.name)
			} else if f.m.kind != kindWater && (row+2 >= rows || !f.tile(col-1, row+2).solid()) {
				f.fail(col, "no floor in front of the lying flue in %s", f.m.name)
			}
		case !free(f.m, col, 2, row-1, row) || !f.breakable(col, row-2) || !f.breakable(col+1, row-2):
			// A small player needs one row, a big one breaks bricks above it.
			f.fail(col, "the flue in %s is closed from above", f.m.name)
		}
	}
}

// Who comes into another area arrives on ground, not in a wall or in bronze,
// and is not hit at once.
func (f *mapFile) checkArrivals() {
	for _, l := range f.m.links {
		if l.kind == linkWarp {
			continue
		}
		to := f.lv.areas[l.area]
		at := func(row int) tile { return to.tiles[row*to.width+l.arrive] }
		// A flue leads out of the topmost rim or lying mouth of the column.
		mouth, lying := -1, false
		for row := 0; l.kind == linkFlue && row < rows && mouth < 0; row++ {
			switch at(row) {
			case tileRimLeft:
				mouth = row
			case tileLyingMouthTop:
				mouth, lying = row, true
			}
		}
		switch {
		case lying:
			if !free(to, l.arrive-1, 1, mouth, mouth+2) {
				f.fail(l.arrive, "the lying flue from %s leads into a wall of %s", f.m.name, to.name)
			}
		case mouth >= 0:
			if !free(to, l.arrive, 2, mouth-2, mouth) {
				f.fail(l.arrive, "the flue from %s leads into a wall of %s", f.m.name, to.name)
			}
		default:
			ground, bronze := -1, false
			for row := range rows {
				if ground < 0 && at(row).solid() {
					ground = row
				}
				bronze = bronze || ground < 0 && at(row) == tileBronze
			}
			if ground < 0 {
				f.fail(l.arrive, "no ground below the arrival from %s in %s", f.m.name, to.name)
			}
			if bronze {
				f.fail(l.arrive, "the arrival from %s in %s is in molten bronze", f.m.name, to.name)
			}
			// A vine leads onto the lowest ground, not through the top.
			if l.kind != linkVine && at(0).solid() {
				f.fail(l.arrive, "the player falls in from %s through a closed top of %s", f.m.name, to.name)
			}
		}
		if l.kind == linkVine {
			continue
		}
		for quest := 1; quest <= 2; quest++ {
			if col, hurt := hurtOnArrival(f.lv, l, quest); hurt {
				f.fail(l.arrive, "in quest %d, the player who comes from %s into %s is hurt at column %d within %d ticks",
					quest, f.m.name, to.name, col, arrivalTicks)
			}
		}
	}
}

// arrivalTicks is the time of rule 3 in which no enemy may hit the player.
const arrivalTicks = 30

// hurtOnArrival plays an arrival with the real rules: the player, who is small,
// comes out of the flue or falls in and then stands still.
func hurtOnArrival(lv *level, l linkDef, quest int) (col int, hurt bool) {
	w := newWorld(lv, 1, newPlayerState(), quest)
	ticks := arrivalTicks
	if l.kind == linkFlue {
		w.trip, w.status, w.wait = trip{area: l.area, arrive: l.arrive}, statusFlue, flueTicks/2-1
		ticks += flueTicks / 2
	} else {
		w.dropIn(l.area, l.arrive)
	}
	for range ticks {
		w.tick(action{})
		if w.status == statusDying || w.status == statusDead {
			return w.p.x / tileSize, true
		}
	}
	return 0, false
}

// Each Warden stands on its bridge, near the right end.
func (f *mapFile) checkWarden() {
	const near = 4
	br := f.m.bridge
	for _, s := range f.m.spawns {
		if s.kind != enemyWarden {
			continue
		}
		end := br.col + br.width
		switch {
		case br.width == 0:
			f.fail(s.at.col, "a Warden without a bridge")
		case s.at.row != br.row-1:
			f.fail(s.at.col, "the Warden does not stand on the bridge in row %d", br.row)
		case s.at.col < br.col || s.at.col+2 > end || end-(s.at.col+2) > near:
			f.fail(s.at.col, "the Warden is not near the right end of the bridge, column %d", end)
		}
	}
}

// Each room can be reached from the map, and each has a way out that ends on
// the map or in another level. That the ways can be used is tried by TestRooms.
func (f *mapFile) checkRooms() {
	reached := f.linked(0)
	for i, a := range f.lv.areas[1:] {
		if !reached[i+1] {
			f.fail(0, "no way into the room %s", a.name)
		}
		// A warp leaves the level.
		out := false
		for j := range f.linked(i + 1) {
			out = out || j == 0 || slices.ContainsFunc(f.lv.areas[j].links, func(l linkDef) bool { return l.kind == linkWarp })
		}
		if !out {
			f.fail(0, "no way out of the room %s", a.name)
		}
	}
}

// linked returns the areas that the links lead to from an area, and itself.
func (f *mapFile) linked(from int) map[int]bool {
	seen := map[int]bool{from: true}
	for todo := []int{from}; len(todo) > 0; {
		i := todo[0]
		todo = todo[1:]
		for _, l := range f.lv.areas[i].links {
			if l.kind != linkWarp && !seen[l.area] {
				seen[l.area] = true
				todo = append(todo, l.area)
			}
		}
	}
	return seen
}

// claim is what the table of levels in spec.md says about a level beyond its
// enemies, as far as it can be counted.
type claim struct {
	bonus int        // Bonus rooms.
	warp  int        // World that the warp of the level leads to.
	ways  []int      // Ways of each loop.
	tiles []tile     // At least one of each.
	lifts []liftKind // At least one of each.
	vine  bool       // A vine into the clouds.
}

var levelClaims = map[string]claim{
	"1-1": {bonus: 1, tiles: []tile{tileHiddenLife}},
	"1-2": {lifts: []liftKind{liftVertical}},
	"1-3": {bonus: 1, tiles: []tile{tileBrick}},
	"2-1": {warp: 4, vine: true},
	"2-2": {tiles: []tile{tileBrickComet}},
	"3-1": {lifts: []liftKind{liftPair}, tiles: []tile{tileSpring}},
	"3-2": {tiles: []tile{tileHiddenLife, tileMortar}},
	"3-3": {bonus: 1},
	"3-4": {ways: []int{2}},
	"4-1": {bonus: 1},
	"4-3": {bonus: 1},
	"5-2": {bonus: 1, warp: 7},
	"6-1": {bonus: 3},
	"6-2": {lifts: []liftKind{liftPair}},
	"6-3": {lifts: []liftKind{liftFalling}, tiles: []tile{tileSpring}},
	"6-4": {ways: []int{3}},
	"7-2": {bonus: 1},
	"7-4": {lifts: []liftKind{liftUp}},
	"8-1": {bonus: 1},
	"8-2": {tiles: []tile{tileHiddenLife}},
	"8-4": {ways: []int{3, 3, 3, 3}},
}

// checkClaims checks the secrets, warps, loops and things of the table. A life
// may also be in a brick.
func (f *mapFile) checkClaims() {
	want := levelClaims[f.lv.id]
	bonus, vine := 0, false
	var warps, ways []int
	tiles := map[tile]bool{}
	lifts := map[liftKind]bool{}
	for i, a := range f.lv.areas {
		if i > 0 && a.width == viewTiles && a.kind != kindWarp && a.kind != kindClouds {
			bonus++
			if !slices.ContainsFunc(a.links, func(l linkDef) bool { return l.kind == linkFlue }) {
				f.fail(0, "the bonus room %s has no flue as its exit", a.name)
			}
		}
		for _, t := range a.tiles {
			if t == tileBrickLife {
				t = tileHiddenLife
			}
			tiles[t] = true
		}
		for _, d := range a.lifts {
			lifts[d.kind] = true
		}
		for _, l := range a.links {
			switch l.kind {
			case linkWarp:
				warps = append(warps, l.world)
			case linkVine:
				vine = vine || f.lv.areas[l.area].kind == kindClouds
			}
		}
		for _, l := range a.loops {
			ways = append(ways, len(l.ways))
			notes := slices.Clone(l.notes)
			slices.Sort(notes)
			if f.lv.id == "8-4" && len(slices.Compact(notes)) != len(l.ways) {
				f.fail(l.from, "the doors of a loop don't have notes that differ")
			}
		}
	}
	if bonus != want.bonus {
		f.fail(0, "%d bonus rooms, not %d", bonus, want.bonus)
	}
	var wantWarps []int
	if want.warp != 0 {
		wantWarps = []int{want.warp}
	}
	if !slices.Equal(warps, wantWarps) {
		f.fail(0, "warps to the worlds %v, not %v", warps, wantWarps)
	}
	if !slices.Equal(ways, want.ways) {
		f.fail(0, "loops with %v ways, not %v", ways, want.ways)
	}
	if want.vine && !vine {
		f.fail(0, "no vine into the clouds")
	}
	for _, t := range want.tiles {
		if !tiles[t] {
			f.fail(0, "the table asks for a tile of kind %d", t)
		}
	}
	for _, k := range want.lifts {
		if !lifts[k] {
			f.fail(0, "the table asks for a lift of kind %d", k)
		}
	}
	switch m := f.m; {
	case f.lv.id == "4-4" && !(slices.ContainsFunc(m.spawns, func(s spawn) bool { return s.kind == enemyWheel && s.reverse }) &&
		slices.ContainsFunc(m.spawns, func(s spawn) bool { return s.kind == enemyWheel && !s.reverse })):
		f.fail(0, "no two Sparkwheels that turn against each other")
	case f.lv.id == "8-4" && len(m.waters) == 0:
		f.fail(0, "no part below water")
	}
}

// A level ends at a rope, and a castle at the lever behind the bridge of its
// one Warden. The levels follow each other in the order of the table.
func (f *mapFile) checkEnd() {
	castle := f.m.kind == kindCastle
	rope, lever := slices.Index(f.m.tiles, tileRope), slices.Index(f.m.tiles, tileLever)
	if castle && (lever < 0 || rope >= 0) {
		f.fail(0, "a castle ends at a lever, without a rope")
	}
	if !castle && (rope < 0 || lever >= 0) {
		f.fail(0, "the level ends at a rope, without a lever")
	}
	if br := f.m.bridge; castle && lever >= 0 && (br.width == 0 || lever%f.m.width < br.col+br.width) {
		f.fail(lever%f.m.width, "the lever is not behind a bridge")
	}
	wardens := 0
	for _, a := range f.lv.areas {
		for _, s := range a.spawns {
			if s.kind == enemyWarden {
				wardens++
			}
		}
	}
	if castle && wardens != 1 {
		f.fail(0, "%d Wardens, not 1", wardens)
	}
	i := slices.IndexFunc(levelTable, func(l tableRow) bool { return l.id == f.lv.id })
	next := ""
	if i >= 0 && i+1 < len(levelTable) {
		next = levelTable[i+1].id
	}
	if f.lv.next != next {
		f.fail(0, "next is %q, not %q", f.lv.next, next)
	}
}

// checkLevel runs all checks of one level.
func checkLevel(lv *level, want tableRow, report func(string)) {
	f := &mapFile{report: report, lv: lv, m: lv.areas[0]}
	if lv.name != want.name || lv.kind != want.kind || lv.time != want.timer {
		f.fail(0, "name, kind or time is %q, %d, %d, not %q, %d, %d",
			lv.name, lv.kind, lv.time, want.name, want.kind, want.timer)
	}
	if w := f.m.width; 100*w < 85*want.tiles || 100*w > 115*want.tiles {
		f.fail(w-1, "the length is %d, not %d within 15%%", w, want.tiles)
	}
	f.checkEnemies(strings.Split(want.enemies, ", "))
	f.checkStart(firstLevels())
	f.checkThings()
	f.checkHalfway()
	for _, a := range lv.areas {
		g := &mapFile{report: report, lv: lv, m: a}
		g.checkJumps()
		g.checkLoops()
		g.checkEntrances()
		g.checkArrivals()
	}
	f.checkWarden()
	f.checkRooms()
	f.checkClaims()
	f.checkEnd()
}

// firstLevels maps each family of enemies to the level that introduces it.
func firstLevels() map[string]string {
	first := map[string]string{}
	for _, l := range levelTable {
		for _, name := range strings.Split(l.enemies, ", ") {
			if _, ok := first[name]; !ok {
				first[name] = l.id
			}
		}
	}
	return first
}

func TestMaps(t *testing.T) {
	ids := levelIDs(t)
	var missing []string
	for _, l := range levelTable {
		if !slices.Contains(ids, l.id) {
			missing = append(missing, l.id)
		}
	}
	if len(missing) > 0 {
		t.Errorf("levels without a file: %s", strings.Join(missing, " "))
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			i := slices.IndexFunc(levelTable, func(l tableRow) bool { return l.id == id })
			if i < 0 {
				t.Fatalf("levels/%s.txt: not in the table", id)
			}
			lv, err := loadLevel(id)
			if err != nil {
				t.Fatal(err)
			}
			checkLevel(lv, levelTable[i], func(msg string) { t.Error(msg) })
		})
	}
}

// checkEnemies compares the kinds of enemies of all areas with the table.
func (f *mapFile) checkEnemies(want []string) {
	if f.m.kind == kindCastle {
		want = append(want, "Warden")
	}
	found := map[string]bool{}
	for _, a := range f.lv.areas {
		for _, s := range a.spawns {
			if s.quest2 {
				continue
			}
			name := families[s.kind]
			// A long wheel counts as a wheel where the table doesn't ask for
			// long ones.
			if name == "long Sparkwheel" && !slices.Contains(want, name) {
				name = "Sparkwheel"
			}
			found[name] = true
			if !slices.Contains(want, name) && !(name == "Sparkwheel" && slices.Contains(want, "long Sparkwheel")) {
				f.fail(s.at.col, "%s is not an enemy of this level (area %s)", name, a.name)
			}
		}
		if slices.Contains(a.tiles, tileMortar) {
			found["mortar"] = true
			if !slices.Contains(want, "mortar") {
				f.fail(0, "a mortar is not in this level (area %s)", a.name)
			}
		}
	}
	for _, name := range want {
		if !found[name] {
			f.fail(0, "no %s", name)
		}
	}
}

// levelText is a level with the rows of its areas as they are written.
type levelText struct {
	lv    *level
	areas [][]string
}

// checkRepeats is rule 7: no group of 24 columns appears in two levels. The
// staircases at the end are left out. Rooms are narrower than a group, so two
// levels don't have the same room either. Only exact copies are found, not
// mirrored or nearly equal ones, and not one that is moved up or down.
func checkRepeats(all []levelText, report func(string)) {
	const group = 24
	type place struct {
		id  string
		col int
	}
	seen := map[string]place{}
	reported := map[[2]string]bool{}
	rooms := map[string]string{}
	for _, l := range all {
		id, m := l.lv.id, l.lv.areas[0]
		end := m.width
		for i, tl := range m.tiles {
			if tl == tileRope {
				end = min(end, i%m.width-16)
			}
		}
		for ai, area := range l.areas {
			width := len(area[0])
			if ai == 0 {
				width = end
			} else {
				key := strings.Join(area, "\n")
				if at, ok := rooms[key]; ok && at != id {
					report(fmt.Sprintf("levels/%s.txt: column 0: the room %s is the same as one of levels/%s.txt",
						id, l.lv.areas[ai].name, at))
				}
				rooms[key] = id
			}
			for col := 0; col+group <= width; col++ {
				var b strings.Builder
				for _, row := range area {
					b.WriteString(strings.NewReplacer("@", " ", ":", " ").Replace(row[col : col+group]))
					b.WriteByte('\n')
				}
				key := b.String()
				at, ok := seen[key]
				if !ok {
					seen[key] = place{id, col}
					continue
				}
				if at.id != id && !reported[[2]string{at.id, id}] {
					reported[[2]string{at.id, id}] = true
					report(fmt.Sprintf("levels/%s.txt: column %d: the %d columns from here are the same as from column %d of levels/%s.txt",
						id, col, group, at.col, at.id))
				}
			}
		}
	}
}

func loadText(t *testing.T, id string) levelText {
	t.Helper()
	lv, err := loadLevel(id)
	if err != nil {
		t.Fatal(err)
	}
	return levelText{lv, levelRows(t, id)}
}

func TestMapsDiffer(t *testing.T) {
	var all []levelText
	for _, id := range levelIDs(t) {
		all = append(all, loadText(t, id))
	}
	checkRepeats(all, func(msg string) { t.Error(msg) })
}

// Each check sees the rule that it is for broken in a copy of a level.
func TestMapChecksFail(t *testing.T) {
	// set puts a tile into the cells of an area, columns from to to, both
	// included.
	set := func(a *areaDef, from, to, row int, tl tile) {
		for c := from; c <= to; c++ {
			a.tiles[row*a.width+c] = tl
		}
	}
	// hole takes all but the two rows of the ceiling out of some columns.
	hole := func(a *areaDef, from, to int) {
		for row := 2; row < rows; row++ {
			set(a, from, to, row, tileAir)
		}
	}
	replace := func(lv *level, old, by tile) {
		for _, a := range lv.areas {
			for i := range a.tiles {
				if a.tiles[i] == old {
					a.tiles[i] = by
				}
			}
		}
	}
	add := func(a *areaDef, k enemyKind, col, row int, quest2 bool) {
		a.spawns = append(a.spawns, spawn{kind: k, at: point{col, row}, quest2: quest2})
	}
	drop := func(lv *level, k enemyKind) {
		for _, a := range lv.areas {
			a.spawns = slices.DeleteFunc(a.spawns, func(s spawn) bool { return s.kind == k })
		}
	}
	link := func(a *areaDef, k linkKind) *linkDef {
		return &a.links[slices.IndexFunc(a.links, func(l linkDef) bool { return l.kind == k })]
	}
	warden := func(lv *level) *spawn {
		a := lv.areas[0]
		return &a.spawns[slices.IndexFunc(a.spawns, func(s spawn) bool { return s.kind == enemyWarden })]
	}
	for _, tc := range []struct {
		name, id, want string
		ruin           func(lv *level, m *areaDef)
	}{
		{"name", "1-1", "name, kind or time", func(lv *level, m *areaDef) { lv.name = "x" }},
		{"time", "1-1", "name, kind or time", func(lv *level, m *areaDef) { lv.time++ }},
		{"length", "1-1", "the length is", func(lv *level, m *areaDef) {
			// Twice as long: each row twice.
			var tiles []tile
			for row := range rows {
				r := m.tiles[row*m.width : (row+1)*m.width]
				tiles = append(append(tiles, r...), r...)
			}
			m.width, m.tiles = 2*m.width, tiles
		}},
		{"foreign enemy", "1-1", "is not an enemy", func(lv *level, m *areaDef) { add(m, enemyTinker, 60, 10, false) }},
		{"missing enemy", "1-1", "no Clod", func(lv *level, m *areaDef) { drop(lv, enemyClod) }},
		{"early enemy", "1-1", "an enemy in the first 10", func(lv *level, m *areaDef) { add(m, enemyClod, 8, 10, true) }},
		{"early gap", "1-1", "a gap in the first 10", func(lv *level, m *areaDef) { hole(m, 5, 6) }},
		{"early bronze", "1-1", "bronze in the first 10", func(lv *level, m *areaDef) { set(m, 5, 5, 12, tileBronze) }},
		{"first not alone", "1-1", "is not alone", func(lv *level, m *areaDef) {
			for col := 10; col < 60; col += 5 {
				add(m, enemyClod, col, 10, false)
			}
		}},
		{"first at a gap", "1-1", "is at a gap", func(lv *level, m *areaDef) { add(m, enemyClod, 12, 10, false); hole(m, 13, 14) }},
		{"wide gap", "1-1", "more than 7", func(lv *level, m *areaDef) { hole(m, 60, 69) }},
		{"wide gap under a ceiling", "1-4", "more than 7", func(lv *level, m *areaDef) { hole(m, 40, 49) }},
		{"no run", "1-1", "free tiles before it", func(lv *level, m *areaDef) { hole(m, 60, 65); hole(m, 57, 57) }},
		{"block height", "1-1", "rows above where", func(lv *level, m *areaDef) { set(m, 60, 60, 8, tileDrumChime) }},
		{"block in a room", "1-1", "(room cave)", func(lv *level, m *areaDef) { set(lv.areas[1], 6, 6, 9, tileBrickMany) }},
		{"few chimes", "1-1", "chimes, not 20", func(lv *level, m *areaDef) { replace(lv, tileChime, tileAir) }},
		{"no power-up", "1-1", "power-ups on the map", func(lv *level, m *areaDef) {
			replace(lv, tileDrumPower, tileStone)
			replace(lv, tileBrickPower, tileStone)
		}},
		{"late power-up", "1-1", "not in the first 40", func(lv *level, m *areaDef) {
			replace(lv, tileDrumPower, tileStone)
			replace(lv, tileBrickPower, tileStone)
			set(m, 100, 100, 7, tileDrumPower)
		}},
		{"no late power-up", "1-1", "after the halfway", func(lv *level, m *areaDef) { m.halfway.col = m.width - 1 }},
		{"halfway in a castle", "1-4", "have no halfway", func(lv *level, m *areaDef) { m.hasHalf = true }},
		{"no halfway", "1-1", "no halfway point ':'", func(lv *level, m *areaDef) { m.hasHalf = false }},
		{"halfway early", "1-1", "of the length", func(lv *level, m *areaDef) { m.halfway.col = 20 }},
		{"halfway in the air", "1-1", "not on the ground", func(lv *level, m *areaDef) { m.halfway.row = 3 }},
		{"enemy at halfway", "1-1", "too near to the halfway", func(lv *level, m *areaDef) { add(m, enemyClod, m.halfway.col+3, 10, true) }},
		{"loop looks different", "3-4", "looks different", func(lv *level, m *areaDef) { set(m, m.loops[0].to, m.loops[0].to, 4, tileStone) }},
		{"chime in a loop", "3-4", "inside of a loop", func(lv *level, m *areaDef) { set(m, 60, 60, 4, tileDrumChime) }},
		{"lift in a loop", "3-4", "a lift inside", func(lv *level, m *areaDef) {
			m.lifts = append(m.lifts, liftDef{at: point{60, 9}, width: 3})
		}},
		{"closed flue", "1-1", "closed from above", func(lv *level, m *areaDef) {
			l := link(m, linkFlue)
			set(m, l.at.col, l.at.col+1, l.at.row-1, tileStone)
		}},
		{"closed lying flue", "1-1", "closed by a wall", func(lv *level, m *areaDef) {
			r := lv.areas[1]
			l := link(r, linkFlue)
			set(r, l.at.col-1, l.at.col-1, l.at.row, tileStone)
		}},
		{"blocked vine", "2-1", "runs into something", func(lv *level, m *areaDef) {
			l := link(m, linkVine)
			set(m, l.at.col, l.at.col, 2, tileStone)
		}},
		{"flue into a wall", "1-1", "leads into a wall", func(lv *level, m *areaDef) {
			col := link(lv.areas[1], linkFlue).arrive
			for row := range rows {
				if m.tiles[row*m.width+col] == tileRimLeft {
					set(m, col, col+1, row-1, tileStone)
					return
				}
			}
		}},
		{"closed top", "1-1", "through a closed top", func(lv *level, m *areaDef) {
			set(lv.areas[1], link(m, linkFlue).arrive, link(m, linkFlue).arrive, 0, tileStone)
		}},
		{"arrival over nothing", "2-1", "no ground below", func(lv *level, m *areaDef) { hole(m, 106, 106) }},
		{"arrival in bronze", "2-1", "in molten bronze", func(lv *level, m *areaDef) { set(m, 106, 106, 3, tileBronze) }},
		{"vine over nothing", "2-1", "no ground below", func(lv *level, m *areaDef) { hole(lv.areas[1], 2, 2) }},
		{"enemy at an arrival", "1-1", "is hurt at column", func(lv *level, m *areaDef) {
			// On the rim of the flue that the player comes out of.
			col := link(lv.areas[1], linkFlue).arrive
			for row := range rows {
				if m.tiles[row*m.width+col] == tileRimLeft {
					add(m, enemyClod, col+1, row-1, false)
					return
				}
			}
		}},
		{"room without a way in", "2-1", "no way into", func(lv *level, m *areaDef) {
			m.links = slices.DeleteFunc(m.links, func(l linkDef) bool { return l.kind == linkVine })
		}},
		{"room without a way out", "1-1", "no way out", func(lv *level, m *areaDef) { lv.areas[1].links = nil }},
		{"Warden off the bridge", "1-4", "does not stand on the bridge", func(lv *level, m *areaDef) { warden(lv).at.row-- }},
		{"Warden on the left", "1-4", "near the right end", func(lv *level, m *areaDef) { warden(lv).at.col = m.bridge.col }},
		{"Warden without bridge", "1-4", "without a bridge", func(lv *level, m *areaDef) { m.bridge = bridgeDef{} }},
		{"two Wardens", "1-4", "Wardens, not 1", func(lv *level, m *areaDef) { m.spawns = append(m.spawns, *warden(lv)) }},
		{"rope in a castle", "1-4", "ends at a lever", func(lv *level, m *areaDef) { set(m, 20, 20, 5, tileRope) }},
		{"no rope", "1-1", "ends at a rope", func(lv *level, m *areaDef) { replace(lv, tileRope, tileAir) }},
		{"lever before the bridge", "1-4", "not behind a bridge", func(lv *level, m *areaDef) { m.bridge.col = m.width - m.bridge.width }},
		{"next", "1-1", "next is", func(lv *level, m *areaDef) { lv.next = "1-3" }},
		{"bonus room", "1-1", "bonus rooms, not", func(lv *level, m *areaDef) { lv.areas[1].kind = kindWarp }},
		{"bonus room without a flue", "1-1", "no flue as its exit", func(lv *level, m *areaDef) { lv.areas[1].links = nil }},
		{"hidden life", "1-1", "asks for a tile", func(lv *level, m *areaDef) { replace(lv, tileHiddenLife, tileAir) }},
		{"comet", "2-2", "asks for a tile", func(lv *level, m *areaDef) { replace(lv, tileBrickComet, tileBrick) }},
		{"warp to another world", "2-1", "warps to the worlds", func(lv *level, m *areaDef) { link(lv.areas[2], linkWarp).world = 5 }},
		{"warp too many", "1-1", "warps to the worlds", func(lv *level, m *areaDef) { m.links = append(m.links, linkDef{kind: linkWarp, world: 8}) }},
		{"vine", "2-1", "no vine into", func(lv *level, m *areaDef) { lv.areas[1].kind = kindUnderground }},
		{"ways of a loop", "6-4", "loops with", func(lv *level, m *areaDef) { m.loops[0].ways = m.loops[0].ways[:2] }},
		{"loop too many", "1-4", "loops with", func(lv *level, m *areaDef) { m.loops = []loopDef{{from: 20, to: 30, ways: make([][2]int, 2)}} }},
		{"notes of the doors", "8-4", "notes that differ", func(lv *level, m *areaDef) { m.loops[0].notes = []int{1, 1, 2} }},
		{"water in 8-4", "8-4", "below water", func(lv *level, m *areaDef) { m.waters = nil }},
		{"lifts", "3-1", "asks for a lift", func(lv *level, m *areaDef) { m.lifts = nil }},
		{"wheels", "4-4", "turn against", func(lv *level, m *areaDef) {
			for i := range m.spawns {
				m.spawns[i].reverse = false
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(ruin bool) (found []string) {
				lv, err := loadLevel(tc.id)
				if err != nil {
					t.Fatal(err)
				}
				if ruin {
					tc.ruin(lv, lv.areas[0])
				}
				i := slices.IndexFunc(levelTable, func(l tableRow) bool { return l.id == tc.id })
				checkLevel(lv, levelTable[i], func(msg string) {
					if strings.Contains(msg, tc.want) {
						found = append(found, msg)
					}
				})
				return found
			}
			before, after := check(false), check(true)
			if len(after) <= len(before) {
				t.Errorf("levels/%s.txt: the check does not see it: %q", tc.id, tc.want)
			}
		})
	}
	t.Run("repeats", func(t *testing.T) {
		count := func(all ...levelText) (n int) {
			checkRepeats(all, func(string) { n++ })
			return n
		}
		a, b := loadText(t, "1-1"), loadText(t, "1-3")
		if count(a, b) != 0 {
			t.Fatal("1-1 and 1-3 repeat each other")
		}
		// 24 columns of 1-1, at another place of 1-3.
		for row := range b.areas[0] {
			r := b.areas[0][row]
			b.areas[0][row] = r[:70] + a.areas[0][row][30:54] + r[94:]
		}
		if count(a, b) != 1 {
			t.Error("a copied group of columns is not seen")
		}
		b = loadText(t, "1-3")
		b.areas[1] = a.areas[1]
		if count(a, b) != 1 {
			t.Error("a copied room is not seen")
		}
	})
}

// searchTo plays from w, nearest to a cell first, until goal is true.
func searchTo(w *world, target point, goal func(*world) bool) (*world, bool) {
	type node struct {
		w           *world
		keys        botKeys
		depth, rank int
	}
	b := newBot(w, 1, false)
	seen := map[uint64]bool{}
	open := []node{{w: w.clone()}}
	for expanded := 0; len(open) > 0 && expanded < 20000; expanded++ {
		best := 0
		for i := range open {
			if open[i].rank < open[best].rank {
				best = i
			}
		}
		n := open[best]
		open[best] = open[len(open)-1]
		open = open[:len(open)-1]
		for _, m := range botMoves {
			c, keys := n.w.clone(), n.keys
			if runStep(c, &keys, m, false, nil) == stepDead {
				continue
			}
			if goal(c) {
				return c, true
			}
			key := b.key(c, keys)
			if seen[key] {
				continue
			}
			seen[key] = true
			col, row := cellOf(c)
			far := abs(col-target.col) + abs(row-target.row)
			rank := 4*far + n.depth + 1
			if c.status == statusFlue {
				rank = -1 // Go on until the player is out of the flue.
			}
			open = append(open, node{c, keys, n.depth + 1, rank})
		}
	}
	return nil, false
}

// growAndGrab hits the brick of a vine, waits until the vine has grown, and
// climbs onto it.
func growAndGrab(t *testing.T, w *world, l linkDef) *world {
	t.Helper()
	w, ok := searchTo(w, point{l.at.col, l.at.row + 2}, func(w *world) bool {
		return w.status == statusPlay && w.vine.col == l.at.col && w.p.onGround
	})
	if !ok {
		t.Fatalf("column %d: the vine brick can't be hit", l.at.col)
	}
	for w.vine.growing && w.status == statusPlay {
		w.tick(action{})
	}
	w, ok = searchTo(w, point{l.at.col, l.at.row - 1}, func(w *world) bool { return w.status == statusVine })
	if !ok {
		t.Fatalf("column %d: the vine can't be climbed", l.at.col)
	}
	return w
}

// Each flue, warp and vine from the map into a room can be entered, and the
// room can be left again.
func TestRooms(t *testing.T) {
	for _, id := range levelIDs(t) {
		lv, err := loadLevel(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range lv.areas[0].links {
			if l.area == 0 || l.kind == linkBack {
				continue
			}
			t.Run(id+" "+lv.areas[l.area].name, func(t *testing.T) {
				t.Parallel()
				// The recorded win brings the player near, but not so far that
				// the view is past the entrance.
				w := newWorld(lv, 1, newPlayerState(), 1)
				if v, err := loadWin(id, 1); err == nil {
					w = newWorld(lv, v.seed, newPlayerState(), 1)
					for _, in := range v.actions {
						if w.p.midX() >= (l.at.col-8)*tileSize {
							break
						}
						w.tick(in)
					}
				}
				at := point{l.at.col, l.at.row - 1}
				switch {
				case l.lying:
					at = point{l.at.col - 1, l.at.row + 1}
				case l.kind == linkVine:
					at.row = l.at.row + 1
				}
				if l.kind == linkVine {
					// A climb is too long for one search: first the vine grows,
					// then the player takes hold of it.
					w = growAndGrab(t, w, l)
					at.row = 0
				}
				in, ok := searchTo(w, at, func(w *world) bool { return w.cur == l.area && w.status == statusPlay })
				if !ok {
					t.Fatalf("levels/%s.txt: column %d: the room %s can't be entered", id, l.at.col, lv.areas[l.area].name)
				}
				room := lv.areas[l.area]
				out := point{room.width - 1, rows - 1}
				for _, x := range room.links {
					if x.area != l.area && x.kind != linkBack {
						out = point{x.at.col, x.at.row - 1}
						if x.lying {
							out = point{x.at.col - 1, x.at.row + 1}
						}
						break
					}
				}
				left := func(w *world) bool {
					return w.status == statusWon || w.cur != l.area && w.status == statusPlay
				}
				if _, ok := searchTo(in, out, left); !ok {
					t.Errorf("levels/%s.txt: the room %s can't be left", id, room.name)
				}
			})
		}
	}
}
