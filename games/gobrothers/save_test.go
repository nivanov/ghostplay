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
	"runtime"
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

func TestSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", saveName)
	s := openSave(path)
	if s.saveData != newSaveData() {
		t.Fatalf("a missing file is not a new start: %+v", s.saveData)
	}
	s.score(1234)
	s.score(1000)
	s.reach(1, 5)
	s.reach(1, 2)
	s.reach(2, 3)
	s.Won, s.Sound = true, false
	s.write()
	if s.err != nil {
		t.Fatal(s.err)
	}
	want := saveData{Version: saveVersion, HighScore: 1234, Worlds: [2]int{5, 3}, Won: true}
	if got := openSave(path); got.saveData != want {
		t.Errorf("read %+v, want %+v", got.saveData, want)
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Errorf("temporary files are left: %v", entries)
	}
}

func TestBrokenSave(t *testing.T) {
	for name, text := range map[string]string{
		"garbage":         "{oops",
		"another version": `{"version": 2, "worlds": [1, 1]}`,
		"bad world":       `{"version": 1, "worlds": [9, 1]}`,
		"bad score":       `{"version": 1, "worlds": [1, 1], "highScore": -1}`,
	} {
		path := filepath.Join(t.TempDir(), saveName)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if s := openSave(path); s.saveData != newSaveData() {
			t.Errorf("%s: not a new start: %+v", name, s.saveData)
		}
		if data, err := os.ReadFile(path + ".bad"); err != nil || string(data) != text {
			t.Errorf("%s: not renamed to .bad: %v", name, err)
		}
	}
}

func TestSaveWithoutWriteRight(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("folders can't be locked here")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o700)
	s := openSave(filepath.Join(dir, saveName))
	s.score(10)
	s.write()
	if s.err == nil {
		t.Error("no error")
	}
}

func TestReadOnlySave(t *testing.T) {
	path := filepath.Join(t.TempDir(), saveName)
	s := openSave(path)
	s.readOnly = true
	s.score(10)
	s.write()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("a read only save was written")
	}
}
