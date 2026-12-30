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
	"os"
	"path/filepath"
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

func TestChooseLevels(t *testing.T) {
	dir := t.TempDir()
	write := func(folder, name string, rows []string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, folder), 0o755); err != nil {
			t.Fatal(err)
		}
		text := strings.Join(rows, "\n")
		if err := os.WriteFile(filepath.Join(dir, folder, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bad := validMap()
	bad[3] = "#x" + bad[3][2:]
	write("good", "b.map", validMap())
	write("good", "a.map", validMap())
	write("good", "notes.txt", bad)
	write("bad", "c.map", bad)
	write("none", "notes.txt", bad)

	for _, tt := range []struct {
		folder string
		first  int
		want   string // Part of the error, or the names of the maps.
	}{
		{"good", 1, "a.map b.map"},
		{"good", 2, "a.map b.map"},
		{"good", 0, "-level must be from 1 to 2"},
		{"good", 3, "-level must be from 1 to 2"},
		{"bad", 1, "c.map:4:2: unknown character 'x'"},
		{"none", 1, "no .map files"},
		{"missing", 1, "no such file"},
	} {
		folder := filepath.Join(dir, tt.folder)
		levels, err := chooseLevels(folder, tt.first)
		var got string
		if err != nil {
			got = err.Error()
			if !strings.HasPrefix(got, "-level") {
				t.Errorf("%s: the error doesn't start with the flag: %q", tt.folder, got)
			}
		} else {
			var names []string
			for _, l := range levels {
				names = append(names, l.name)
			}
			got = strings.Join(names, " ")
		}
		if !strings.Contains(got, tt.want) {
			t.Errorf("chooseLevels(%s, %d) = %q, want %q", tt.folder, tt.first, got, tt.want)
		}
	}

	levels, err := chooseLevels("", 20)
	if err != nil || len(levels) != 20 {
		t.Errorf("%d levels, %v; want the 20 maps of the game", len(levels), err)
	}
}
