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
	saveVersion = 1
	saveRegions = 5
	// saveEndlessRegion is the first region after stage 12.
	saveEndlessRegion = 3
)

// warner takes the warnings of the save file. A *gp.Log is one.
type warner interface {
	Warnf(format string, args ...any)
}

// saveFile is what stays from one start of the program to the next.
type saveFile struct {
	Version     int  `json:"version"`
	HighScore   int  `json:"highScore"`
	BestRegion  int  `json:"bestRegion"`  // 1 to 5.
	BestEndless int  `json:"bestEndless"` // 0 before the first endless stage.
	Sound       bool `json:"sound"`

	path string // Empty if nothing is written.
	log  warner
}

func newSave(path string, log warner) *saveFile {
	return &saveFile{Version: saveVersion, BestRegion: 1, Sound: true, path: path, log: log}
}

// loadSave reads the save file. It never fails, so that a bad file can't keep the player from
// playing: a missing file is a new start, and a broken one is renamed to .bad.
func loadSave(path string, log warner) *saveFile {
	s := newSave(path, log)
	if path == "" {
		return s
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && info.IsDir() {
		return s // A folder is left alone. Writing fails later and says so.
	}
	read := newSave(path, log)
	if err = read.read(); err == nil {
		return read
	}
	log.Warnf("broken save file %s: %v", path, err)
	if err := os.Rename(path, path+".bad"); err != nil {
		log.Warnf("can't rename the broken save file: %v", err)
	}
	return s
}

func (s *saveFile) read() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	s.Version = 0
	if err := json.Unmarshal(data, s); err != nil {
		return err
	}
	if s.Version != saveVersion {
		return fmt.Errorf("version %d", s.Version)
	}
	if s.HighScore < 0 || s.BestEndless < 0 || s.BestRegion < 1 || s.BestRegion > saveRegions {
		return errors.New("values outside of their limits")
	}
	return nil
}

// neverWrite is for a game that was started with -stage.
func (s *saveFile) neverWrite() { s.path = "" }

// addScore keeps the score if it is the highest.
func (s *saveFile) addScore(score int) { s.HighScore = max(s.HighScore, score) }

// reachRegion keeps the region, 1 to 5, if it is the furthest.
func (s *saveFile) reachRegion(region int) {
	s.BestRegion = min(max(s.BestRegion, region), saveRegions)
}

// reachEndless keeps the endless stage if it is the furthest.
func (s *saveFile) reachEndless(stage int) { s.BestEndless = max(s.BestEndless, stage) }

// endlessOpen reports whether the title has the endless mode: stage 12 was won.
func (s *saveFile) endlessOpen() bool { return s.BestRegion >= saveEndlessRegion }

// write saves the file. An error is also logged, and the game can go on.
func (s *saveFile) write() error {
	if s.path == "" {
		return nil
	}
	err := s.replace()
	if err != nil {
		s.log.Warnf("can't write the save file: %v", err)
	}
	return err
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
