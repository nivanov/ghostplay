# GhostPlay manual for coding agents

GhostPlay is a Go engine for games in the terminal. The screen is a grid of colored characters, drawn 30 times per second. This file is for agents that build a game with it. It is based on the engine code and on the six large games in `games/`: Yam Digger, GoDash, BomberGo, DeepGo, SquallGo and GoBrothers.

- To change the engine itself, or to add code to this repository, also read `CLAUDE.md`. It has the rules for license headers, the logo comment, naming and dependencies.
- The doc comments in the code are complete and have samples. Use `go doc` for signatures, and this file for what to choose and what goes wrong.

## Setup

Go 1.27 or newer, no cgo. Always use the alias `gp`:

```go
import gp "github.com/nivanov/ghostplay"
```

In another module, run `go get github.com/nivanov/ghostplay`. For a local checkout, use `go mod edit -replace github.com/nivanov/ghostplay=/path/to/ghostplay` and then `go mod tidy`.

The games and examples are in the same module, so you can read them from any project:

```sh
GP=$(go list -m -f '{{.Dir}}' github.com/nivanov/ghostplay)   # The folder of the engine.
go doc github.com/nivanov/ghostplay                            # All names.
go doc github.com/nivanov/ghostplay Canvas.DrawImage           # One symbol.
go doc github.com/nivanov/ghostplay/prefabs/shaders            # One package.
```

`games/*` are `main` packages and can't be imported. Look in `prefabs` first, and copy from a game only what isn't there.

## Where things are

| Path | Content |
| --- | --- |
| `*.go` in the root | The engine, one flat package. The file name is the type name: `Canvas` is in `canvas.go`. |
| `engine.go`, `game_loop.go` | `Engine`, and the exact order of a frame |
| `scene_object.go`, `scene_object_context.go` | The two interfaces that you use most |
| `prefabs/shaders`, `prefabs/scenes`, `prefabs/particles` | Light, shock waves, fades and other shaders, logo scenes, particle effects, confetti |
| `prefabs/fonts` | 277 FIGlet fonts for titles. They add about 3 MB to the program. |
| `prefabs/images`, `prefabs/images/ani`, `prefabs/videos` | Ready-made art |
| `examples/*` | One small program for each feature |
| `games/snake`, `games/pong`, `games/bird`, `games/macarena` | Small games with one sprite for each thing, and with the light and effects of the large ones |
| `games/{yamdigger,godash,bombergo,deepgo,squallgo,gobrothers}` | Large games. Each has a `spec.md` with its rules, design and file list. |
| `internal/` | Terminal, audio, layout parser. Not for games. |

Don't read a large game from start to end: they have about 10,000 to 26,000 lines each. Use the [table of solutions](#find-a-solution-in-the-games).

## How the engine works

`Engine` plays one `Scene` at a time. A scene has `SceneObject`s. Most objects are sprites. Embed one and define `Update` or `Render` to add behavior.

The order of a frame:

1. The engine reads the key press of the frame, and calls functions from `RunLater` and `RunNextFrame`.
2. `Update` of all objects, then `Monitor` of all objects. Change state here, and don't draw.
3. The camera moves.
4. `Render` of the objects that are visible and overlap the camera frame. Draw here, and don't change state.
5. Shaders: first those of visible objects, then those of invisible ones. They read and replace pixels on the canvas.
6. Changes from `AddObject`, `DeleteObject` and the focus, then those from `AddScene`, `SwitchScene` and caches.
7. Only the characters that have changed are sent to the terminal.

Objects are called by z-index from low to high, and in the order they were added if it is the same. So add the object that runs the game logic first, with z-index 0, before those that draw.

| Concept | What to know |
| --- | --- |
| Coordinates | Characters, (0, 0) at the top left, y points down. A character is about twice as high as it is wide. |
| `Pixel` | Character, foreground, optional background. Without a background, the one below stays. `gp.XRayPixel` is transparent. |
| `Canvas` | A new pixel replaces the old one if its z-index is larger or equal. Drawing outside is ignored, but `ZPixel(x, y)` panics there. |
| `Image` | Never changes, so share it freely. Make it with `ImageFromLines(ArtLines(...), skin)`, or load `.xp`, `.csv` or `.txt` with `LoadImage`. |
| Scene size | `gp.Dim{}` is the size of the terminal and can change at any frame. A fixed size stays: a smaller terminal shows a part of it, and in a larger one it is centered. |
| Scene IDs | Unique in the game. `SwitchScene(id)` keeps the old scene, `DeleteAndSwitchScene(id)` deletes it. |
| Lifecycle | `OnStart`, `OnActivate`, `OnDeactivate`, `OnStop` on scenes and objects. They get no context. |
| Time | `ctx.FrameStart()` in place of `time.Now()`. Most effects count frames. |

