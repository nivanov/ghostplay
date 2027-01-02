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

// The sea band. All tracks use these instruments, and some parts others.
var (
	organ    = instrument{timbre: reed, volume: 0.22, attack: 0.03, release: 0.15, gate: 0.95, vibrato: 0.15}
	pad      = instrument{timbre: reed, volume: 0.08, attack: 0.12, release: 0.3, gate: 0.95}
	melody   = instrument{timbre: pluck, volume: 0.42, decay: 0.5, release: 0.08, gate: 0.95}
	strings8 = instrument{timbre: pluck, volume: 0.2, decay: 0.25, release: 0.05, gate: 0.9}
	chimes   = instrument{timbre: bell, volume: 0.32, decay: 0.7, release: 0.5, gate: 1}
	bassman  = instrument{timbre: round, volume: 0.42, attack: 0.012, release: 0.05, gate: 0.9}
)

func band(name string, k key, bpm float64, lead, harmony instrument, order []string, parts map[string]part) track {
	return track{
		name: name, key: k, bpm: bpm, isLoop: true,
		voices: [3]instrument{lead, harmony, bassman},
		echo:   3, echoGain: 0.3,
		parts: parts, order: order,
	}
}

var abcd = []string{"a", "b", "c", "d"}

// title is slow, with waves, and the theme on the reed organ. D Dorian.
func title() track {
	k := key{2, dorian}
	const (
		a = "1 1 4 1 7 4 1 1"
		b = "3 7 4 1 3 7 4 5"
	)
	waves := "w+k:16 | w:16 | w+k:16 | w:8 x:8"
	sway := "R:6 F:2 F:6 T:2"
	return band("title", k, 92, organ, strings8, abcd, map[string]part{
		"a": {
			k.m(4, "1:6 5:6 4:4 | 6:12 5:4 | 2:8 3:8 | -:16 | 7:6 6:2 5:8 | 4:6 5:2 6:8 | 5:4 3:4 2:8 | 1:12 -:4"),
			k.follow("R:2 F:2 O:2 F:2 U:2 F:2 O:2 F:2", 3, a),
			k.follow(sway, 2, a),
			join(waves, waves),
		},
		"b": {
			k.m(4, "10:6 9:2 7:8 | 9:6 7:2 6:8 | 8:4 6:4 4:8 | 5:12 -:4 | 10:4 12:4 10:4 9:4 | 7:6 9:2 11:8 | 11:4 10:4 8:4 6:4 | 9:16"),
			k.follow("R+T+F:8 R+T+F:8", 3, b),
			k.follow(sway, 2, b),
			times(4, "w+k:8 h:2 h:2 s:4") + " | " + times(3, "w+k:8 s:4 h:2 h:2") + " | w:8 x:8",
		},
		"c": {
			k.m(4, "1:4 5:4 4:4 6:4 | 5:4 6:4 7:4 8:4 | 9:6 8:2 7:4 6:4 | 5:8 7:8"),
			k.follow("R:2 T:2 F:2 O:2 F:2 O:2 U:2 O:2", 3, "1 3 7 5"),
			k.follow("R:4 R:4 F:4 O:4", 2, "1 3 7 5"),
			"k:4 h:4 k:4 h:4 | k:4 s:4 k:4 s:4 | k:4 t:4 k:4 t:4 | t:2 t:2 m:2 m:2 x:8",
		},
		"d": {
			k.m(5, "1:3 5:3 4:2 6:6 5:2 | 2:4 3:12 | 4:4 3:4 2:4 0:4 | 1:12 -:4"),
			k.follow("T+F:8 R+T+F:8", 3, "1 1 4 1"),
			k.follow(sway, 2, "1 1 4 1"),
			"c+w:16 | w:16 | w+k:16 | w:16",
		},
	})
}

