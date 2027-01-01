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
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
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

const (
	fpsWindow    = 500             // Number of frames for the average FPS.
	low1PctCount = fpsWindow / 100 // Number of the slowest frames for the low 1% FPS.
)

// game is the state of a running game. Only the goroutine that called [Engine.StartGame] uses it.
// It implements [InputContext].
type game struct {
	eng    *Engine
	scenes container[Scene]
	start  time.Time

	scene      Scene // Current scene.
	sceneLog   *Log
	sceneStart time.Time
	scr        *screen // nil if a new one is needed.

	frame, sceneFrame int64
	frameStart        time.Time
	stopFrame         bool          // Whether to skip the rest of the frame.
	objs              []SceneObject // Objects of the scene at the start of the frame, by z-index.
	termDim           Dim
	view              view
	camRect           Rect // Part of the scene that is on the screen.

	gameCache, sceneCache *Cache

	kbEvent, lastKbEvent       KeyboardEvent
	hasKbEvent, hasLastKbEvent bool
	heldKeys                   []KeyboardKey // Keys that are down, in the order they were pressed.
	hasKeyReleases             bool
	focusOwner                 string // Empty if no object has the keyboard focus.

	messages      map[string][]any // By ID of the receiver.
	laterRuns     []laterRun
	nextFrameRuns []func(SceneObjectContext)

	// Changes for the end of the frame. Those to objects are made before those to scenes and
	// caches.
	objectChanges, sceneChanges []func()

	fps []int // FPS of the last frames, oldest first.
}

// laterRun is a function that waits for its time.
type laterRun struct {
	at time.Time
	f  func(SceneObjectContext)
}

func newGame(e *Engine) *game {
	g := &game{eng: e, messages: map[string][]any{}}
	g.gameCache = newCache(g.changeScenes)
	g.sceneCache = newCache(g.changeScenes)
	return g
}

func (g *game) changeObjects(f func()) { g.objectChanges = append(g.objectChanges, f) }
func (g *game) changeScenes(f func())  { g.sceneChanges = append(g.sceneChanges, f) }

func (g *game) Log() *Log                        { return g.sceneLog }
func (g *game) GameCache() *Cache                { return g.gameCache }
func (g *game) SceneCache() *Cache               { return g.sceneCache }
func (g *game) Frame() int64                     { return g.frame }
func (g *game) SceneFrame() int64                { return g.sceneFrame }
func (g *game) GameStart() time.Time             { return g.start }
func (g *game) SceneStart() time.Time            { return g.sceneStart }
func (g *game) FrameStart() time.Time            { return g.frameStart }
func (g *game) RenderStats() (RenderStats, bool) { return g.eng.RenderStats() }

// play plays the game until it ends.
func (g *game) play(first Scene) error {
	defer func() { // Also after a panic.
		g.eng.log.Tracef("Game stopped.")
		for _, sc := range g.scenes.values() {
			stopScene(sc)
		}
	}()
	g.eng.log.Tracef("Game started.")
	g.start = time.Now()
	g.setScene(first)
	for !g.eng.exited.Load() {
		if err := g.playFrame(); err != nil {
			return err
		}
	}
	return nil
}