## Choose a structure

**Small game, a few moving things:** one sprite for each thing, as in `games/snake`, `games/pong` and `games/bird`. Use `ImageSprite`, `AnimationSprite` and `ParticleSprite`. For collisions of sprites, set `Collidable: true` and call `ctx.Collisions()` in `Update`. It compares rectangles.

**Grid, levels, many things or rules:** use the structure of the six large games. They all have the same one, except that GoBrothers draws its light and effects in the sprite of the world and has no shaders:

```
keys -> control -> world.tick(action) -> []event -> sounds, particles, score
                        |
                        v
        one CanvasSprite draws the whole world -> light shader -> wave shader -> fades
```

1. **The world doesn't import the engine.** Rules, level parser, score, enemies and key logic are plain Go. Then tests run without a terminal, and bots can play thousands of ticks.
2. **The world is deterministic.** `newWorld(level, seed)` and `tick(action) []event`, with its own `rand.New(rand.NewPCG(seed, 0))`. The same seed and actions give the same result, so recorded wins are tests.
3. **Events connect rules and looks.** The world returns what happened, and the scene starts sounds and effects for it. Effects have their own random numbers and never change the world.
4. **Ticks are separate from frames.** Yam Digger has 18 ticks per second at normal speed, DeepGo 15, BomberGo, SquallGo and GoBrothers 60. GoDash changes the time of a tick with the cave. Except for BomberGo, SquallGo and GoBrothers, they run at most one tick per frame, so that the game slows down after a slow frame and doesn't jump, and drawing interpolates between the last two positions. GoBrothers runs 2 ticks in each frame, never more, and draws where things are.
5. **One sprite draws the world.** The large games have no sprite for each enemy or tile, and draw with a z-index for each layer. GoBrothers paints its layers in order into its own picture, and then writes that to the canvas.
6. **A plain `game` struct is shared between scenes** by pointer: score, lives, level, sounds, save file. None of the large games uses `GameCache`, `SendMessage`, `RunLater` or engine collisions.
7. **A new scene for each try** if the camera scrolls, with a new ID such as `round-7`. The size of a scene can't change, and the camera jumps to the tracked object only on the first frame. GoBrothers scrolls without the camera of the engine, so it keeps one play scene and makes a new world for each try.

Sizes that work:

| Game | Cell | Scene of the level | Smallest terminal | Camera |
| --- | --- | --- | --- | --- |
| Yam Digger | 2x2, actors 4x2 | size of the terminal, field of 100x32 in the center | 100x34 | no |
| GoDash | 4x2 | 160x46 | 80x24 | follows the player |
| BomberGo | 6x3 | 186x41 | 96x32 | follows the player |
| DeepGo | 4x2 | 120x42 | 80x24 | follows the player |
| SquallGo | no cells, 1 column and half a row for each dot | size of the terminal, field of 96x38 in the center | 96x40 | no |
| GoBrothers | 6x3 | size of the terminal, 16 to 32 tiles of the level in view | 96x41 | its own, rightward within a room except at a loop reset |

File names are nearly the same in these games: `main.go`, `world.go`, `control.go`, `camera.go`, `art.go`, `colors.go`, `*_sprite.go`, `light.go`, `effects.go`, `play_effects.go`, `play_scene.go`, `title_scene.go`, `hud.go`, `dialog.go`, `audio.go`. GoBrothers has `view.go` for its camera.

## Skeleton

A complete game with this structure: a world of ticks, a camera, a status line, pause, and a test without a terminal. Copy it, then replace the rules.

`world.go`:

```go
// world.go: the rules. No engine import, no clock, no global random numbers.
package main

import "math/rand/v2"

const (
	worldW, worldH = 40, 20 // In cells.
	ticksPerSecond = 15
	numCoins       = 5
)

type pos struct{ x, y int }

func (p pos) add(d pos) pos { return pos{p.x + d.x, p.y + d.y} }

type eventKind uint8

const (
	evStep eventKind = iota
	evCoin
	evWon
)

type event struct {
	kind eventKind
	at   pos
}

type world struct {
	player, prev pos // prev is where the player was before the last tick, for smooth drawing.
	coins        map[pos]bool
}

// newWorld returns the same world for the same seed.
func newWorld(seed uint64) *world {
	rng := rand.New(rand.NewPCG(seed, 0))
	w := &world{player: pos{1, 1}, prev: pos{1, 1}, coins: map[pos]bool{}}
	for len(w.coins) < numCoins {
		w.coins[pos{2 + rng.IntN(worldW-3), 2 + rng.IntN(worldH-3)}] = true
	}
	return w
}

func (w *world) isWall(p pos) bool {
	return p.x <= 0 || p.y <= 0 || p.x >= worldW-1 || p.y >= worldH-1
}

// tick moves the world forward by one step. dir is the zero value to stand still.
func (w *world) tick(dir pos) []event {
	w.prev = w.player
	next := w.player.add(dir)
	if dir == (pos{}) || w.isWall(next) {
		return nil
	}
	w.player = next
	events := []event{{evStep, next}}
	if w.coins[next] {
		delete(w.coins, next)
		events = append(events, event{evCoin, next})
		if len(w.coins) == 0 {
			events = append(events, event{evWon, next})
		}
	}
	return events
}
```

