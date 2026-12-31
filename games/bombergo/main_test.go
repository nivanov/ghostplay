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
	"testing"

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

func TestChooseStart(t *testing.T) {
	for _, tt := range []struct {
		mode  string
		stage int
		rules *rules // Nil for an error.
	}{
		{"", 0, normalRules},
		{"normal", 0, normalRules},
		{"classic", 0, classicRules},
		{"Classic", 12, classicRules},
		{"NORMAL", 1, normalRules},
		{"", numStages, normalRules},
		{"", -1, nil},
		{"", numStages + 1, nil},
		{"classic", 51, nil},
		{"hard", 0, nil},
		{"hard", 3, nil},
		{" classic", 0, nil},
	} {
		got, err := chooseStart(tt.mode, tt.stage)
		switch {
		case tt.rules == nil:
			if err == nil {
				t.Errorf("%q, %d: no error, got %+v", tt.mode, tt.stage, got)
			}
		case err != nil:
			t.Errorf("%q, %d: %v", tt.mode, tt.stage, err)
		case got != (start{tt.rules, tt.stage}):
			t.Errorf("%q, %d: %s, stage %d", tt.mode, tt.stage, got.rules.name, got.stage)
		}
	}
}

func TestQuitKeys(t *testing.T) {
	for _, tt := range []struct {
		key  gp.KeyboardKey
		quit bool
	}{{gp.KeyLoQ, true}, {gp.KeyUpQ, true}, {gp.KeyCtrlC, true}, {gp.KeyEsc, false}, {gp.KeyEnter, false}} {
		c := &testContext{key: tt.key}
		newQuitSprite().Update(c)
		if c.hasExited != tt.quit {
			t.Errorf("key %v: quit %v", tt.key, c.hasExited)
		}
	}
}
