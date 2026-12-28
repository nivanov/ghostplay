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
	"strings"
	"testing"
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

func TestFrames(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		start := time.Now()
		var frames, sceneFrames []int64
		a := newActor("a", func(ctx SceneObjectContext) {
			frames = append(frames, ctx.Frame())
			sceneFrames = append(sceneFrames, ctx.SceneFrame())
			if got, want := ctx.FrameStart().Sub(start), time.Duration(ctx.Frame())*FrameTime; got != want {
				t.Errorf("frame %d was at %v, want %v", ctx.Frame(), got, want)
			}
			if ctx.GameStart() != start || ctx.SceneStart() != start {
				t.Errorf("GameStart = %v, SceneStart = %v, want %v", ctx.GameStart(), ctx.SceneStart(), start)
			}
			if got := ctx.Log().Category(); got != "root/s/a" {
				t.Errorf("log category is %q", got)
			}
			switch ctx.Frame() {
			case 1:
				dev.check(t, "first frame", 50, "@         ", "          ", "          ", "          ", "          ")
				dev.w = 4
			case 2:
				if ctx.Canvas().Dim() != MustDim(4, 5) || dev.title != "Test v1.0.0, 4x5" {
					t.Errorf("after a resize: canvas is %v, title is %q", ctx.Canvas().Dim(), dev.title)
				}
				ctx.ExitGame()
			}
		})
		a.render = func(ctx SceneObjectContext) { ctx.Canvas().DrawPixel(NewPixel('@', ColorRed), 0, 0, 0) }
		err := e.StartGame(newTestScene("s", a))
		checkSlice(t, "frames", frames, 0, 1, 2)
		checkSlice(t, "scene frames", sceneFrames, 0, 1, 2)
		return err
	})
}

func TestCallOrder(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		var calls []string
		newObj := func(id string, z int, visible bool) *actor {
			log := func(name string) func(SceneObjectContext) {
				return func(ctx SceneObjectContext) {
					if ctx.ID() != id || ctx.Owner().ID() != id || ctx.IsVisible() != visible {
						t.Errorf("%s of %s: ID = %s, Owner = %s, IsVisible = %t", name, id, ctx.ID(), ctx.Owner().ID(), ctx.IsVisible())
					}
					calls = append(calls, id+" "+name)
				}
			}
			a := newActor(id, log("update"))
			a.z, a.monitor, a.render = z, log("monitor"), log("render")
			a.shaders = []Shader{ShaderFunc(func(ctx SceneObjectContext, r Rect, inCamera bool) {
				if r != a.rect || inCamera != (id != "far") {
					t.Errorf("shader of %s: r = %v, inCamera = %t", id, r, inCamera)
				}
				log("shader")(ctx)
				if id == "far" {
					ctx.ExitGame()
				}
			})}
			a.SetVisible(visible)
			return a
		}
		top, hidden, low, far := newObj("top", 5, true), newObj("hidden", 1, false), newObj("low", 1, true), newObj("far", 9, true)
		far.rect.X = 50
		hidden.shaders = append(hidden.shaders, ShaderFunc(func(SceneObjectContext, Rect, bool) { t.Error("called after ExitGame") }))
		err := e.StartGame(newTestScene("s", top, hidden, low, far))
		want := "hidden update,low update,top update,far update," +
			"hidden monitor,low monitor,top monitor,far monitor," +
			"low render,top render," +
			"low shader,top shader,far shader"
		if got := strings.Join(calls, ","); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
		return err
	})
}

func TestKeyboardEvents(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		var events []KeyboardEvent
		start := time.Now()
		a := newActor("a", func(ctx SceneObjectContext) {
			if evt, ok := ctx.KeyboardEvent(); ok {
				events = append(events, evt)
				if !ctx.IsKeyPressed(evt.Key) || ctx.IsKeyPressed(KeyF1) {
					t.Error("IsKeyPressed is wrong")
				}
				ctx.ConsumeKeyboardEvent()
				if _, ok := ctx.KeyboardEvent(); ok {
					t.Error("the event was not consumed")
				}
			}
			switch ctx.Frame() {
			case 0, 1:
				dev.press("\r")
			case 3:
				dev.press("ab") // The last one wins.
			case 5:
				ctx.ExitGame()
			}
		})
		b := newActor("b", func(ctx SceneObjectContext) {
			if _, ok := ctx.KeyboardEvent(); ok {
				t.Error("b got a consumed event")
			}
		})
		err := e.StartGame(newTestScene("s", a, b))
		at := func(frame int) time.Time { return start.Add(time.Duration(frame) * FrameTime) }
		checkSlice(t, "events", events,
			KeyboardEvent{KeyEnter, false, 1, at(1), 0, time.Time{}},
			KeyboardEvent{KeyEnter, true, 2, at(2), 1, at(1)},
			KeyboardEvent{KeyLoB, false, 4, at(4), 2, at(2)},
		)
		return err
	})
}