`main.go`:

```go
package main

import (
	"fmt"
	"math/rand/v2"
	"os"

	gp "github.com/nivanov/ghostplay"
)

func main() {
	if err := run(); err != nil { // Close has restored the terminal before this prints.
		fmt.Fprintln(os.Stderr, "coins:", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse flags and load levels and sounds here, before the engine takes the terminal.
	info := gp.NewGameInfo("Coins")
	info.MinDim = gp.MustDim(80, 24)
	eng, err := gp.NewEngine(info)
	if err != nil {
		return err
	}
	defer eng.Close()
	return eng.StartGame(newPlayScene(rand.Uint64()))
}
```

`play_scene.go`:

```go
// play_scene.go: keys, ticks, camera and drawing.
package main

import (
	"fmt"

	gp "github.com/nivanov/ghostplay"
)

const (
	cellW, cellH = 4, 2 // Characters per cell. 2:1 looks square in most terminal fonts.
	hudH         = 2

	actorZ = 1
	hudZ   = 10
)

var (
	bgPx    = gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorFromRGB(0x12101f))
	wallPx  = gp.NewPixelBg(' ', gp.ColorBlack, gp.ColorFromRGB(0x3a3460))
	coinArt = art("(())", gp.ColorGold1)
	heroArt = art(".oo.\n/||\\", gp.ColorWhite)
)

// art returns an image in which '.' is transparent.
func art(s string, fg gp.Color) *gp.Image {
	return gp.ImageFromLines(gp.ArtLines(s), func(ch rune, _, _ int) gp.Pixel {
		if ch == '.' {
			return gp.XRayPixel
		}
		return gp.NewPixel(ch, fg)
	})
}

type playScene struct {
	*gp.BaseScene
	world    *world
	dir      pos     // The player runs until another key is pressed, which works in all terminals.
	progress float32 // Part of the current tick that is over, from 0 to 1.
	paused   bool
	won      bool
	objs     []gp.SceneObject // Kept for tests.
}

func newPlayScene(seed uint64) *playScene {
	s := &playScene{world: newWorld(seed)}
	s.objs = []gp.SceneObject{
		gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC),
		gp.NewUpdateSprite(s.update), // Before the sprites that draw, so that they see the new state.
		&focusSprite{gp.NewBaseSceneObject("focus"), s},
		gp.NewCanvasSprite("field", s.drawField, nil),
		gp.NewCanvasSprite("hud", s.drawHUD, nil),
	}
	// hudH more rows, so that the status line never hides the last row of the world.
	s.BaseScene = gp.NewScene("play", gp.MustDim(worldW*cellW, worldH*cellH+hudH), bgPx, s.objs...)
	cam := s.Camera()
	cam.SetFocusTrackID("focus")
	cam.SetPanningStepX(2)
	cam.SetMinPanningX(false) // Go on until the player is in the center.
	cam.SetMinPanningY(false)
	return s
}

func (s *playScene) update(ctx gp.SceneObjectContext) {
	frame := ctx.CameraFrame()
	in := gp.NewInsets(frame.Width()/4, frame.Height()/4)
	s.Camera().SetFocusFrameInsets(in.WithBottom(in.Bottom + hudH))
	if ev, ok := ctx.KeyboardEvent(); ok {
		s.press(ev.Key)
	}
	if s.paused || s.won {
		return
	}
	if s.progress += float32(ticksPerSecond) / gp.FPS; s.progress < 1 {
		return
	}
	s.progress-- // At most one tick per frame.
	for _, e := range s.world.tick(s.dir) {
		if e.kind == evWon { // Start sounds and effects for events here.
			s.won, s.progress = true, 1 // Show the player in the last cell.
		}
	}
}

func (s *playScene) press(key gp.KeyboardKey) {
	switch key {
	case gp.KeyLeft, gp.KeyLoA, gp.KeyUpA:
		s.dir = pos{-1, 0}
	case gp.KeyRight, gp.KeyLoD, gp.KeyUpD:
		s.dir = pos{1, 0}
	case gp.KeyUp, gp.KeyLoW, gp.KeyUpW:
		s.dir = pos{0, -1}
	case gp.KeyDown, gp.KeyLoS, gp.KeyUpS:
		s.dir = pos{0, 1}
	case gp.KeyLoC, gp.KeyUpC:
		s.dir = pos{}
	case gp.KeyLoP, gp.KeyUpP:
		s.paused = !s.paused
	}
}

// heroPos returns where the player is drawn, between two cells during a tick.
func (s *playScene) heroPos() (x, y int) {
	a, b := s.world.prev, s.world.player
	return a.x*cellW + int(s.progress*float32((b.x-a.x)*cellW)), a.y*cellH + int(s.progress*float32((b.y-a.y)*cellH))
}

// focusSprite is the invisible object that the camera follows.
type focusSprite struct {
	gp.BaseSceneObject
	scene *playScene
}

func (f *focusSprite) Z() int { return 0 }
func (f *focusSprite) Rect() gp.Rect {
	x, y := f.scene.heroPos()
	return gp.NewRect(x, y, gp.MustDim(cellW, cellH))
}

func (s *playScene) drawField(ctx gp.SceneObjectContext) {
	c := ctx.Canvas()
	for x, y := range ctx.CameraFrame().Points() { // Only what is visible.
		if p := (pos{x / cellW, y / cellH}); p.y < worldH && s.world.isWall(p) {
			c.DrawPixel(wallPx, x, y, 0)
		}
	}
	for p := range s.world.coins {
		c.DrawImage(coinArt, p.x*cellW, p.y*cellH, 0)
	}
	x, y := s.heroPos()
	c.DrawImage(heroArt, x, y, actorZ)
}

// drawHUD draws relative to the camera frame, and in Render: in Update the frame is still the old one.
func (s *playScene) drawHUD(ctx gp.SceneObjectContext) {
	c, f := ctx.Canvas(), ctx.CameraFrame()
	bar := gp.NewRect(f.X, f.YMax()-hudH+1, gp.MustDim(f.Width(), hudH))
	c.FillRect(bar, hudZ, gp.SolidPixel(bgPx))
	text := fmt.Sprintf("Coins left %d   [P] Pause   [Q] Quit", len(s.world.coins))
	switch {
	case s.won:
		text = "You win!   [Q] Quit"
	case s.paused:
		text = "PAUSE   [P] Continue"
	}
	c.DrawPixels(gp.StyledString(text, gp.ColorWhite), bar.X+1, bar.Y+1, hudZ)
}
```

