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
	"embed"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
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

// # Level files
//
// levels/<world>-<number>.txt is a header, the map and then any number of
// rooms. This comment is the complete syntax. All columns count from 0 at the
// left of their own area, all rows from 0 at the top. "col row" always names a
// cell.
//
//	name: Morning Bell
//	kind: surface
//	time: 400
//	next: 1-2
//	flue: 57 room cave 2
//
//	map:
//	(13 rows of the same length, at least 16)
//
//	room: cave underground
//	exit: 13 main 163
//	(13 rows of the same length, at least 16)
//
// Rows must be padded with spaces to the full length: an empty line ends the
// rows. Lines that start with "//" before "map:" and between "room:" and its
// rows are comments, and so is everything after " #" in a header line.
//
// # Characters
//
//	space air            '@' start (main map only)   ':' halfway point
//	'#' ground           'o' chime                   'c' Clod
//	'X' stone            'r' 'f' Roly, amber, slate  'R' 'F' Skip, amber, slate
//	'B' brick            'a' Anvil beetle            't' Tinker
//	'=' platform/bridge  'e' flue eel                'M' Magpie starts here
//	'I' ice              'u' top of a mortar         'j' lamp jelly
//	'?' drum, chime      'd' 'D' dart, slate, amber  'k' Ember
//	'P' drum, power-up   'w' 'W' Sparkwheel, short and long, at its center
//	'p' brick, power-up  'y' spring                  '|' bell rope
//	'm' brick, chimes    '^' molten bronze           '!' lever
//	's' brick, comet     'G' Warden                  '*' second quest only:
//	'l' brick, life      '[' ']' rim of a flue           an Ember in a castle,
//	'v' brick, vine      '(' ')' body of a flue          else a beetle
//	'h' hidden life      'i' hidden chime
//
//   - The start, enemies and the halfway point stand on the lower edge of their
//     cell, so they go in the cell directly above the ground.
//   - 'G' is the cell of the lower left part of the Warden, which is 2x2 tiles.
//   - '[' needs ']' to its right, and '(' needs ')'. '(' stands below '[' or
//     below another '('. An upright flue is a rim with 0 or more body rows. It
//     may also hang in the air.
//   - 'u' is the top of a mortar. The cells below it down to the first solid
//     cell belong to the mortar and have to be spaces; the parser fills them.
//   - A 'd' or 'D' in a cell that is not under water is a dart that jumps out
//     of the water again and again, from below the level up to its cell.
//   - 'k' is an Ember. It jumps out of the first '^' in or below its cell, or
//     else from below the level.
//   - 'e' stands in the cell directly above a '['. In front of a lying flue it
//     stands directly left of the upper mouth cell, and the eel comes out to
//     the left.
//   - '|' is the rope. Draw it as one column, normally in rows 2 to 10, on solid
//     ground. The grip height is measured from the lower edge of the lowest
//     rope cell to the feet of the player. The belfry is drawn by the view.
//   - '!' is the lever behind the bridge. See "bridge:".
//   - The map needs one '@' and an end: a '|' or a '!'.
//
// # Header keys of the file and of rooms
//
// name, kind, time and next belong to the file header only. name, kind and time
// are required. kind is surface, underground, treetops, water or castle.
// "world: N" sets the world (1 to 8) if the file name does not give it.
//
// Every key below may stand in the file header (it then belongs to the map) or
// below a "room:" line (it then belongs to that room). "main" is the name of
// the map.
//
//   - flue: <col> [room] <name> <arrival col>
//     The flue whose left rim '[' is in <col> (the topmost one), or the lying
//     flue whose mouth is in <col>, can be entered and leads to <room>. The
//     player comes up out of the flue in <arrival col>, or falls in from the
//     top if there is none.
//   - exit: <col> <name> <arrival col>
//     The same as flue. By convention it is the way back out of a room.
//   - warp: <col> <world>
//     The flue in <col> leads to level <world>-1.
//   - lying: <col> <row> <length>
//     A lying flue, 2 cells high: rows <row> and <row>+1, <length> columns from
//     <col> to the right. The mouth faces left and is in <col>. The map must
//     have spaces in these cells. It is entered with Right if a flue, exit or
//     warp line names <col>.
//   - vine: <col> <row> <room> <arrival col>
//     The brick 'v' at <col> <row> grows a vine into <room>. The player arrives
//     in column <arrival col> of it. Every 'v' needs this line.
//   - back: <room> <arrival col>
//     Falling out of this room leads to <room> at <arrival col>.
//   - lift: <col> <row> <width> <kind> [numbers]
//     A lift that is <width> columns wide, with its upper edge on the upper
//     edge of row <row>. The kinds:
//       vertical <d>    moves between row and row+d, starting at row. d may be
//                       negative (upwards).
//       horizontal <d>  moves between col and col+d, starting at col.
//       up              always goes up and comes back from below.
//       down            always goes down and comes back from above.
//       falling         falls when someone stands on it.
//       pair <col2> <row2> <top>
//                       two lifts on one rope: this one and one at <col2>
//                       <row2> with the same width. The rope runs over pulleys
//                       in row <top>; a lift that reaches it breaks the rope.
//   - wheel: <col> <row> [fast] [reverse] [second]
//     Options of the 'w' or 'W' at <col> <row>. A wheel turns clockwise in 180
//     ticks; fast takes 120 and reverse turns the other way. A second one is
//     there only in the second quest.
//   - water: <from col> <to col> <row>
//     Columns <from col> to <to col> (both included) are water from row <row>
//     down. Areas of kind water are water everywhere, without such a line.
//   - current: <col> <width>
//     A current pulls down above these columns (over a pit).
//   - bridge: <col> <row> <width>
//     The bridge of a castle: the '=' or 'I' cells of row <row> in these
//     columns. Spaces in it are gaps. The lever drops them from right to left.
//     The Warden belongs to the bridge.
//   - loop: <from> <to> at <col> right <n> ways <a>-<b> <a>-<b> [<a>-<b>] [notes <p> <q> [<r>]]
//     A part of a castle that comes again, the columns <from> to <to>-1. It has
//     2 or 3 ways, each given by its rows <a>-<b>, listed from the top. The way
//     of the player is the one with the feet row when their center passes
//     column <col>: the right way <n> (1 is the top one) rings a soft bell
//     there, a wrong one a muted one, and the view lets the lamps of way <n>
//     swing. If the way was wrong when they reach column <to>, everything is
//     set back by <to>-<from> columns. notes gives each way a note from 1 to 8
//     (the doors of 8-4); the note of way <n> is heard at <from>.
//
// # Rooms
//
// "room: <name> <kind>" with kind underground, surface, clouds, water, castle
// or warp. A room of 16 columns does not scroll (a bonus room, a warp room); a
// longer one scrolls like the map (a room in the clouds, rooms below a level).

