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
	"path/filepath"
	"strings"
	"sync"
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

// sceneRun plays the scenes of a game without an engine, one frame at a time.
type sceneRun struct {
	gp.SceneObjectContext
	t      testing.TB
	game   *game
	dim    gp.Dim
	scenes map[string]gp.Scene
	id     string // Of the current scene.
	next   string
	gone   []string
	canvas *gp.Canvas
	key    gp.KeyboardKey
	now    time.Time
	frames int64
	exited bool
}

var sceneSounds = sync.OnceValues(func() (*audio, error) {
	a, err := newAudio(false)
	if err == nil {
		a.gain = 0
	}
	return a, err
})

func newSceneGame(t testing.TB) *game {
	t.Helper()
	snd, err := sceneSounds()
	if err != nil {
		t.Fatal(err)
	}
	return newGame(loadSave(filepath.Join(t.TempDir(), "save.json"), gp.RootLog()), snd, 7, gp.RootLog())
}

func newSceneRun(t testing.TB, g *game, w, h int) *sceneRun {
	r := &sceneRun{t: t, game: g, dim: gp.MustDim(w, h), scenes: map[string]gp.Scene{}, now: time.Unix(1000, 0)}
	title := newTitleScene(g)
	r.AddScene(title)
	r.id = title.ID()
	title.OnActivate()
	return r
}

func sceneObjects(s gp.Scene) []gp.SceneObject {
	switch s := s.(type) {
	case *titleScene:
		return s.objs
	case *playScene:
		return s.objs
	case *endScene:
		return s.objs
	}
	return nil
}

func (r *sceneRun) Canvas() *gp.Canvas            { return r.canvas }
func (r *sceneRun) CameraFrame() gp.Rect          { return gp.NewRect(0, 0, r.dim) }
func (r *sceneRun) Frame() int64                  { return r.frames }
func (r *sceneRun) FrameStart() time.Time         { return r.now }
func (r *sceneRun) HasKeyReleases() bool          { return false }
func (r *sceneRun) AddScene(s gp.Scene)           { r.scenes[s.ID()] = s }
func (r *sceneRun) SwitchScene(id string)         { r.next = id }
func (r *sceneRun) DeleteScene(id string)         { r.gone = append(r.gone, id) }
func (r *sceneRun) ExitGame()                     { r.exited = true }
func (r *sceneRun) IsKeyDown(gp.KeyboardKey) bool { return false }
func (r *sceneRun) LastKeyDown(...gp.KeyboardKey) (gp.KeyboardKey, bool) {
	return gp.KeyUnknown, false
}
func (r *sceneRun) DeleteAndSwitchScene(id string) {
	r.gone, r.next = append(r.gone, r.id), id
}
func (r *sceneRun) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: r.key}, r.key != gp.KeyUnknown
}

// frame plays one frame with a key.
func (r *sceneRun) frame(key gp.KeyboardKey) {
	r.key = key
	r.frames++
	r.now = r.now.Add(gp.FrameTime)
	r.canvas = gp.NewCanvas(r.dim, gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorBlack))
	objs := sceneObjects(r.scenes[r.id])
	for _, o := range objs {
		o.Update(r)
	}
	for _, o := range objs {
		if o.IsVisible() {
			o.Render(r)
		}
	}
	for _, o := range objs {
		for _, sh := range o.Shaders() {
			sh.Render(r, o.Rect(), true)
		}
	}
	if r.next != "" {
		for _, id := range r.gone {
			delete(r.scenes, id)
		}
		r.id, r.next, r.gone = r.next, "", nil
		s, ok := r.scenes[r.id]
		if !ok {
			r.t.Fatalf("no scene %q", r.id)
		}
		s.(interface{ OnActivate() }).OnActivate()
	}
}

func (r *sceneRun) wait(frames int) {
	for range frames {
		r.frame(gp.KeyUnknown)
	}
}