`play_scene_test.go`:

```go
package main

import (
	"strings"
	"testing"

	gp "github.com/nivanov/ghostplay"
)

// testContext has what the scene uses. All other methods panic, because the embedded interface is nil.
type testContext struct {
	gp.SceneObjectContext
	canvas *gp.Canvas
	camera gp.Rect
	key    gp.KeyboardKey
}

func (c *testContext) Canvas() *gp.Canvas   { return c.canvas }
func (c *testContext) CameraFrame() gp.Rect { return c.camera }
func (c *testContext) KeyboardEvent() (gp.KeyboardEvent, bool) {
	return gp.KeyboardEvent{Key: c.key}, c.key != gp.KeyUnknown
}

// frame plays one frame and returns the text on the screen.
func (c *testContext) frame(s *playScene, key gp.KeyboardKey) string {
	dim, _ := s.Dim()
	c.key, c.canvas = key, gp.NewCanvas(dim, s.BgPixel())
	for _, o := range s.objs {
		o.Update(c)
	}
	for _, o := range s.objs {
		if o.IsVisible() {
			o.Render(c)
		}
	}
	var sb strings.Builder
	for y := c.camera.Y; y <= c.camera.YMax(); y++ {
		for x := c.camera.X; x <= c.camera.XMax(); x++ {
			sb.WriteRune(c.canvas.ZPixel(x, y).Px.Char)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func TestPlay(t *testing.T) {
	s := newPlayScene(1)
	s.world.coins = map[pos]bool{{3, 1}: true}
	c := &testContext{camera: gp.NewRect(0, 0, gp.MustDim(80, 24))}
	screen := c.frame(s, gp.KeyRight)
	if !strings.Contains(screen, "Coins left 1") || !strings.Contains(screen, "(())") {
		t.Fatalf("no status line or coin:\n%s", screen)
	}
	for range gp.FPS {
		screen = c.frame(s, gp.KeyUnknown)
	}
	if !strings.Contains(screen, "You win!") {
		t.Errorf("the last coin doesn't win:\n%s", screen)
	}
}
```