// region1 is light, like a shanty. D Dorian.
func region1() track {
	k := key{2, dorian}
	const (
		a = "1 1 7 1 4 1 7 5"
		b = "3 7 1 5 3 4 7 1"
	)
	step := "R:3 R:1 F:4 O:3 O:1 F:4"
	beat := "k:4 s:2 h:2 k:2 k:2 s:2 h:2"
	roll := "k:4 s:2 s:2 m:2 m:2 t:2 t:2"
	return band("region1", k, 126, melody, pad, abcd, map[string]part{
		"a": {
			k.m(4, "1:3 5:3 4:2 6:4 5:4 | 2:4 3:4 -:4 5:2 6:2 | 7:3 7:3 6:2 5:4 2:4 | 3:4 5:4 1:6 -:2 | "+
				"4:3 6:3 8:2 6:4 4:4 | 5:3 3:3 1:2 3:4 5:4 | 7:3 6:3 5:2 4:4 2:4 | 5:12 -:4"),
			k.follow("-:2 R+T+F:2 -:2 R+T+F:2 -:2 R+T+F:2 -:2 R+T+F:2", 3, a),
			k.follow(step, 2, a),
			join(times(7, beat), roll),
		},
		"b": {
			k.m(4, "10:2 10:2 9:2 7:2 10:4 12:4 | 11:2 9:2 7:4 9:6 -:2 | 8:2 8:2 7:2 5:2 8:4 10:4 | 9:8 5:4 -:4 | "+
				"10:3 9:3 7:2 5:4 7:4 | 8:3 6:3 4:2 6:4 8:4 | 7:3 9:3 11:2 9:4 7:4 | 8:12 -:4"),
			k.follow("R+T+F:6 R+T+F:6 R+T+F:4", 3, b),
			k.follow("R:2 R:2 F:2 R:2 O:2 R:2 F:2 T:2", 2, b),
			join("c+k:4 s:2 h:2 k:2 k:2 s:2 h:2", times(6, "k:2 h:2 s:2 o:2 k:2 h:2 s:2 o:2"), roll),
		},
		"c": {
			k.m(4, "5:2 5:2 6:2 6:2 7:2 7:2 8:4 | 7:2 7:2 8:2 8:2 9:2 9:2 10:4 | 11:4 10:4 9:4 8:4 | 9:8 12:4 -:4"),
			k.follow("R:2 F:2 T:2 F:2 O:2 F:2 U:2 F:2", 3, "4 5 7 5"),
			k.follow("R:4 R:4 R:4 R:4", 2, "4 5 7 5"),
			"k:4 k:4 k:4 k:4 | k:4 k+s:4 k:4 k+s:4 | k+s:2 s:2 k+s:2 s:2 k+s:2 s:2 k+s:2 s:2 | m:2 m:2 t:2 t:2 k:4 x:4",
		},
		"d": {
			k.m(5, "1:3 5:3 4:2 6:4 5:4 | 2:4 3:4 5:4 3:4 | 4:3 2:3 0:2 2:4 4:4 | 1:8 -:4 -3:4"),
			k.follow("R+T+F:4 -:4 R+T+F:4 -:4", 3, "1 1 7 1"),
			k.follow(step, 2, "1 1 7 1"),
			join("c+"+beat, beat, beat, "k:4 s:4 k:2 k:2 t:2 m:2"),
		},
	})
}

