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
	"sync/atomic"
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

// LogLevel is the severity of a log message.
type LogLevel int

// Log levels, from the least to the most severe.
const (
	LogTrace LogLevel = iota
	LogDebug
	LogInfo
	LogWarn
	LogError
	LogFatal

	numLogLevels = iota
)

// String returns the level in upper case, such as "INFO".
func (l LogLevel) String() string {
	names := [numLogLevels]string{"TRACE", "DEBUG", "INFO", "WARN", "ERROR", "FATAL"}
	if l < 0 || l >= numLogLevels {
		return fmt.Sprintf("LogLevel(%d)", int(l))
	}
	return names[l]
}

// Log writes messages to the log file of the game. Games draw on the terminal, so they
// must not print log messages to stdout or stderr.
//
// The file is ~/.ghostplay/<game ID>/log/log.txt. Messages logged before the engine is
// initialized are kept in memory and written once the file is open.
//
// All levels are enabled by default. Game code runs on every frame, about 30 times a
// second. Use [Log.SetThrottle] or [Log.Every] to log on some of the frames only.
//
// A Log can be used from several goroutines.
type Log struct {
	out      *logOutput
	category string
	disabled [numLogLevels]atomic.Bool
	throttle atomic.Int64
}

var rootLog = newLog("ghostplay", newLogOutput())

// RootLog returns the root log of the engine. It can be used at any time, including
// before the engine is initialized.
func RootLog() *Log { return rootLog }

func newLog(category string, out *logOutput) *Log {
	l := &Log{out: out, category: category}
	l.throttle.Store(1)
	return l
}

// Category returns the category, which is written with each message.
func (l *Log) Category() string { return l.category }

// Sub returns a new log with the category "<category of l>/<category>". It starts with
// the enabled levels and the throttle of l. Later changes to one don't affect the other.
func (l *Log) Sub(category string) *Log { return l.derive(l.category + "/" + category) }

// Every returns a copy of l that logs only on every nth frame, for example
// log.Every(30).Debugf("x=%d", x). It panics if n < 1.
func (l *Log) Every(n int) *Log {
	c := l.derive(l.category)
	c.SetThrottle(n)
	return c
}

func (l *Log) derive(category string) *Log {
	c := newLog(category, l.out)
	for i := range l.disabled {
		c.disabled[i].Store(l.disabled[i].Load())
	}
	c.throttle.Store(l.throttle.Load())
	return c
}

// Throttle returns the throttle. See [Log.SetThrottle].
func (l *Log) Throttle() int { return int(l.throttle.Load()) }

// SetThrottle makes l log only on every nth frame and ignore messages on the other
// frames. The default is 1. It panics if n < 1.
func (l *Log) SetThrottle(n int) {
	if n < 1 {
		panic("ghostplay: log throttle must be >= 1")
	}
	l.throttle.Store(int64(n))
}

// Enable enables the given levels.
func (l *Log) Enable(levels ...LogLevel) {
	for _, lvl := range levels {
		l.disabled[lvl].Store(false)
	}
}

// Disable disables the given levels.
func (l *Log) Disable(levels ...LogLevel) {
	for _, lvl := range levels {
		l.disabled[lvl].Store(true)
	}
}

// IsEnabled reports whether the given level is enabled.
func (l *Log) IsEnabled(lvl LogLevel) bool { return !l.disabled[lvl].Load() }

// Tracef logs a message at [LogTrace] level. The arguments are the same as for
// [fmt.Printf], and no newline is needed at the end.
func (l *Log) Tracef(format string, args ...any) { l.logf(LogTrace, format, args...) }

// Debugf is like [Log.Tracef] at [LogDebug] level.
func (l *Log) Debugf(format string, args ...any) { l.logf(LogDebug, format, args...) }

// Infof is like [Log.Tracef] at [LogInfo] level.
func (l *Log) Infof(format string, args ...any) { l.logf(LogInfo, format, args...) }

// Warnf is like [Log.Tracef] at [LogWarn] level.
func (l *Log) Warnf(format string, args ...any) { l.logf(LogWarn, format, args...) }

// Errorf is like [Log.Tracef] at [LogError] level. It returns nothing, unlike
// [fmt.Errorf].
func (l *Log) Errorf(format string, args ...any) { l.logf(LogError, format, args...) }

// Fatalf is like [Log.Tracef] at [LogFatal] level. Unlike Fatalf in the standard log
// package, it does not exit the program.
func (l *Log) Fatalf(format string, args ...any) { l.logf(LogFatal, format, args...) }

// Snapshot logs the main rendering stats as a table at [LogTrace] level. Use it to compare the
// speed of the game with the other messages in the log:
//
//	if stats, ok := ctx.RenderStats(); ok {
//		ctx.Log().Every(100).Snapshot(stats)
//	}
func (l *Log) Snapshot(stats RenderStats) {
	if !l.logsNow(LogTrace) {
		return // Don't create the table.
	}
	tbl := NewAsciiTable("Frm#", "ScFrm#", "FPS", "AvgFPS", "Low1%FPS", "UsrTime", "SysTime", "Obj#", "RndObj#")
	tbl.AddRow(
		stats.Frame, stats.SceneFrame, stats.FPS, stats.AvgFPS, stats.Low1PctFPS,
		fmt.Sprintf("%dms", stats.UserTime.Milliseconds()), fmt.Sprintf("%dms", stats.SysTime.Milliseconds()),
		stats.Objects, stats.RenderedObjects,
	)
	l.Tracef("Performance snapshot:\n%v", tbl)
}

// logsNow reports whether messages with the given level are logged on the current frame.
func (l *Log) logsNow(lvl LogLevel) bool {
	return l.IsEnabled(lvl) && l.out.frame.Load()%l.throttle.Load() == 0
}

func (l *Log) logf(lvl LogLevel, format string, args ...any) {
	if !l.logsNow(lvl) {
		return
	}
	now := time.Now().Format("2006-01-02 15:04:05.000")
	l.out.write(fmt.Sprintf("%s %-5s %s %s\n", now, lvl, l.category, fmt.Sprintf(format, args...)))
}