// press waits until the screen takes keys, and presses one.
func (r *sceneRun) press(key gp.KeyboardKey) {
	r.wait(sceneQuiet + 1)
	r.frame(key)
	r.wait(1)
}

func (r *sceneRun) text() string {
	var sb strings.Builder
	for y := range r.canvas.Height() {
		for x := range r.canvas.Width() {
			sb.WriteRune(r.canvas.ZPixel(x, y).Px.Char)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (r *sceneRun) want(parts ...string) {
	r.t.Helper()
	text := r.text()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			r.t.Fatalf("%q is not on the screen:\n%s", p, text)
		}
	}
}

func (r *sceneRun) play() *playScene {
	r.t.Helper()
	s, ok := r.scenes[r.id].(*playScene)
	if !ok {
		r.t.Fatalf("scene %q is not the game", r.id)
	}
	return s
}

// until plays frames until done is true.
func (r *sceneRun) until(limit int, what string, done func() bool) {
	r.t.Helper()
	for range limit {
		if done() {
			return
		}
		r.frame(gp.KeyUnknown)
	}
	r.t.Fatalf("no %s after %d frames:\n%s", what, limit, r.text())
}

// sceneBoss plays frames until the boss of the stage is there.
func sceneBoss(r *sceneRun, p *playScene) {
	r.t.Helper()
	r.until(8*gp.FPS, "boss", func() bool { return p.intro > 0 })
}

func TestSceneRunFromTitleToEnd(t *testing.T) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, 96, 40)
	r.wait(3 * gp.FPS)
	r.want("Enter  start", "High score 0", "Space  fire on/off")

	r.press(gp.KeyEnter)
	p := r.play()
	r.wait(2 * gp.FPS)
	r.want("STAGE 1", "SPARKS", "┻┻┻")
	if p.w.time < 2*gp.FPS*ticksPerFrame-4 {
		t.Errorf("%d ticks after 2 seconds", p.w.time)
	}

	// A lost life.
	p.w.skiff.safe = 0
	p.w.enemyShots = []shot{{pos: vec{p.w.skiff.x, toFix(skiffY)}}}
	r.until(10, "lost skiff", func() bool { return !p.w.skiff.alive })
	if p.hold == 0 {
		t.Error("no standstill")
	}
	time := p.w.time
	r.wait(lostHold)
	if p.w.time != time {
		t.Errorf("the world moved %d ticks in the standstill", p.w.time-time)
	}
	r.until(5*gp.FPS, "new skiff", func() bool { return p.w.skiff.alive })

	// Pause.
	r.frame(gp.KeyLoP)
	time = p.w.time
	r.wait(gp.FPS)
	r.want("PAUSED")
	if p.w.time != time || !p.look.paused {
		t.Errorf("the pause moved: %d ticks, weather paused %v", p.w.time-time, p.look.paused)
	}
	r.frame(gp.KeyLoP)

	// Title and continue.
	r.press(gp.KeyEsc)
	r.want("Enter  continue", "N  new game")
	if g.save.HighScore != p.w.score {
		t.Errorf("high score %d, score %d", g.save.HighScore, p.w.score)
	}
	r.press(gp.KeyEnter)
	if r.play() != p || !p.paused {
		t.Fatal("Enter didn't continue the same game, paused")
	}
	r.press(gp.KeyLoP)

	// Game over, and continue from the region.
	p.w.lives, p.w.skiff.safe = 1, 0
	p.w.score = 1234
	p.w.enemyShots = []shot{{pos: vec{p.w.skiff.x, toFix(skiffY)}}}
	r.until(10*gp.FPS, "end screen", func() bool { _, ok := r.scenes[r.id].(*endScene); return ok })
	r.wait(3 * gp.FPS)
	r.want("Score 1234", "Stage 1", "High score 1234", "continue at stage 1")
	if g.play != nil {
		t.Error("a lost game can't be continued from the title")
	}
	r.press(gp.KeyEnter)
	p = r.play()
	if p.number != 1 || p.w.score != 0 || p.w.lives != startLives {
		t.Errorf("continue: stage %d, %d points, %d lives", p.number, p.w.score, p.w.lives)
	}
	r.press(gp.KeyLoQ)
	if !r.exited {
		t.Error("Q didn't end the game")
	}
}

