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

package ghostplay

import "testing"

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

func TestNewGameInfo(t *testing.T) {
	want := GameInfo{Name: "Ascii Bird", Version: "1.0.0", TermBg: Color{17, 17, 17}}
	if got := NewGameInfo("Ascii Bird"); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestGameInfoID(t *testing.T) {
	tests := []struct{ name, want string }{
		{"Ascii Bird", "ascii_bird"},
		{"Layout Example - [Q] to Exit", "layout_example__q_to_exit"},
		{"snake_2", "snake_2"},
		{"../a/b\\c", "abc"},
		{"Змейка 2", "змейка_2"},
		{"..", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := NewGameInfo(tt.name).id(); got != tt.want {
			t.Errorf("id of %q is %q, want %q", tt.name, got, tt.want)
		}
	}
}
