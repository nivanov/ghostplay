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
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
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

const (
	// FPS is how many frames per second the engine plays. If a frame is ready earlier, the engine
	// waits.
	FPS = 30

	// FrameTime is the duration of one frame at [FPS].
	FrameTime = time.Second / FPS
)

// Engine runs a game in the terminal. A process can have one engine and play one game:
//
//	func main() {
//		if err := run(); err != nil {
//			fmt.Fprintln(os.Stderr, err)
//			os.Exit(1)
//		}
//	}
//
//	func run() error {
//		eng, err := ghostplay.NewEngine(ghostplay.NewGameInfo("My Game"))
//		if err != nil {
//			return err
//		}
//		defer eng.Close()
//
//		// Create the scenes and their objects here.
//		return eng.StartGame(titleScene, playScene)
//	}
//
// Always defer Close, because it restores the terminal, also when the game panics. For the same
// reason don't call [os.Exit] or [log.Fatal] before Close.
//
// Two keys are used by the engine: Ctrl-Q shows or hides the FPS overlay, see [Engine.EnableCtrlFPS],
// and F12 saves a screenshot to an .xp file in the current folder.
//
// The methods can be called from any goroutine, also while the game is running.
type Engine struct {
	info GameInfo
	term *terminal
	log  *Log
	home string // Folder of the game.

	pressed atomic.Pointer[KeyboardKey] // Last key since the previous frame, or nil.
	exited  atomic.Bool
	showFPS atomic.Bool
	ctrlFPS atomic.Bool

	mu        sync.Mutex // Guards the fields below.
	resumed   sync.Cond  // Signaled when paused becomes false.
	paused    bool
	started   bool
	inputs    []Input
	listeners []RenderStatsListener
	stats     RenderStats
	hasStats  bool
	messages  []message // From SendMessage, for the next frame.
}

// message has messages for the scene object with the given ID.
type message struct {
	id   string
	msgs []any
}

// NewEngine opens the terminal and the log file for the given game. It returns an error if stdin
// or stdout is not a terminal, or if the name of the game has no letters or digits.
//
// The terminal is in raw mode until [Engine.Close] is called. Don't write to stdout or stderr
// before that. Ctrl-C is an ordinary key, so the game needs its own way to exit, such as
// [NewKeySprite].
func NewEngine(info GameInfo) (*Engine, error) {
	if info.id() == "" {
		return nil, fmt.Errorf("game name must have letters or digits: %q", info.Name)
	}
	home, err := gameHome(info.id())
	if err != nil {
		return nil, err
	}
	t, err := openTerminal(info.TermBg)
	if err != nil {
		return nil, err
	}
	if err := openLogFile(info.id()); err != nil {
		t.Close()
		return nil, err
	}
	e, err := newEngine(info, t, rootLog, home)
	if err != nil {
		t.Close()
		return nil, err
	}
	return e, nil
}

func newEngine(info GameInfo, t *terminal, log *Log, home string) (*Engine, error) {
	e := &Engine{info: info, term: t, log: log, home: home}
	e.resumed.L = &e.mu
	e.ctrlFPS.Store(true)

	// Files can be left from a game that didn't call Close.
	if err := os.RemoveAll(e.tempDir()); err != nil {
		return nil, fmt.Errorf("temporary files: %w", err)
	}
	dim, err := t.dim()
	if err != nil {
		return nil, err
	}
	if err := e.setTitle(dim); err != nil {
		return nil, err
	}

	tbl := NewAsciiTable()
	tbl.AddRow("Game name", info.Name)
	tbl.AddRow("Version", info.Version)
	minDim := "n/a"
	if !info.MinDim.IsZero() {
		minDim = info.MinDim.String()
	}
	tbl.AddRow("Minimum size", minDim)
	log.Infof("Game initialized:\n%v", tbl)

	go e.readKeys()
	return e, nil
}

// Close restores the terminal, deletes the temporary files and closes the log file. Call it after
// [Engine.StartGame] returns. Calling it again does nothing.
func (e *Engine) Close() error {
	return errors.Join(e.term.Close(), os.RemoveAll(e.tempDir()), e.log.out.close())
}

// GameInfo returns the game that was passed to [NewEngine].
func (e *Engine) GameInfo() GameInfo { return e.info }

