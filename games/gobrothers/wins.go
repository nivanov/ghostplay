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

//go:embed testdata/wins
var winFiles embed.FS

// win is a recorded win of a level: a seed and the actions of each tick. It is
// played with a small player at the start of a game.
//
// The file has the lines "level: 1-1", "seed: 1" and "quest: 1", then one line
// "<ticks> <keys>" for each stretch of ticks with the same keys. The keys are
// '<', '>', 'j' (jump), 'r' (run), 'd' (duck), 'c' (climb), or '-' for none.
type win struct {
	level   string
	seed    uint64
	quest   int
	actions []action
}

// winName is the path of the recorded win of a level.
func winName(level string, quest int) string {
	if quest == 2 {
		return "testdata/wins/" + level + ".q2.txt"
	}
	return "testdata/wins/" + level + ".txt"
}

// loadWin returns the embedded win of a level.
func loadWin(level string, quest int) (win, error) {
	data, err := winFiles.ReadFile(winName(level, quest))
	if err != nil {
		return win{}, err
	}
	return parseWin(string(data))
}

func parseWin(data string) (win, error) {
	var v win
	for i, line := range strings.Split(strings.TrimRight(data, "\n"), "\n") {
		key, value, ok := strings.Cut(line, " ")
		var err error
		switch {
		case !ok:
			err = fmt.Errorf("no value")
		case key == "level:":
			v.level = value
		case key == "seed:":
			v.seed, err = strconv.ParseUint(value, 10, 64)
		case key == "quest:":
			v.quest, err = strconv.Atoi(value)
		default:
			var n int
			n, err = strconv.Atoi(key)
			var in action
			for _, k := range value {
				switch k {
				case '<':
					in.dir = -1
				case '>':
					in.dir = 1
				case 'j':
					in.jump = true
				case 'r':
					in.run = true
				case 'd':
					in.duck = true
				case 'c':
					in.climb = true
				case '-':
				default:
					err = fmt.Errorf("unknown key %q", k)
				}
			}
			for range n {
				v.actions = append(v.actions, in)
			}
		}
		if err != nil {
			return win{}, fmt.Errorf("win line %d: %w", i+1, err)
		}
	}
	return v, nil
}

// String returns the text of the file.
func (v win) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "level: %s\nseed: %d\nquest: %d\n", v.level, v.seed, v.quest)
	for i := 0; i < len(v.actions); {
		in := v.actions[i]
		n := i
		for i < len(v.actions) && v.actions[i] == in {
			i++
		}
		keys := ""
		switch in.dir {
		case -1:
			keys = "<"
		case 1:
			keys = ">"
		}
		for _, k := range []struct {
			down bool
			key  string
		}{{in.jump, "j"}, {in.run, "r"}, {in.duck, "d"}, {in.climb, "c"}} {
			if k.down {
				keys += k.key
			}
		}
		if keys == "" {
			keys = "-"
		}
		fmt.Fprintf(&b, "%d %s\n", i-n, keys)
	}
	return b.String()
}
