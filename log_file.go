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
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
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

// maxLogFileSize is the size in bytes at which a new log file is started.
const maxLogFileSize = 10 << 20

// openLogFile opens the log file for the given game and writes the messages logged so
// far to it. The engine calls it once, during initialization.
func openLogFile(gameID string) error {
	home, err := gameHome(gameID)
	if err != nil {
		return err
	}
	return rootLog.out.open(filepath.Join(home, "log", "log.txt"), maxLogFileSize)
}

// gameHome returns the folder with the files of the given game. It may not exist yet.
func gameHome(gameID string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("game folder: %w", err)
	}
	return filepath.Join(home, ".ghostplay", gameID), nil
}

// logOutput is where a root log and all the logs derived from it write.
type logOutput struct {
	frame atomic.Int64 // Current frame, set by the engine and used for throttling.

	mu sync.Mutex
	w  io.Writer // A *bytes.Buffer before open, a *logFile after it, io.Discard after close.
}

func newLogOutput() *logOutput { return &logOutput{w: new(bytes.Buffer)} }

// write ignores errors, because a game should go on if its log can't be written.
func (o *logOutput) write(s string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	io.WriteString(o.w, s)
}

func (o *logOutput) open(path string, maxSize int64) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	pending, ok := o.w.(*bytes.Buffer)
	if !ok {
		return errors.New("log file was already opened")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("log file: %w", err)
	}
	f := &logFile{path: path, maxSize: maxSize}
	if err := f.open(); err != nil {
		return fmt.Errorf("log file: %w", err)
	}
	o.w = f
	if _, err := f.Write(pending.Bytes()); err != nil {
		return fmt.Errorf("log file: %w", err)
	}
	return nil
}

// close closes the file. Messages logged after it are dropped.
func (o *logOutput) close() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	w := o.w
	o.w = io.Discard
	if f, ok := w.(*logFile); ok {
		return f.f.Close()
	}
	return nil
}

// logFile appends to the file at path. When the file would grow over maxSize, it is
// renamed to <path>.old, replacing the previous one, and a new file is started.
type logFile struct {
	path    string
	maxSize int64
	f       *os.File
	size    int64
}

func (l *logFile) open() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	l.f, l.size = f, info.Size()
	return nil
}

func (l *logFile) Write(p []byte) (int, error) {
	if l.size > 0 && l.size+int64(len(p)) > l.maxSize {
		// Windows can't rename an open file. If the rename fails, keep appending to
		// the same file.
		l.f.Close()
		os.Rename(l.path, l.path+".old")
		if err := l.open(); err != nil {
			return 0, err
		}
	}
	n, err := l.f.Write(p)
	l.size += int64(n)
	return n, err
}