// StartGame plays the game, starting with the first scene, and returns when the game ends. See
// [SceneObjectContext.ExitGame] and [Engine.ExitGame]. Other scenes can be added later with
// [SceneObjectContext.AddScene]. When the game ends, all scenes and their objects are stopped.
//
// It returns an error if there are no scenes, if two of them have the same ID, if the terminal is
// smaller than [GameInfo.MinDim], if a scene without objects is played, if the terminal fails, or
// if it is called a second time.
func (e *Engine) StartGame(scenes ...Scene) error {
	if len(scenes) == 0 {
		return errNoScenes
	}
	return e.StartGameAt(scenes[0].ID(), scenes...)
}

var errNoScenes = errors.New("a game must have at least one scene")

// StartGameAt is like [Engine.StartGame], but starts with the scene that has the given ID.
func (e *Engine) StartGameAt(id string, scenes ...Scene) error {
	if len(scenes) == 0 {
		return errNoScenes
	}
	g := newGame(e)
	for _, sc := range scenes {
		if err := g.scenes.add(sc); err != nil {
			return err
		}
	}
	first, ok := g.scenes.get(id)
	if !ok {
		return fmt.Errorf("no scene with ID %q", id)
	}
	dim, err := e.term.dim()
	if err != nil {
		return err
	}
	if !dim.GreaterOrEqual(e.info.MinDim) {
		return fmt.Errorf("terminal is too small: it is %v and must be at least %v", dim, e.info.MinDim)
	}

	e.mu.Lock()
	started := e.started
	e.started = true
	e.mu.Unlock()
	if started {
		return errors.New("the game was already started")
	}
	return g.play(first)
}

// ExitGame ends the game after the current frame, also if it is paused. If the game was not
// started yet, [Engine.StartGame] will return immediately. Scene objects can use
// [SceneObjectContext.ExitGame], which also skips the rest of the frame.
func (e *Engine) ExitGame() {
	e.exited.Store(true)
	e.ResumeGame()
}

// PauseGame pauses the game before the next frame. While it is paused, scene objects are not
// called and get no key presses, so call [Engine.ResumeGame] from another goroutine.
func (e *Engine) PauseGame() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.paused = true
}

// ResumeGame resumes the game. It does nothing if the game is not paused.
func (e *Engine) ResumeGame() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.paused = false
	e.resumed.Broadcast()
}

// IsGamePaused reports whether the game is paused.
func (e *Engine) IsGamePaused() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.paused
}

// waitWhilePaused reports whether it had to wait.
func (e *Engine) waitWhilePaused() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	waited := false
	for e.paused && !e.exited.Load() {
		e.resumed.Wait()
		waited = true
	}
	return waited
}

// EnableCtrlFPS sets whether Ctrl-Q shows and hides the FPS overlay, which it does by default.
// Games usually turn this off before a release.
func (e *Engine) EnableCtrlFPS(on bool) { e.ctrlFPS.Store(on) }

// IsCtrlFPS reports whether Ctrl-Q shows and hides the FPS overlay.
func (e *Engine) IsCtrlFPS() bool { return e.ctrlFPS.Load() }

// ShowFPSOverlay shows or hides the rendering stats in the top right corner of the screen.
func (e *Engine) ShowFPSOverlay(show bool) { e.showFPS.Store(show) }

// RenderStats returns the latest rendering stats, or false if there are none yet.
func (e *Engine) RenderStats() (RenderStats, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stats, e.hasStats
}

func (e *Engine) setStats(stats RenderStats) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stats, e.hasStats = stats, true
}

// AddStatsListener adds a listener for the rendering stats. Adding it again does nothing.
// Listeners are compared with ==, so use a pointer.
func (e *Engine) AddStatsListener(l RenderStatsListener) { addTo(e, &e.listeners, l) }

// RemoveStatsListener removes a listener that was added with [Engine.AddStatsListener].
func (e *Engine) RemoveStatsListener(l RenderStatsListener) { removeFrom(e, &e.listeners, l) }

// AddInput adds an external input device. Adding it again does nothing. If several devices return
// a key on the same frame, the one that was added first wins. Devices are compared with ==, so use
// a pointer.
func (e *Engine) AddInput(in Input) { addTo(e, &e.inputs, in) }

// RemoveInput removes a device that was added with [Engine.AddInput].
func (e *Engine) RemoveInput(in Input) { removeFrom(e, &e.inputs, in) }

