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
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	gp "github.com/nivanov/ghostplay"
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

const saveVersion = 1

// saveFile is what stays from one start of the program to the next.
type saveFile struct {
	Version int      `json:"version"`
	Classic modeSave `json:"classic"`
	Normal  modeSave `json:"normal"`

	path string // Empty if nothing is written.
	err  error  // Of the last write.
}

// modeSave is the progress in one mode.
type modeSave struct {
	Best int       `json:"best"`
	Game *gameSave `json:"game,omitempty"` // Nil if there is nothing to continue.
	// Worlds has the power-ups with which each world was reached, or nil if it wasn't.
	Worlds [numWorlds]*powers `json:"worlds"`
}

// gameSave is a game at the start of a stage or a boss fight.
type gameSave struct {
	Stage  int    `json:"stage"`
	Boss   bool   `json:"boss"`
	Lives  int    `json:"lives"`
	Score  int    `json:"score"`
	Powers powers `json:"powers"`
}

func defaultSavePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ghostplay", "bombergo.json"), nil
}

func saveLog() *gp.Log { return gp.RootLog().Sub("bombergo") }

func newSave(path string) *saveFile {
	s := &saveFile{Version: saveVersion, path: path}
	s.Classic.openWorld1()
	s.Normal.openWorld1()
	return s
}

// openWorld1 makes the first world always available, with nothing but the start power-ups.
func (m *modeSave) openWorld1() {
	p := startPowers()
	m.Worlds[0] = &p
}

// openSave reads the save file. It never fails, so that a bad file can't keep the player from playing: a
// missing file is a new start, and a broken one is put aside.
func openSave(path string) *saveFile {
	s := newSave(path)
	if path == "" {
		return s
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && info.IsDir() {
		return s // A folder is left alone. Writing fails later and says so.
	}
	read, err := readSave(path)
	if err == nil {
		read.path = path
		read.Classic.openWorld1()
		read.Normal.openWorld1()
		return read
	}
	saveLog().Warnf("broken save file %s: %v", path, err)
	if err := os.Rename(path, path+".bad"); err != nil {
		saveLog().Errorf("can't rename the broken save file: %v", err)
	}
	return s
}

func readSave(path string) (*saveFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := &saveFile{}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	if s.Version != saveVersion {
		return nil, fmt.Errorf("version %d", s.Version)
	}
	if !s.Classic.isValid(classicRules) || !s.Normal.isValid(normalRules) {
		return nil, errors.New("values outside of their limits")
	}
	return s, nil
}

func within(v, lo, hi int) bool { return v >= lo && v <= hi }

func (m *modeSave) isValid(r *rules) bool {
	valid := func(p powers) bool {
		return within(p.Bombs, 1, maxBombs) && within(p.Flame, 1, maxFlame) &&
			within(p.Mystery, 0, mysteryTicks) && !(r.isClassic && (p.Kick || p.Throw))
	}
	for _, p := range m.Worlds {
		if p != nil && !valid(*p) {
			return false
		}
	}
	g := m.Game
	return within(m.Best, 0, maxScore) && (g == nil ||
		within(g.Stage, 1, numStages) && within(g.Lives, 1, maxLives) && within(g.Score, 0, maxScore) &&
			valid(g.Powers) && (!g.Boss || !r.isClassic && g.Stage%10 == 0))
}

func (s *saveFile) mode(r *rules) *modeSave {
	if r.isClassic {
		return &s.Classic
	}
	return &s.Normal
}

// start is called at the start of each stage and boss fight. A bonus stage is not saved.
func (s *saveFile) start(r *round) {
	if r.leg != legStage && r.leg != legBoss {
		return
	}
	m := s.mode(r.rules)
	// Another try of the same stage doesn't count as reaching the world again: in the Classic mode it
	// would replace the power-ups with those that are left after a death.
	w := worldOf(r.stage) - 1
	arrives := r.leg == legStage && (r.stage-1)%10 == 0 && (m.Game == nil || m.Game.Stage != r.stage)
	if w > 0 && (arrives || m.Worlds[w] == nil) {
		p := r.powers
		m.Worlds[w] = &p
	}
	m.Best = max(m.Best, r.score)
	m.Game = &gameSave{r.stage, r.leg == legBoss, r.lives, r.score, r.powers}
	s.write()
}

// over keeps the stage of a game that is over, so that the player can continue there with new lives.
func (s *saveFile) over(r *round) {
	m := s.mode(r.rules)
	m.Best = max(m.Best, r.score)
	m.Game = &gameSave{r.stage, r.leg == legBoss, r.rules.lives, 0, r.powers}
	s.write()
}

// finish is called after the ending. There is nothing left to continue.
func (s *saveFile) finish(r *round) {
	m := s.mode(r.rules)
	m.Best = max(m.Best, r.score)
	m.Game = nil
	s.write()
}

// round returns the game to continue, if there is one.
func (m *modeSave) round(r *rules) (round, bool) {
	g := m.Game
	if g == nil {
		return round{}, false
	}
	next := newRound(r, g.Stage, g.Powers)
	if g.Boss {
		next.leg = legBoss
	}
	next.lives, next.score = g.Lives, g.Score
	return next, true
}

// worldRound returns a new game at the first stage of a world, if the player has reached it.
func (m *modeSave) worldRound(r *rules, world int) (round, bool) {
	if !within(world, 1, numWorlds) || m.Worlds[world-1] == nil {
		return round{}, false
	}
	return newRound(r, (world-1)*10+1, *m.Worlds[world-1]), true
}

// reached returns the highest world that was reached.
func (m *modeSave) reached() int {
	for w := numWorlds; w > 1; w-- {
		if m.Worlds[w-1] != nil {
			return w
		}
	}
	return 1
}

// write saves the file. A failure doesn't stop the game: it is logged and kept in s.err.
func (s *saveFile) write() {
	if s.path == "" {
		return
	}
	if s.err = s.replace(); s.err != nil {
		saveLog().Errorf("can't write the save file: %v", s.err)
	}
}

// replace writes a temporary file and renames it, so that a crash can't leave half a save file.
func (s *saveFile) replace() (err error) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, filepath.Base(s.path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(f.Name())
		}
	}()
	_, err = f.Write(data)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), s.path)
}
