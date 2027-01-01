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
	"fmt"
	"slices"
	"time"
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

// gameContext implements [SceneObjectContext]. There is one for each frame.
type gameContext struct {
	*game
	owner  SceneObject // nil in functions from RunLater and RunNextFrame.
	canvas *Canvas
}

var _ SceneObjectContext = (*gameContext)(nil)

func (c *gameContext) ID() string {
	if c.owner == nil {
		return ""
	}
	return c.owner.ID()
}

func (c *gameContext) Log() *Log {
	if c.owner == nil {
		return c.sceneLog
	}
	return c.sceneLog.Sub(c.ID())
}

func (c *gameContext) Owner() SceneObject { return c.owner }
func (c *gameContext) IsVisible() bool    { return c.owner != nil && c.owner.IsVisible() }
func (c *gameContext) Canvas() *Canvas    { return c.canvas }
func (c *gameContext) Camera() *Camera    { return c.scene.base().camera }
func (c *gameContext) CameraFrame() Rect  { return c.camRect }

func (c *gameContext) ExitGame() {
	c.stopFrame = true
	c.eng.ExitGame()
}

func (c *gameContext) RunLater(delay time.Duration, f func(SceneObjectContext)) {
	c.laterRuns = append(c.laterRuns, laterRun{c.frameStart.Add(delay), f})
}

func (c *gameContext) RunNextFrame(f func(SceneObjectContext)) {
	c.nextFrameRuns = append(c.nextFrameRuns, f)
}

func (c *gameContext) Object(id string) (SceneObject, bool) { return c.scene.base().objects.get(id) }
func (c *gameContext) Objects() []SceneObject               { return c.scene.base().objects.values() }
func (c *gameContext) ObjectsWithAnyTag(tags ...string) []SceneObject {
	return c.scene.base().objects.withAnyTag(tags...)
}

func (c *gameContext) AddObject(obj SceneObject) {
	c.changeObjects(func() {
		sc := c.scene.base()
		if err := sc.objects.add(obj); err != nil {
			panic(fmt.Sprintf("ghostplay: scene %q: %v", sc.ID(), err))
		}
		c.eng.log.Tracef("Scene object added to scene %q: %s", sc.ID(), describeObject(obj))
	})
}

func (c *gameContext) DeleteObject(id string) {
	c.changeObjects(func() {
		sc := c.scene.base()
		obj, ok := sc.objects.remove(id)
		if !ok {
			c.eng.log.Warnf("Ignored an attempt to delete unknown object from scene %q: %s", sc.ID(), id)
			return
		}
		if c.focusOwner == id {
			c.focusOwner = ""
		}
		c.eng.log.Tracef("Scene object deleted from scene %q: %s", sc.ID(), describeObject(obj))
		ensureStopped(obj)
	})
}

func (c *gameContext) AddScene(sc Scene) {
	if sc.ID() == c.scene.ID() {
		panic(fmt.Sprintf("ghostplay: can't add a scene with the ID of the current one: %q", sc.ID()))
	}
	c.changeScenes(func() {
		if err := c.scenes.add(sc); err != nil {
			panic(fmt.Sprintf("ghostplay: %v", err))
		}
		c.eng.log.Tracef("Scene added: %s", sc.ID())
	})
}

func (c *gameContext) DeleteScene(id string) {
	if id == c.scene.ID() {
		panic(fmt.Sprintf("ghostplay: can't delete the current scene %q", id))
	}
	c.changeScenes(func() {
		sc, ok := c.scenes.remove(id)
		if !ok {
			c.eng.log.Warnf("Ignored an attempt to delete unknown scene: %s", id)
			return
		}
		c.eng.log.Tracef("Scene deleted: %s", id)
		stopScene(sc)
	})
}

func (c *gameContext) SwitchScene(id string)          { c.switchScene(id, false) }
func (c *gameContext) DeleteAndSwitchScene(id string) { c.switchScene(id, true) }

