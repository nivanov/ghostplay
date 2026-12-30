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
	"slices"
	"strings"
	"testing"
	"time"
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

// testChars has the characters for elements that have none in a cave file: the player is 'p', the open exit
// is 'E', what falls is a capital letter, the birth of the player is <, = and >, an explosion is 1 to 5, and
// the birth of a diamond is 6 to 9 and then 0.
var testChars = func() map[element]byte {
	m := map[element]byte{elPlayer: 'p', elExitOpen: 'E', elBoulderFalling: 'R', elDiamondFalling: 'D'}
	for i := range element(5) {
		m[elExplosion1+i] = "12345"[i]
		m[elDiamondBirth1+i] = "67890"[i]
	}
	for i := range element(3) {
		m[elBirth1+i] = "<=>"[i]
	}
	for e := range numElements {
		if ch := infos[e].char; ch != 0 {
			m[e] = ch
		}
	}
	return m
}()

// newTestWorld returns a world with a small map in the top left corner, inside of the steel wall. The rest
// of the cave is steel.
func newTestWorld(t testing.TB, rows ...string) *world {
	t.Helper()
	c := newCave(1)
	c.diamondValue = [2]int{10, 15}
	c.objects = []object{{kind: objFillRect, args: [6]int{0, 0, mapW, mapH}, el: elSteel, fill: elSteel}}
	w := newWorld(c, 0, 1)
	w.hasStarted, w.state = true, stateAlive
	w.goneFor = 0
	chars := map[byte]element{}
	for e, ch := range testChars {
		chars[ch] = e
	}
	for y, row := range rows {
		for x := range len(row) {
			e, ok := chars[row[x]]
			if !ok {
				t.Fatalf("unknown character %q", row[x])
			}
			w.cells[testCell(x, y)] = e
			if e == elPlayer {
				w.player = testCell(x, y)
			}
		}
	}
	w.before = w.cells
	return w
}

// testCell returns the index of a position in the small map of newTestWorld.
func testCell(x, y int) int { return (y+1)*mapW + x + 1 }

