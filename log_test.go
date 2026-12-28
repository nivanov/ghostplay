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
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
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

func newTestLog() (*Log, *bytes.Buffer) {
	out := newLogOutput()
	return newLog("root", out), out.w.(*bytes.Buffer)
}

func TestLogFormat(t *testing.T) {
	log, buf := newTestLog()
	log.Tracef("100%%")
	log.Debugf("d")
	log.Infof("two\nlines")
	log.Sub("scene").Sub("obj").Warnf("x=%d", 5)
	log.Errorf("failed: %v", errors.New("oops"))
	log.Fatalf("f")

	date := regexp.MustCompile(`(?m)^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d\.\d{3} `)
	want := `TRACE root 100%
DEBUG root d
INFO  root two
lines
WARN  root/scene/obj x=5
ERROR root failed: oops
FATAL root f
`
	if got := date.ReplaceAllString(buf.String(), ""); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	if n := len(date.FindAllString(buf.String(), -1)); n != 6 {
		t.Errorf("%d messages have a date, want 6", n)
	}
}

func TestLogLevels(t *testing.T) {
	log, buf := newTestLog()
	log.Disable(LogTrace, LogInfo)
	sub := log.Sub("sub")
	log.Enable(LogTrace)

	if !log.IsEnabled(LogTrace) || log.IsEnabled(LogInfo) || !log.IsEnabled(LogError) {
		t.Error("wrong levels are enabled")
	}
	if sub.IsEnabled(LogTrace) || sub.IsEnabled(LogInfo) || !sub.IsEnabled(LogError) {
		t.Error("Sub should copy the levels")
	}
	log.Infof("no")
	sub.Tracef("no")
	if buf.Len() != 0 {
		t.Errorf("disabled levels were logged: %q", buf)
	}
}

func TestLogThrottle(t *testing.T) {
	log, buf := newTestLog()
	log.SetThrottle(3)
	sub := log.Sub("sub")
	every := log.Every(4)
	for frame := range 7 {
		log.out.frame.Store(int64(frame))
		log.Infof("log%d", frame)
		sub.Infof("sub%d", frame)
		every.Infof("every%d", frame)
	}
	got := regexp.MustCompile(`[a-z]+\d\b`).FindAllString(buf.String(), -1)
	want := []string{"log0", "sub0", "every0", "log3", "sub3", "every4", "log6", "sub6"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if log.Throttle() != 3 || every.Throttle() != 4 {
		t.Errorf("throttles are %d and %d, want 3 and 4", log.Throttle(), every.Throttle())
	}
	expectPanic(t, "SetThrottle", func() { log.SetThrottle(0) })
	expectPanic(t, "Every", func() { log.Every(-1) })
}

func TestOpenLogFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows.
	saved := rootLog
	t.Cleanup(func() { rootLog = saved })
	rootLog = newLog("root", newLogOutput())

	sub := RootLog().Sub("sub")
	sub.Infof("before")
	if err := openLogFile("my_game"); err != nil {
		t.Fatal(err)
	}
	sub.Infof("after")
	if err := openLogFile("my_game"); err == nil {
		t.Error("opening the file twice should fail")
	}
	if err := rootLog.out.close(); err != nil {
		t.Error(err)
	}
	sub.Infof("closed")

	got := readFile(t, filepath.Join(home, ".ghostplay", "my_game", "log", "log.txt"))
	if !regexp.MustCompile(`^.* before\n.* after\n$`).MatchString(got) {
		t.Errorf("wrong log file: %q", got)
	}
}

func TestOpenLogFileError(t *testing.T) {
	log, _ := newTestLog()
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := log.out.open(filepath.Join(file, "log.txt"), 100); err == nil {
		t.Error("open should fail if the folder can't be created")
	}
	log.Infof("still works")
}

func TestLogFileRotation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.txt")
	if err := os.WriteFile(path, []byte("1234\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := newLogOutput()
	if err := out.open(path, 10); err != nil {
		t.Fatal(err)
	}
	defer out.close()

	steps := []struct{ write, file, old string }{
		{"abcd\n", "1234\nabcd\n", ""},
		{"e\n", "e\n", "1234\nabcd\n"},
		{"longer than the limit\n", "longer than the limit\n", "e\n"},
		{"f\n", "f\n", "longer than the limit\n"},
	}
	for _, s := range steps {
		out.write(s.write)
		if got := readFile(t, path); got != s.file {
			t.Errorf("after %q: file is %q, want %q", s.write, got, s.file)
		}
		if s.old == "" {
			continue
		}
		if got := readFile(t, path+".old"); got != s.old {
			t.Errorf("after %q: old file is %q, want %q", s.write, got, s.old)
		}
	}
}

func TestLogConcurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.txt")
	log, _ := newTestLog()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 100 {
				log.Infof("message")
				log.SetThrottle(1)
			}
		})
	}
	if err := log.out.open(path, 1<<20); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	log.out.close()
	if n := strings.Count(readFile(t, path), "INFO  root message\n"); n != 1000 {
		t.Errorf("%d messages in the file, want 1000", n)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func expectPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s should panic", name)
		}
	}()
	f()
}

func TestLogSnapshot(t *testing.T) {
	log, buf := newTestLog()
	stats := RenderStats{
		Frame: 1000, SceneFrame: 200, FPS: 900, AvgFPS: 800, Low1PctFPS: 70,
		UserTime: 1500 * time.Microsecond, SysTime: 2 * time.Millisecond, Objects: 12, RenderedObjects: 5,
	}
	log.Snapshot(stats)
	_, got, _ := strings.Cut(buf.String(), " TRACE root ")
	want := "Performance snapshot:\n" + strings.Join(ArtLinesMargin('#', `
		#+==============================================================================+
		#| Frm# | ScFrm# | FPS | AvgFPS | Low1%FPS | UsrTime | SysTime | Obj# | RndObj# |
		#+==============================================================================+
		#| 1000 | 200    | 900 | 800    | 70       | 1ms     | 2ms     | 12   | 5       |
		#+------------------------------------------------------------------------------+
	`), "\n") + "\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}

	buf.Reset()
	log.Disable(LogTrace)
	log.Snapshot(stats)
	if buf.Len() != 0 {
		t.Errorf("logged although the level is disabled: %q", buf)
	}
}
