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

// SingletonScope says when a [SingletonSprite] calls its function.
type SingletonScope int

const (
	// SingletonObject is for one call in the first frame in which the sprite is processed.
	SingletonObject SingletonScope = iota

	// SingletonScene is for one call each time the scene of the sprite starts, in its first frame.
	SingletonScene

	// SingletonGame is for one call in the first frame of the game. If the sprite is not in the
	// first scene, its function is never called.
	SingletonGame
)

// SingletonSprite is an off-screen sprite that calls a function only once. Use it to initialize
// something that needs a context. Create it with [NewSingletonSprite].
type SingletonSprite struct {
	OffScreenSprite
	f    func(ctx SceneObjectContext)
	opts SingletonOptions
	done bool
}

// SingletonOptions has the settings of a [SingletonSprite]. All of them are optional.
type SingletonOptions struct {
	ID        string         // Unique ID. If empty, the sprite gets a random one.
	Scope     SingletonScope // When the function is called.
	InMonitor bool           // Whether the function is called in Monitor instead of Update.
	Shaders   []Shader
	Tags      []string
}

// NewSingletonSprite returns a sprite that calls f once. It panics if the ID is invalid. See
// [NewBaseSceneObject].
func NewSingletonSprite(f func(ctx SceneObjectContext), opts SingletonOptions) *SingletonSprite {
	return &SingletonSprite{
		OffScreenSprite: *NewOffScreenSprite(opts.ID, opts.Shaders, opts.Tags...),
		f:               f,
		opts:            opts,
	}
}

// Update implements [SceneObject].
func (s *SingletonSprite) Update(ctx SceneObjectContext) {
	if !s.opts.InMonitor {
		s.check(ctx)
	}
}

// Monitor implements [SceneObject].
func (s *SingletonSprite) Monitor(ctx SceneObjectContext) {
	if s.opts.InMonitor {
		s.check(ctx)
	}
}

func (s *SingletonSprite) check(ctx SceneObjectContext) {
	var now bool
	switch s.opts.Scope {
	case SingletonGame:
		now = ctx.Frame() == 0
	case SingletonScene:
		now = ctx.SceneFrame() == 0
	default:
		now = !s.done
		s.done = true
	}
	if now {
		s.f(ctx)
	}
}
