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

func TestProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), progressName)
	p := loadProgress(path)
	if p.HighScore != 0 {
		t.Fatalf("high score %d without a file", p.HighScore)
	}
	p.HighScore, p.BestRound, p.Relics[3] = 1234, 5, true
	p.save()
	if got := loadProgress(path); *got != *p {
		t.Errorf("read %+v, want %+v", got, p)
	}
	if err := os.WriteFile(path, []byte(`{"highScore":7,`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadProgress(path); got.HighScore != 0 || got.path != path {
		t.Errorf("a broken file gives %+v", got)
	}
}
