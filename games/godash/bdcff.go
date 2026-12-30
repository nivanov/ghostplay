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

//go:embed caves/*.bd
var caveFiles embed.FS

const (
	numLevels = 5
	mapW      = 40
	mapH      = 22
	mapSize   = mapW * mapH

	maxNumber = 10_000 // In objects and moves. Without it, a broken file could take forever.
)

// caveSet is all caves of a file, in the order in which they are played.
type caveSet struct {
	name    string
	caves   []*cave
	schemes []string // The colors of the caves if they aren't those of the file, see atariSchemes.
}

// scheduling is how the length of a tick is calculated.
type scheduling uint8

const (
	schedulingMS scheduling = iota
	schedulingBD1
	schedulingBD2
)

// perLevel has a value for each level of difficulty.
type perLevel [numLevels]int

// cave is a cave as it is in a file.
type cave struct {
	name           string
	isIntermission bool
	visible        [4]int // Left, top, right and bottom. The cells there are included.
	colors         []string

	diamonds, time, timeValue perLevel
	diamondValue              [2]int // Before and after the exit opens.

	scheduling                 scheduling
	delay, frameTime           perLevel
	isPAL                      bool
	hatchingTime, hatchingTick perLevel

	seed        perLevel
	initialFill element
	randomFill  []fill
	objects     []object

	amoebaTime, amoebaThreshold, magicTime, slimePermeability perLevel

	amoebaImmediately bool // Whether amoebaTime also counts while the amoeba is asleep.
	magicStopsAmoeba  bool
	replays           []replay
	line              int // Of the start in the file.
}

// fill is an element that is chosen if a random number is less than below.
type fill struct {
	el    element
	below int
}

// objectKind is the way in which an object of a cave is drawn.
type objectKind uint8

const (
	objPoint objectKind = iota
	objLine
	objRectangle
	objFillRect
	objRaster
	objAdd
)

// object draws elements on the map of a cave.
type object struct {
	kind     objectKind
	args     [6]int // The numbers in the file, in the same order.
	el, fill element
}

// objectKinds has the names of the objects in a file, and the numbers and elements after them.
var objectKinds = map[string]struct {
	kind                  objectKind
	nums, minElems, elems int
}{
	"point":     {objPoint, 2, 1, 1},
	"line":      {objLine, 4, 1, 1},
	"rectangle": {objRectangle, 4, 1, 1},
	"fillrect":  {objFillRect, 4, 1, 2},
	"raster":    {objRaster, 6, 1, 1},
	"add":       {objAdd, 2, 2, 2},
}

// replay is a recorded game in a cave.
type replay struct {
	level       int // From 0.
	seed        uint32
	score       int
	checksum    int32
	hasChecksum bool
	moves       []action // One for each tick.
}

func newCave(line int) *cave {
	all := func(v int) perLevel { return perLevel{v, v, v, v, v} }
	return &cave{
		visible: [4]int{0, 0, mapW - 1, mapH - 1},

		diamonds: all(10), time: all(999), timeValue: perLevel{1, 2, 3, 4, 5},
		frameTime: all(200), hatchingTime: all(2), hatchingTick: all(21),

		seed:        perLevel{0, 1, 2, 3, 4},
		initialFill: elDirt,

		amoebaTime: all(999), amoebaThreshold: all(200), magicTime: all(999),
		amoebaImmediately: true, magicStopsAmoeba: true,
		line: line,
	}
}

// parseError is a mistake in a line of a cave file.
type parseError struct {
	file string
	line int
	msg  string
}

func (e *parseError) Error() string { return fmt.Sprintf("%s:%d: %s", e.file, e.line, e.msg) }