func TestFocus(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		var got []string
		log := func(ctx SceneObjectContext) {
			dev.press("x")
			if _, ok := ctx.KeyboardEvent(); ok {
				got = append(got, ctx.ID())
			}
			if owner, ok := ctx.FocusOwner(); ctx.IsFocusOwner() != (ok && owner == ctx.ID()) {
				t.Errorf("FocusOwner = %q, but IsFocusOwner = %t for %q", owner, ctx.IsFocusOwner(), ctx.ID())
			}
		}
		script := step(
			nil,
			func(ctx SceneObjectContext) { ctx.AcquireFocus("b") }, // Both have it on this frame.
			func(ctx SceneObjectContext) { ctx.ReleaseFocus("a") }, // Ignored.
			func(ctx SceneObjectContext) { ctx.DeleteObject("b") },
			nil,
		)
		a := newActor("a", func(ctx SceneObjectContext) { log(ctx); script(ctx) })
		err := e.StartGame(newTestScene("s", a, newActor("b", log)))
		checkSlice(t, "receivers", got, "a", "b", "b", "b", "a", "a")
		return err
	})
}

func TestMessages(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		var got [][]any
		sender := newActor("sender", step(
			func(ctx SceneObjectContext) {
				ctx.SendMessage("receiver", 1, "two")
				ctx.SendMessage("receiver", 3)
				ctx.SendMessage("nobody", 4)
				e.SendMessage("receiver", 5)
			},
			nil,
			nil,
		))
		receiver := newActor("receiver", func(ctx SceneObjectContext) { got = append(got, ctx.ReceiveMessages()) })
		err := e.StartGame(newTestScene("s", sender, receiver))
		if len(got) != 3 || len(got[0]) != 0 || len(got[2]) != 0 {
			t.Fatalf("got %v", got)
		}
		checkSlice(t, "messages", got[1], any(1), "two", 3, 5)
		return err
	})
}

func TestObjects(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		var events []string
		ids := func(objs []SceneObject) string {
			var s []string
			for _, o := range objs {
				s = append(s, o.ID())
			}
			return strings.Join(s, ",")
		}
		check := func(ctx SceneObjectContext, want string) {
			t.Helper()
			if got := ids(ctx.Objects()); got != want {
				t.Errorf("frame %d: objects are %s, want %s", ctx.Frame(), got, want)
			}
		}
		added := newActor("added", nil)
		added.GameObject = NewGameObject("added", "tag")
		added.events = &events
		a := newActor("a", step(
			func(ctx SceneObjectContext) {
				ctx.AddObject(added)
				check(ctx, "a,b")
			},
			func(ctx SceneObjectContext) {
				check(ctx, "a,b,added")
				if got := ids(ctx.ObjectsWithAnyTag("x", "tag")); got != "added" {
					t.Errorf("ObjectsWithAnyTag returned %s", got)
				}
				if o, ok := ctx.Object("added"); !ok || o != added {
					t.Errorf("Object returned %v, %t", o, ok)
				}
				ctx.DeleteObject("added")
				ctx.DeleteObject("unknown")
				replacement := newActor("b", nil)
				replacement.events = &events
				ctx.DeleteObject("b")
				ctx.AddObject(replacement)
			},
			func(ctx SceneObjectContext) { check(ctx, "a,b") },
		))
		err := e.StartGame(newTestScene("s", a, newActor("b", nil)))
		checkSlice(t, "events", events,
			"added start", "added activate", "added deactivate", "added stop",
			"b start", "b activate", "b deactivate", "b stop")
		return err
	})
}