//go:embed levels/*.txt
var levelFiles embed.FS

// levelKind is the setting of an area.
type levelKind uint8

const (
	kindSurface levelKind = iota
	kindUnderground
	kindTreetops
	kindWater
	kindCastle
	kindClouds // Rooms only.
	kindWarp   // Rooms only.
)

var levelKinds = map[string]levelKind{
	"surface": kindSurface, "underground": kindUnderground, "treetops": kindTreetops,
	"water": kindWater, "castle": kindCastle, "clouds": kindClouds, "warp": kindWarp,
}

// point is a cell.
type point struct{ col, row int }

// spawn is an enemy of a map.
type spawn struct {
	kind          enemyKind
	at            point
	quest2        bool // Only in the second quest ('*').
	fast, reverse bool // Sparkwheels.
	lying         bool // An eel in a lying flue.
}

// liftKind is the way a lift moves.
type liftKind uint8

const (
	liftVertical liftKind = iota
	liftHorizontal
	liftUp
	liftDown
	liftFalling
	liftPair
)

var liftKinds = map[string]liftKind{
	"vertical": liftVertical, "horizontal": liftHorizontal, "up": liftUp,
	"down": liftDown, "falling": liftFalling, "pair": liftPair,
}

type liftDef struct {
	kind     liftKind
	at       point
	width    int // Columns.
	distance int // Rows or columns, for vertical and horizontal.
	other    point
	top      int // Row of the pulleys of a pair.
}

