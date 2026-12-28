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
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nivanov/ghostplay/internal/term"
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

// gameDevice is a [fakeDevice] with a keyboard and a title.
type gameDevice struct {
	fakeDevice
	keys  chan rune
	title string
	close func() error
}

func newGameDevice(w, h int) *gameDevice {
	d := &gameDevice{fakeDevice: fakeDevice{w: w, h: h}, keys: make(chan rune, 100)}
	d.close = sync.OnceValue(func() error { close(d.keys); return nil })
	return d
}

func (d *gameDevice) SetTitle(title string) error { d.title = title; return nil }
func (d *gameDevice) Close() error                { return d.close() }

func (d *gameDevice) ReadChar(timeout time.Duration) (rune, error) {
	var expired <-chan time.Time
	if timeout > 0 {
		expired = time.After(timeout)
	}
	select {
	case ch, ok := <-d.keys:
		if !ok {
			return 0, io.EOF
		}
		return ch, nil
	case <-expired:
		return 0, term.ErrTimeout
	}
}

func (d *gameDevice) press(codes string) {
	for _, ch := range codes {
		d.keys <- ch
	}
}

// newTestEngine returns an engine for a w x h terminal. The caller has to close it.
func newTestEngine(t *testing.T, w, h int) (*Engine, *gameDevice) {
	t.Helper()
	dev := newGameDevice(w, h)
	log, _ := newTestLog()
	e, err := newEngine(NewGameInfo("Test"), newTerminal(dev, ColorBlack), log, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return e, dev
}

// playTest plays a game on a 10x5 terminal with a fake clock, and fails if it takes too long.
func playTest(t *testing.T, f func(e *Engine, dev *gameDevice) error) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		e, dev := newTestEngine(t, 10, 5)
		defer e.Close()
		timeout := time.AfterFunc(time.Hour, func() {
			t.Error("the game didn't end")
			e.ExitGame()
		})
		defer timeout.Stop()
		if err := f(e, dev); err != nil {
			t.Error(err)
		}
	})
}

// actor is a scene object with functions that tests can set. It logs its lifecycle.
type actor struct {
	testObject
	update  func(ctx SceneObjectContext)
	monitor func(ctx SceneObjectContext)
	render  func(ctx SceneObjectContext)
	shaders []Shader
	events  *[]string
}

func newActor(id string, update func(ctx SceneObjectContext)) *actor {
	a := &actor{testObject: *newTestObject(id), update: update, events: new([]string)}
	a.rect = NewRect(0, 0, MustDim(1, 1))
	return a
}

func call(f func(SceneObjectContext), ctx SceneObjectContext) {
	if f != nil {
		f(ctx)
	}
}

func (a *actor) Update(ctx SceneObjectContext)  { call(a.update, ctx) }
func (a *actor) Monitor(ctx SceneObjectContext) { call(a.monitor, ctx) }
func (a *actor) Render(ctx SceneObjectContext)  { call(a.render, ctx) }
func (a *actor) Shaders() []Shader              { return a.shaders }
func (a *actor) event(name string)              { *a.events = append(*a.events, a.ID()+" "+name) }
func (a *actor) OnStart()                       { a.event("start") }
func (a *actor) OnActivate()                    { a.event("activate") }
func (a *actor) OnDeactivate()                  { a.event("deactivate") }
func (a *actor) OnStop()                        { a.event("stop") }

// eventScene logs its lifecycle.
type eventScene struct {
	*BaseScene
	events *[]string
}

func (s eventScene) event(name string) { *s.events = append(*s.events, s.ID()+" "+name) }
func (s eventScene) OnStart()          { s.event("start") }
func (s eventScene) OnActivate()       { s.event("activate") }
func (s eventScene) OnDeactivate()     { s.event("deactivate") }
func (s eventScene) OnStop()           { s.event("stop") }

func newTestScene(id string, objs ...SceneObject) *BaseScene {
	return NewScene(id, Dim{}, testBgPx, objs...)
}

