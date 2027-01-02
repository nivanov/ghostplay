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

type saveTestLog struct{ warnings []string }

func (l *saveTestLog) Warnf(format string, args ...any) {
	l.warnings = append(l.warnings, fmt.Sprintf(format, args...))
}

// saveValues returns what is in the file, without the path and the log.
func saveValues(s *saveFile) saveFile {
	v := *s
	v.path, v.log = "", nil
	return v
}

func TestSaveRoundTrip(t *testing.T) {
	log := &saveTestLog{}
	path := filepath.Join(t.TempDir(), "new", "squallgo.json")
	s := loadSave(path, log)
	if *s != *newSave(path, log) || !s.Sound || s.endlessOpen() {
		t.Fatalf("missing file: %+v", s)
	}
	s.addScore(500)
	s.addScore(200)
	s.reachRegion(3)
	s.reachRegion(2)
	s.reachEndless(7)
	s.Sound = false
	if err := s.write(); err != nil {
		t.Fatal(err)
	}
	got := loadSave(path, log)
	want := saveFile{Version: 1, HighScore: 500, BestRegion: 3, BestEndless: 7}
	if saveValues(got) != want || !got.endlessOpen() || len(log.warnings) != 0 {
		t.Errorf("read %+v, warnings %v", got, log.warnings)
	}
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 1 {
		t.Errorf("%d files", len(files))
	}
}

func TestSaveBroken(t *testing.T) {
	for name, data := range map[string]string{
		"not JSON":        "{",
		"empty":           "",
		"no version":      `{"highScore": 5, "bestRegion": 1}`,
		"another version": `{"version": 2, "bestRegion": 1}`,
		"region":          `{"version": 1, "bestRegion": 6}`,
		"score":           `{"version": 1, "bestRegion": 1, "highScore": -1}`,
	} {
		log := &saveTestLog{}
		path := filepath.Join(t.TempDir(), "squallgo.json")
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		s := loadSave(path, log)
		if *s != *newSave(path, log) || len(log.warnings) != 1 {
			t.Errorf("%s: %+v, warnings %v", name, s, log.warnings)
		}
		if bad, err := os.ReadFile(path + ".bad"); err != nil || string(bad) != data {
			t.Errorf("%s: the .bad file: %q, %v", name, bad, err)
		}
	}
}

func TestSaveNoRightToWrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	if f, err := os.CreateTemp(dir, "probe"); err == nil {
		f.Close()
		t.Skip("this user can write into every folder")
	}
	log := &saveTestLog{}
	s := loadSave(filepath.Join(dir, "squallgo.json"), log)
	if err := s.write(); err == nil || len(log.warnings) != 1 {
		t.Errorf("error %v, warnings %v", err, log.warnings)
	}
}

func TestSaveNeverWrite(t *testing.T) {
	dir := t.TempDir()
	s := loadSave(filepath.Join(dir, "squallgo.json"), &saveTestLog{})
	s.neverWrite()
	s.addScore(9)
	if err := s.write(); err != nil {
		t.Fatal(err)
	}
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Errorf("%d files were written", len(files))
	}
}