// parseCaves reads a file in the BDCFF format. It returns either all caves or an error with the file and
// the line. Names of properties and sections can have capital letters anywhere, as in GDash.
func parseCaves(file, text string) (*caveSet, error) {
	set := &caveSet{name: file}
	var c *cave
	var sections []string // The open ones.
	for i, line := range strings.Split(text, "\n") {
		fail := func(format string, args ...any) error {
			return &parseError{file, i + 1, fmt.Sprintf(format, args...)}
		}
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.ToLower(line[1 : len(line)-1])
			if closed, ok := strings.CutPrefix(name, "/"); ok {
				if len(sections) == 0 || sections[len(sections)-1] != closed {
					return nil, fail("[/%s] without its start", closed)
				}
				if closed == "cave" {
					if err := c.check(); err != nil {
						return nil, &parseError{file, c.line, err.Error()}
					}
					c = nil
				}
				sections = sections[:len(sections)-1]
				continue
			}
			switch {
			case name == "cave" && c != nil:
				return nil, fail("[cave] inside of another one")
			case name == "cave":
				c = newCave(i + 1)
				set.caves = append(set.caves, c)
			case c == nil:
			case name == "replay":
				c.replays = append(c.replays, replay{})
			case name == "map" || strings.HasPrefix(name, "level="):
				return nil, fail("[%s] isn't supported", name)
			}
			sections = append(sections, name)
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || len(sections) == 0 {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		if value == "" {
			continue
		}
		var err error
		switch section := sections[len(sections)-1]; {
		case section == "game" && key == "name":
			set.name = value
		case c == nil:
		case section == "cave":
			err = c.setProperty(key, value)
		case section == "objects":
			err = c.addObject(key, value)
		case section == "replay":
			err = c.replays[len(c.replays)-1].setProperty(key, value)
		}
		if err != nil {
			return nil, fail("%v", err)
		}
	}
	if len(sections) > 0 {
		line := strings.Count(strings.TrimRight(text, "\n"), "\n") + 1
		return nil, &parseError{file, line, fmt.Sprintf("[%s] has no end", sections[len(sections)-1])}
	}
	if len(set.caves) == 0 {
		return nil, fmt.Errorf("%s: no caves", file)
	}
	return set, nil
}

// embeddedCaves returns the caves of both games.
func embeddedCaves() ([]*caveSet, error) {
	var sets []*caveSet
	for i, name := range []string{"Boulder_Dash_1.bd", "Boulder_Dash_2.bd"} {
		data, err := caveFiles.ReadFile("caves/" + name)
		if err != nil {
			return nil, err
		}
		set, err := parseCaves(name, string(data))
		if err != nil {
			return nil, err
		}
		set.name = fmt.Sprintf("Game %d", i+1)
		set.schemes = atariSchemes[i]
		sets = append(sets, set)
	}
	return sets, nil
}

func (c *cave) setProperty(key, value string) error {
	for _, p := range []struct {
		key string
		v   *perLevel
	}{
		{"diamondsrequired", &c.diamonds},
		{"cavetime", &c.time},
		{"timevalue", &c.timeValue},
		{"cavedelay", &c.delay},
		{"frametime", &c.frameTime},
		{"hatchingtime", &c.hatchingTime},
		{"hatchingdelay", &c.hatchingTick},
		{"randseed", &c.seed},
		{"amoebatime", &c.amoebaTime},
		{"amoebathreshold", &c.amoebaThreshold},
		{"magicwalltime", &c.magicTime},
		{"slimepermeabilityc64", &c.slimePermeability},
	} {
		if key == p.key {
			return p.v.parse(value)
		}
	}
	for _, p := range []struct {
		key string
		v   *bool
	}{
		{"intermission", &c.isIntermission},
		{"paltiming", &c.isPAL},
		{"amoebaproperties.immediately", &c.amoebaImmediately},
		{"magicwallproperties.convertamoeba", &c.magicStopsAmoeba},
	} {
		if key == p.key {
			v, err := strconv.ParseBool(strings.ToLower(value))
			if err != nil {
				return fmt.Errorf("%q must be true or false", value)
			}
			*p.v = v
			return nil
		}
	}

	words := strings.Fields(value)
	switch key {
	case "name":
		c.name = value
	case "colors":
		c.colors = words
	case "size":
		return c.setSize(words)
	case "diamondvalue":
		nums, err := parseInts(words)
		if err != nil {
			return err
		}
		c.diamondValue = [2]int{nums[0], nums[min(1, len(nums)-1)]}
	case "cavescheduling":
		s, ok := map[string]scheduling{"ms": schedulingMS, "bd1": schedulingBD1, "bd2": schedulingBD2}[strings.ToLower(value)]
		if !ok {
			return fmt.Errorf("unknown CaveScheduling %q", value)
		}
		c.scheduling = s
	case "initialfill":
		return setElement(&c.initialFill, value)
	case "randomfill":
		if len(words)%2 != 0 {
			return fmt.Errorf("RandomFill needs a number for each element")
		}
		c.randomFill = nil
		for i := 0; i < len(words); i += 2 {
			var f fill
			if err := setElement(&f.el, words[i]); err != nil {
				return err
			}
			nums, err := parseInts(words[i+1 : i+2])
			if err != nil {
				return err
			}
			f.below = nums[0]
			c.randomFill = append(c.randomFill, f)
		}
	}
	return nil
}

func (c *cave) setSize(words []string) error {
	nums, err := parseInts(words)
	switch {
	case err != nil:
		return err
	case len(nums) != 2 && len(nums) != 6:
		return fmt.Errorf("Size needs 2 or 6 numbers")
	case nums[0] != mapW || nums[1] != mapH:
		return fmt.Errorf("the size is %dx%d, but only %dx%d is possible", nums[0], nums[1], mapW, mapH)
	case len(nums) == 2:
		return nil
	}
	v := [4]int(nums[2:])
	if v[0] < 0 || v[1] < 0 || v[2] >= mapW || v[3] >= mapH || v[0] > v[2] || v[1] > v[3] {
		return fmt.Errorf("the visible part isn't inside of the cave")
	}
	c.visible = v
	return nil
}

func (c *cave) addObject(name, value string) error {
	k, ok := objectKinds[name]
	if !ok {
		return fmt.Errorf("unknown object %q", name)
	}
	words := strings.Fields(value)
	if len(words) < k.nums+k.minElems || len(words) > k.nums+k.elems {
		return fmt.Errorf("%s has %d values, which isn't possible", name, len(words))
	}
	nums, err := parseInts(words[:k.nums])
	if err != nil {
		return err
	}
	for _, n := range nums {
		if abs(n) > maxNumber {
			return fmt.Errorf("%d is too large", n)
		}
	}
	o := object{kind: k.kind}
	copy(o.args[:], nums)
	if err := setElement(&o.el, words[k.nums]); err != nil {
		return err
	}
	o.fill = o.el
	if len(words) > k.nums+1 {
		if err := setElement(&o.fill, words[k.nums+1]); err != nil {
			return err
		}
	}
	c.objects = append(c.objects, o)
	return nil
}

// check returns an error if the cave can't be played.
func (c *cave) check() error {
	for level := range numLevels {
		if c.seed[level] < 0 {
			return fmt.Errorf("a negative RandSeed isn't supported")
		}
		if c.scheduling == schedulingMS && c.frameTime[level] <= 0 {
			return fmt.Errorf("FrameTime must be more than 0")
		}
		cells, _ := c.build(level)
		hasInbox, hasExit := false, false
		for _, e := range cells {
			hasInbox = hasInbox || e == elInbox
			hasExit = hasExit || e == elExitClosed
		}
		if !hasInbox {
			return fmt.Errorf("the cave has no INBOX at level %d", level+1)
		}
		if !hasExit {
			return fmt.Errorf("the cave has no OUTBOX at level %d", level+1)
		}
	}
	return nil
}

func (r *replay) setProperty(key, value string) error {
	switch key {
	case "movements":
		moves, err := parseMoves(value)
		r.moves = append(r.moves, moves...)
		return err
	case "level", "randomseed", "score", "checksum":
		n, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid number %q", value)
		}
		switch key {
		case "level":
			if n < 1 || n > numLevels {
				return fmt.Errorf("the level must be from 1 to %d", numLevels)
			}
			r.level = n - 1
		case "randomseed":
			r.seed = uint32(n)
		case "score":
			r.score = n
		case "checksum":
			r.checksum, r.hasChecksum = int32(n), true
		}
	}
	return nil
}