// region2 has bells and a sparse bass. B minor.
func region2() track {
	k := key{11, minor}
	const (
		a = "1 6 3 7 1 4 6 5"
		b = "4 1 6 3 4 1 5 5"
	)
	soft := "R:8 -:4 F:4"
	rain := "k:4 h:4 -:4 h:4"
	arp := "R:2 F:2 U:2 F:2 O:2 F:2 U:2 F:2"
	return band("region2", k, 118, chimes, strings8, abcd, map[string]part{
		"a": {
			k.m(4, "1:4 5:4 4:4 6:4 | 5:8 2:8 | 3:12 -:4 | 7:4 9:4 7:8 | 8:4 7:4 5:8 | 6:6 4:2 8:8 | 6:4 5:4 3:8 | 2:8 5:8"),
			k.follow(arp, 3, a),
			k.follow(soft, 2, a),
			times(3, rain+" | k:4 h:4 s:4 h:4") + " | " + rain + " | k:4 h:4 s:4 o:4",
		},
		"b": {
			k.m(4, "11:6 10:2 8:8 | 10:6 8:2 5:8 | 6:4 8:4 10:8 | 9:4 7:4 5:8 | 11:4 13:4 11:4 8:4 | 12:6 10:2 8:8 | 9:8 12:8 | 9:12 -:4"),
			k.follow("R+T+F:8 R+T+F:8", 3, b),
			k.follow(soft, 2, b),
			times(8, "k:4 h:2 h:2 s:4 h:4"),
		},
		"c": {
			k.m(5, "1:2 -:2 5:2 -:2 4:2 -:2 6:2 -:2 | 5:2 -:2 4:2 -:2 3:2 -:2 2:2 -:2 | 3:4 4:4 5:4 6:4 | 7:8 9:8"),
			k.follow("R:2 T:2 F:2 T:2 R:2 T:2 F:2 O:2", 3, "1 5 6 7"),
			k.follow("R:4 R:4 R:4 R:4", 2, "1 5 6 7"),
			"k:4 h:4 k:4 h:4 | k:4 h:4 k:4 s:4 | k:4 s:4 k:4 s:4 | t:4 m:4 x:8",
		},
		"d": {
			k.m(4, "1:3 5:3 4:2 6:6 5:2 | 2:4 3:12 | 6:4 5:4 4:4 2:4 | 1:12 -:4"),
			k.follow(arp, 3, "1 1 4 1"),
			k.follow(soft, 2, "1 1 4 1"),
			join("c+"+rain, rain, rain, "k:4 h:4 s:2 s:2 o:4"),
		},
	})
}

// region3 is uneasy, with a buoy bell on beat 1. F# Phrygian.
func region3() track {
	k := key{6, phrygian}
	const (
		a = "1 2 1 7 1 2 6 2"
		b = "4 2 1 1 6 7 2 1"
	)
	lurch := "R:3 -:3 R:2 -:2 F:6"
	creep := "b+k:6 h:4 s:2 h:4"
	creep2 := "b+k:6 h:2 h:2 s:4 h:2"
	return band("region3", k, 104, organ, strings8, abcd, map[string]part{
		"a": {
			k.m(4, "1:6 5:6 4:4 | 6:10 5:6 | -:4 2:6 3:6 | 2:12 -:4 | 1:6 2:6 5:4 | 4:10 2:6 | -:4 6:6 5:6 | 2:16"),
			k.follow("-:3 R:3 T:2 -:3 F:3 T:2", 3, a),
			k.follow(lurch, 2, a),
			times(4, creep+" | "+creep2),
		},
		"b": {
			k.m(4, "8:3 9:3 8:2 11:8 | 9:12 -:4 | 8:3 7:3 5:2 8:8 | 5:12 -:4 | 10:6 8:6 6:4 | 11:6 9:6 7:4 | 9:4 8:4 6:4 4:4 | 5:16"),
			k.follow("R+T+F:10 -:2 R+T+F:4", 3, b),
			k.follow("R:6 R:6 F:4", 2, b),
			times(4, creep+" | b+k:3 k:3 h:2 s:4 o:4"),
		},
		"c": {
			k.m(4, "5:2 6:2 5:2 -:2 5:2 6:2 5:2 -:2 | 6:2 7:2 6:2 -:2 6:2 7:2 6:2 -:2 | 7:2 8:2 9:2 8:2 9:2 10:2 9:2 10:2 | 11:8 9:8"),
			k.follow("R:2 F:2 O:2 F:2 R:2 F:2 O:2 F:2", 3, "1 2 7 2"),
			k.follow("R:4 R:4 R:4 R:4", 2, "1 2 7 2"),
			"b+k:4 k:4 k:4 k:4 | b+k:4 t:4 k:4 t:4 | b+t:2 t:2 t:2 t:2 m:2 m:2 m:2 m:2 | b+x:16",
		},
		"d": {
			k.m(5, "1:3 5:3 4:2 6:6 5:2 | 2:4 3:12 | 2:6 4:6 2:4 | 1:12 -:4"),
			k.follow("R+T+F:12 -:4", 3, "1 1 2 1"),
			k.follow(lurch, 2, "1 1 2 1"),
			join(creep, creep2, creep, "b+k:6 h:4 x:6"),
		},
	})
}