// linkKind is a way from one area to another.
type linkKind uint8

const (
	linkFlue linkKind = iota // flue and exit lines.
	linkWarp
	linkVine
	linkBack
)

type linkDef struct {
	kind    linkKind
	at      point // Cell of the entrance: the rim, the mouth or the vine brick.
	lying   bool
	area    int // Index of the target in level.areas.
	arrive  int // Column in the target.
	world   int // Warps.
	name    string
	line    int
	linePos int
}

type waterDef struct{ from, to, row int }

type currentDef struct{ col, width int }

type bridgeDef struct{ col, row, width int }

type loopDef struct {
	from, to, check int
	right           int // Index in ways, from 0.
	ways            [][2]int
	notes           []int
}

// areaDef is the map or a room of a level.
type areaDef struct {
	name     string
	kind     levelKind
	width    int
	tiles    []tile // width*rows, row by row. Never changed.
	spawns   []spawn
	lifts    []liftDef
	links    []linkDef
	waters   []waterDef
	currents []currentDef
	loops    []loopDef
	bridge   bridgeDef // width 0: none.
	halfway  point
	hasHalf  bool
}

// level is a parsed level file. The first area is the map.
type level struct {
	id    string
	world int
	name  string
	kind  levelKind
	time  int
	next  string
	start point
	areas []*areaDef
}

// parseError is an error in a level file. Line and column count from 1.
type parseError struct {
	file      string
	line, col int
	msg       string
}

func (e *parseError) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", e.file, e.line, e.col, e.msg)
}

// loadLevel returns an embedded level, such as "1-1".
func loadLevel(id string) (*level, error) {
	name := "levels/" + id + ".txt"
	data, err := levelFiles.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("level %s: %w", id, err)
	}
	return parseLevel(name, string(data))
}

// headerLine is a "key: value" line, kept until the maps are read.
type headerLine struct {
	key, value string
	line, col  int // Of the value.
}

type rawArea struct {
	name      string
	kind      levelKind
	headers   []headerLine
	rows      []string
	line      int // Of "map:" or "room:".
	firstRow  int // Line of the first row.
	def       *areaDef
	rowsDone  bool
	lyingDefs []point
}

type parser struct {
	file  string
	lv    *level
	areas []*rawArea
	err   error
}

func (p *parser) fail(line, col int, format string, args ...any) {
	if p.err == nil {
		p.err = &parseError{p.file, line, col, fmt.Sprintf(format, args...)}
	}
}

// splitHeader splits a "key: value" line. ok is false if the line does not look
// like one.
func splitHeader(s string, line int) (h headerLine, ok bool) {
	i := strings.IndexByte(s, ':')
	if i <= 0 {
		return h, false
	}
	for _, r := range s[:i] {
		if r < 'a' || r > 'z' {
			return h, false
		}
	}
	v := s[i+1:]
	if j := strings.Index(v, " #"); j >= 0 {
		v = v[:j]
	}
	col := i + 2 + len(v) - len(strings.TrimLeft(v, " "))
	return headerLine{s[:i], strings.TrimSpace(v), line, col}, true
}

// parseLevel parses a level file. The file name gives the id and the world.
func parseLevel(file, data string) (*level, error) {
	p := &parser{file: file, lv: &level{id: strings.TrimSuffix(path.Base(file), ".txt")}}
	if w, _, ok := strings.Cut(p.lv.id, "-"); ok {
		p.lv.world, _ = strconv.Atoi(w)
	}
	p.split(data)
	if p.err == nil {
		p.fileHeader()
	}
	if p.err == nil {
		p.maps()
	}
	if p.err == nil {
		p.areaHeaders()
	}
	if p.err == nil {
		p.check()
	}
	if p.err != nil {
		return nil, p.err
	}
	return p.lv, nil
}

