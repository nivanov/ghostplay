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

import (
	"slices"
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

func TestKeyboardSprite(t *testing.T) {
	var got []KeyboardKey
	s := NewKeyboardSprite(func(_ SceneObjectContext, key KeyboardKey) { got = append(got, key) }, "kbd")
	s.Update(&testContext{key: KeyLoA, hasKey: true})
	s.Update(&testContext{})
	s.Update(&testContext{key: KeyEnter, hasKey: true})
	if !slices.Equal(got, []KeyboardKey{KeyLoA, KeyEnter}) {
		t.Errorf("got %v", got)
	}
	if s.IsVisible() || !s.HasAnyTag("kbd") {
		t.Errorf("IsVisible = %t, Tags = %q", s.IsVisible(), s.Tags())
	}
}

func TestKeySprite(t *testing.T) {
	s := NewKeySprite(SceneObjectContext.ExitGame, KeyLoQ, KeyUpQ)
	tests := []struct {
		key    KeyboardKey
		hasKey bool
		want   bool
	}{
		{KeyLoQ, true, true},
		{KeyUpQ, true, true},
		{KeyLoA, true, false},
		{KeyLoQ, false, false},
	}
	for _, tt := range tests {
		ctx := &testContext{key: tt.key, hasKey: tt.hasKey}
		s.Update(ctx)
		if ctx.exited != tt.want {
			t.Errorf("key %v, pressed = %t: exited = %t, want %t", tt.key, tt.hasKey, ctx.exited, tt.want)
		}
	}
}