// region4 drives, with strings in sixteenths. A minor.
func region4() track {
	k := key{9, minor}
	const (
		a = "1 1 6 7 1 4 6 5"
		b = "4 7 3 6 4 1 2 5"
	)
	run := "R:1 F:1 O:1 F:1 U:1 F:1 O:1 F:1 R:1 F:1 O:1 F:1 U:1 O:1 F:1 T:1"
	pump := "R:2 R:2 R:2 R:2 R:2 R:2 F:2 O:2"
	drive := "k:2 h:2 s:2 h:2 k:2 k:2 s:2 h:2"
	fill := "k:2 s:2 s:2 s:2 m:2 m:2 t:2 t:2"
	return band("region4", k, 138, organ, strings8, abcd, map[string]part{
		"a": {
			k.m(4, "1:3 5:3 4:2 6:6 5:2 | 2:4 3:4 5:8 | 6:3 8:3 6:2 10:4 8:4 | 9:8 7:4 4:4 | "+
				"5:3 8:3 10:2 12:6 10:2 | 11:4 10:4 8:4 6:4 | 10:3 8:3 6:2 8:4 10:4 | 9:12 -:4"),
			k.follow(run, 3, a),
			k.follow(pump, 2, a),
			join(times(7, drive), fill),
		},
		"b": {
			k.m(4, "8:8 11:8 | 9:8 11:4 9:4 | 10:8 7:8 | 8:4 10:4 13:8 | 11:6 10:2 8:8 | 12:6 10:2 8:8 | 9:4 11:4 13:4 11:4 | 12:8 9:8"),
			k.follow(run, 3, b),
			k.follow("R:3 R:3 O:2 R:3 R:3 F:2", 2, b),
			join("c+"+drive, times(6, "k:2 o:2 s:2 o:2 k:2 o:2 s:2 o:2"), fill),
		},
		"c": {
			k.m(4, "5:2 5:2 -:2 5:2 6:4 5:4 | 6:2 6:2 -:2 6:2 7:4 6:4 | 7:2 7:2 -:2 7:2 8:4 7:4 | 8:4 9:4 10:4 11:4"),
			k.follow(run, 3, "1 6 7 5"),
			k.follow("R:2 R:2 R:2 R:2 R:2 R:2 R:2 R:2", 2, "1 6 7 5"),
			"k:4 k:4 k:4 k:4 | k:4 k+s:4 k:4 k+s:4 | k:2 s:2 k:2 s:2 k:2 s:2 k:2 s:2 | " + fill,
		},
		"d": {
			k.m(5, "1:3 5:3 4:2 6:6 5:2 | 2:4 3:12 | 4:3 6:3 4:2 2:4 0:4 | 1:8 -:4 -3:4"),
			k.follow(run, 3, "1 1 7 1"),
			k.follow(pump, 2, "1 1 7 1"),
			join("c+"+drive, drive, drive, fill),
		},
	})
}