// split sorts the lines into headers and rows of the areas.
func (p *parser) split(data string) {
	lines := strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n")
	main := &rawArea{name: "main"}
	var cur *rawArea // The area whose header or rows are read; nil in the file header.
	inRows := false
	for i, s := range lines {
		n := i + 1
		switch {
		case inRows && s != "" && !strings.HasPrefix(s, "room:"):
			if len(cur.rows) == rows {
				p.fail(n, 1, "more than %d rows", rows)
				return
			}
			if len(cur.rows) == 0 {
				cur.firstRow = n
			}
			cur.rows = append(cur.rows, s)
			continue
		case inRows && s == "" && len(cur.rows) == 0:
			continue
		case inRows && s == "":
			inRows, cur.rowsDone = false, true
			continue
		case s == "" || strings.HasPrefix(s, "//"):
			continue
		}
		h, ok := splitHeader(s, n)
		switch {
		case ok && h.key == "map":
			if len(p.areas) > 0 {
				p.fail(n, 1, "second map")
				return
			}
			main.line = n
			p.areas = append(p.areas, main)
			cur, inRows = main, true
		case ok && h.key == "room":
			f := strings.Fields(h.value)
			if len(p.areas) == 0 {
				p.fail(n, 1, "room before the map")
				return
			}
			if len(f) != 2 {
				p.fail(n, h.col, "room needs a name and a kind")
				return
			}
			k, known := levelKinds[f[1]]
			if !known || k == kindTreetops {
				p.fail(n, h.col+len(f[0])+1, "unknown kind of room %q", f[1])
				return
			}
			if slices.ContainsFunc(p.areas, func(a *rawArea) bool { return a.name == f[0] }) {
				p.fail(n, h.col, "second room %q", f[0])
				return
			}
			cur, inRows = &rawArea{name: f[0], kind: k, line: n}, false
			p.areas = append(p.areas, cur)
		case ok:
			switch {
			case cur == nil:
				main.headers = append(main.headers, h)
			case cur.rowsDone:
				p.fail(n, 1, "header line after the rows")
				return
			default:
				cur.headers = append(cur.headers, h)
			}
		case cur != nil && !cur.rowsDone:
			cur.rows, cur.firstRow, inRows = append(cur.rows, s), n, true
		default:
			p.fail(n, 1, "expected a header line, \"map:\" or \"room:\"")
			return
		}
	}
	if len(p.areas) == 0 {
		p.fail(len(lines), 1, "no map")
	}
}

// fileHeader takes name, kind, time, next and world out of the headers.
func (p *parser) fileHeader() {
	main := p.areas[0]
	seen := map[string]bool{}
	rest := main.headers[:0]
	for _, h := range main.headers {
		switch h.key {
		case "name", "kind", "time", "next", "world":
		default:
			rest = append(rest, h)
			continue
		}
		if h.value == "" {
			p.fail(h.line, h.col, "%s is empty", h.key)
			continue
		}
		seen[h.key] = true
		switch h.key {
		case "name":
			p.lv.name = h.value
		case "next":
			p.lv.next = h.value
		case "kind":
			k, ok := levelKinds[h.value]
			if !ok || k == kindClouds || k == kindWarp {
				p.fail(h.line, h.col, "unknown kind %q", h.value)
			}
			p.lv.kind, main.kind = k, k
		case "time":
			n, err := strconv.Atoi(h.value)
			if err != nil || n <= 0 {
				p.fail(h.line, h.col, "bad time %q", h.value)
			}
			p.lv.time = n
		case "world":
			n, err := strconv.Atoi(h.value)
			if err != nil || n < 1 || n > 8 {
				p.fail(h.line, h.col, "bad world %q", h.value)
			}
			p.lv.world = n
		}
	}
	main.headers = rest
	for _, key := range []string{"name", "kind", "time"} {
		if !seen[key] {
			p.fail(main.line, 1, "missing %s", key)
		}
	}
}

// thingChars are the characters that put an enemy into the map.
var thingChars = map[byte]enemyKind{
	'c': enemyClod, 'r': enemyRolyAmber, 'f': enemyRolySlate, 'R': enemySkipAmber,
	'F': enemySkipSlate, 'a': enemyBeetle, 'e': enemyEel, 't': enemyTinker,
	'M': enemyMagpie, 'j': enemyJelly, 'd': enemyDartSlate, 'D': enemyDartAmber,
	'k': enemyEmber, 'w': enemyWheel, 'W': enemyWheelLong, 'G': enemyWarden,
}

