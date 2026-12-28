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

import "fmt"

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

// Scene is a part of a game with its own objects, such as the title screen or a level. The game
// shows one scene at a time.
//
// For most scenes call [NewScene]. To add fields or lifecycle callbacks, embed the result:
//
//	type titleScene struct{ *ghostplay.BaseScene }
//
//	func (s titleScene) OnActivate() { startMusic() }
//
//	sc := titleScene{ghostplay.NewScene("title", ghostplay.Dim{}, bgPx, logo, menu)}
type Scene interface {
	lifecycleObject

	// ID returns the ID, which is unique in the game.
	ID() string

	// HasAnyTag reports whether the scene has at least one of the given tags.
	HasAnyTag(tags ...string) bool

	// base returns the part that the engine works with.
	base() *BaseScene
}

// BaseScene is a [Scene]. Create it with [NewScene].
type BaseScene struct {
	GameObject
	Lifecycle
	dim     Dim // 0x0 if the scene has the size of the terminal.
	bgPx    Pixel
	camera  *Camera
	objects container[SceneObject]
}

// NewScene returns a scene with the given objects. If id is empty, the scene gets a random one.
//
// If dim is 0x0, the scene always has the size of the terminal. The size of its canvas can then
// change from one frame to the next, and the objects have to adapt to it.
//
// bgPx is shown where no object has drawn anything. NewScene panics if bgPx has no background
// color, or if two objects have the same ID.
//
// A scene must have at least one object when it is played.
func NewScene(id string, dim Dim, bgPx Pixel, objs ...SceneObject) *BaseScene {
	if _, ok := bgPx.Bg(); !ok {
		panic("ghostplay: background pixel of a scene must have a background color")
	}
	s := &BaseScene{GameObject: NewGameObject(id), dim: dim, bgPx: bgPx, camera: newCamera()}
	s.AddObjects(objs...)
	return s
}

// AddObjects adds objects to a scene that has not been played yet. During the game use
// [SceneObjectContext.AddObject]. It panics if the scene was already started, or if two objects
// have the same ID.
func (s *BaseScene) AddObjects(objs ...SceneObject) {
	if s.State() != StateInit {
		panic(fmt.Sprintf("ghostplay: AddObjects is called for scene %q after it was started", s.ID()))
	}
	for _, obj := range objs {
		if err := s.objects.add(obj); err != nil {
			panic(fmt.Sprintf("ghostplay: scene %q: %v", s.ID(), err))
		}
	}
}

// Camera returns the camera of the scene. It doesn't track any object by default.
func (s *BaseScene) Camera() *Camera { return s.camera }

// Dim returns the dimension, or false if the scene has the size of the terminal.
func (s *BaseScene) Dim() (Dim, bool) { return s.dim, !s.dim.IsZero() }

// BgPixel returns the background pixel. It always has a background color.
func (s *BaseScene) BgPixel() Pixel { return s.bgPx }

func (s *BaseScene) base() *BaseScene { return s }