func mapText(w *world, width, height int) string {
	var sb strings.Builder
	for y := range height {
		for x := range width {
			ch, ok := testChars[w.cells[testCell(x, y)]]
			if !ok {
				ch = '?'
			}
			sb.WriteByte(ch)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func wantMap(t *testing.T, w *world, rows ...string) {
	t.Helper()
	want := strings.Join(rows, "\n") + "\n"
	if got := mapText(w, len(rows[0]), len(rows)); got != want {
		t.Fatalf("tick %d: got\n%swant\n%s", w.ticks, got, want)
	}
}

// TestRules plays small maps without the player. Each line has the rows of the map after a tick, with a '|'
// after each row. The first one is the start.
func TestRules(t *testing.T) {
	for _, tt := range []struct {
		name  string
		steps []string
	}{
		{"boulder falls and stops", []string{"r| | |.|", " |R| |.|", " | |R|.|", " | |r|.|", " | |r|.|"}},
		{"diamond falls and stops", []string{"d| |.|", " |D|.|", " |d|.|"}},
		{"dirt and steel aren't round", []string{" r | . |", " r | . |"}},
		{"rolls to the left first", []string{" r | w |...|", "R  | w |...|", "   |Rw |...|", "   |rw |...|"}},
		{"rolls to the right if the left is blocked", []string{".r | w |...|", ". R| w |...|", ".  | wR|...|"}},
		{"needs space below the side too", []string{" r |.w.|", " r |.w.|"}},
		{"rolls off a diamond", []string{" r | d |...|", "R  | d |...|"}},
		{"doesn't roll off a magic wall", []string{" r | M |...|", " r | M |...|"}},
		{"rolls on while falling", []string{" R | w | w.|", "R  | w | w.|", "   |Rw | w.|", "   | w |Rw.|"}},

		// The upper boulder is scanned first and sees the mark or the place of the lower one.
		{"a stack falls one by one", []string{"r|r| |.|", "r| |R|.|", " |R|r|.|", " |r|r|.|"}},
		{"nothing rolls off a marked boulder", []string{"  r |r   | w  |....|", "    |  R |Rw  |....|"}},

		{"firefly turns left", []string{"   | Q |   |", "   |   | q |", "   |   |  O|", "   |  o|   |"}},
		{"butterfly turns right", []string{"   | C |   |", " b |   |   |", "  B|   |   |"}},
		{"firefly goes straight on", []string{"  Q|...|", " Q |...|", "Q  |...|", "o  |...|"}},
		{"firefly turns in place", []string{"Q|", "o|", "O|", "q|", "Q|"}},
		{"butterfly turns in place", []string{"C|", "c|", "B|", "b|", "C|"}},

		{"boulder hits a firefly", []string{
			"..R..|..Q..|.. ..|WWWWW|",
			".222.|.222.|.222.|WWWWW|",
			".333.|.333.|.333.|WWWWW|",
			".444.|.444.|.444.|WWWWW|",
			".555.|.555.|.555.|WWWWW|",
			".   .|.   .|.   .|WWWWW|",
		}},
		{"boulder hits a butterfly", []string{
			"..R..|..C..|XwMa.|WWWWW|",
			".777.|.777.|X777.|WWWWW|",
			".888.|.888.|X888.|WWWWW|",
			".999.|.999.|X999.|WWWWW|",
			".000.|.000.|X000.|WWWWW|",
			".ddd.|.ddd.|Xddd.|WWWWW|",
		}},
		{"an explosion doesn't start another one", []string{
			"...R...|...QQ..|...... |", "..222..|..222..|..222. |", "..333..|..333..|..333. |",
		}},

		{"expanding wall grows left, then right", []string{"  x  |", " xx  |", "xxxx |", "xxxxx|"}},
		{"slime lets things through", []string{"r|s| |.|", " |s|R|.|"}},
		{"slime needs space", []string{"r|s|.|", "r|s|.|"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			split := func(s string) []string { return strings.Split(strings.TrimSuffix(s, "|"), "|") }
			w := newTestWorld(t, split(tt.steps[0])...)
			for _, s := range tt.steps[1:] {
				w.tick(action{})
				wantMap(t, w, split(s)...)
			}
		})
	}
}

// play makes a tick for each letter: u, d, l, r for moves, capitals for snaps, and '.' for nothing.
func play(t *testing.T, w *world, moves string) []event {
	t.Helper()
	var all []event
	for _, m := range moves {
		as, err := parseMoves(string(m))
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, w.tick(as[0])...)
	}
	return all
}

func countEvents(events []event, kind eventKind) int {
	n := 0
	for _, e := range events {
		if e.kind == kind {
			n++
		}
	}
	return n
}

func TestPlayerMoves(t *testing.T) {
	w := newTestWorld(t, "p. ", "wdE", "WxM")
	events := play(t, w, "d")
	wantMap(t, w, "p. ", "wdE", "WxM")
	events = append(events, play(t, w, "r")...)
	wantMap(t, w, " p ", "wdE", "WxM")
	events = append(events, play(t, w, "D")...)
	wantMap(t, w, " p ", "w E", "WxM")
	if w.score != 10 || w.collected != 1 {
		t.Errorf("score = %d, collected = %d", w.score, w.collected)
	}
	play(t, w, "r")
	if w.state != stateAlive {
		t.Fatal("the cave shouldn't be over yet")
	}
	events = append(events, play(t, w, "d")...)
	if w.state != stateWon {
		t.Error("the player should have won")
	}
	for _, k := range []eventKind{evDig, evDiamond, evWon} {
		if n := countEvents(events, k); n != 1 {
			t.Errorf("%d events of kind %d, want 1", n, k)
		}
	}
}

func TestPlayerPushes(t *testing.T) {
	w := newTestWorld(t, "pr ..", ".....")
	n := 0
	for w.at(testCell(1, 0)) != elPlayer {
		if n++; n > 100 {
			t.Fatal("the boulder can't be pushed")
		}
		wantMap(t, w, "pr ..", ".....")
		play(t, w, "r")
	}
	wantMap(t, w, " pr..", ".....")
	play(t, w, strings.Repeat("r", 100))
	wantMap(t, w, " pr..", ".....")

	// A snap pushes without moving.
	w = newTestWorld(t, " rp", "...")
	play(t, w, strings.Repeat("L", 100))
	wantMap(t, w, "r p", "...")

	// Not up or down, and not a falling one.
	w = newTestWorld(t, " ", "r", "p", "r", " ")
	play(t, w, strings.Repeat("u", 100))
	wantMap(t, w, " ", "r", "p", " ", "r")

	pushed := 0
	for seed := range uint32(4000) {
		w := newTestWorld(t, "pr ", "...")
		w.rand.seed(seed)
		pushed += countEvents(play(t, w, "r"), evPush)
	}
	if pushed < 900 || pushed > 1100 {
		t.Errorf("%d of 4000 pushes worked, want about 1000", pushed)
	}
}

// The number for a push is drawn only if there is space behind the boulder.
func TestPushDrawsNumber(t *testing.T) {
	w := newTestWorld(t, "pr.", "...")
	pos := w.rand.pos
	play(t, w, "rrr")
	if w.rand.pos != pos {
		t.Error("a blocked push shouldn't draw a number")
	}
}

func TestMarkedBoulderCantBePushed(t *testing.T) {
	// The boulder rolls next to the player in the same tick, and is marked when the player's turn comes.
	w := newTestWorld(t, " r  ", " wp ", "....")
	w.cells[testCell(0, 1)] = elSpace
	w.tick(action{dir: dirLeft})
	wantMap(t, w, "R   ", " wp ", "....")
}

func TestPlayerDies(t *testing.T) {
	w := newTestWorld(t, "R", " ", "p", ".")
	play(t, w, ".")
	wantMap(t, w, " ", "R", "p", ".")
	if n := countEvents(play(t, w, "."), evPlayerDied); n != 1 {
		t.Errorf("%d deaths, want 1", n)
	}
	wantMap(t, w, " ", "2", "2", "2")
	ticks := 0
	for w.state == stateAlive && ticks < 100 {
		play(t, w, ".")
		ticks++
	}
	if w.state != stateDied || ticks != goneTicks-1 && ticks != goneTicks {
		t.Errorf("state = %d after %d ticks", w.state, ticks)
	}

	// A boulder that rests on the player is harmless.
	w = newTestWorld(t, "r", "p", ".")
	play(t, w, "....")
	wantMap(t, w, "r", "p", ".")

	// Flies explode next to the player, also if the player has just moved there.
	for _, moves := range []string{".", "r"} {
		w = newTestWorld(t, "p Qw", "....")
		if moves == "." {
			w = newTestWorld(t, ".pQw", "....")
		}
		if n := countEvents(play(t, w, moves), evPlayerDied); n != 1 {
			t.Errorf("%q: %d deaths, want 1", moves, n)
		}
	}
}

func TestExplosionDestroysExit(t *testing.T) {
	w := newTestWorld(t, " R ", "XQE", "PMx")
	play(t, w, ".")
	wantMap(t, w, "222", "222", "222")
}

// TestBorder checks that the sides of the map are connected with the row above or below.
func TestBorder(t *testing.T) {
	w := newTestWorld(t)
	clear := func(x, y int, e element) { w.cells[y*mapW+x] = e }
	// A boulder in column 0 rolls to the left, to column 39 of the row above.
	clear(0, 5, elBoulder)
	clear(0, 6, elWall)
	clear(mapW-1, 4, elSpace)
	clear(mapW-1, 5, elSpace)
	w.tick(action{})
	if w.at(4*mapW+mapW-1) != elBoulderFalling || w.at(5*mapW) != elSpace {
		t.Error("the boulder should roll through the border")
	}
	// The player goes from the last row to the first one.
	w = newTestWorld(t)
	clear(7, mapH-1, elPlayer)
	clear(7, 0, elDirt)
	w.tick(action{dir: dirDown})
	if w.at(7) != elPlayer {
		t.Error("the player should go through the lower border")
	}
}

func TestMagicWall(t *testing.T) {
	w := newTestWorld(t, "R.D", " . ", "MwM", " . ", " . ", "...")
	w.magicTime = 300 // Two ticks of 200 ms.
	play(t, w, ".")
	if w.magic != magicDormant {
		t.Error("the wall should sleep until something hits it")
	}
	events := play(t, w, ".")
	wantMap(t, w, " . ", " . ", "MwM", "D.R", " . ", "...")
	if w.magic != magicActive || countEvents(events, evMagicStart) != 1 || countEvents(events, evMagic) != 2 {
		t.Errorf("magic = %d", w.magic)
	}
	play(t, w, ".")
	wantMap(t, w, " . ", " . ", "MwM", " . ", "D.R", "...")
	if w.magic != magicExpired {
		t.Errorf("magic = %d, want an expired wall", w.magic)
	}
	// Now everything disappears.
	w.cells[testCell(0, 1)] = elBoulderFalling
	play(t, w, ".")
	wantMap(t, w, " . ", " . ", "MwM", " . ", "d.r", "...")

	// If there is no space below an active wall, the boulder is gone.
	w = newTestWorld(t, "R", "M", ".")
	play(t, w, ".")
	wantMap(t, w, " ", "M", ".")
}

func TestAmoeba(t *testing.T) {
	t.Run("enclosed", func(t *testing.T) {
		w := newTestWorld(t, "waw", "www")
		w.amoeba = amoebaAwake
		play(t, w, ".")
		wantMap(t, w, "waw", "www")
		if w.amoeba != amoebaEnclosed {
			t.Fatalf("state = %d", w.amoeba)
		}
		play(t, w, ".")
		wantMap(t, w, "wdw", "www")
	})
	t.Run("asleep", func(t *testing.T) {
		w := newTestWorld(t, "waw", "www")
		play(t, w, "....")
		wantMap(t, w, "waw", "www")
		w.cells[testCell(0, 0)] = elDirt
		play(t, w, ".")
		if w.amoeba != amoebaAwake {
			t.Error("the amoeba should wake up")
		}
	})
	t.Run("too big", func(t *testing.T) {
		w := newTestWorld(t, "aa ", "aaw", "www")
		w.cave.amoebaThreshold[0] = 4
		w.amoebaTime = 1 << 30
		play(t, w, ".")
		if w.amoeba != amoebaBig {
			t.Fatalf("state = %d", w.amoeba)
		}
		w.cells[testCell(2, 0)] = elWall
		play(t, w, ".")
		wantMap(t, w, "rrw", "rrw", "www")
	})
	t.Run("too big and enclosed", func(t *testing.T) {
		w := newTestWorld(t, "aa", "ww")
		w.cave.amoebaThreshold[0] = 2
		w.amoeba = amoebaAwake
		play(t, w, "..")
		wantMap(t, w, "dd", "ww")
	})
	t.Run("magic wall", func(t *testing.T) {
		for _, stops := range []bool{true, false} {
			w := newTestWorld(t, "Rwa.", "Mwww", ".www")
			w.cave.magicStopsAmoeba = stops
			play(t, w, ".")
			if got := w.amoeba == amoebaEnclosed; got != stops {
				t.Errorf("stops = %t: state = %d", stops, w.amoeba)
			}
		}
	})
	t.Run("speed", func(t *testing.T) {
		grown := func(isFast bool) int {
			n := 0
			for seed := range uint32(4000) {
				w := newTestWorld(t, "...", ".a.", "...")
				w.rand.seed(seed)
				w.amoebaIsFast = isFast
				w.amoebaTime = 1 << 30
				n += countEvents(w.tick(action{}), evAmoebaGrow)
			}
			return n
		}
		if n := grown(false); n < 90 || n > 160 {
			t.Errorf("%d of 4000 slow cells grew, want about 125", n)
		}
		if n := grown(true); n < 900 || n > 1100 {
			t.Errorf("%d of 4000 fast cells grew, want about 1000", n)
		}
	})
	t.Run("time", func(t *testing.T) {
		for _, immediately := range []bool{true, false} {
			w := newTestWorld(t, "waw", "www")
			w.cave.amoebaImmediately = immediately
			w.amoebaTime = 200
			play(t, w, ".")
			if w.amoebaIsFast != immediately {
				t.Errorf("immediately = %t: fast = %t", immediately, w.amoebaIsFast)
			}
		}
	})
}

func TestSlimeDrawsNumbers(t *testing.T) {
	w := newTestWorld(t, "r", "s", " ", ".")
	w.cave.slimePermeability[0] = 255
	rng, n := w.c64, 0
	for w.at(testCell(0, 0)) == elBoulder {
		v := rng.next()
		play(t, w, ".")
		if (w.at(testCell(0, 0)) == elSpace) != (v == 0) {
			t.Fatalf("number %d: %d", n, v)
		}
		if n++; n > 100_000 {
			t.Skip("the generator has no 0 for this seed")
		}
	}
}

func TestExitOpens(t *testing.T) {
	w := newTestWorld(t, "pdd.d", "X....")
	w.needed = 2
	play(t, w, "r")
	wantMap(t, w, " pd.d", "X....")
	events := play(t, w, "r")
	if countEvents(events, evExitOpen) != 1 || w.score != 20 {
		t.Errorf("score = %d", w.score)
	}
	wantMap(t, w, "  p.d", "E....")
	play(t, w, "rr")
	if w.score != 35 || w.collected != 3 {
		t.Errorf("score = %d, collected = %d; want the second value for the third one", w.score, w.collected)
	}
}

func TestBirthAndTime(t *testing.T) {
	sets, err := embeddedCaves()
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(sets[0].caves[0], 0, 1)
	total, born, started := 0, 0, 0
	for i := range 40 {
		for _, e := range w.tick(action{}) {
			switch e.kind {
			case evStart:
				started = i + 1
			case evBorn:
				born = i + 1
			}
		}
		if started == 0 {
			total += w.speed
		}
	}
	if total >= 2400 || total+w.speed < 2400 {
		t.Errorf("the cave starts after %d ms, want 2400", total)
	}
	if born-started < 4 || born-started > 5 {
		t.Errorf("start in tick %d, birth in tick %d", started, born)
	}
	if ms := w.tickTime() / time.Millisecond; ms < 98 || ms > 191 {
		t.Errorf("a tick has %d ms", ms)
	}
	if left := w.secondsLeft(); left < 145 || left > 150 {
		t.Errorf("%d seconds left", left)
	}
	w.timeLeft = 1
	if events := w.tick(action{}); w.state != stateTimeout || countEvents(events, evTimeout) != 1 {
		t.Errorf("state = %d, want a timeout", w.state)
	}
	if events := w.tick(action{}); countEvents(events, evTimeout) != 0 {
		t.Error("the time should be over only once")
	}
}

func TestWinInTheLastTick(t *testing.T) {
	w := newTestWorld(t, "pE")
	w.timeLeft = 1
	w.tick(action{dir: dirRight})
	if w.state != stateWon {
		t.Errorf("state = %d, want a win", w.state)
	}
}

func TestSpeed(t *testing.T) {
	c := newCave(1)
	c.scheduling = schedulingBD1
	c.delay = perLevel{12, 6, 3, 1, 0}
	c.objects = []object{{kind: objFillRect, args: [6]int{0, 0, mapW, mapH}, el: elSteel, fill: elSteel}}
	for level, want := range []int{131, 109, 98, 91, 88} {
		if w := newWorld(c, level, 0); w.speed != want {
			t.Errorf("level %d: %d ms, want %d", level, w.speed, want)
		}
	}
	c.isIntermission = true
	if w := newWorld(c, 4, 0); w.speed != 60 {
		t.Errorf("intermission: %d ms, want 60", w.speed)
	}
	c.scheduling, c.delay = schedulingBD2, perLevel{9, 0, 0, 0, 0}
	c.objects = append(c.objects,
		object{kind: objPoint, args: [6]int{3, 3}, el: elAmoeba}, object{kind: objPoint, args: [6]int{5, 5}, el: elFirefly})
	if w := newWorld(c, 0, 0); w.speed != 180 {
		t.Errorf("BD2: %d ms, want 180", w.speed)
	}
	if w := newWorld(c, 1, 0); w.speed != 68 { // 60 + (5200 + 2600 + 260 + 384) / 1000.
		t.Errorf("BD2 without a delay: %d ms, want 68", w.speed)
	}
}

func TestTickSpeedOfAllCaves(t *testing.T) {
	sets, err := embeddedCaves()
	if err != nil {
		t.Fatal(err)
	}
	for i, set := range sets {
		for _, c := range set.caves {
			for level := range numLevels {
				w := newWorld(c, level, 1)
				for range 300 {
					w.tick(action{})
					if ms := w.speed; ms < 60 || ms > 250 {
						t.Fatalf("game %d, %s, level %d: a tick of %d ms", i+1, c.name, level+1, ms)
					}
				}
			}
		}
	}
}

func TestWorldIsDeterministic(t *testing.T) {
	set := loadTestCaves(t, exampleFile)
	c := set.caves[6] // Has amoeba, or is close to it. All that matters is that a lot happens.
	r := &c.replays[0]
	a := newWorld(c, r.level, r.seed)
	for i, m := range r.moves {
		b := a.clone()
		wantEvents := slices.Clone(b.tick(m))
		if !slices.Equal(a.tick(m), wantEvents) || a.cells != b.cells || a.rand != b.rand || a.timeLeft != b.timeLeft {
			t.Fatalf("tick %d is different in a copy", i)
		}
	}
}

func TestTickDoesNotAllocate(t *testing.T) {
	sets, err := embeddedCaves()
	if err != nil {
		t.Fatal(err)
	}
	w := newWorld(sets[0].caves[7], 0, 1)
	if n := testing.AllocsPerRun(500, func() { w.tick(action{}) }); n != 0 {
		t.Errorf("%g allocations in a tick", n)
	}
}