func (c *gameContext) switchScene(id string, deleteCurrent bool) {
	// The functions can call RunLater and SwitchScene again, so empty the list first. What they
	// add with RunLater is dropped, because it belongs to the old scene.
	runs := c.laterRuns
	c.laterRuns = nil
	for _, r := range runs {
		r.f(c)
	}
	c.laterRuns = nil

	c.changeScenes(func() {
		if deleteCurrent {
			c.scenes.remove(c.scene.ID())
			stopScene(c.scene)
		} else {
			deactivateScene(c.scene)
		}
		sc, ok := c.scenes.get(id)
		if !ok {
			panic(fmt.Sprintf("ghostplay: can't switch to unknown scene %q", id))
		}
		c.setScene(sc)
		c.stopFrame = true
	})
}

func (c *gameContext) KeyboardEvent() (KeyboardEvent, bool) {
	if !c.hasKbEvent || c.focusOwner != "" && c.focusOwner != c.ID() {
		return KeyboardEvent{}, false
	}
	return c.kbEvent, true
}

func (c *gameContext) IsKeyPressed(key KeyboardKey) bool {
	evt, ok := c.KeyboardEvent()
	return ok && evt.Key == key
}

func (c *gameContext) ConsumeKeyboardEvent() { c.kbEvent, c.hasKbEvent = KeyboardEvent{}, false }

func (c *gameContext) HasKeyReleases() bool { return c.hasKeyReleases }

func (c *gameContext) IsKeyDown(key KeyboardKey) bool {
	_, ok := c.LastKeyDown(key)
	return ok
}

func (c *gameContext) LastKeyDown(keys ...KeyboardKey) (KeyboardKey, bool) {
	if c.focusOwner != "" && c.focusOwner != c.ID() {
		return KeyUnknown, false
	}
	for _, held := range slices.Backward(c.heldKeys) {
		for _, key := range keys {
			if key.withoutModifiers() == held {
				return key, true
			}
		}
	}
	return KeyUnknown, false
}

func (c *gameContext) FocusOwner() (string, bool) { return c.focusOwner, c.focusOwner != "" }
func (c *gameContext) IsFocusOwner() bool         { return c.focusOwner != "" && c.focusOwner == c.ID() }

func (c *gameContext) AcquireFocus(id string) {
	c.changeObjects(func() {
		if c.focusOwner != "" && c.focusOwner != id {
			c.sceneLog.Tracef("Keyboard focus is held by %q, switching to %q.", c.focusOwner, id)
		}
		c.focusOwner = id
	})
}

func (c *gameContext) ReleaseFocus(id string) {
	c.changeObjects(func() {
		if c.focusOwner == id {
			c.focusOwner = ""
		}
	})
}

func (c *gameContext) SendMessage(id string, msgs ...any) {
	msgs = slices.Clone(msgs)
	c.changeObjects(func() { c.messages[id] = append(c.messages[id], msgs...) })
}

func (c *gameContext) ReceiveMessages() []any {
	msgs := c.messages[c.ID()]
	delete(c.messages, c.ID())
	return msgs
}

func (c *gameContext) Collisions(zs ...int) []SceneObject {
	if c.owner == nil {
		panic("ghostplay: Collisions is called without an owner")
	}
	r, ok := c.owner.CollisionRect()
	if !ok {
		panic(fmt.Sprintf("ghostplay: scene object %q has no collision shape", c.ID()))
	}
	return slices.DeleteFunc(c.CollisionsWith(r, zs...), func(obj SceneObject) bool {
		return obj.ID() == c.ID()
	})
}

func (c *gameContext) CollisionsWith(r Rect, zs ...int) []SceneObject {
	var res []SceneObject
	for _, obj := range c.objs {
		if !obj.IsVisible() || len(zs) > 0 && !slices.Contains(zs, obj.Z()) {
			continue
		}
		if shape, ok := obj.CollisionRect(); ok && shape.Overlaps(r) {
			res = append(res, obj)
		}
	}
	return res
}