func TestSceneStagesGoOn(t *testing.T) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, 96, 40)
	g.first = 3 // A calm.
	r.press(gp.KeyEnter)
	p := r.play()
	if p.track() != trackCalm {
		t.Errorf("track %d in a calm", p.track())
	}
	r.until(60*gp.FPS, "stage 4", func() bool { return p.number == 4 })
	if g.save.BestRegion != 1 {
		t.Errorf("best region %d", g.save.BestRegion)
	}

	// A boss: the name in lightning, then the chain of explosions and the next region.
	st, err := loadStage(6)
	if err != nil {
		t.Fatal(err)
	}
	p.number = 6
	p.start(st, skiffState{lives: 2, score: 500})
	sceneBoss(r, p)
	r.wait(10)
	if p.look.script == nil || p.intro == 0 || p.track() != trackBoss {
		t.Error("no intro")
	}
	r.want("OLD KETTLE", "█")
	r.wait(introFrames)
	if p.look.script != nil {
		t.Error("the name stays")
	}
	p.w.phase, p.w.health = phWon, [2]int{}
	p.showEvent(newFieldView(96, 40), event{kind: evBossKilled, x: 48, y: 22, points: 5000})
	if len(p.look.fx.chains) == 0 {
		t.Error("no chain of explosions")
	}
	r.until(bossWait+5, "stage 7", func() bool { return p.number == 7 })
	if p.st.region != 2 || p.w.score != 500 || p.w.lives != 2 || g.save.BestRegion != 2 {
		t.Errorf("region %d, score %d, lives %d, best %d", p.st.region, p.w.score, p.w.lives, g.save.BestRegion)
	}
}

func TestSceneEnding(t *testing.T) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, 96, 40)
	g.first = lastStage
	r.press(gp.KeyEnter)
	p := r.play()
	p.w.phase, p.w.score = phWon, 99
	r.until(bossWait+5, "end screen", func() bool { _, ok := r.scenes[r.id].(*endScene); return ok })
	r.wait(sunRise)
	r.want("endless mode", "High score 99")
	r.press(gp.KeyEnter)
	p = r.play()
	if !p.isEndless || p.number != 1 || p.w.score != 99 {
		t.Errorf("endless %v, stage %d, score %d", p.isEndless, p.number, p.w.score)
	}
}

func TestSceneTitleChoices(t *testing.T) {
	g := newSceneGame(t)
	g.save.BestRegion = 4
	r := newSceneRun(t, g, 120, 45)
	r.press(gp.KeyLoR)
	r.want("region 2: Glass Shoals", "E  endless")
	r.press(gp.KeyEnter)
	if p := r.play(); p.number != 7 {
		t.Errorf("stage %d", p.number)
	}
	r.press(gp.KeyEsc)
	r.press(gp.KeyLoN)
	if p := r.play(); p.number != 7 || p.w.time > 10 {
		t.Errorf("N: stage %d, %d ticks", p.number, p.w.time)
	}
}

func TestSceneSlowMotion(t *testing.T) {
	g := newSceneGame(t)
	r := newSceneRun(t, g, 96, 40)
	r.press(gp.KeyEnter)
	p := r.play()
	r.wait(3)
	ticks := func() int {
		before := p.w.time
		r.wait(30)
		return p.w.time - before
	}
	if n := ticks(); n < 59 || n > 61 {
		t.Errorf("%d ticks in 30 frames", n)
	}
	// A bolt with many targets that doesn't jump yet.
	p.w.bolt = &boltRun{total: 6, targets: 6, timer: 1 << 30, from: vec{p.w.skiff.x, toFix(mastY)}}
	if n := ticks(); n < 18 || n > 22 {
		t.Errorf("%d ticks in 30 frames of slow motion", n)
	}
}