func (g *game) playFrame() error {
	e := g.eng
	resumed := e.waitWhilePaused()
	g.stopFrame = false
	g.frameStart = time.Now()
	e.log.out.frame.Store(g.frame)

	termDim, err := e.term.dim()
	if err != nil {
		return err
	}
	sc := g.scene.base()
	dim, ok := sc.Dim()
	if !ok {
		dim = termDim
	}
	if g.scr == nil || g.scr.Dim() != dim {
		g.scr = newScreen(dim, sc.BgPixel())
	}

	ensureActive(g.scene)
	g.objs = sc.objects.values()
	if len(g.objs) == 0 {
		return fmt.Errorf("scene %q has no objects", sc.ID())
	}
	slices.SortStableFunc(g.objs, func(a, b SceneObject) int { return cmp.Compare(a.Z(), b.Z()) })
	for _, obj := range g.objs {
		ensureActive(obj)
	}

	redraw := g.sceneFrame == 0 || termDim != g.termDim
	g.termDim = termDim
	if redraw {
		if err := e.setTitle(termDim); err != nil {
			return err
		}
		g.view = view{}
		if obj, ok := g.trackedObject(); ok {
			g.view.center(obj.Rect(), termDim)
		}
	}
	if g.sceneFrame == 0 {
		g.camRect = NewRect(g.view.x, g.view.y, termDim).Intersect(g.scr.rect())
	}
	g.pollKeyboard()

	ctx := &gameContext{game: g, canvas: g.scr.canvas()}
	g.runDelayed(ctx)
	g.updateObjects(ctx)

	// The camera moves after the objects, but before they are drawn.
	if obj, ok := g.trackedObject(); ok && !redraw {
		g.view.track(sc.camera, obj.Rect(), termDim)
	}
	g.view.pan(sc.camera)
	g.camRect = g.view.frame(g.scr.rect(), termDim)

	rendered := g.renderObjects(ctx)

	sysStart := time.Now()
	g.handleHotkeys(ctx.canvas)
	g.applyChanges(&g.objectChanges)
	g.applyChanges(&g.sceneChanges)
	if !g.stopFrame {
		if stats, ok := e.RenderStats(); ok && e.showFPS.Load() {
			drawFPSOverlay(ctx.canvas, stats, g.camRect)
		}
		if err := e.term.render(g.scr, g.camRect, redraw); err != nil {
			return err
		}
		g.scr.clear()
	}
	end := time.Now()
	g.updateStats(end.Sub(g.frameStart), end.Sub(sysStart), rendered, resumed)

	for _, m := range e.takeMessages() {
		g.messages[m.id] = append(g.messages[m.id], m.msgs...)
	}
	g.frame++
	if !g.stopFrame {
		g.sceneFrame++
	}
	time.Sleep(FrameTime - time.Since(g.frameStart))
	return nil
}

// trackedObject returns the object that the camera tracks.
func (g *game) trackedObject() (SceneObject, bool) {
	sc := g.scene.base()
	id, ok := sc.camera.FocusTrackID()
	if !ok {
		return nil, false
	}
	return sc.objects.get(id)
}

// pollKeyboard sets the keyboard event of the frame and the keys that are down.
func (g *game) pollKeyboard() {
	var key KeyboardKey
	var ok bool
	key, ok, g.heldKeys, g.hasKeyReleases = g.eng.keys.take()

	fromInput := false
	for _, in := range copyOf(g.eng, &g.eng.inputs) {
		// Poll all devices, even if there is a key already.
		if k, pressed := in.Poll(g); pressed && !fromInput {
			key, ok, fromInput = k, true, true
		}
	}

	g.kbEvent, g.hasKbEvent = KeyboardEvent{}, ok
	if !ok {
		return
	}
	switch key { // These pairs have the same code in a terminal.
	case KeyCtrlH:
		key = KeyBackspace
	case KeyCtrlI:
		key = KeyTab
	case KeyCtrlM:
		key = KeyEnter
	}
	g.kbEvent = KeyboardEvent{
		Key:        key,
		SameAsLast: g.hasLastKbEvent && g.lastKbEvent.Key == key,
		Frame:      g.frame,
		Time:       g.frameStart,
		LastFrame:  g.lastKbEvent.Frame,
		LastTime:   g.lastKbEvent.Time,
	}
	g.lastKbEvent, g.hasLastKbEvent = g.kbEvent, true
}

// runDelayed calls the functions from RunLater whose time has come, and those from RunNextFrame.
func (g *game) runDelayed(ctx SceneObjectContext) {
	// The functions can add new ones, so change the lists first.
	var due, rest []laterRun
	for _, r := range g.laterRuns {
		if r.at.After(g.frameStart) {
			rest = append(rest, r)
		} else {
			due = append(due, r)
		}
	}
	g.laterRuns = rest
	next := g.nextFrameRuns
	g.nextFrameRuns = nil

	for _, r := range due {
		r.f(ctx)
	}
	for _, f := range next {
		f(ctx)
	}
}

func (g *game) updateObjects(ctx *gameContext) {
	for _, phase := range []func(SceneObject, SceneObjectContext){SceneObject.Update, SceneObject.Monitor} {
		for _, obj := range g.objs {
			if g.stopFrame {
				return
			}
			ctx.owner = obj
			phase(obj, ctx)
		}
	}
}

