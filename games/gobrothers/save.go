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

const saveName = "gobrothers.json"

const saveVersion = 1

// saveData is what stays from one start of the program to the next.
type saveData struct {
	Version   int    `json:"version"`
	HighScore int    `json:"highScore"`
	Worlds    [2]int `json:"worlds"` // Highest world reached in each quest, 1 to 8.
	Won       bool   `json:"won"`
	Sound     bool   `json:"sound"`
}

// saveFile is the save data and where it is written.
type saveFile struct {
	saveData
	path     string // Empty if there is none.
	readOnly bool   // A game that was started with -level is never saved.
	err      error  // Of the last write.
}

func newSaveData() saveData {
	return saveData{Version: saveVersion, Worlds: [2]int{1, 1}, Sound: true}
}

func saveLog() *gp.Log { return gp.RootLog().Sub("gobrothers") }

// openSave reads the save file. It never fails, so that a bad file can't keep
// the player from playing: a missing file is a new start, and a broken one is
// renamed to .bad.
func openSave(path string) *saveFile {
	s := &saveFile{saveData: newSaveData(), path: path}
	if path == "" {
		return s
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && info.IsDir() {
		return s // A folder is left alone. Writing fails later and says so.
	}
	data, err := readSave(path)
	if err == nil {
		s.saveData = data
		return s
	}
	saveLog().Warnf("broken save file %s: %v", path, err)
	if err := os.Rename(path, path+".bad"); err != nil {
		saveLog().Errorf("can't rename the broken save file: %v", err)
	}
	return s
}

func readSave(path string) (saveData, error) {
	var d saveData
	data, err := os.ReadFile(path)
	if err != nil {
		return d, err
	}
	if err := json.Unmarshal(data, &d); err != nil {
		return d, err
	}
	if d.Version != saveVersion {
		return d, fmt.Errorf("version %d", d.Version)
	}
	for _, w := range d.Worlds {
		if w < 1 || w > numWorlds {
			return d, fmt.Errorf("world %d", w)
		}
	}
	if d.HighScore < 0 || d.HighScore > maxPoints {
		return d, fmt.Errorf("high score %d", d.HighScore)
	}
	return d, nil
}

// score keeps the high score.
func (s *saveFile) score(points int) { s.HighScore = max(s.HighScore, min(points, maxPoints)) }

// reach notes that a world was reached in a quest.
func (s *saveFile) reach(quest, world int) {
	q := &s.Worlds[quest-1]
	*q = max(*q, min(world, numWorlds))
}

// write saves the file. A failure doesn't stop the game: it is logged and kept
// in s.err.
func (s *saveFile) write() {
	if s.path == "" || s.readOnly {
		return
	}
	if s.err = s.replace(); s.err != nil {
		saveLog().Errorf("can't write the save file: %v", s.err)
	}
}

// replace writes a temporary file and renames it, so that a crash can't leave
// half a save file.
func (s *saveFile) replace() (err error) {
	data, err := json.MarshalIndent(s.saveData, "", "  ")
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
