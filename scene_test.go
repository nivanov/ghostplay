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

var testBgPx = NewPixelBg(' ', ColorWhite, ColorBlack)

func TestScene(t *testing.T) {
	a, b, c := newTestObject("a"), newTestObject("b"), newTestObject("c")
	s := NewScene("play", MustDim(10, 5), testBgPx, a, b)
	s.AddObjects(c)
	if got := s.objects.values(); !slices.Equal(got, []SceneObject{a, b, c}) {
		t.Errorf("objects = %v", got)
	}
	if dim, ok := s.Dim(); !ok || dim != MustDim(10, 5) {
		t.Errorf("Dim = %v, %t", dim, ok)
	}
	if s.ID() != "play" || s.BgPixel() != testBgPx {
		t.Errorf("ID = %q, BgPixel = %v", s.ID(), s.BgPixel())
	}
	if _, ok := s.Camera().FocusTrackID(); ok {
		t.Error("the camera should not track anything by default")
	}
	if _, ok := NewScene("title", Dim{}, testBgPx).Dim(); ok {
		t.Error("a scene with a 0x0 dimension should have the size of the terminal")
	}
}

func TestScenePanics(t *testing.T) {
	expectPanic(t, "no background color", func() { NewScene("s", Dim{}, NewPixel(' ', ColorWhite)) })
	expectPanic(t, "duplicate ID", func() {
		NewScene("s", Dim{}, testBgPx, newTestObject("a"), newTestObject("a"))
	})
	s := NewScene("s", Dim{}, testBgPx)
	startObject(s)
	expectPanic(t, "AddObjects after the start", func() { s.AddObjects(newTestObject("a")) })
}

// activeScene has its own callback, as the scenes of games do.
type activeScene struct {
	*BaseScene
	activated *int
}

func (s activeScene) OnActivate() { *s.activated++ }

func TestEmbeddedScene(t *testing.T) {
	n := 0
	var s Scene = activeScene{NewScene("s", Dim{}, testBgPx), &n}
	startObject(s)
	activateObject(s)
	if n != 1 || s.base().State() != StateActive {
		t.Errorf("activated %d times, state = %d", n, s.base().State())
	}
}