// parseMoves reads the moves of a replay, such as "u R3 .10". If there are two letters, the horizontal one
// counts.
func parseMoves(s string) ([]action, error) {
	var moves []action
	for _, word := range strings.Fields(s) {
		letters := strings.TrimRight(word, "0123456789")
		n := 1
		if len(letters) < len(word) {
			var err error
			if n, err = strconv.Atoi(word[len(letters):]); err != nil || n > maxNumber {
				return nil, fmt.Errorf("invalid move %q", word)
			}
		}
		var a action
		for _, ch := range letters {
			lower := ch | 0x20
			i := strings.IndexRune("lurd", lower)
			switch {
			case ch == '.':
				continue
			case i < 0:
				return nil, fmt.Errorf("invalid move %q", word)
			}
			a.isSnap = a.isSnap || ch != lower
			if dir := dirLeft + direction(i); a.dir == dirNone || dir.isHorizontal() {
				a.dir = dir
			}
		}
		if letters == "" {
			return nil, fmt.Errorf("invalid move %q", word)
		}
		for range n {
			moves = append(moves, a)
		}
	}
	return moves, nil
}

// parse reads the values for the levels. The last one is also for the levels after it.
func (p *perLevel) parse(value string) error {
	nums, err := parseInts(strings.Fields(value))
	if err != nil {
		return err
	}
	for i := range p {
		p[i] = nums[min(i, len(nums)-1)]
	}
	return nil
}

// parseInts returns at least one number.
func parseInts(words []string) ([]int, error) {
	if len(words) == 0 {
		return nil, fmt.Errorf("a number is missing")
	}
	nums := make([]int, len(words))
	for i, w := range words {
		n, err := strconv.Atoi(w)
		if err != nil {
			return nil, fmt.Errorf("invalid number %q", w)
		}
		nums[i] = n
	}
	return nums, nil
}

func setElement(e *element, name string) error {
	v, ok := parseElement(name)
	if !ok {
		return fmt.Errorf("unknown element %q", name)
	}
	*e = v
	return nil
}