var tileChars = map[byte]tile{
	' ': tileAir, '#': tileGround, 'X': tileStone, 'B': tileBrick, '=': tilePlatform,
	'I': tileIce, '?': tileDrumChime, 'P': tileDrumPower, 'p': tileBrickPower,
	'm': tileBrickMany, 's': tileBrickComet, 'l': tileBrickLife, 'v': tileBrickVine,
	'h': tileHiddenLife, 'i': tileHiddenChime, '[': tileRimLeft, ']': tileRimRight,
	'(': tileFlueLeft, ')': tileFlueRight, '^': tileBronze, '|': tileRope,
	'!': tileLever, 'o': tileChime, 'y': tileSpring, 'u': tileMortar,
}

// maps reads the rows of all areas.
func (p *parser) maps() {
	starts := 0
	for ai, raw := range p.areas {
		if len(raw.rows) != rows {
			p.fail(raw.line, 1, "%s has %d rows, not %d", raw.name, len(raw.rows), rows)
			return
		}
		a := &areaDef{name: raw.name, kind: raw.kind, width: len(raw.rows[0])}
		raw.def = a
		p.lv.areas = append(p.lv.areas, a)
		if a.width < viewTiles {
			p.fail(raw.firstRow, 1, "rows are shorter than %d", viewTiles)
			return
		}
		a.tiles = make([]tile, a.width*rows)
		for r, s := range raw.rows {
			line := raw.firstRow + r
			if len(s) != a.width {
				p.fail(line, min(len(s), a.width)+1, "row has length %d, not %d", len(s), a.width)
				return
			}
			for c := range len(s) {
				ch, at := s[c], point{c, r}
				if t, ok := tileChars[ch]; ok {
					a.tiles[r*a.width+c] = t
					if t == tileMortar {
						a.spawns = append(a.spawns, spawn{kind: enemyMortar, at: at})
					}
					continue
				}
				if k, ok := thingChars[ch]; ok {
					a.spawns = append(a.spawns, spawn{kind: k, at: at})
					continue
				}
				switch ch {
				case '*':
					k := enemyBeetle
					if p.lv.kind == kindCastle {
						k = enemyEmber
					}
					a.spawns = append(a.spawns, spawn{kind: k, at: at, quest2: true})
				case '@':
					if ai != 0 {
						p.fail(line, c+1, "start in a room")
					}
					p.lv.start = at
					starts++
					if starts > 1 {
						p.fail(line, c+1, "second start")
					}
				case ':':
					if a.hasHalf || ai != 0 {
						p.fail(line, c+1, "second halfway point or one in a room")
					}
					a.halfway, a.hasHalf = at, true
				default:
					p.fail(line, c+1, "unknown character %q", ch)
					return
				}
			}
		}
		for _, h := range raw.headers {
			if h.key == "lying" {
				p.lying(raw, h)
			}
		}
		if p.err != nil {
			return
		}
		p.flueParts(raw)
		p.mortars(raw)
	}
	if starts == 0 {
		p.fail(p.areas[0].line, 1, "no start")
	}
	m := p.lv.areas[0]
	if !slices.Contains(m.tiles, tileRope) && !slices.Contains(m.tiles, tileLever) {
		p.fail(p.areas[0].line, 1, "no end: no bell rope and no lever")
	}
}

// number reads the value i of a header line and checks its range.
func (p *parser) number(h headerLine, f []string, i, lo, hi int) int {
	col := h.col
	for _, s := range f[:min(i, len(f))] {
		col += len(s) + 1
	}
	if i >= len(f) {
		p.fail(h.line, h.col, "%s: a value is missing", h.key)
		return lo
	}
	n, err := strconv.Atoi(f[i])
	if err != nil || n < lo || n > hi {
		p.fail(h.line, col, "%s: %q is not a number from %d to %d", h.key, f[i], lo, hi)
		return lo
	}
	return n
}