func checkSlice[T comparable](t *testing.T, name string, got []T, want ...T) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

// step returns an update function that calls the function for the frame of the scene, and ends the
// game after the last one.
func step(fs ...func(ctx SceneObjectContext)) func(ctx SceneObjectContext) {
	return func(ctx SceneObjectContext) {
		if i := int(ctx.SceneFrame()); i < len(fs) {
			call(fs[i], ctx)
		} else {
			ctx.ExitGame()
		}
	}
}

func TestReadKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tests := []struct {
			codes string
			want  []KeyboardKey
		}{
			{"a", []KeyboardKey{KeyLoA}},
			{"A?", []KeyboardKey{KeyUpA, KeyQuestion}},
			{"\x1b", []KeyboardKey{KeyEsc}},
			{"\x1b[A\x1bOB", []KeyboardKey{KeyUp, KeyDown}},
			{"\x1b[1;5Cq", []KeyboardKey{KeyCtrlRight, KeyLoQ}},
			{"\x1b[24~", []KeyboardKey{KeyF12}},
			{"\x1b[", []KeyboardKey{KeyUnknown}},
			{"ж", []KeyboardKey{KeyUnknown}},
		}
		for _, tt := range tests {
			dev := newGameDevice(1, 1)
			dev.press(tt.codes)
			for _, want := range tt.want {
				if got, err := readKey(dev); err != nil || got != want {
					t.Errorf("%q: got %v and error %v, want %v", tt.codes, got, err, want)
				}
			}
			if len(dev.keys) != 0 {
				t.Errorf("%q: %d characters are left", tt.codes, len(dev.keys))
			}
			dev.Close()
			if _, err := readKey(dev); err != io.EOF {
				t.Errorf("got error %v, want io.EOF", err)
			}
		}
	})
}

func TestKeyCodes(t *testing.T) {
	for key := range KeyboardKey(numKeyboardKeys) {
		for _, code := range key.info().codes {
			if n := len([]rune(code)); n > maxKeyCode {
				t.Errorf("the code of %v has %d characters, more than maxKeyCode", key, n)
			}
		}
	}
}

// TestEngineFiles is the port of homeFileTest.
func TestEngineFiles(t *testing.T) {
	e, _ := newTestEngine(t, 2, 2)
	file, err := e.HomeFile("fs/test")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(e.home, "data", "fs", "test"); file != want {
		t.Errorf("HomeFile = %q, want %q", file, want)
	}
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Error(err)
	}
	dir, err := e.HomeDir("saves/old")
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Errorf("HomeDir didn't create the folder: %v", err)
	}
	for _, path := range []string{"", "../x", "/x", "a/../../x"} {
		if _, err := e.HomeFile(path); err == nil {
			t.Errorf("HomeFile should fail for %q", path)
		}
		if _, err := e.HomeDir(path); err == nil {
			t.Errorf("HomeDir should fail for %q", path)
		}
	}

	temp, err := e.TempFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(temp, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(e.Close(), e.Close()); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(temp); !os.IsNotExist(err) {
		t.Errorf("Close should delete temporary files, got %v", err)
	}
	if _, err := os.Stat(file); err != nil {
		t.Error("Close should keep other files")
	}
}

func TestNewEngineErrors(t *testing.T) {
	if _, err := NewEngine(NewGameInfo("?!")); err == nil {
		t.Error("NewEngine should fail for a name without letters and digits")
	}
}

