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

import "time"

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

// SceneObjectContext is what scene objects and shaders use to work with the rest of the game.
// The engine passes it to them on each frame.
//
// It belongs to one scene object, the owner. For a shader this is the object that the shader is
// attached to. The engine reuses the context for other objects, so don't keep it after the call.
//
// Unless a method says otherwise, changes take effect at the end of the frame, in the order of
// the calls. Changes to scenes and caches come after all other changes. When the game switches to
// another scene, changes to scenes and caches that were made after the switch on the same frame
// are lost.
type SceneObjectContext interface {
	BaseContext

	// ID returns the ID of the owner.
	ID() string

	// Owner returns the scene object that the context belongs to.
	Owner() SceneObject

	// IsVisible reports whether the owner is visible.
	IsVisible() bool

	// Canvas returns the canvas of the scene. Draw on it only in [SceneObject.Render] and
	// [Shader.Render].
	Canvas() *Canvas

	// Camera returns the camera of the scene.
	Camera() *Camera

	// CameraFrame returns the part of the scene that is on the screen.
	CameraFrame() Rect

	// RenderStats returns the latest rendering stats, or false on the first frame of the game,
	// when there are none.
	RenderStats() (RenderStats, bool)

	// ExitGame ends the game. The rest of the current frame is skipped.
	ExitGame()

	// RunLater calls f on a later frame, once the given time has passed. If the game switches to
	// another scene before that, f is called at the time of the switch.
	//
	// The context that f gets can have a different owner or none. If f needs the ID of the
	// current owner, get it before calling RunLater.
	RunLater(delay time.Duration, f func(ctx SceneObjectContext))

	// RunNextFrame calls f at the start of the next frame, before any scene object is updated. If
	// the game switches to another scene on this frame, f is not called. As in RunLater, don't
	// use the owner of the context that f gets.
	RunNextFrame(f func(ctx SceneObjectContext))

	// Object returns the scene object with the given ID, or false if there is none.
	Object(id string) (SceneObject, bool)

	// Objects returns all objects of the scene.
	Objects() []SceneObject

	// ObjectsWithAnyTag returns the scene objects that have at least one of the given tags.
	ObjectsWithAnyTag(tags ...string) []SceneObject

	// AddObject adds obj to the scene. The game panics at the end of the frame if the scene
	// already has an object with the same ID. To replace an object, call DeleteObject first.
	AddObject(obj SceneObject)

	// DeleteObject deletes the scene object with the given ID and stops it. If the object has the
	// keyboard focus, the focus is released. An unknown ID is ignored.
	DeleteObject(id string)

	// AddScene adds sc to the game. It panics if sc has the same ID as the current scene. The
	// game panics at the end of the frame if there is another scene with that ID. To replace a
	// scene, call DeleteScene first.
	AddScene(sc Scene)

	// DeleteScene deletes the scene with the given ID and stops it. An unknown ID is ignored. It
	// panics if this is the current scene. Use DeleteAndSwitchScene for that.
	DeleteScene(id string)

	// SwitchScene switches the game to the scene with the given ID. The game panics at the end of
	// the frame if there is no such scene. To pass data to the other scene, put it in the game
	// cache before calling SwitchScene.
	SwitchScene(id string)

	// DeleteAndSwitchScene is like SwitchScene, but also deletes the current scene.
	DeleteAndSwitchScene(id string)

	// KeyboardEvent returns the key press on this frame, or false if there was none. If a scene
	// object has the keyboard focus, all other objects get false.
	KeyboardEvent() (KeyboardEvent, bool)

	// IsKeyPressed reports whether KeyboardEvent returns an event with the given key.
	IsKeyPressed(key KeyboardKey) bool

	// ConsumeKeyboardEvent immediately removes the key press of this frame, so that KeyboardEvent
	// returns false from now on.
	ConsumeKeyboardEvent()

	// HasKeyReleases reports whether the terminal reports key releases, so that IsKeyDown and
	// LastKeyDown work. It is always false without [GameInfo.KeyReleases]. It becomes
	// true when the terminal reports the first release. This is usually the Enter key that started
	// the game, but can also be the first key that the player presses. So call it on each frame,
	// and use other controls while it is false.
	HasKeyReleases() bool

	// IsKeyDown reports whether the key is held down. A key that was pressed and released between
	// two frames is down for one frame. If another scene object has the keyboard focus, or
	// HasKeyReleases is false, no key is down. Keys from an [Input] are never down.
	//
	// Shift, Ctrl and Caps Lock make no difference: [KeyLoA], [KeyUpA] and [KeyCtrlA] are the same
	// key, and so are [KeyLeft] and [KeyCtrlLeft]. For other characters with Shift, use the key
	// without it, such as [Key1] in place of [KeyExcl].
	IsKeyDown(key KeyboardKey) bool

	// LastKeyDown returns the one of the given keys that is down and was pressed last, or false if
	// none is down. The keys are the same as in IsKeyDown. Use it for opposite directions, so that
	// a player who holds both goes in the newer one, and back in the older one after the newer
	// key is released:
	//
	//	switch key, _ := ctx.LastKeyDown(gp.KeyLeft, gp.KeyRight); key {
	//	case gp.KeyLeft:
	//		x--
	//	case gp.KeyRight:
	//		x++
	//	}
	LastKeyDown(keys ...KeyboardKey) (KeyboardKey, bool)

	// FocusOwner returns the ID of the scene object that has the keyboard focus, or false if none
	// has it. Without a focus owner all objects get the key presses.
	FocusOwner() (string, bool)

	// IsFocusOwner reports whether the owner of the context has the keyboard focus.
	IsFocusOwner() bool

	// AcquireFocus gives the keyboard focus to the scene object with the given ID, even if another
	// object has it.
	AcquireFocus(id string)

	// ReleaseFocus releases the keyboard focus. It does nothing if the scene object with the given
	// ID doesn't have it.
	ReleaseFocus(id string)

	// SendMessage sends messages to the object of the current scene with the given ID. The object
	// can receive them from the next frame on. They are kept until then, or until the game
	// switches to another scene.
	SendMessage(id string, msgs ...any)

	// ReceiveMessages returns the messages sent to the owner since the last call, oldest first.
	ReceiveMessages() []any

	// Collisions returns the other visible scene objects whose collision shapes overlap the one of
	// the owner. If any z-indexes are given, only objects with one of them are returned. It panics
	// if the owner has no collision shape. See [SceneObject.CollisionRect].
	Collisions(zs ...int) []SceneObject

	// CollisionsWith returns the visible scene objects whose collision shapes overlap r. This can
	// include the owner. If any z-indexes are given, only objects with one of them are returned.
	CollisionsWith(r Rect, zs ...int) []SceneObject
}