// renderObjects draws the objects, calls the shaders and returns the number of drawn objects.
func (g *game) renderObjects(ctx *gameContext) int {
	rendered := 0
	for _, obj := range g.objs {
		if g.stopFrame {
			return rendered
		}
		if obj.IsVisible() && g.camRect.Overlaps(obj.Rect()) {
			ctx.owner = obj
			obj.Render(ctx)
			rendered++
		}
	}

	// Shaders of visible objects come first. They can show and hide objects, so the order is
	// decided before the first one is called.
	var visible, hidden []SceneObject
	for _, obj := range g.objs {
		if obj.IsVisible() {
			visible = append(visible, obj)
		} else {
			hidden = append(hidden, obj)
		}
	}
	for _, obj := range slices.Concat(visible, hidden) {
		if g.stopFrame {
			break
		}
		shaders := obj.Shaders()
		if len(shaders) == 0 {
			continue
		}
		ctx.owner = obj
		rect := obj.Rect()
		inCamera := g.camRect.Overlaps(rect)
		for _, sh := range shaders {
			if g.stopFrame {
				break
			}
			sh.Render(ctx, rect, inCamera)
		}
	}
	return rendered
}

// handleHotkeys handles the keys that the engine uses itself.
func (g *game) handleHotkeys(c *Canvas) {
	e := g.eng
	switch {
	case !g.hasKbEvent:
	case g.kbEvent.Key == KeyCtrlQ && e.ctrlFPS.Load():
		e.showFPS.Store(!e.showFPS.Load())
	case g.kbEvent.Key == KeyF12:
		path := fmt.Sprintf("ghostplay-screenshot-%s.xp", GUID6())
		bg, _ := g.scene.base().BgPixel().Bg()
		if err := c.Capture(c.Rect()).SaveRexXP(path, bg); err != nil {
			e.log.Errorf("Can't save a screenshot: %v", err)
			return
		}
		e.log.Tracef("Screenshot saved: %s", path)
	}
}

// applyChanges makes the changes in the queue and empties it. The changes after one that stops the
// frame are dropped.
func (g *game) applyChanges(queue *[]func()) {
	for i := 0; i < len(*queue) && !g.stopFrame; i++ { // A change can add another one.
		(*queue)[i]()
	}
	*queue = nil
}

// setScene makes sc the current scene, starting from the next frame.
func (g *game) setScene(sc Scene) {
	g.scene = sc
	g.sceneLog = g.eng.log.Sub(sc.ID())
	g.sceneStart = time.Now()
	g.sceneFrame = 0
	g.scr = nil
	g.sceneCache.reset()
	clear(g.messages)
	g.nextFrameRuns = nil
	g.lastKbEvent, g.hasLastKbEvent = KeyboardEvent{}, false
	g.focusOwner = ""

	dim := "[adaptive]"
	if d, ok := sc.base().Dim(); ok {
		dim = d.String()
	}
	tbl := NewAsciiTable("ID", "Tags", "Visible", "Z-index", "Rect")
	for _, obj := range sc.base().objects.values() {
		tbl.AddRow(obj.ID(), strings.Join(obj.Tags(), ","), obj.IsVisible(), obj.Z(), obj.Rect())
	}
	g.eng.log.Tracef("Switching to scene %q %s with scene objects:\n%v", sc.ID(), dim, tbl)
}

func (g *game) updateStats(total, sys time.Duration, rendered int, force bool) {
	fps := 9999
	if total > 0 {
		fps = int(math.Round(float64(time.Second) / float64(total)))
	}
	g.fps = append(g.fps, fps)
	if len(g.fps) > fpsWindow {
		g.fps = g.fps[1:]
	}
	// Not on each frame, so that the numbers can be read on the screen.
	if g.sceneFrame == 0 || g.frame%3 == 0 || force {
		sorted := slices.Sorted(slices.Values(g.fps))
		g.eng.setStats(RenderStats{
			Frame:           g.frame,
			SceneFrame:      g.sceneFrame,
			FPS:             fps,
			AvgFPS:          average(sorted),
			Low1PctFPS:      average(sorted[:min(low1PctCount, len(sorted))]),
			UserTime:        total - sys,
			SysTime:         sys,
			Objects:         len(g.objs),
			RenderedObjects: rendered,
			kbEvent:         g.kbEvent,
			hasKbEvent:      g.hasKbEvent,
		})
	}
	if stats, ok := g.eng.RenderStats(); ok {
		for _, l := range copyOf(g.eng, &g.eng.listeners) {
			l.OnStats(stats)
		}
	}
}

func average(s []int) int {
	sum := 0
	for _, n := range s {
		sum += n
	}
	return sum / len(s)
}