func TestSwitchScene(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		var events, trace []string
		newScene := func(id string, update func(SceneObjectContext)) Scene {
			obj := newActor(id+"-obj", func(ctx SceneObjectContext) {
				trace = append(trace, id)
				update(ctx)
			})
			obj.events = &events
			return eventScene{newTestScene(id, obj), &events}
		}
		visits := 0
		play := newScene("play", step(
			func(ctx SceneObjectContext) {
				if ctx.Frame() != 2 || !ctx.SceneStart().After(ctx.GameStart()) {
					t.Errorf("Frame = %d, SceneStart = %v", ctx.Frame(), ctx.SceneStart())
				}
				if v, _ := ctx.GameCache().Get("level"); v != 7 {
					t.Errorf("the game cache has level %v, want 7", v)
				}
				if _, ok := ctx.SceneCache().Get("temp"); ok {
					t.Error("the scene cache was not emptied")
				}
				if _, ok := ctx.GameCache().Get("lost"); ok {
					t.Error("a change after the switch was not dropped")
				}
				if len(ctx.ReceiveMessages()) != 0 {
					t.Error("messages were kept after the switch")
				}
				ctx.DeleteAndSwitchScene("title")
			},
		))
		title := newScene("title", func(ctx SceneObjectContext) {
			switch {
			case visits == 1 && ctx.SceneFrame() == 0:
				ctx.AddScene(newScene("unused", nil))
				ctx.DeleteScene("play") // Unknown, ignored.
				ctx.AddScene(play)
				ctx.SceneCache().Put("temp", 1)
			case visits == 1:
				ctx.GameCache().Put("level", 7)
				ctx.SendMessage("play-obj", "hi")
				ctx.RunNextFrame(func(SceneObjectContext) { t.Error("RunNextFrame should be dropped") })
				ctx.RunLater(time.Hour, func(ctx SceneObjectContext) {
					trace = append(trace, "later")
					ctx.RunLater(0, func(SceneObjectContext) { t.Error("a nested RunLater should be dropped") })
				})
				ctx.SwitchScene("play")
				ctx.GameCache().Put("lost", 1)
			default:
				ctx.ExitGame()
			}
		})
		titleBase := title.base()
		titleBase.AddObjects(newActor("counter", nil))
		counter, _ := titleBase.objects.get("counter")
		counter.(*actor).monitor = nil
		counter.(*actor).z = -1 // Updated first.
		counter.(*actor).update = func(ctx SceneObjectContext) {
			if ctx.SceneFrame() == 0 {
				visits++
			}
		}

		err := e.StartGame(title)
		checkSlice(t, "trace", trace, "title", "title", "later", "play", "title")
		checkSlice(t, "events", events,
			"title start", "title activate", "title-obj start", "title-obj activate",
			"title deactivate", "title-obj deactivate",
			"play start", "play activate", "play-obj start", "play-obj activate",
			"play-obj deactivate", "play-obj stop", "play deactivate", "play stop",
			"title activate", "title-obj activate",
			"title-obj deactivate", "title-obj stop", "title deactivate", "title stop")
		return err
	})
}

// TestSwitchWithNewObject adds an object on the frame of the switch. It should not be started
// until its scene is played again.
func TestSwitchWithNewObject(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		added := newActor("added", nil)
		first := newTestScene("first", newActor("a", func(ctx SceneObjectContext) {
			ctx.AddObject(added)
			ctx.SwitchScene("second")
		}))
		second := newTestScene("second", newActor("b", SceneObjectContext.ExitGame))
		err := e.StartGame(first, second)
		checkSlice(t, "events", *added.events)
		return err
	})
}

func TestRunLater(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		var got []string
		log := func(name string) func(SceneObjectContext) {
			return func(ctx SceneObjectContext) {
				if ctx.Owner() != nil || ctx.ID() != "" {
					t.Errorf("%s has the owner %q", name, ctx.ID())
				}
				got = append(got, name)
			}
		}
		a := newActor("a", step(
			func(ctx SceneObjectContext) {
				ctx.RunLater(2*FrameTime, log("later"))
				ctx.RunLater(0, func(ctx SceneObjectContext) {
					log("soon")(ctx)
					ctx.RunLater(0, log("nested"))
				})
				ctx.RunNextFrame(func(ctx SceneObjectContext) {
					log("next")(ctx)
					ctx.RunNextFrame(log("next again"))
				})
				got = append(got, "frame 0")
			},
			func(SceneObjectContext) { got = append(got, "frame 1") },
			func(SceneObjectContext) { got = append(got, "frame 2") },
		))
		err := e.StartGame(newTestScene("s", a))
		checkSlice(t, "calls", got, "frame 0", "soon", "next", "frame 1", "later", "nested", "next again", "frame 2")
		return err
	})
}

func TestGamePanics(t *testing.T) {
	tests := map[string]func(ctx SceneObjectContext){
		"duplicate object":      func(ctx SceneObjectContext) { ctx.AddObject(newActor("a", nil)) },
		"adding current scene":  func(ctx SceneObjectContext) { ctx.AddScene(newTestScene("s")) },
		"duplicate scene":       func(ctx SceneObjectContext) { ctx.AddScene(newTestScene("other")) },
		"deleting current":      func(ctx SceneObjectContext) { ctx.DeleteScene("s") },
		"unknown scene":         func(ctx SceneObjectContext) { ctx.SwitchScene("x") },
		"switch to deleted":     func(ctx SceneObjectContext) { ctx.DeleteAndSwitchScene("s") },
		"no collision shape":    func(ctx SceneObjectContext) { ctx.Collisions() },
		"adding stopped object": func(ctx SceneObjectContext) { ctx.DeleteObject("a"); ctx.AddObject(ctx.Owner()) },
	}
	for name, f := range tests {
		playTest(t, func(e *Engine, _ *gameDevice) error {
			b := newActor("b", nil)
			expectPanic(t, name, func() {
				e.StartGame(newTestScene("s", newActor("a", step(f, nil)), b), newTestScene("other", newActor("c", nil)))
			})
			if b.State() != StateStopped {
				t.Errorf("%s: objects were not stopped after the panic", name)
			}
			return nil
		})
	}
}

