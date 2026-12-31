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
	"reflect"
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

func saveTestPath(t *testing.T) string { return filepath.Join(t.TempDir(), "bombergo.json") }

func saveTestRound(r *rules, stage int, l leg, lives, score int, p powers) *round {
	return &round{rules: r, stage: stage, leg: l, lives: lives, score: score, powers: p}
}

// saveTestSame checks that the file on disk has the same progress as s.
func saveTestSame(t *testing.T, s *saveFile) {
	t.Helper()
	got := openSave(s.path)
	if !reflect.DeepEqual(got.Classic, s.Classic) || !reflect.DeepEqual(got.Normal, s.Normal) {
		t.Errorf("read %+v and %+v, want %+v and %+v", got.Classic, got.Normal, s.Classic, s.Normal)
	}
}

func TestSaveDefaultPath(t *testing.T) {
	got, err := defaultSavePath()
	if err != nil {
		t.Skip(err)
	}
	if filepath.Base(filepath.Dir(got)) != "ghostplay" || filepath.Base(got) != "bombergo.json" {
		t.Errorf("got %s", got)
	}
}

func TestSaveMissing(t *testing.T) {
	s := openSave(saveTestPath(t))
	for _, r := range []*rules{classicRules, normalRules} {
		m := s.mode(r)
		if _, ok := m.round(r); ok || m.Best != 0 || m.reached() != 1 {
			t.Errorf("%s: not a new start: %+v", r.name, m)
		}
		got, ok := m.worldRound(r, 1)
		if want := newRound(r, 1, startPowers()); !ok || got != want {
			t.Errorf("%s: world 1 is %+v %v, want %+v", r.name, got, ok, want)
		}
		for _, w := range []int{0, 2, numWorlds + 1} {
			if _, ok := m.worldRound(r, w); ok {
				t.Errorf("%s: world %d can be chosen", r.name, w)
			}
		}
	}
	if _, err := os.Stat(s.path); !os.IsNotExist(err) {
		t.Error("opening wrote a file")
	}
}

func TestSaveWriteAndRead(t *testing.T) {
	s := openSave(filepath.Join(t.TempDir(), "new", "folder", "save.json"))
	p := powers{Bombs: 4, Flame: 3, Speed: true, Kick: true, Mystery: 100}
	s.start(saveTestRound(normalRules, 20, legBoss, 7, 12345, p))
	if s.err != nil {
		t.Fatal(s.err)
	}
	saveTestSame(t, s)
	got, ok := openSave(s.path).Normal.round(normalRules)
	if want := *saveTestRound(normalRules, 20, legBoss, 7, 12345, p); !ok || got != want {
		t.Errorf("continue with %+v %v, want %+v", got, ok, want)
	}
	if s.Normal.Best != 12345 || s.Normal.reached() != 2 || s.Classic.Game != nil || s.Classic.Best != 0 {
		t.Errorf("got %+v and %+v", s.Normal, s.Classic)
	}
	if files, _ := os.ReadDir(filepath.Dir(s.path)); len(files) != 1 {
		t.Errorf("%d files in the folder, want no temporary ones", len(files))
	}
}

func TestSaveBonusStage(t *testing.T) {
	s := openSave(saveTestPath(t))
	s.start(saveTestRound(classicRules, 5, legBonus, 3, 100, startPowers()))
	if _, err := os.Stat(s.path); !os.IsNotExist(err) || s.Classic.Game != nil || s.Classic.Best != 0 {
		t.Errorf("a bonus stage was saved: %+v", s.Classic)
	}
}

func TestSaveOverAndFinish(t *testing.T) {
	s := openSave(saveTestPath(t))
	p := powers{Bombs: 2, Flame: 2, Speed: true}
	s.over(saveTestRound(classicRules, 7, legStage, 0, 500, p))
	saveTestSame(t, s)
	got, ok := s.Classic.round(classicRules)
	if want := *saveTestRound(classicRules, 7, legStage, classicRules.lives, 0, p); !ok || got != want {
		t.Errorf("after game over: %+v %v, want %+v", got, ok, want)
	}
	s.over(saveTestRound(normalRules, 50, legBoss, 0, 40, p))
	if g := s.Normal.Game; !g.Boss || g.Lives != normalRules.lives {
		t.Errorf("after game over at a boss: %+v", g)
	}
	s.finish(saveTestRound(classicRules, 50, legEnding, 2, 300, p))
	saveTestSame(t, s)
	if s.Classic.Game != nil || s.Classic.Best != 500 {
		t.Errorf("after the ending: %+v, want no game and the best of before", s.Classic)
	}
}

func TestSaveWorlds(t *testing.T) {
	s := openSave(saveTestPath(t))
	m := &s.Classic
	full := powers{Bombs: 5, Flame: 4, WallPass: true}
	less := powers{Bombs: 5, Flame: 4}
	other := powers{Bombs: 6, Flame: 5, Detonator: true}
	steps := []struct {
		name  string
		stage int
		p     powers
		want  powers // Of world 2.
	}{
		{"reached", 11, full, full},
		{"another try after a death", 11, less, full},
		{"a later stage", 12, less, full},
		{"reached again", 11, other, other},
	}
	for _, st := range steps {
		s.start(saveTestRound(classicRules, st.stage, legStage, 3, 0, st.p))
		if got := *m.Worlds[1]; got != st.want {
			t.Errorf("%s: %+v, want %+v", st.name, got, st.want)
		}
	}
	s.start(saveTestRound(classicRules, 1, legStage, 3, 0, full))
	if got := *m.Worlds[0]; got != startPowers() {
		t.Errorf("world 1 starts with %+v", got)
	}
	if got, ok := m.worldRound(classicRules, 2); !ok || got != newRound(classicRules, 11, other) {
		t.Errorf("world 2: %+v %v", got, ok)
	}
	if m.reached() != 2 {
		t.Errorf("reached %d, want 2", m.reached())
	}
	saveTestSame(t, s)
}

