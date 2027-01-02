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

// levelTable is a second copy of the table of levels in spec.md. Burrs come
// from the Magpie and kettles from mortars, so only those are listed.
var levelTable = []struct {
	id, name     string
	kind         levelKind
	tiles, timer int
	enemies      string
}{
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
	t     *testing.T
	lv    *level
	m     *areaDef
	rows  []string // The rows of the map as written.
	ropes int      // Column of the rope or the lever.
}

// fail reports a broken rule at a column of the map.
func (f *mapFile) fail(col int, format string, args ...any) {
	f.t.Helper()
	f.t.Errorf("levels/%s.txt: column %d: %s", f.lv.id, col, fmt.Sprintf(format, args...))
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
	for row := range rows {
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
		if s.at.col < 10 && !s.quest2 {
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

// Who falls out of a room, or out of a flue without a rim, comes down on
// ground.
func (f *mapFile) checkArrivals() {
	for _, l := range f.m.links {
		if l.kind != linkBack && l.kind != linkFlue {
			continue
		}
		to := f.lv.areas[l.area]
		rim, ground := false, false
		for row := range rows {
			t := to.tiles[row*to.width+l.arrive]
			rim = rim || l.kind == linkFlue && (t == tileRimLeft || t == tileLyingMouthTop)
			ground = ground || t.solid()
		}
		if !rim && !ground {
			f.fail(l.arrive, "no ground below the arrival from %s in %s", f.m.name, to.name)
		}
		if !rim && to.tiles[l.arrive].solid() {
			f.fail(l.arrive, "the player falls in from %s through a closed top of %s", f.m.name, to.name)
		}
	}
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

// Each room has a way out. That it can be used is tried by TestRooms.
func (f *mapFile) checkRooms() {
	for i, a := range f.lv.areas {
		if i > 0 && !slices.ContainsFunc(a.links, func(l linkDef) bool { return l.area != i }) {
			f.fail(0, "no way out of the room %s", a.name)
		}
	}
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
		t.Logf("levels without a file: %s", strings.Join(missing, " "))
	}
	first := firstLevels()
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			i := slices.IndexFunc(levelTable, func(l struct {
				id, name     string
				kind         levelKind
				tiles, timer int
				enemies      string
			}) bool {
				return l.id == id
			})
			if i < 0 {
				t.Fatalf("levels/%s.txt: not in the table", id)
			}
			want := levelTable[i]
			lv, err := loadLevel(id)
			if err != nil {
				t.Fatal(err)
			}
			f := &mapFile{t: t, lv: lv, m: lv.areas[0], rows: levelRows(t, id)[0]}
			if lv.name != want.name || lv.kind != want.kind || lv.time != want.timer {
				f.fail(0, "name, kind or time is %q, %d, %d, not %q, %d, %d",
					lv.name, lv.kind, lv.time, want.name, want.kind, want.timer)
			}
			if w := f.m.width; 100*w < 85*want.tiles || 100*w > 115*want.tiles {
				f.fail(w-1, "the length is %d, not %d within 15%%", w, want.tiles)
			}
			f.checkEnemies(strings.Split(want.enemies, ", "))
			f.checkStart(first)
			f.checkJumps()
			f.checkThings()
			f.checkHalfway()
			for _, a := range lv.areas {
				(&mapFile{t: t, lv: lv, m: a}).checkLoops()
				(&mapFile{t: t, lv: lv, m: a}).checkArrivals()
			}
			f.checkWarden()
			f.checkRooms()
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

// Rule 7: no group of 24 columns appears in two levels. The staircases at the
// end are left out.
func TestMapsDiffer(t *testing.T) {
	const group = 24
	type place struct {
		id  string
		col int
	}
	seen := map[string]place{}
	reported := map[[2]string]bool{}
	for _, id := range levelIDs(t) {
		lv, err := loadLevel(id)
		if err != nil {
			t.Fatal(err)
		}
		m := lv.areas[0]
		end := m.width
		for i, tl := range m.tiles {
			if tl == tileRope {
				end = min(end, i%m.width-16)
			}
		}
		for ai, area := range levelRows(t, id) {
			width := len(area[0])
			if ai == 0 {
				width = end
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
					t.Errorf("levels/%s.txt: column %d: the %d columns from here are the same as from column %d of levels/%s.txt",
						id, col, group, at.col, at.id)
				}
			}
		}
	}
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