// region5 is the full band with toms. C minor.
func region5() track {
	k := key{0, minor}
	const (
		a = "1 7 6 5 1 3 4 5"
		b = "6 7 1 1 4 6 7 5"
	)
	gallop := "R:2 R:1 R:1 O:2 R:2 F:2 R:1 R:1 O:2 F:2"
	toms := "k:2 t:1 t:1 s:2 t:2 k:2 k:1 t:1 s:2 m:2"
	fill := "s:1 s:1 m:1 m:1 m:1 m:1 t:1 t:1 t:2 t:2 k:2 k:2"
	return band("region5", k, 146, organ, melody, abcd, map[string]part{
		"a": {
			k.m(4, "8:3 12:3 11:2 13:4 12:4 | 9:4 10:4 7:8 | 8:3 8:3 10:2 13:4 10:4 | 12:8 9:4 5:4 | "+
				"1:3 5:3 4:2 6:6 5:2 | 2:4 3:12 | 4:3 6:3 8:2 11:4 8:4 | 9:12 -:4"),
			k.follow("R+T+F:3 R+T+F:3 R+T+F:2 -:2 R+T+F:2 R+T+F:4", 3, a),
			k.follow(gallop, 2, a),
			join("c+"+toms, times(6, toms), fill),
		},
		"b": {
			k.m(4, "13:6 12:2 10:8 | 14:6 13:2 11:8 | 15:4 14:4 12:4 10:4 | 8:12 -:4 | 11:6 10:2 8:4 6:4 | 13:6 12:2 10:4 8:4 | 11:4 9:4 14:8 | 12:12 -:4"),
			k.follow("R:2 F:2 O:2 U:2 G:2 U:2 O:2 F:2", 3, b),
			k.follow("R:2 O:2 R:2 O:2 R:2 O:2 F:2 O:2", 2, b),
			join("c+k:2 h:2 s:2 h:2 k:2 k:2 s:2 h:2", times(6, "k:2 h:2 s:2 h:2 k:2 k:2 s:2 o:2"), fill),
		},
		"c": {
			k.m(4, "5:2 6:2 7:2 8:2 5:2 6:2 7:2 8:2 | 7:2 8:2 9:2 10:2 7:2 8:2 9:2 10:2 | 9:4 10:4 11:4 12:4 | 13:4 14:4 12:8"),
			k.follow("R+T+F:2 R+T+F:2 R+T+F:2 R+T+F:2 R+T+F:2 R+T+F:2 R+T+F:2 R+T+F:2", 3, "4 5 6 5"),
			k.follow("R:2 R:2 R:2 R:2 R:2 R:2 R:2 R:2", 2, "4 5 6 5"),
			"t:4 t:4 t:4 t:4 | t:2 t:2 m:4 t:2 t:2 m:4 | t:2 m:2 t:2 m:2 t:2 m:2 t:2 m:2 | " + fill,
		},
		"d": {
			k.m(5, "1:3 5:3 4:2 6:6 5:2 | 2:4 3:12 | 6:3 4:3 2:2 4:4 2:4 | 1:8 -:4 5:4"),
			k.follow("R+T+F:6 R+T+F:6 R+T+F:4", 3, "1 1 4 1"),
			k.follow(gallop, 2, "1 1 4 1"),
			join("c+"+toms, toms, "c+"+toms, fill),
		},
	})
}