## Keys

By default a terminal reports key presses, no releases, and repeats a held key only after a delay. The engine passes on only the last key of each frame. So you can't ask if a key is down, and two keys can't be held together. Choose one of these, or [held keys](#held-keys) for a game that needs them:

| Approach | Good for | Code |
| --- | --- | --- |
| The player runs until another key, a stop key or a wall | Mazes, chases | The skeleton, `games/bombergo/control.go` with turns that wait for the next corner |
| One step for each press, a held key is found by the time between its repeats | Puzzles | `games/godash/control.go`, which has both modes |
| The same key again stops | Arcade | `games/deepgo/control.go` |
| A short queue of keys for the next ticks | Ticks that are slower than frames | `addKey` in `games/yamdigger/play_scene.go` |

- Give the key code the time as an argument, so that tests can set it.
- Handle both cases of a letter: `gp.KeyLoP` and `gp.KeyUpP`.
- Ctrl-C doesn't end the program by itself. Every scene needs `gp.NewKeySprite(gp.SceneObjectContext.ExitGame, gp.KeyLoQ, gp.KeyUpQ, gp.KeyCtrlC)`.
- The engine uses Ctrl-Q (FPS overlay) and F12 (screenshot). Ctrl-H, Ctrl-I and Ctrl-M arrive as Backspace, Tab and Enter.
- A key that is held down goes on into the next scene. Wait for about half a second before a key ends a screen.
- While an object has the focus (`ctx.AcquireFocus(id)`), no other object gets keys, including the quit sprite. See `examples/textinput` and `examples/dialog`.

### Held keys

Shooters, platformers and other games where the player moves while a key is down can ask for key releases. This is optional, and works only in terminals with the Kitty keyboard protocol, such as iTerm2 3.5.6 or newer, kitty, Ghostty and WezTerm (where the user has to turn it on). It doesn't work in Terminal.app and `tmux`. So always write a fallback. Mazes, puzzles and turn-based games don't need this.

```go
info.KeyReleases = true // Before NewEngine.

func (s *playScene) Update(ctx gp.SceneObjectContext) {
	if ctx.HasKeyReleases() { // Ask on each frame: it is false until the first release.
		dx := 0
		switch key, _ := ctx.LastKeyDown(gp.KeyLeft, gp.KeyLoA, gp.KeyRight, gp.KeyLoD); key {
		case gp.KeyLeft, gp.KeyLoA:
			dx = -1
		case gp.KeyRight, gp.KeyLoD:
			dx = 1
		}
		s.move(dx, ctx.IsKeyDown(gp.KeySpace))
		return
	}
	// The fallback: one of the approaches in the table above.
}
```

- `LastKeyDown` returns the key that was pressed last. If Left and Right are both down, the newer one wins, and after its release the older one is back. Don't calculate `right - left`: then the player stops while both are down. For 8 directions, call it once for Left and Right and once for Up and Down.
- `IsKeyDown(gp.KeyLoA)` is also true with Shift, Ctrl or Caps Lock. There is no need to check `gp.KeyUpA` too.
- `KeyboardEvent` and `IsKeyPressed` work as before, including the repeats of held keys. Use them for menus and the quit key. For a jump or a single shot, keep `wasDown` and compare it with `IsKeyDown`.
- Use the fallback in `tmux`, which drops key releases. To test held keys, define `HasKeyReleases`, `IsKeyDown` and `LastKeyDown` in the test context, as in `examples/heldkeys/main_test.go`.
- `examples/heldkeys` is a small ship with both kinds of controls. It also shows if a terminal reports releases.
- In iTerm2, the setting "Apps can change how keys are reported" (Profiles > Keys) has to be on, which is the default.

## Camera, status line and dialogs

- Track an invisible object and never delete it. Set its `Rect` to where the player is drawn. See `camera.go` in GoDash, BomberGo and DeepGo.
- GoBrothers doesn't use the camera of the engine. Its world keeps the scroll position, and `view.go` turns it into whole characters once for the level and everything in it, so that nothing shakes against the ground.
- Good settings: a step of 2 columns and 1 row, `SetMinPanningX(false)`, `SetMinPanningY(false)`, and insets of a quarter of the frame, set again on each frame.
- Draw the status line and dialogs in `Render`, relative to `ctx.CameraFrame()`. In `Update` the frame is still the old one, and they would shake.
- Make the scene higher by the rows of the status line. Otherwise it always hides the last row of the level.
- `CenteredImageSprite` and `LayoutSprite` use the whole scene, so use them only in scenes that don't scroll. For scrolling scenes, copy `games/bombergo/dialog.go`.
- Check the status line with the longest values at the smallest terminal. `layoutHud` in `games/deepgo/hud.go` leaves out labels if there is no room.

## Shaders and light

A shader is `Render(ctx, objRect, inCamera)`. It runs on each frame, also for invisible objects. Attach all full-screen shaders to one `NewOffScreenSprite("shaders", []gp.Shader{...})`, so that their order is known.

```go
func (s *dimShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	c := ctx.Canvas()
	for x, y := range ctx.CameraFrame().Points() { // Only what is visible.
		zpx := c.ZPixel(x, y)
		if zpx.Z >= hudZ { // Leave out the status line and dialogs.
			continue
		}
		c.DrawPixel(zpx.Px.WithDarkerFg(0.5).WithDarkerBg(0.5), x, y, zpx.Z) // Keep the z-index.
	}
}
```

- If a shader moves pixels, read all of them before you write the first one. See `prefabs/shaders/wave_shader.go`.
- `NewFadeOutShader` and the fades and slides in `prefabs/shaders` have a `Duration` and an `OnFinish`. Use `OnFinish` to switch the scene. They do nothing until `Start()`, or from the first frame with `AutoStart: true`. The background pixel needs a background color.
- After a fade-out the original colors are back. Switch the scene or hide the object in `OnFinish`.
- Light: `shaders.NewLightShader` multiplies the colors on the canvas with a `LightMap`, which has one `RGB` value for each character. Add round lights to it in the `Lights` function.
- `shaders.NewIrisShader` opens or closes the picture in a circle.

## Effects

Use `particles.NewEffects()` in `prefabs/particles`. It has particles, bursts, fireworks, flashes, shock waves and shaking. `shaders.NewLightShader` shows its flashes, and `shaders.NewWaveShader` shows its waves and shaking. The doc comment of `Effects` has a complete sample, and `look.go` in `games/snake`, `games/pong`, `games/bird` and `games/macarena` connects the parts in a game. Bird has no lamps, only flashes. Macarena has its own confetti and notes, made of `particles.Particle`.

The large games need more than the prefabs have, and show how to extend them:

- `games/godash/light.go` lights a cave that scrolls, with a `LightMap` that is larger than the screen.
- `games/bombergo/light.go` embeds a `LightMap` and adds lights that walls stop. `warp.go` adds hot air to the waves, with `Waves.At`. `play_effects.go` limits the number of particles with `Effects.AddAtMost`.
- `games/yamdigger/effects.go` embeds `Effects` for a field that isn't at the corner of the screen. Its particles are behind actors and move in half characters, with `Effects.SetGlyph`.
- DeepGo and SquallGo have their own particles in `effects.go`, and only use `RGB` and what belongs to it, and DeepGo also `LightMap`. Don't copy those particles.
- GoBrothers uses no prefab effects or shaders: its `effects.go` and `light.go` draw into its own picture of dots.

- An emitter with `BaseParticleEmitter` is paused until `Resume()`.
- For points that fly up, add a `NewBubbleSprite` with `ctx.AddObject`. It deletes itself.
- For confetti, use `particles.NewConfettiEmitter`.

## Sound

- Load all sounds before the game starts, with `gp.LoadSound(assets, "sounds/x.wav")` and `go:embed`. Decoding takes longer than a frame.
- `Replay(0)` starts an effect again. `Play(0)` does nothing if it is already playing. One `Sound` can't overlap itself.
- `Loop(fade)` is for music. WAV, OGG and FLAC have no gap, and MP3 does.
- In one tick, play each sound once at most, even if ten things explode.
- Ctrl-A turns the sound on and off in all games here. Stop loops in `OnDeactivate` or when the scene changes.
- Without an audio device, the sounds are silent and there is no error.
- No sound files? Copy `internal/gensounds` of a large game: a Go program that makes WAV files with the standard library.

## Files and logs

- The terminal belongs to the engine. Never use `fmt.Print`, `log.Print`, `os.Exit` or `log.Fatal` between `NewEngine` and `Close`. Return errors from a `run()` function, as in the skeleton.
- Log with `ctx.Log()` or `gp.RootLog()`. `ctx.Log().Every(30).Debugf(...)` writes only on each 30th frame. The file is `~/.ghostplay/<game>/log/log.txt`, where `<game>` is the name in lower case with `_` for spaces.
- Save files go to `eng.HomeFile("progress.json")`. A missing or broken file must not stop the game. See `games/deepgo/progress.go`, and `games/bombergo/save.go` for a version number and safe writing.
- Embed levels and sounds with `go:embed`. It can't read parent folders.
- Level files are text, with an error that has the file, line and column. Add flags such as `-level 6`, so that you can get to a level quickly.

## Test without a terminal

`NewEngine` needs a real terminal, so it fails in tests and in the shell of most agents. Do this:

1. **Rules:** small maps as strings in the test, and the expected events.
2. **Scenes:** embed `gp.SceneObjectContext` in a test context and define only the methods that you use, as in the skeleton. The full version has the camera, z-order, shaders and scene switches: copy `games/deepgo/scene_test.go`.
3. **Look at the screen:** print the characters of the canvas in the test, at the smallest size and at a large one. For colors, `go test ./games/bombergo -run TestSnap -snap <folder>` writes the size, then a line for each position with the character code and both colors.
4. **Levels can be won:** record a win as a seed and actions, and replay it in a fast test. Search for wins only with a flag. See `games/deepgo/wins_test.go`.
5. **Speed:** a benchmark of a full frame, as in `games/godash/bench_test.go`. All large games aim for less than 10 ms. A frame has 33 ms.

Then run the real program in `tmux`:

```sh
go build -o /tmp/mygame . && tmux new-session -d -s g -x 80 -y 24 /tmp/mygame
sleep 1; tmux send-keys -t g Right; sleep 1
tmux capture-pane -p -t g        # The screen as text. Add -e for colors.
tmux send-keys -t g q
```

If the session ends at once, the program has failed. Start it as `'/tmp/mygame; sleep 5'` and capture the screen to see the message. "Terminal is too small" means that `MinDim` is larger than `-x` and `-y`.

## Speed

- Each changed character is sent to the terminal. For consecutive printable ASCII characters on the same row, only the first needs a cursor position. Unchanged colors need no new escape sequence. So large areas of one color are cheap, and `▀`, `▄` and box drawing characters cost a position each.
- A level that scrolls changes much of the screen in each frame. Keep the sky the same in each column and patterns on the edges of tiles, and test the bytes per frame, as in `games/gobrothers/bytes_test.go`.
- Change lights at most 10 to 15 times per second, and round colors to 64 steps per channel. Otherwise a slight flicker redraws the whole screen. `shaders.RGB.Color` and `shaders.Mix` do this.
- Draw and shade only inside `ctx.CameraFrame()`.
- `Image.Skin`, `HorFlip` and `VerFlip` calculate each pixel again on each frame. Add `.Copy()` to keep the result.
- Render titles with FIGlet fonts once, not on each frame.
- `gp.Uses8BitColors()` reports whether only 256 colors are used. Then keep backgrounds plain. Test it with `GHOSTPLAY_FORCE_8BIT_COLOR=true`.

## When something goes wrong

| Symptom | Cause |
| --- | --- |
| Panic "must have a background color" | The background pixel of a scene or a fade was made with `NewPixel`. Use `NewPixelBg`. |
| Panic "was stopped can't be used again" | A deleted scene or object was added again. Create a new one. |
| Panic "can't switch to unknown scene" | `AddScene` was not called, or was called after `SwitchScene`. Call it before. |
| Error "scene has no objects" | A scene needs at least one object when it is played |
| Panic about an ID | IDs of objects can have letters, digits, `-`, `_` and `$`, and are unique in the scene |
| An embedded sprite doesn't move, play or have a `Rect` | Your `Update` replaced the one of the sprite. Call it too, for example `s.CanvasSprite.Update(ctx)`. |
| Nothing is drawn | The z-index is too low, the object is outside of the camera frame, `Rect` is empty, or the character is 0 |
| A box of spaces around an image | Images and fonts have spaces as background. Call `.TrimBg()`. |
| Particles don't appear | The emitter is paused. Call `Resume()`. |
| `IsKeyDown` is always false | `GameInfo.KeyReleases` is not set, or the terminal reports no releases. Check `ctx.HasKeyReleases()`. |
| An effect doesn't start | Call `Start()` or set `AutoStart` |
| `RunLater` runs too early | It is called at once when the scene switches |
| A cache has the old value | Changes to caches are made at the end of the frame |
| Characters overlap or are cut off | The character is 2 columns wide, such as an emoji. Each pixel is 1 column. |
| A font panics | FIGlet fonts have only printable ASCII and a few German letters |
| The image is torn or has text in it | Something writes to stdout or stderr |

## Find a solution in the games

Paths are below `games/`.

| Problem | Read |
| --- | --- |
| Flags, logo scene, start of the program | `deepgo/main.go` |
| Platform physics in integers: running, jumping, walls | `gobrothers/physics.go`, `gobrothers/player.go`, `gobrothers/tuning.go` |
| Own camera in whole characters | `gobrothers/view.go`, `gobrothers/view_test.go` |
| Scrolling with few bytes per frame | `gobrothers/backdrop.go`, `gobrothers/tile_art.go`, `gobrothers/bytes_test.go` |
| Phases of a level: card, play, death, win, next level | `deepgo/play_scene.go` |
| Title with a menu | `bombergo/title_scene.go` |
| Title on which a bot plays | `deepgo/title_demo.go`, `bombergo/demo.go` |
| Leave to the title and continue later | `leave` and `OnActivate` in `godash/play_scene.go` |
| Pause and dialogs | `bombergo/dialog.go` |
| Save file | `bombergo/save.go` |
| Level files with good errors | `yamdigger/level.go`, `deepgo/round.go` |
| Generated levels | `bombergo/arena.go`, `deepgo/generate.go`. `roundScene` in `deepgo/play_scene.go` makes them on another goroutine. |
| Enemies that find a way | `yamdigger/guard.go`, `deepgo/creature.go`, `bombergo/enemy.go` |
| Bosses with phases | `bombergo/boss.go`, `squallgo/boss.go` |
| Formations, flight on curves, dives | `squallgo/storm.go`, `squallgo/paths.go`, `squallgo/creature.go` |
| Falling things, liquids, fire that spreads | `godash/world.go`, `yamdigger/lava.go`, `deepgo/hazard.go` |
| Sky with clouds and a time of the day, parallax | `bird/world.go` |
| Storm: clouds of noise, rain, lightning, a sea that mirrors lights | `squallgo/sky.go`, `rain.go`, `lightning.go`, `sea.go` |
| Ball with a tail of light | `trail` in `pong/court.go` |
| Effects in time with the music, equalizer | `macarena/music.go`, `drawBars` in `macarena/club.go` |
| Floor in perspective, mirror ball, reflections | `macarena/club.go` |
| Smooth movement between cells | `offset` in `godash/cave_sprite.go` |
| Art with 2 colored dots per character (`▀` and `▄`) | `bombergo/art.go` |
| Textures and ragged edges from noise | `fray` in `godash/cave_sprite.go`, with `shaders.Hash` and `shaders.Noise` |
| Round lights | `snake/look.go`, with `shaders.LightShader` |
| Lights with shadows | `deepgo/shadow.go`, `bombergo/light.go` |
| Movement while a key is held | `../examples/heldkeys/main.go`. With a fallback, steady fire and tests: `squallgo/control.go` |
| Key releases with a fallback that latches walking, running and jumps | `gobrothers/control.go`, `gobrothers/control_test.go` |
| A bot that wins levels, and recorded wins as tests | `gobrothers/bot.go`, `gobrothers/wins.go`, `gobrothers/wins_test.go` |
| Fire as a heat field | `bombergo/fire.go` |
| Shaking, shock waves, closing circle | `shaders.WaveShader` and `shaders.IrisShader` in `../prefabs/shaders` |
| Slow motion and short stops | `tickClock` in `deepgo/play_scene.go`, `runTicks` in `bombergo/arena_view.go` |
| Outlines of everything (x-ray) | `Canvas.Sobel` in the engine, used in `godash/light.go` |
| Arrow to something outside of the view | `arrowTo` in `deepgo/hud.go` |
| Sounds by event, volume by distance | `playEvents` in `godash/audio.go` |
| Sounds with pitch and left or right position | `deepgo/audio.go` |
| Composed music from Go code | `bombergo/internal/gensounds` |
| Contrast of characters and background | `deepgo/art_test.go` |
| Archives for macOS, Linux and Windows | `yamdigger/packaging/README.md` |

For single features: `examples/camera` (parallax), `examples/tilemapper`, `examples/animation`, `examples/listbox`, `examples/layout`, `examples/video`, `examples/imageformats`.

## Order of work for a new game

The large games were built in this order, with one commit for each step:

1. A short spec: rules with numbers, keys, size of a cell, smallest terminal, files.
2. The world and its tests. No drawing yet.
3. Playable early: keys, camera, simple drawing. Run it in `tmux`.
4. All rules, levels and recorded wins.
5. Art, light, effects, title, pause and end screens. Look at frames at the smallest and at a large size.
6. Sound.
7. Read all code again, go through every screen in `tmux`, and run the benchmark.

Before you finish: `gofmt -l .`, `go vet ./...`, `go test ./...`. Tell the user what you can't check yourself: how the keys feel, how hard the game is, and how it sounds.
