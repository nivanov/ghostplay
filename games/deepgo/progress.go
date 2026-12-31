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
	"io/fs"
	"os"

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

const progressName = "progress.json" // In the folder of the game, see [gp.Engine.HomeFile].

// progress is what stays from one start of the program to the next.
type progress struct {
	HighScore int             `json:"highScore"`
	BestRound int             `json:"bestRound"` // The highest made round that was won, or 0.
	Relics    [numRounds]bool `json:"relics"`

	path string // Empty if nothing is written.
}

func progressLog() *gp.Log { return gp.RootLog().Sub("deepgo") }

// loadProgress reads the file. It never fails, so that a bad file can't keep the player from playing: a
// missing or broken one gives empty values.
func loadProgress(path string) *progress {
	p := &progress{path: path}
	if path == "" {
		return p
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		progressLog().Warnf("no progress file yet: %s", path)
		return p
	}
	var read progress
	if err == nil {
		err = json.Unmarshal(data, &read)
	}
	if err != nil {
		progressLog().Warnf("broken progress file %s: %v", path, err)
		return p
	}
	read.path = path
	return &read
}

// save writes the file. An error is only logged.
func (p *progress) save() {
	if p.path == "" {
		return
	}
	data, err := json.Marshal(p)
	if err == nil {
		err = os.WriteFile(p.path, data, 0o644)
	}
	if err != nil {
		progressLog().Warnf("can't write the progress file: %v", err)
	}
}