func (p *parser) lying(raw *rawArea, h headerLine) {
	a, f := raw.def, strings.Fields(h.value)
	col := p.number(h, f, 0, 0, a.width-1)
	row := p.number(h, f, 1, 0, rows-2)
	n := p.number(h, f, 2, 1, a.width-col)
	if p.err != nil {
		return
	}
	for c := col; c < col+n; c++ {
		top, bottom := tileLyingBodyTop, tileLyingBodyBottom
		if c == col {
			top, bottom = tileLyingMouthTop, tileLyingMouthBottom
		}
		for i, t := range [2]tile{top, bottom} {
			if a.tiles[(row+i)*a.width+c] != tileAir {
				p.fail(raw.firstRow+row+i, c+1, "lying flue over a cell that is not empty")
				return
			}
			a.tiles[(row+i)*a.width+c] = t
		}
	}
	raw.lyingDefs = append(raw.lyingDefs, point{col, row})
}

// flueParts reports half flues and eels that are not at a flue.
func (p *parser) flueParts(raw *rawArea) {
	a := raw.def
	at := func(c, r int) tile {
		if c < 0 || c >= a.width || r < 0 || r >= rows {
			return tileAir
		}
		return a.tiles[r*a.width+c]
	}
	for r := range rows {
		for c := range a.width {
			var ok bool
			switch at(c, r) {
			case tileRimLeft:
				ok = at(c+1, r) == tileRimRight
			case tileRimRight:
				ok = at(c-1, r) == tileRimLeft
			case tileFlueLeft:
				up := at(c, r-1)
				ok = at(c+1, r) == tileFlueRight && (up == tileRimLeft || up == tileFlueLeft)
			case tileFlueRight:
				ok = at(c-1, r) == tileFlueLeft
			default:
				continue
			}
			if !ok {
				p.fail(raw.firstRow+r, c+1, "half a flue")
				return
			}
		}
	}
	for i := range a.spawns {
		s := &a.spawns[i]
		if s.kind != enemyEel {
			continue
		}
		switch {
		case at(s.at.col, s.at.row+1) == tileRimLeft:
		case at(s.at.col+1, s.at.row) == tileLyingMouthTop:
			s.lying = true
		default:
			p.fail(raw.firstRow+s.at.row, s.at.col+1, "eel without a flue")
		}
	}
}

// mortars fills the cells below each mortar top.
func (p *parser) mortars(raw *rawArea) {
	a := raw.def
	for i, t := range a.tiles {
		if t != tileMortar {
			continue
		}
		for j := i + a.width; j < len(a.tiles) && a.tiles[j] == tileAir; j += a.width {
			a.tiles[j] = tileMortarBase
		}
	}
}

// areaHeaders reads the header lines of all areas.
func (p *parser) areaHeaders() {
	for _, raw := range p.areas {
		for _, h := range raw.headers {
			p.header(raw, h)
			if p.err != nil {
				return
			}
		}
	}
}

func (p *parser) areaIndex(h headerLine, name string) int {
	i := slices.IndexFunc(p.areas, func(a *rawArea) bool { return a.name == name })
	if i < 0 {
		p.fail(h.line, h.col, "unknown room %q", name)
		return 0
	}
	return i
}