func drawFPSOverlay(c *Canvas, stats RenderStats, camRect Rect) {
	const separator = "-----------+-------"
	lines := []string{
		fmt.Sprintf("%12s%-7d", "CURR FPS|", stats.FPS),
		fmt.Sprintf("%12s%-7d", "AVG FPS|", stats.AvgFPS),
		fmt.Sprintf("%12s%-7d", "AVG 1% FPS|", stats.Low1PctFPS),
		separator,
		fmt.Sprintf("%12s%-7s", "USR TIME|", fmt.Sprintf("%dms", stats.UserTime.Milliseconds())),
		fmt.Sprintf("%12s%-7s", "SYS TIME|", fmt.Sprintf("%dms", stats.SysTime.Milliseconds())),
		separator,
		fmt.Sprintf("%12s%-7d", "OBJ COUNT|", stats.Objects),
		fmt.Sprintf("%12s%-7d", "VIS COUNT|", stats.RenderedObjects),
	}
	for i, line := range lines {
		fg := ColorBlack
		if line == separator {
			fg = ColorWhite.Darker(0.3)
		}
		x := camRect.X + camRect.Width() - len(line)
		c.DrawPixels(StyledStringBg(line, fg, ColorWhite), x, camRect.Y+i, math.MaxInt)
	}
}

// ensureActive starts and activates o, if that was not done yet.
func ensureActive(o lifecycleObject) {
	switch o.State() {
	case StateInit:
		startObject(o)
		activateObject(o)
	case StateStarted, StateInactive:
		activateObject(o)
	case StateStopped:
		panic("ghostplay: a scene or a scene object that was stopped can't be used again")
	}
}

func ensureInactive(o lifecycleObject) {
	if o.State() == StateActive {
		deactivateObject(o)
	}
}

// ensureStopped deactivates and stops o. It does nothing if o was never started or is stopped.
func ensureStopped(o lifecycleObject) {
	ensureInactive(o)
	if s := o.State(); s == StateStarted || s == StateInactive {
		stopObject(o)
	}
}

func deactivateScene(sc Scene) {
	ensureInactive(sc)
	for _, obj := range sc.base().objects.values() {
		ensureInactive(obj)
	}
}

func stopScene(sc Scene) {
	for _, obj := range sc.base().objects.values() {
		ensureStopped(obj)
	}
	ensureStopped(sc)
}

// view is the position of the camera in the scene. It has the size of the terminal, and parts of
// it can be outside of the scene.
type view struct {
	x, y       int
	panX, panY float32 // How far the camera still has to move.
}

// center puts obj in the center.
func (v *view) center(obj Rect, termDim Dim) {
	v.x, v.y = obj.X-termDim.w/2, obj.Y-termDim.h/2
}

// track decides how far the camera has to move for obj.
func (v *view) track(cam *Camera, obj Rect, termDim Dim) {
	focus := NewRect(v.x, v.y, termDim)
	in := cam.FocusFrameInsets()
	if in.Horizontal() <= termDim.w { // Otherwise there is no space for the insets.
		focus.X += in.Left
		focus.dim.w -= in.Horizontal()
	}
	if in.Vertical() <= termDim.h {
		focus.Y += in.Top
		focus.dim.h -= in.Vertical()
	}

	if !focus.ContainsHor(obj) {
		v.panX = float32(obj.CenterX() - focus.CenterX())
	} else if cam.IsMinPanningX() {
		v.panX = 0
	}
	if !focus.ContainsVer(obj) {
		v.panY = float32(obj.CenterY() - focus.CenterY())
	} else if cam.IsMinPanningY() {
		v.panY = 0
	}
}

// pan moves the camera by one step.
func (v *view) pan(cam *Camera) {
	dx := round32(min(max(v.panX, -cam.PanningStepX()), cam.PanningStepX()))
	dy := round32(min(max(v.panY, -cam.PanningStepY()), cam.PanningStepY()))
	v.x += dx
	v.y += dy
	v.panX -= float32(dx)
	v.panY -= float32(dy)
}

// frame returns the part of the scene that is on the screen. If the terminal is bigger than the
// scene, it is the whole scene.
func (v *view) frame(scene Rect, termDim Dim) Rect {
	x := max(min(v.x, scene.dim.w-termDim.w), 0)
	y := max(min(v.y, scene.dim.h-termDim.h), 0)
	return scene.Intersect(NewRect(x, y, termDim))
}