// calm is the theme with plucked strings only, and so without drums. D major.
func calm() track {
	k := key{2, major}
	rest := "-:16 | -:16 | -:16 | -:16"
	low := instrument{timbre: pluck, volume: 0.35, decay: 0.9, release: 0.1, gate: 1}
	t := band("calm", k, 84, melody, strings8, []string{"a", "b", "c"}, map[string]part{
		"a": {
			k.m(4, "1:6 5:6 4:4 | 6:10 5:6 | 2:8 3:8 | -:4 5:4 3:4 2:4"),
			k.follow("R:2 F:2 O:2 U:2 O:2 F:2 O:2 F:2", 3, "1 4 5 1"),
			k.follow("R:8 F:8", 2, "1 4 5 1"),
			rest,
		},
		"b": {
			k.m(4, "8:6 7:2 6:8 | 4:6 5:2 6:4 8:4 | 7:4 5:4 2:4 5:4 | 3:12 -:4"),
			k.follow("R:2 T:2 F:2 O:2 U:2 O:2 F:2 T:2", 3, "6 4 5 1"),
			k.follow("R:8 F:8", 2, "6 4 5 1"),
			rest,
		},
		"c": {
			k.m(5, "1:3 5:3 4:2 6:6 5:2 | 2:4 3:12 | 4:4 3:4 2:4 0:4 | 1:8 -:4 -2:4"),
			k.follow("R+T+F:4 O:4 U:4 O:4", 3, "1 1 5 1"),
			k.follow("R:8 F:8", 2, "1 1 5 1"),
			rest,
		},
	})
	t.voices[bass] = low
	return t
}

// boss has a chromatic bass and the theme in pieces. E minor.
func boss() track {
	k := key{4, minor}
	const (
		a = "1 1 1 2 1 1 6 5"
		b = "4 4 1 1 6 7 5 5"
	)
	crawl := "R:2 R:2 N:2 R:2 L:2 R:2 N:2 L:2"
	hunt := "k:2 k:2 s:2 h:2 k:2 h:2 s:2 k:2"
	fill := "k+s:2 s:2 m:2 m:2 t:2 t:2 x:4"
	stab := "R+T+F:2 -:4 R+T+F:2 -:4 R+T+F:2 -:2"
	return band("boss", k, 152, organ, strings8, abcd, map[string]part{
		"a": {
			k.m(4, "1:3 5:3 4:2 -:8 | -:8 1:3 5:3 4:2 | -:16 | 6:4 5:4 -:8 | -:8 2:4 3:4 | -:16 | 6:3 5:3 2:2 3:8 | -:16"),
			k.follow(stab, 3, a),
			k.follow(crawl, 2, a),
			join(times(7, hunt), fill),
		},
		"b": {
			k.m(4, "11:2 11:2 -:2 11:2 13:4 12:4 | 11:8 8:8 | 8:2 8:2 -:2 8:2 12:4 11:4 | 8:8 5:8 | "+
				"13:6 12:2 10:8 | 14:6 13:2 11:8 | 12:2 11:2 9:2 11:2 12:2 11:2 9:2 11:2 | 12:12 -:4"),
			k.follow("R:1 O:1 F:1 O:1 R:1 O:1 F:1 O:1 R:1 O:1 F:1 O:1 R:1 O:1 F:1 O:1", 3, b),
			k.follow("R:3 R:3 N:2 R:3 R:3 L:2", 2, b),
			join("c+"+hunt, times(6, "k:2 h:2 s:2 k:2 k:2 k:2 s:2 o:2"), fill),
		},
		"c": {
			k.m(3, "1:4 -:4 5:4 -:4 | 4:4 -:4 6:4 -:4 | 5:4 2:4 3:4 5:4 | 8:2 9:2 10:2 11:2 12:8"),
			k.follow("R+T+F:8 R+T+F:8", 3, "1 2 1 5"),
			k.follow("R:1 R:1 N:1 N:1 R:1 R:1 L:1 L:1 R:1 R:1 N:1 N:1 R:1 R:1 L:1 L:1", 2, "1 2 1 5"),
			"t:4 t:4 t:4 t:4 | t:2 t:2 t:4 m:2 m:2 m:4 | k+s:4 k+s:4 k+s:4 k+s:4 | " + fill,
		},
		"d": {
			k.m(5, "1:2 5:2 4:2 -:2 6:2 5:2 -:4 | 2:2 3:6 -:8 | 1:3 5:3 4:2 6:6 5:2 | 2:4 3:12"),
			k.follow(stab, 3, "1 1 6 5"),
			k.follow(crawl, 2, "1 1 6 5"),
			join("c+"+hunt, hunt, hunt, fill),
		},
	})
}