func (p *parser) header(raw *rawArea, h headerLine) {
	a, f := raw.def, strings.Fields(h.value)
	word := func(i int) string {
		if i < len(f) {
			return f[i]
		}
		p.fail(h.line, h.col, "%s: a value is missing", h.key)
		return ""
	}
	want := func(n int) {
		if len(f) > n {
			p.fail(h.line, h.col, "%s: too many values", h.key)
		}
	}
	switch h.key {
	case "lying": // Read with the rows.
		want(3)
	case "flue", "exit":
		// The word "room" before the name of the target may be left out.
		if len(f) > 3 && f[1] == "room" {
			f = slices.Delete(f, 1, 2)
		}
		want(3)
		l := linkDef{kind: linkFlue, line: h.line, linePos: h.col}
		l.at.col = p.number(h, f, 0, 0, a.width-1)
		l.name = word(1)
		if p.err != nil {
			return
		}
		l.area = p.areaIndex(h, l.name)
		if p.err == nil {
			l.arrive = p.number(h, f, 2, 0, p.areas[l.area].def.width-1)
		}
		a.links = append(a.links, l)
	case "warp":
		want(2)
		l := linkDef{kind: linkWarp, line: h.line, linePos: h.col}
		l.at.col = p.number(h, f, 0, 0, a.width-1)
		l.world = p.number(h, f, 1, 1, 8)
		a.links = append(a.links, l)
	case "vine":
		want(4)
		l := linkDef{kind: linkVine, line: h.line, linePos: h.col}
		l.at.col = p.number(h, f, 0, 0, a.width-1)
		l.at.row = p.number(h, f, 1, 0, rows-1)
		l.name = word(2)
		if p.err != nil {
			return
		}
		if a.tiles[l.at.row*a.width+l.at.col] != tileBrickVine {
			p.fail(h.line, h.col, "vine: there is no 'v' at %d %d", l.at.col, l.at.row)
		}
		l.area = p.areaIndex(h, l.name)
		if p.err == nil {
			l.arrive = p.number(h, f, 3, 0, p.areas[l.area].def.width-1)
		}
		a.links = append(a.links, l)
	case "back":
		want(2)
		l := linkDef{kind: linkBack, name: word(0), line: h.line, linePos: h.col}
		if p.err != nil {
			return
		}
		l.area = p.areaIndex(h, l.name)
		if p.err == nil {
			l.arrive = p.number(h, f, 1, 0, p.areas[l.area].def.width-1)
		}
		a.links = append(a.links, l)
	case "lift":
		p.lift(a, h, f, word)
	case "wheel":
		want(4)
		at := point{p.number(h, f, 0, 0, a.width-1), p.number(h, f, 1, 0, rows-1)}
		i := slices.IndexFunc(a.spawns, func(s spawn) bool {
			return s.at == at && (s.kind == enemyWheel || s.kind == enemyWheelLong)
		})
		if i < 0 {
			p.fail(h.line, h.col, "wheel: there is no Sparkwheel at %d %d", at.col, at.row)
			return
		}
		for _, opt := range f[min(2, len(f)):] {
			switch opt {
			case "fast":
				a.spawns[i].fast = true
			case "reverse":
				a.spawns[i].reverse = true
			case "second":
				a.spawns[i].quest2 = true
			default:
				p.fail(h.line, h.col, "wheel: unknown option %q", opt)
			}
		}
	case "water":
		want(3)
		from := p.number(h, f, 0, 0, a.width-1)
		a.waters = append(a.waters, waterDef{from, p.number(h, f, 1, from, a.width-1), p.number(h, f, 2, 0, rows-1)})
	case "current":
		want(2)
		col := p.number(h, f, 0, 0, a.width-1)
		a.currents = append(a.currents, currentDef{col, p.number(h, f, 1, 1, a.width-col)})
	case "bridge":
		want(3)
		col := p.number(h, f, 0, 0, a.width-1)
		a.bridge = bridgeDef{col: col, row: p.number(h, f, 1, 0, rows-1), width: p.number(h, f, 2, 1, a.width-col)}
	case "loop":
		p.loop(a, h, f)
	default:
		p.fail(h.line, 1, "unknown key %q", h.key)
	}
}

func (p *parser) lift(a *areaDef, h headerLine, f []string, word func(int) string) {
	d := liftDef{}
	d.at.col = p.number(h, f, 0, 0, 1<<20)
	d.at.row = p.number(h, f, 1, 0, 1<<20)
	d.width = p.number(h, f, 2, 1, viewTiles)
	name := word(3)
	if p.err != nil {
		return
	}
	k, ok := liftKinds[name]
	if !ok {
		p.fail(h.line, h.col, "unknown kind of lift %q", name)
		return
	}
	d.kind = k
	inside := func(at point) bool { return at.col+d.width <= a.width && at.row < rows }
	n, ok := 4, inside(d.at)
	switch k {
	case liftVertical:
		d.distance = p.number(h, f, 4, -rows, rows)
		n, ok = 5, ok && inside(point{d.at.col, max(d.at.row+d.distance, 0)}) && d.at.row+d.distance >= 0
	case liftHorizontal:
		d.distance = p.number(h, f, 4, -a.width, a.width)
		n, ok = 5, ok && inside(point{d.at.col + d.distance, d.at.row}) && d.at.col+d.distance >= 0
	case liftPair:
		d.other = point{p.number(h, f, 4, 0, 1<<20), p.number(h, f, 5, 0, 1<<20)}
		d.top = p.number(h, f, 6, 0, rows-1)
		n, ok = 7, ok && inside(d.other)
	}
	if !ok {
		p.fail(h.line, h.col, "lift outside of the map")
	}
	if len(f) > n {
		p.fail(h.line, h.col, "lift: too many values")
	}
	a.lifts = append(a.lifts, d)
}

