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
	"os"
	"path/filepath"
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

const (
	exampleFile = "replays_example.bd"
	expert1File = "Boulder_Dash-The_Expert_Levels.bd"
	expert2File = "Boulder_Dash_2-The_Expert_Levels.bd"
)

func loadTestCaves(t testing.TB, file string) *caveSet {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", file))
	if err != nil {
		t.Fatal(err)
	}
	set, err := parseCaves(file, string(data))
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// letters returns names such as "A" and "i1" for the caves, in order.
func letters(set *caveSet) []string {
	var names []string
	caves, intermissions := 0, 0
	for _, c := range set.caves {
		if c.isIntermission {
			intermissions++
			names = append(names, fmt.Sprintf("i%d", intermissions))
		} else {
			names = append(names, string(rune('A'+caves)))
			caves++
		}
	}
	return names
}

func TestChecksums(t *testing.T) {
	for _, f := range []struct {
		file string
		want int
	}{{exampleFile, 12}, {expert1File, 94}, {expert2File, 97}} {
		n := 0
		set := loadTestCaves(t, f.file)
		names := letters(set)
		for i, c := range set.caves {
			for _, r := range c.replays {
				if !r.hasChecksum {
					continue
				}
				m, _ := c.build(r.level)
				if got := m.checksum(); got != r.checksum {
					t.Errorf("%s: %s%d: checksum = %d, want %d", f.file, names[i], r.level+1, got, r.checksum)
					continue
				}
				n++
			}
		}
		if n != f.want {
			t.Errorf("%s: %d right checksums, want %d", f.file, n, f.want)
		}
	}
}