func TestStartGameErrors(t *testing.T) {
	quit := func(id string) Scene { return newTestScene(id, newActor("a", SceneObjectContext.ExitGame)) }
	tests := []struct {
		name string
		play func(e *Engine, dev *gameDevice) error
		want string
	}{
		{"no scenes", func(e *Engine, _ *gameDevice) error { return e.StartGame() }, "at least one scene"},
		{"no scenes with a start scene", func(e *Engine, _ *gameDevice) error { return e.StartGameAt("a") }, "at least one scene"},
		{"duplicate scene", func(e *Engine, _ *gameDevice) error { return e.StartGame(quit("s"), quit("s")) }, "duplicate"},
		{"unknown scene", func(e *Engine, _ *gameDevice) error { return e.StartGameAt("x", quit("s")) }, "no scene"},
		{"empty scene", func(e *Engine, _ *gameDevice) error { return e.StartGame(newTestScene("s")) }, "no objects"},
		{"low terminal", func(e *Engine, _ *gameDevice) error {
			e.info.MinDim = MustDim(8, 6)
			return e.StartGame(quit("s"))
		}, "too small"},
		{"second start", func(e *Engine, _ *gameDevice) error {
			return errors.Join(e.StartGame(quit("s")), e.StartGame(quit("s")))
		}, "already started"},
		{"no output", func(e *Engine, dev *gameDevice) error {
			dev.outErr = errors.New("no output")
			return e.StartGame(newTestScene("s", newActor("a", nil)))
		}, "no output"},
	}
	for _, tt := range tests {
		playTest(t, func(e *Engine, dev *gameDevice) error {
			if err := tt.play(e, dev); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("%s: got error %v, want %q", tt.name, err, tt.want)
			}
			return nil
		})
	}
}

func TestStartGameAt(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		first := newTestScene("first", newActor("a", nil))
		second := newTestScene("second", newActor("a", SceneObjectContext.ExitGame))
		return e.StartGameAt("second", first, second)
	})
}

func TestPauseGame(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		var frames []time.Time
		a := newActor("a", func(ctx SceneObjectContext) {
			frames = append(frames, ctx.FrameStart())
			if ctx.Frame() < 2 {
				e.PauseGame()
			}
			if ctx.Frame() == 2 {
				ctx.ExitGame()
			}
		})
		go func() {
			for range 2 {
				time.Sleep(time.Minute)
				if !e.IsGamePaused() {
					t.Error("the game should be paused")
				}
				e.ResumeGame()
			}
		}()
		err := e.StartGame(newTestScene("s", a))
		if len(frames) != 3 || frames[1].Sub(frames[0]) != time.Minute || frames[2].Sub(frames[1]) != time.Minute {
			t.Errorf("frames were at %v", frames)
		}
		return err
	})
}

func TestExitPausedGame(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		e.PauseGame()
		time.AfterFunc(time.Second, e.ExitGame)
		return e.StartGame(newTestScene("s", newActor("a", nil)))
	})
}

// testInput returns the given keys, one on each frame. 0 is no key.
type testInput struct{ keys []KeyboardKey }

func (in *testInput) Poll(ctx InputContext) (KeyboardKey, bool) {
	if ctx.Frame() >= int64(len(in.keys)) {
		return 0, false
	}
	key := in.keys[ctx.Frame()]
	return key, key != 0
}

func TestInput(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		var got []KeyboardKey
		a := newActor("a", func(ctx SceneObjectContext) {
			evt, _ := ctx.KeyboardEvent()
			got = append(got, evt.Key)
			if ctx.Frame() == 4 {
				ctx.ExitGame()
			}
		})
		first := &testInput{[]KeyboardKey{KeyUp, 0, KeyCtrlH}}
		second := &testInput{[]KeyboardKey{KeyDown, KeyDown}}
		removed := &testInput{[]KeyboardKey{0, 0, 0, KeyEsc}}
		for _, in := range []Input{removed, first, first, second} {
			e.AddInput(in)
		}
		e.RemoveInput(removed)
		dev.press("x")
		synctest.Wait()
		err := e.StartGame(newTestScene("s", a))
		checkSlice(t, "keys", got, KeyUp, KeyDown, KeyBackspace, 0, 0)
		return err
	})
}

type statsListener struct{ stats []RenderStats }

func (l *statsListener) OnStats(s RenderStats) { l.stats = append(l.stats, s) }