func TestSceneEveryEventHasALook(t *testing.T) {
	g := newSceneGame(t)
	s, err := newPlayScene(g, 1, false, skiffState{})
	if err != nil {
		t.Fatal(err)
	}
	view := newFieldView(96, 40)
	for k := eventKind(0); k <= evOver; k++ {
		_, silent := silentLooks[k]
		s.look.fx.clear()
		if !s.showEvent(view, event{kind: k, x: 48, y: 30, n: 2, points: 10}) {
			t.Errorf("event %d has no look and no reason", k)
		}
		if silent && len(s.look.fx.parts) > 0 {
			t.Errorf("event %d is silent and has particles", k)
		}
	}
}

func TestSceneOptions(t *testing.T) {
	o, err := parseOptions([]string{"-stage", "7", "-seed", "3", "-save", "x.json"})
	if err != nil || o != (options{7, 3, "x.json"}) {
		t.Errorf("%+v, %v", o, err)
	}
	if _, err := parseOptions([]string{"-stage", "31"}); err == nil {
		t.Error("stage 31 was taken")
	}
	g := newSceneGame(t)
	g.startAt(2)
	g.record(100)
	if fresh := loadSave(g.save.path, gp.RootLog()); g.save.path != "" || fresh.HighScore != 0 {
		t.Error("a game with -stage was saved")
	}
}

func TestSceneStatusLine(t *testing.T) {
	text := func(v hudValues, w int) (s string) {
		for _, span := range hudLine(v, w) {
			s += span.text
		}
		return s
	}
	v := hudValues{score: 99999999, high: 99999999, stage: 999, endless: true, sparks: 12, lives: maxLives, soundOff: true}
	got := text(v, fieldW)
	if n := len([]rune(got)); n > fieldW {
		t.Errorf("%d columns: %q", n, got)
	}
	for _, want := range []string{"99999999", "E999", "◆◆◆◆|◆◆◆◆◆|◆◆◆", "┻┻┻┻┻", "Sound off"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in %q", want, got)
		}
	}
	short := text(v, 60)
	if strings.Contains(short, "SCORE") || strings.Contains(short, "SPARKS") || !strings.Contains(short, "E999") {
		t.Errorf("without labels: %q", short)
	}
	if got := text(hudValues{stage: 30, sparks: 1}, fieldW); !strings.Contains(got, "STAGE 30") ||
		!strings.Contains(got, "SCORE 000000") || !strings.Contains(got, "◆···|·····|···") {
		t.Errorf("%q", got)
	}
}

func TestSceneBossCanBeReadWhenItCanBeHurt(t *testing.T) {
	g := newSceneGame(t)
	g.first = 6
	r := newSceneRun(t, g, 96, 40)
	r.press(gp.KeyEnter)
	p := r.play()
	sceneBoss(r, p)
	r.wait(introFrames)
	body := &p.w.parts[0]
	body.open = false
	p.show = func(*world) []event { return nil }
	r.wait(1)
	if strings.Contains(r.text(), "┌─") {
		t.Errorf("corners around a closed boss:\n%s", r.text())
	}
	body.open = true
	r.wait(1)
	r.want("┌─", "─┘")

	// A shot that the closed body stops leaves a dull spark.
	body.open = false
	p.look.fx.clear()
	gone := shot{pos: vec{body.pos.x, body.pos.y + toFix(body.h/2+2)}, vel: vec{y: -fixOne}}
	p.w.shots = nil
	p.bounced(newFieldView(96, 40), []shot{gone})
	if len(p.look.fx.parts) == 0 {
		t.Error("no spark")
	}
	body.open = true
	p.look.fx.clear()
	p.bounced(newFieldView(96, 40), []shot{gone})
	if len(p.look.fx.parts) != 0 {
		t.Error("a spark for a shot that does damage")
	}
}
