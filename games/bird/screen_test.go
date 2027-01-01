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
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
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

var snapDir = flag.String("snap", "", "write pictures of scenes into this `folder`")

// screenContext plays a whole scene without an engine, one frame at a time.
type screenContext struct {
	gp.SceneObjectContext
	scene    *gp.BaseScene
	objs     []gp.SceneObject
	added    []gp.SceneObject // From AddObject.
	later    []func(gp.SceneObjectContext)
	next     string   // Where the game switched to.
	newScene gp.Scene // From AddScene.
	canvas   *gp.Canvas
	owner    gp.SceneObject
	key      gp.KeyboardKey // KeyUnknown if no key is pressed.
	frames   int64
	now      time.Time
}

// newScreen returns a context for a scene in a terminal of the given size.
func newScreen(w, h int, scene *gp.BaseScene, objs []gp.SceneObject) *screenContext {
	return &screenContext{
		scene: scene, objs: slices.Clone(objs), canvas: gp.NewCanvas(gp.MustDim(w, h), scene.BgPixel()), now: time.Now(),
	}
}

func (c *screenContext) Canvas() *gp.Canvas             { return c.canvas }
func (c *screenContext) CameraFrame() gp.Rect           { return c.canvas.Rect() }
func (c *screenContext) ID() string                     { return c.owner.ID() }
func (c *screenContext) Frame() int64                   { return c.frames }
func (c *screenContext) FrameStart() time.Time          { return c.now }
func (c *screenContext) IsVisible() bool                { return c.owner.IsVisible() }
func (c *screenContext) AddObject(obj gp.SceneObject)   { c.added = append(c.added, obj) }
func (c *screenContext) AddScene(s gp.Scene)            { c.newScene = s }
func (c *screenContext) SwitchScene(id string)          { c.next = id }
func (c *screenContext) DeleteAndSwitchScene(id string) { c.next = id }
func (c *screenContext) DeleteObject(id string) {
	c.objs = slices.DeleteFunc(slices.Clone(c.objs), func(o gp.SceneObject) bool { return o.ID() == id })
}
func (c *screenContext) RunNextFrame(f func(gp.SceneObjectContext)) { c.later = append(c.later, f) }
func (c *screenContext) ObjectsWithAnyTag(tags ...string) []gp.SceneObject {
	var res []gp.SceneObject
	for _, obj := range c.objs {
		if obj.HasAnyTag(tags...) {
			res = append(res, obj)
		}
	}
	return res
}
func (c *screenContext) IsKeyPressed(key gp.KeyboardKey) bool { return c.key == key }
func (c *screenContext) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: c.key}, c.key != gp.KeyUnknown
}

// frame plays one frame with a key.
func (c *screenContext) frame(key gp.KeyboardKey) {
	c.key = key
	c.frames++
	c.now = c.now.Add(gp.FrameTime)
	c.canvas = gp.NewCanvas(c.canvas.Dim(), c.scene.BgPixel())
	later := c.later
	c.later = nil
	for _, f := range later {
		f(c)
	}
	objs := slices.Clone(c.objs)
	slices.SortStableFunc(objs, func(a, b gp.SceneObject) int { return a.Z() - b.Z() })
	for _, c.owner = range objs {
		c.owner.Update(c)
	}
	for _, c.owner = range objs {
		if c.owner.IsVisible() && c.CameraFrame().Overlaps(c.owner.Rect()) {
			c.owner.Render(c)
		}
	}
	for _, c.owner = range objs {
		for _, sh := range c.owner.Shaders() {
			sh.Render(c, c.owner.Rect(), c.CameraFrame().Overlaps(c.owner.Rect()))
		}
	}
	c.objs = append(c.objs, c.added...)
	c.added = nil
}

// wait plays frames without a key.
func (c *screenContext) wait(frames int) {
	for range frames {
		c.frame(gp.KeyUnknown)
	}
}

// wantText checks that a text is on the screen, and that nothing else covers it.
func (c *screenContext) wantText(t *testing.T, want string) {
	t.Helper()
	var sb strings.Builder
	for y := range c.canvas.Height() {
		for x := range c.canvas.Width() {
			sb.WriteRune(c.canvas.ZPixel(x, y).Px.Char)
		}
		sb.WriteByte('\n')
	}
	if !strings.Contains(sb.String(), want) {
		t.Errorf("%q is not on the screen:\n%s", want, sb.String())
	}
}

// snap writes what is on the screen as text if there is a -snap flag: the size, then a character and its
// two colors for each position.
func (c *screenContext) snap(t testing.TB, name string) {
	t.Helper()
	if *snapDir == "" {
		return
	}
	var sb strings.Builder
	fmt.Fprintln(&sb, c.canvas.Width(), c.canvas.Height())
	for x, y := range c.canvas.Rect().Points() {
		px := c.canvas.ZPixel(x, y).Px
		bg, _ := px.Bg()
		fmt.Fprintf(&sb, "%d %06x %06x\n", px.Char, px.Fg.RGB(), bg.RGB())
	}
	if err := os.WriteFile(*snapDir+"/"+name+".snap", []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