func TestRenderStats(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		l := &statsListener{}
		e.AddStatsListener(l)
		a := newActor("a", func(ctx SceneObjectContext) {
			if _, ok := ctx.RenderStats(); ok != (ctx.Frame() > 0) {
				t.Errorf("frame %d: RenderStats returned %t", ctx.Frame(), ok)
			}
			time.Sleep(10 * time.Millisecond) // The clock is fake, so this is exact.
			switch ctx.Frame() {
			case 6:
				e.RemoveStatsListener(l)
			case 7:
				ctx.ExitGame()
			}
		})
		hidden := newActor("hidden", nil)
		hidden.SetVisible(false)
		outside := newActor("outside", nil)
		outside.rect.X = 100
		err := e.StartGame(newTestScene("s", a, hidden, outside))

		var frames []int64
		for _, s := range l.stats {
			frames = append(frames, s.Frame)
			if s.FPS != 100 || s.AvgFPS != 100 || s.Low1PctFPS != 100 {
				t.Errorf("FPS = %d, AvgFPS = %d, Low1PctFPS = %d", s.FPS, s.AvgFPS, s.Low1PctFPS)
			}
			if s.UserTime != 10*time.Millisecond || s.SysTime != 0 || s.Objects != 3 || s.RenderedObjects != 1 {
				t.Errorf("wrong stats: %+v", s)
			}
		}
		checkSlice(t, "frames", frames, 0, 0, 0, 3, 3, 3)
		return err
	})
}

func TestLow1PctFPS(t *testing.T) {
	e, _ := newTestEngine(t, 1, 1)
	defer e.Close()
	g := newGame(e)
	for i := range 600 {
		d := 10 * time.Millisecond
		if i < 50 || i >= 595 { // The first 50 are not in the last 500.
			d = 100 * time.Millisecond
		}
		g.updateStats(d, 0, 0, true)
	}
	if s, _ := e.RenderStats(); s.Low1PctFPS != 10 || s.AvgFPS != 99 || s.FPS != 10 {
		t.Errorf("Low1PctFPS = %d, AvgFPS = %d, FPS = %d", s.Low1PctFPS, s.AvgFPS, s.FPS)
	}
	if len(g.fps) != fpsWindow {
		t.Errorf("%d frames are kept, want %d", len(g.fps), fpsWindow)
	}
}

func TestHotkeys(t *testing.T) {
	t.Chdir(t.TempDir())
	playTest(t, func(e *Engine, dev *gameDevice) error {
		dev.w, dev.h = 21, 9
		var rows []string
		row := func(SceneObjectContext) { rows = append(rows, string(dev.chars.Row(0))) }
		a := newActor("a", step(
			func(SceneObjectContext) { dev.press("\x11") }, // Ctrl-Q.
			nil,
			row,
			func(SceneObjectContext) { dev.press("\x11") },
			nil,
			row,
			func(SceneObjectContext) { e.EnableCtrlFPS(false); dev.press("\x11") },
			nil,
			row,
			func(SceneObjectContext) { dev.press("\x1b[24~") }, // F12.
			nil,
		))
		a.render = func(ctx SceneObjectContext) { ctx.Canvas().DrawPixel(NewPixel('@', ColorRed), 0, 0, 0) }
		if err := e.StartGame(newTestScene("s", a)); err != nil {
			return err
		}
		blank := "@" + strings.Repeat(" ", 20)
		checkSlice(t, "first row", rows, "@    CURR FPS|9999   ", blank, blank)

		files, err := filepath.Glob("ghostplay-screenshot-*.xp")
		if err != nil || len(files) != 1 {
			t.Fatalf("screenshots: %v, error %v", files, err)
		}
		img, err := LoadImage(os.DirFS("."), files[0])
		if err != nil {
			t.Fatal(err)
		}
		if img.Dim() != MustDim(21, 9) || img.Pixel(0, 0).Char != '@' {
			t.Errorf("wrong screenshot:\n%v", img)
		}
		return nil
	})
}
