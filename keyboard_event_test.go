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

func TestKeyboardEventIsRepeated(t *testing.T) {
	tests := []struct {
		same        bool
		frame, last int64
		want        bool
	}{
		{true, 11, 10, true},
		{true, 12, 10, false},
		{false, 11, 10, false},
		{false, 1, 0, false}, // The first event.
	}
	for _, tt := range tests {
		e := KeyboardEvent{Key: KeyLoA, SameAsLast: tt.same, Frame: tt.frame, LastFrame: tt.last}
		if e.IsRepeated() != tt.want {
			t.Errorf("IsRepeated() = %t for %+v", !tt.want, tt)
		}
	}
}
