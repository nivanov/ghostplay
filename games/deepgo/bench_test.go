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
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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

// busyRound returns a round with 10 creatures, gas and tunnels.
func busyRound(t testing.TB) *round {
	t.Helper()
	row := func(s string) string { return "#" + s + strings.Repeat(".", roundW-2-len(s)) + "#" }
	rows := []string{strings.Repeat("#", roundW)}
	for y := 1; y < roundH-1; y++ {
		switch y {
		case 1:
			rows = append(rows, row("@           s    b    w"))
		case 5:
			rows = append(rows, row("  s    s    b    f    "))
		case 9:
			rows = append(rows, row("   %%%%%%%%   $$$$  b  w"))
		case 13:
			rows = append(rows, row("  s               *    "))
		default:
			rows = append(rows, row(".. ..... ....... ..... .."))
		}
	}
	rows = append(rows, strings.Repeat("#", roundW))
	r, err := parseRound("busy", "name: Busy\nregion: 2\n\n"+strings.Join(rows, "\n")+"\n")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// BenchmarkFrame draws a frame with 10 creatures, a fire, 400 crumbs, the lantern in flight and particles.
// It has to take less than 10 ms.
func BenchmarkFrame(b *testing.B) {
	g := newGame([]*round{busyRound(b)}, 1, 1, &silence{}, &progress{})
	s := g.newScene()
	c := newPlayContext(120, 42, s)
	c.wait(cardFrames + 40)
	w, rs := s.world(), s.round
	sleep(w)
	if len(w.creatures) != 10 {
		b.Fatalf("%d creatures", len(w.creatures))
	}
	w.lantern = lantern{state: lanternFlies, at: pos{8, 5}, prev: pos{7, 5}, dir: dirRight}
	s.input = func(*world) action { return action{} }
	s.clock.hold = 1 << 30 // The world stays as it is.
	for len(rs.crumbs.list) < maxCrumbs {
		rs.spray(pos{1 + len(rs.crumbs.list)%20, 5}, 1, shaders.RGB{R: 0.5, G: 0.4, B: 0.3})
	}
	frames := 0
	for b.Loop() {
		if frames%20 == 0 {
			for x := 4; x < 12; x++ {
				w.fire[9][x] = 3
			}
			rs.pop(pos{12, 9}, 60, 0.5, 30, "*+.", whiteColor, goldColor)
			rs.fx.wave(40, 20, 40, shaders.RGB{R: 1, G: 0.6, B: 0.3}, 18)
			rs.crumbs.jump(rs.fx)
		}
		frames++
		c.frame(gp.KeyUnknown)
	}
	if n := len(rs.crumbs.list); n < maxCrumbs*3/4 {
		b.Fatalf("only %d crumbs", n)
	}
}

// BenchmarkTitleFrame draws frames of the title screen, on which the bot plays a round. Every frame has to
// take less than 10 ms, also the slowest one, so it reports the worst frames of all made rounds.
func BenchmarkTitleFrame(b *testing.B) {
	rounds, err := loadRounds()
	if err != nil {
		b.Fatal(err)
	}
	for _, size := range [][2]int{{80, 24}, {120, 42}, {200, 60}} {
		b.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(b *testing.B) {
			s := newTitleScene(newGame(rounds, 1, 1, &silence{}, &progress{}))
			c := newTitleContext(size[0], size[1], s)
			var times []time.Duration
			frame := func() {
				start := time.Now()
				c.frame(gp.KeyUnknown)
				times = append(times, time.Since(start))
			}
			for b.Loop() {
				frame()
			}
			b.StopTimer()
			// Every round, to its end.
			for i := range rounds {
				s.demo.index = i
				s.demo.restart()
				for n := 0; n < demoFrames && s.demo.over == 0; n++ {
					frame()
				}
			}
			slices.Sort(times)
			ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
			b.ReportMetric(ms(times[len(times)*999/1000]), "p99.9-ms")
			b.ReportMetric(ms(times[len(times)-1]), "max-ms")
		})
	}
}