func addTo[T comparable](e *Engine, s *[]T, v T) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !slices.Contains(*s, v) {
		*s = append(*s, v)
	}
}

func removeFrom[T comparable](e *Engine, s *[]T, v T) {
	e.mu.Lock()
	defer e.mu.Unlock()
	*s = slices.DeleteFunc(*s, func(x T) bool { return x == v })
}

// copyOf returns a copy of s, so that callbacks can add and remove elements.
func copyOf[T any](e *Engine, s *[]T) []T {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(*s)
}

// SendMessage sends messages to the object of the current scene with the given ID, like
// [SceneObjectContext.SendMessage]. It is for code outside of the game loop. The object can receive
// the messages from the next frame on.
func (e *Engine) SendMessage(id string, msgs ...any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.messages = append(e.messages, message{id, slices.Clone(msgs)})
}

func (e *Engine) takeMessages() []message {
	e.mu.Lock()
	defer e.mu.Unlock()
	msgs := e.messages
	e.messages = nil
	return msgs
}

// HomeFile returns the full path of a file in the folder where the game keeps its data, such as
// high scores. The path is relative to that folder, uses '/' as the separator, and can't lead out
// of the folder. HomeFile creates the parent folders, but not the file.
func (e *Engine) HomeFile(path string) (string, error) {
	file, err := e.dataPath(path)
	if err != nil {
		return "", err
	}
	return file, os.MkdirAll(filepath.Dir(file), 0o755)
}

// HomeDir is like [Engine.HomeFile] for a folder. It creates the folder if there is none.
func (e *Engine) HomeDir(path string) (string, error) {
	dir, err := e.dataPath(path)
	if err != nil {
		return "", err
	}
	return dir, os.MkdirAll(dir, 0o755)
}

func (e *Engine) dataPath(path string) (string, error) {
	local, err := filepath.Localize(path)
	if err != nil {
		return "", fmt.Errorf("invalid path in the game folder: %q", path)
	}
	return filepath.Join(e.home, "data", local), nil
}

// TempFile returns the full path for a new temporary file. It doesn't create the file.
// [Engine.Close] deletes all temporary files.
func (e *Engine) TempFile() (string, error) {
	return filepath.Join(e.tempDir(), GUID()), os.MkdirAll(e.tempDir(), 0o755)
}

func (e *Engine) tempDir() string { return filepath.Join(e.home, "temp") }

func (e *Engine) setTitle(dim Dim) error {
	return e.term.SetTitle(fmt.Sprintf("%s v%s, %dx%d", e.info.Name, e.info.Version, dim.w, dim.h))
}

// readKeys reads the keyboard until the terminal is closed.
func (e *Engine) readKeys() {
	for {
		key, err := readKey(e.term)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				e.log.Errorf("Can't read the keyboard: %v", err)
			}
			return
		}
		e.pressed.Store(&key)
	}
}

// keyCodeTimeout is how long to wait for the next character of a key with several characters.
// They are sent together, so a longer pause after an escape means that Esc was pressed.
const keyCodeTimeout = 10 * time.Millisecond

const maxKeyCode = 6 // Characters in the longest code, such as "\x1b[1;5A".

var keysByCode = newKeysByCode()

func newKeysByCode() map[string]KeyboardKey {
	m := map[string]KeyboardKey{}
	for key := range KeyboardKey(numKeyboardKeys) {
		for _, code := range key.info().codes {
			m[code] = key
		}
	}
	return m
}

// readKey waits for a key press. It returns [KeyUnknown] for a key that is not in the list.
func readKey(dev terminalDevice) (KeyboardKey, error) {
	const esc = '\x1b'
	ch, err := dev.ReadChar(0)
	if err != nil {
		return KeyUnknown, err
	}
	if ch != esc {
		return keysByCode[string(ch)], nil
	}
	code := []rune{esc}
	for len(code) < maxKeyCode {
		ch, err := dev.ReadChar(keyCodeTimeout)
		if errors.Is(err, term.ErrTimeout) {
			break
		}
		if err != nil {
			return KeyUnknown, err
		}
		code = append(code, ch)
		if key, ok := keysByCode[string(code)]; ok {
			return key, nil
		}
	}
	if len(code) == 1 {
		return KeyEsc, nil
	}
	return KeyUnknown, nil
}
