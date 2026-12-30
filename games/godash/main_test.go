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

func TestChooseStart(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	good := write("good.bd", "[BDCFF]\n[cave]\nName=Mine\nIntermission=true\n[objects]\nPoint=1 1 INBOX\nPoint=2 2 OUTBOX\n[/objects]\n[/cave]\n"+
		"[cave]\n[objects]\nPoint=1 1 INBOX\nPoint=2 2 OUTBOX\n[/objects]\n[/cave]\n[/BDCFF]\n")
	short := write("short.bd", "[cave]\nIntermission=true\n[objects]\nPoint=1 1 INBOX\nPoint=2 2 OUTBOX\n[/objects]\n[/cave]\n")
	bad := write("bad.bd", "[BDCFF]\n[cave]\n[objects]\nPoint=1 1 BOMB\n[/objects]\n[/cave]\n[/BDCFF]\n")

	for _, tt := range []struct {
		file, cave string
		level      int
		sets       int
		label      string
	}{
		{"", "A", 1, 2, "A"},
		{"", "p", 5, 2, "P"},
		{"", "", 1, 2, "A"},
		{good, "A", 2, 1, "A"},
		{short, "", 1, 1, "i1"},
		{short, "i1", 1, 1, "i1"},
		{filepath.Join("testdata", expert1File), "C", 1, 1, "C"},
	} {
		c, err := chooseStart(tt.file, tt.cave, tt.level)
		if err != nil {
			t.Errorf("%+v: %v", tt, err)
			continue
		}
		if label := c.caveSet().label(c.caveIndex()); len(c.sets) != tt.sets || label != tt.label || c.level != tt.level-1 {
			t.Errorf("%+v: %d sets, cave %s, level %d", tt, len(c.sets), label, c.level)
		}
	}

	for _, tt := range []struct {
		file, cave string
		level      int
		want       string
	}{
		{"", "A", 0, "-level must be from 1 to 5"},
		{"", "A", 6, "-level must be from 1 to 5"},
		{"", "Q", 1, `-cave: no cave "Q"`},
		{good, "B", 1, `-cave: no cave "B"`},
		{bad, "A", 1, "-caves: bad.bd:4: "},
		{filepath.Join(dir, "missing.bd"), "A", 1, "no such file"},
	} {
		if _, err := chooseStart(tt.file, tt.cave, tt.level); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%+v: error = %v", tt, err)
		}
	}
}
