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
	"time"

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

// testContext is a context for a dancer without an engine.
type testContext struct {
	gp.SceneObjectContext
	key gp.KeyboardKey // KeyUnknown if no key is pressed.
}

func (c *testContext) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: c.key}, c.key != gp.KeyUnknown
}

func (c *testContext) FrameStart() time.Time { return time.Time{} }

func TestDancerToggles(t *testing.T) {
	frames := []*gp.Image{gp.ImageFromLines([]string{"o"}, func(ch rune, _, _ int) gp.Pixel {
		return gp.NewPixel(ch, gp.ColorWhite)
	})}
	d := newDancer("1", frames, gp.ColorRed, gp.Key1)
	for _, tt := range []struct {
		key  gp.KeyboardKey
		want string
	}{
		{gp.Key2, idleID},
		{gp.Key1, danceID},
		{gp.KeyUnknown, danceID},
		{gp.Key1, idleID},
	} {
		d.Update(&testContext{key: tt.key})
		if got := d.Animation().ID(); got != tt.want {
			t.Errorf("key %v: animation = %q, want %q", tt.key, got, tt.want)
		}
	}
}

// TestBeats checks that the sound gets louder at the beats much more than at other times.
func TestBeats(t *testing.T) {
	s := newTestScene(t).spectrum
	var atBeats, others float32
	beats := 0
	for i := 1; i < len(s.levels)-1; i++ {
		var rise float32
		for b := range numBands {
			rise += max(s.levels[i+1][b]-s.levels[i-1][b], 0)
		}
		if isBeat(i) {
			beats++
			atBeats += rise
		} else {
			others += rise
		}
	}
	if beats != 20 {
		t.Errorf("%d beats, want 20", beats)
	}
	atBeats /= float32(beats)
	others /= float32(len(s.levels) - 2 - beats)
	t.Logf("rise at beats %.2f, at other frames %.2f", atBeats, others)
	if atBeats < 1.5*others {
		t.Errorf("the sound rises by %.2f at the beats, and by %.2f at other frames", atBeats, others)
	}
}

func newTestScene(t testing.TB) *danceScene {
	t.Helper()
	music, err := gp.LoadSound(assets, "sounds/macarena.wav")
	if err != nil {
		t.Fatal(err)
	}
	s, err := newDanceScene(music)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