func (p *parser) loop(a *areaDef, h headerLine, f []string) {
	var l loopDef
	keyword := func(i int, s string) {
		if i >= len(f) || f[i] != s {
			p.fail(h.line, h.col, "loop: expected %q", s)
		}
	}
	l.from = p.number(h, f, 0, 0, a.width-1)
	l.to = p.number(h, f, 1, l.from+1, a.width-1)
	keyword(2, "at")
	l.check = p.number(h, f, 3, l.from, l.to-1)
	keyword(4, "right")
	l.right = p.number(h, f, 5, 1, 3) - 1
	keyword(6, "ways")
	i := 7
	for ; i < len(f) && f[i] != "notes"; i++ {
		lo, hi, ok := strings.Cut(f[i], "-")
		from, err1 := strconv.Atoi(lo)
		to, err2 := strconv.Atoi(hi)
		if !ok || err1 != nil || err2 != nil || from < 0 || to < from || to >= rows {
			p.fail(h.line, h.col, "loop: bad way %q", f[i])
			return
		}
		l.ways = append(l.ways, [2]int{from, to})
	}
	if len(l.ways) < 2 || len(l.ways) > 3 || l.right >= len(l.ways) {
		p.fail(h.line, h.col, "loop: needs 2 or 3 ways and a right one among them")
		return
	}
	if i < len(f) {
		for j := i + 1; j < len(f); j++ {
			l.notes = append(l.notes, p.number(h, f, j, 1, loopNoteCount))
		}
		if len(l.notes) != len(l.ways) {
			p.fail(h.line, h.col, "loop: one note for each way")
		}
	}
	if len(a.loops) == maxLoops {
		p.fail(h.line, h.col, "loop: more than %d", maxLoops)
	}
	a.loops = append(a.loops, l)
}

// check finds the entrances of all links and reports ways without an end.
func (p *parser) check() {
	for ai, a := range p.lv.areas {
		raw := p.areas[ai]
		for i := range a.links {
			l := &a.links[i]
			if l.kind == linkFlue || l.kind == linkWarp {
				if !p.entrance(raw, l) {
					p.fail(l.line, l.linePos, "no flue in column %d", l.at.col)
					return
				}
			}
			if l.kind == linkFlue && l.area != 0 && len(p.lv.areas[l.area].links) == 0 && !p.hasExitHeader(l.area) {
				p.fail(l.line, l.linePos, "flue without an exit: room %q has no exit, warp or back line", l.name)
				return
			}
		}
		for i, t := range a.tiles {
			if t != tileBrickVine {
				continue
			}
			at := point{i % a.width, i / a.width}
			if !slices.ContainsFunc(a.links, func(l linkDef) bool { return l.kind == linkVine && l.at == at }) {
				p.fail(raw.firstRow+at.row, at.col+1, "vine brick without a vine line")
				return
			}
		}
	}
}

func (p *parser) hasExitHeader(area int) bool {
	return slices.ContainsFunc(p.areas[area].headers, func(h headerLine) bool {
		return h.key == "exit" || h.key == "warp" || h.key == "back" || h.key == "flue"
	})
}

// entrance sets the row of a flue link.
func (p *parser) entrance(raw *rawArea, l *linkDef) bool {
	a := raw.def
	for _, m := range raw.lyingDefs {
		if m.col == l.at.col {
			l.at.row, l.lying = m.row, true
			return true
		}
	}
	for r := range rows {
		if a.tiles[r*a.width+l.at.col] == tileRimLeft {
			l.at.row = r
			return true
		}
	}
	return false
}