func TestCollisions(t *testing.T) {
	playTest(t, func(e *Engine, _ *gameDevice) error {
		newObj := func(id string, x, z int) *actor {
			a := newActor(id, nil)
			a.rect, a.z, a.collidable = NewRect(x, 0, MustDim(3, 1)), z, true
			return a
		}
		me, near, high, far := newObj("me", 0, 0), newObj("near", 2, 1), newObj("high", 1, 2), newObj("far", 3, 1)
		hidden, soft := newObj("hidden", 0, 1), newObj("soft", 0, 1)
		hidden.SetVisible(false)
		soft.collidable = false
		me.update = func(ctx SceneObjectContext) {
			checkSlice(t, "Collisions", ctx.Collisions(), SceneObject(near), SceneObject(high))
			checkSlice(t, "Collisions with z", ctx.Collisions(1, 5), SceneObject(near))
			checkSlice(t, "CollisionsWith", ctx.CollisionsWith(NewRect(2, 0, MustDim(1, 1))), SceneObject(me), SceneObject(near), SceneObject(high))
			checkSlice(t, "CollisionsWith nothing", ctx.CollisionsWith(NewRect(0, 3, MustDim(1, 1))))
			ctx.ExitGame()
		}
		return e.StartGame(newTestScene("s", me, near, high, far, hidden, soft))
	})
}

func TestCameraTracking(t *testing.T) {
	playTest(t, func(e *Engine, dev *gameDevice) error {
		var frames []int
		a := newActor("a", nil)
		a.rect = NewRect(10, 2, MustDim(1, 1))
		a.update = func(ctx SceneObjectContext) {
			frames = append(frames, ctx.CameraFrame().X)
			switch ctx.Frame() {
			case 0:
				a.rect.X = 16
			case 4:
				ctx.Camera().SetFocusTrackID("")
				a.rect.X = 0
			case 6:
				ctx.ExitGame()
			}
		}
		sc := NewScene("s", MustDim(30, 5), testBgPx, a)
		sc.Camera().SetFocusTrackID("a")
		err := e.StartGame(sc)
		// The terminal has 10 columns. The camera moves until column 16 is visible.
		checkSlice(t, "camera", frames, 5, 5, 6, 7, 7, 7, 7)
		return err
	})
}

func TestViewPan(t *testing.T) {
	termDim := MustDim(10, 10)
	obj := NewRect(20, 0, MustDim(1, 1))
	run := func(set func(*Camera)) view {
		cam := newCamera()
		set(cam)
		var v view
		for range 100 {
			v.track(cam, obj, termDim)
			v.pan(cam)
		}
		return v
	}
	tests := []struct {
		name string
		set  func(*Camera)
		x    int
	}{
		{"minimal", func(*Camera) {}, 11},
		{"to the center", func(c *Camera) { c.SetMinPanningX(false) }, 16},
		{"insets", func(c *Camera) { c.SetFocusFrameInsets(NewInsets(3, 0)) }, 14},
		{"insets that don't fit", func(c *Camera) { c.SetFocusFrameInsets(NewInsets(6, 0)) }, 11},
		{"big step", func(c *Camera) { c.SetPanningStepX(5) }, 15},
	}
	for _, tt := range tests {
		if v := run(tt.set); v.x != tt.x || v.y != 0 {
			t.Errorf("%s: camera is at (%d, %d), want (%d, 0)", tt.name, v.x, v.y, tt.x)
		}
	}
}

func TestViewFrame(t *testing.T) {
	scene := NewRect(0, 0, MustDim(20, 10))
	tests := []struct {
		x, y int
		term Dim
		want Rect
	}{
		{3, 4, MustDim(5, 5), NewRect(3, 4, MustDim(5, 5))},
		{-3, -4, MustDim(5, 5), NewRect(0, 0, MustDim(5, 5))},
		{100, 7, MustDim(5, 5), NewRect(15, 5, MustDim(5, 5))},
		{3, 3, MustDim(30, 5), NewRect(0, 3, MustDim(20, 5))},
		{-9, 3, MustDim(30, 30), scene},
	}
	for _, tt := range tests {
		v := view{x: tt.x, y: tt.y}
		if got := v.frame(scene, tt.term); got != tt.want {
			t.Errorf("(%d, %d) on %v: got %v, want %v", tt.x, tt.y, tt.term, got, tt.want)
		}
	}
}