// ending has the theme complete for the first time: it comes home to the tonic. D major.
func ending() track {
	k := key{2, major}
	const (
		a = "1 4 5 1 6 4 5 5"
		b = "4 5 3 6 4 5 1 5"
		c = "1 1 4 1 6 4 5 1"
	)
	march := "k:4 h:2 h:2 s:4 h:2 h:2"
	t := band("ending", k, 92, organ, strings8, []string{"a", "b", "c"}, map[string]part{
		"a": {
			k.m(4, "1:6 5:6 4:4 | 6:12 5:4 | 2:8 3:8 | -:16 | 6:6 8:6 6:4 | 4:8 6:8 | 5:6 4:2 3:4 2:4 | 5:16"),
			k.follow("R:2 F:2 O:2 U:2 O:2 F:2 O:2 F:2", 3, a),
			k.follow("R:8 F:8", 2, a),
			times(4, "w:16 | w:16"),
		},
		"b": {
			k.m(4, "11:6 10:2 8:8 | 12:6 11:2 9:8 | 10:6 9:2 7:8 | 10:4 11:4 13:8 | 11:4 10:4 8:4 11:4 | 12:4 11:4 9:4 12:4 | 10:8 8:8 | 9:12 -:4"),
			k.follow("R+T+F:6 R+T+F:6 R+T+F:4", 3, b),
			k.follow("R:4 R:4 F:4 O:4", 2, b),
			join(times(7, march), "t:2 t:2 m:2 m:2 t:2 t:2 x:4"),
		},
		"c": {
			k.m(5, "1:6 5:6 4:4 | 6:12 5:4 | 2:8 1:8 | -:4 3:4 5:4 8:4 | 6:6 5:2 4:8 | 4:6 3:2 2:8 | 5:4 4:4 2:4 0:4 | 1:16"),
			k.follow("R+T+F:8 R+T+F:8", 3, c),
			k.follow("R:4 F:4 O:4 F:4", 2, c),
			join("c+"+march, times(5, march), "k:4 s:4 k:4 s:4", "c+x:16"),
		},
	})
	t.isLoop, t.tail = false, 0.4
	return t
}

// jingle is a short track that is played once, from the theme. D Dorian.
func jingle(name string, bpm float64, lead, harmony, low, beat string) track {
	k := key{2, dorian}
	return track{
		name: name, key: k, bpm: bpm, tail: 0.35,
		voices: [3]instrument{melody, pad, bassman},
		echo:   2, echoGain: 0.25,
		parts: map[string]part{"a": {k.m(4, lead), k.m(3, harmony), k.m(2, low), beat}},
		order: []string{"a"},
	}
}

func startJingle() track {
	return jingle("start", 138, "1:2 5:2 4:2 6:2 5:2 2:2 3:4", "1+3+5:12 1+3+5:4", "1:6 5:6 1:4", "k:4 k:4 s:2 s:2 c+k:4")
}

func wonJingle() track {
	return jingle("won", 132, "1:3 5:3 4:2 6:4 5:4 | 2:2 3:2 5:2 8:10",
		"1+3+5:8 4+6+8:8 | 7+9+11:4 1+3+5:12", "1:8 4:8 | 7:4 1:12", "k:4 s:4 k:4 s:4 | s:2 s:2 c+k:12")
}

func lostJingle() track {
	return jingle("lost", 100, "1:2 5:2 4:2 6:4 5:2 2:4 3:8", "1+3+5:8 0+2+4:8 3+5+7:8", "1:8 0:8 3:8", "t:8 t:8 x:8")
}

func overJingle() track {
	return jingle("over", 112, "1:4 5:4 4:4 6:4 | 5:3 2:3 3:6 1:4",
		"1+3+5:8 4+6+8:8 | 7+9+11:8 1+3+5:8", "1:8 4:8 | 7:8 1:8", "x:16 | t:8 x:8")
}