func TestSaveBroken(t *testing.T) {
	const ok = `{"bombs":1,"flame":1}`
	normalGame := func(g string) string { return `{"version":1,"normal":{"game":{` + g + `}}}` }
	classicGame := func(g string) string { return `{"version":1,"classic":{"game":{` + g + `}}}` }
	normalPowers := func(p string) string { return normalGame(`"stage":1,"lives":1,"powers":{` + p + `}`) }
	tests := map[string]string{
		"empty":            "",
		"not JSON":         "bombergo",
		"cut off":          `{"version":1,`,
		"null":             "null",
		"no version":       `{}`,
		"other version":    `{"version":2}`,
		"wrong type":       `{"version":1,"normal":{"best":"a"}}`,
		"negative best":    `{"version":1,"normal":{"best":-1}}`,
		"best too high":    `{"version":1,"classic":{"best":1000000000}}`,
		"stage 0":          normalGame(`"stage":0,"lives":1,"powers":` + ok),
		"stage 51":         normalGame(`"stage":51,"lives":1,"powers":` + ok),
		"lives 0":          normalGame(`"stage":1,"lives":0,"powers":` + ok),
		"lives 100":        normalGame(`"stage":1,"lives":100,"powers":` + ok),
		"negative score":   normalGame(`"stage":1,"lives":1,"score":-1,"powers":` + ok),
		"score too high":   normalGame(`"stage":1,"lives":1,"score":1000000000,"powers":` + ok),
		"no powers":        normalGame(`"stage":1,"lives":1`),
		"boss at stage 11": normalGame(`"stage":11,"boss":true,"lives":1,"powers":` + ok),
		"Classic boss":     classicGame(`"stage":10,"boss":true,"lives":1,"powers":` + ok),
		"Classic kick":     classicGame(`"stage":10,"lives":1,"powers":{"bombs":1,"flame":1,"kick":true}`),
		"Classic throw":    `{"version":1,"classic":{"worlds":[null,{"bombs":1,"flame":1,"throw":true}]}}`,
		"bombs 0":          normalPowers(`"bombs":0,"flame":1`),
		"bombs 11":         normalPowers(`"bombs":11,"flame":1`),
		"flame 0":          normalPowers(`"bombs":1,"flame":0`),
		"flame 6":          normalPowers(`"bombs":1,"flame":6`),
		"mystery -1":       normalPowers(`"bombs":1,"flame":1,"mystery":-1`),
		"mystery 2041":     normalPowers(`"bombs":1,"flame":1,"mystery":2041`),
		"world powers":     `{"version":1,"normal":{"worlds":[{"bombs":99,"flame":1}]}}`,
	}
	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := saveTestPath(t)
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if got, want := openSave(path), newSave(path); !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want a new one", got)
			}
			if bad, err := os.ReadFile(path + ".bad"); err != nil || string(bad) != content {
				t.Errorf("the broken file wasn't kept: %q, %v", bad, err)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Error("the broken file is still there")
			}
		})
	}
}

func TestSaveLimits(t *testing.T) {
	s := openSave(saveTestPath(t))
	top := powers{Bombs: maxBombs, Flame: maxFlame, Kick: true, Throw: true, Mystery: mysteryTicks}
	s.start(saveTestRound(normalRules, numStages, legBoss, maxLives, maxScore, top))
	saveTestSame(t, s)
}

func TestSaveNoPath(t *testing.T) {
	t.Chdir(t.TempDir())
	s := openSave("")
	s.start(saveTestRound(normalRules, 1, legStage, 5, 10, startPowers()))
	s.over(saveTestRound(normalRules, 1, legStage, 0, 10, startPowers()))
	if files, _ := os.ReadDir("."); s.err != nil || len(files) != 0 || s.Normal.Best != 10 {
		t.Errorf("err %v, %d files, %+v", s.err, len(files), s.Normal)
	}
}

func TestSaveWriteFails(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the folder stays writable")
	}
	dir := t.TempDir()
	s := openSave(filepath.Join(dir, "bombergo.json"))
	chmod := func(mode os.FileMode) {
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
	}
	chmod(0o500)
	defer chmod(0o700)
	r := saveTestRound(classicRules, 3, legStage, 3, 10, startPowers())
	s.start(r)
	if s.err == nil || s.Classic.Game == nil {
		t.Fatalf("err %v, game %v: want an error and the game in memory", s.err, s.Classic.Game)
	}
	chmod(0o700)
	s.start(r)
	if s.err != nil {
		t.Errorf("the error stays after a good write: %v", s.err)
	}
}

func TestSaveFolderAsFile(t *testing.T) {
	dir := t.TempDir()
	s := openSave(dir)
	s.finish(saveTestRound(classicRules, 50, legEnding, 1, 1, startPowers()))
	if info, err := os.Stat(dir); err != nil || !info.IsDir() || s.err == nil {
		t.Errorf("the folder must stay, and writing must fail: %v, %v", err, s.err)
	}
}
