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

// testContext plays a scene without an engine, one frame at a time, in a terminal of any size. The camera
// moves in the same way as in the engine.
type testContext struct {
	gp.SceneObjectContext
	term       gp.Dim
	scene      *gp.BaseScene
	objs       []gp.SceneObject
	added      []gp.SceneObject // From AddObject.
	nextScene  gp.Scene         // From AddScene.
	next       string           // Where the game switched to.
	isDeleted  bool             // Whether the scene deleted itself.
	hasExited  bool
	canvas     *gp.Canvas
	owner      gp.SceneObject
	key        gp.KeyboardKey // KeyUnknown if no key is pressed.
	frames     int64
	now        time.Time
	camera     gp.Rect
	x, y       int // The position of the camera, which can be outside of the scene.
	panX, panY int
}

func newTestContext(w, h int, scene *gp.BaseScene, objs ...gp.SceneObject) *testContext {
	return &testContext{term: gp.MustDim(w, h), scene: scene, objs: objs, now: time.Now()}
}

func newPlayContext(w, h int, s *playScene) *testContext {
	return newTestContext(w, h, s.BaseScene, s.objects()...)
}

func (c *testContext) Canvas() *gp.Canvas           { return c.canvas }
func (c *testContext) CameraFrame() gp.Rect         { return c.camera }
func (c *testContext) Frame() int64                 { return c.frames }
func (c *testContext) FrameStart() time.Time        { return c.now }
func (c *testContext) IsVisible() bool              { return c.owner.IsVisible() }
func (c *testContext) AddObject(obj gp.SceneObject) { c.added = append(c.added, obj) }
func (c *testContext) AddScene(s gp.Scene)          { c.nextScene = s }
func (c *testContext) DeleteScene(string)           {}
func (c *testContext) SwitchScene(id string)        { c.next = id }
func (c *testContext) ExitGame()                    { c.hasExited = true }
func (c *testContext) DeleteAndSwitchScene(id string) {
	c.next, c.isDeleted = id, true
}
func (c *testContext) DeleteObject(id string) {
	c.added = slices.DeleteFunc(c.added, func(o gp.SceneObject) bool { return o.ID() == id })
}
func (c *testContext) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: c.key}, c.key != gp.KeyUnknown
}

func (c *testContext) dim() gp.Dim {
	if dim, ok := c.scene.Dim(); ok {
		return dim
	}
	return c.term
}

func (c *testContext) setCamera() {
	dim := c.dim()
	x := max(min(c.x, dim.Width()-c.term.Width()), 0)
	y := max(min(c.y, dim.Height()-c.term.Height()), 0)
	c.camera = gp.NewRect(x, y, c.term).Intersect(gp.NewRect(0, 0, dim))
}

func (c *testContext) tracked() (gp.Rect, bool) {
	id, _ := c.scene.Camera().FocusTrackID()
	i := slices.IndexFunc(c.objs, func(o gp.SceneObject) bool { return o.ID() == id })
	if i < 0 {
		return gp.Rect{}, false
	}
	return c.objs[i].Rect(), true
}

// center puts the camera at the tracked object, as on the first frame of a scene.
func (c *testContext) center() {
	if r, ok := c.tracked(); ok {
		c.x, c.y, c.panX, c.panY = r.X-c.term.Width()/2, r.Y-c.term.Height()/2, 0, 0
	}
	c.setCamera()
}

// moveCamera does the same as the engine between Update and Render.
func (c *testContext) moveCamera() {
	r, ok := c.tracked()
	if !ok {
		return
	}
	cam := c.scene.Camera()
	in := cam.FocusFrameInsets()
	focus := gp.NewRect(c.x+in.Left, c.y+in.Top, gp.MustDim(c.term.Width()-in.Horizontal(), c.term.Height()-in.Vertical()))
	if !focus.ContainsHor(r) {
		c.panX = r.CenterX() - focus.CenterX()
	}
	if !focus.ContainsVer(r) {
		c.panY = r.CenterY() - focus.CenterY()
	}
	dx := min(max(c.panX, -int(cam.PanningStepX())), int(cam.PanningStepX()))
	dy := min(max(c.panY, -int(cam.PanningStepY())), int(cam.PanningStepY()))
	c.x, c.y, c.panX, c.panY = c.x+dx, c.y+dy, c.panX-dx, c.panY-dy
	c.setCamera()
}

// frame plays one frame with a key.
func (c *testContext) frame(key gp.KeyboardKey) {
	if c.frames == 0 {
		c.center()
	}
	c.key = key
	c.frames++
	c.now = c.now.Add(gp.FrameTime)
	c.canvas = gp.NewCanvas(c.dim(), c.scene.BgPixel())
	objs := slices.Concat(c.objs, c.added)
	slices.SortStableFunc(objs, func(a, b gp.SceneObject) int { return a.Z() - b.Z() })
	for _, o := range objs {
		c.owner = o
		o.Update(c)
	}
	if c.frames > 1 {
		c.moveCamera()
	}
	for _, o := range objs {
		if c.owner = o; o.IsVisible() && c.camera.Overlaps(o.Rect()) {
			o.Render(c)
		}
	}
	for _, o := range objs {
		c.owner = o
		for _, sh := range o.Shaders() {
			sh.Render(c, o.Rect(), c.camera.Overlaps(o.Rect()))
		}
	}
}

// wait plays frames without a key.
func (c *testContext) wait(frames int) {
	for range frames {
		c.frame(gp.KeyUnknown)
	}
}

// lines returns the text that is on the screen.
func (c *testContext) lines() []string {
	var lines []string
	for y := c.camera.Y; y <= c.camera.YMax(); y++ {
		var sb strings.Builder
		for x := c.camera.X; x <= c.camera.XMax(); x++ {
			sb.WriteRune(c.canvas.ZPixel(x, y).Px.Char)
		}
		lines = append(lines, strings.TrimRight(sb.String(), " "))
	}
	return lines
}

func (c *testContext) wantText(t *testing.T, want string) {
	t.Helper()
	if text := strings.Join(c.lines(), "\n"); !strings.Contains(text, want) {
		t.Errorf("%q is not on the screen:\n%s", want, text)
	}
}

// playTestRound returns a round that is earth everywhere, with the start of the player at (1, 1), a long
// open row to the right of it, and a Snuffler and the relic at the bottom.
func playTestRound(t testing.TB) *round {
	t.Helper()
	rows := make([]string, roundH)
	for y := range rows {
		switch y {
		case 0, roundH - 1:
			rows[y] = strings.Repeat("#", roundW)
		case 1:
			rows[y] = "#@" + strings.Repeat(" ", 10) + strings.Repeat(".", roundW-13) + "#"
		case roundH - 2:
			rows[y] = "#" + strings.Repeat(".", roundW-5) + "s.*#"
		default:
			rows[y] = "#" + strings.Repeat(".", roundW-2) + "#"
		}
	}
	r, err := parseRound("test", "name: Test\nregion: 1\nhint: A test.\n\n"+strings.Join(rows, "\n")+"\n")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// sleep dazzles all creatures for the whole test.
func sleep(w *world) {
	for i := range w.creatures {
		w.creatures[i].mood, w.creatures[i].dazzle = moodDazzled, 1<<20
	}
}

// newTestGame returns a game with the round of [playTestRound].
func newTestGame(t testing.TB) *game {
	t.Helper()
	return newGame([]*round{playTestRound(t), playTestRound(t)}, 1, 1, &silence{}, &progress{})
}
