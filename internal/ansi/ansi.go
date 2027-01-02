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

// Package ansi has the ANSI escape sequences for terminals.
package ansi

import "strconv"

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
	Esc  = "\x1b"
	Bell = "\a"
	CSI  = Esc + "["
	OSC  = Esc + "]"

	Bold         = CSI + "1m"
	Reversed     = CSI + "7m"
	Invisible    = CSI + "8m"
	UnderlineOn  = CSI + "4m"
	UnderlineOff = CSI + "24m"

	ResetAll = CSI + "0m" // Resets colors and styles.
	ResetBg  = CSI + "49m"

	ClearScreen       = CSI + "2J"
	ClearScreenAfter  = CSI + "0J"
	ClearScreenBefore = CSI + "1J"
	ClearLine         = CSI + "K"
	ClearLineAfter    = CSI + "0K"
	ClearLineBefore   = CSI + "1K"

	CursorHide       = CSI + "?25l"
	CursorShow       = CSI + "?25h"
	CursorUp         = CSI + "1A"
	CursorDown       = CSI + "1B"
	CursorLeft       = CSI + "1D"
	CursorRight      = CSI + "1C"
	CursorLineHome   = CSI + "0G"
	CursorScreenHome = CSI + "H"
	CursorSave       = CSI + "s"
	CursorRestore    = CSI + "u"

	// A terminal with synchronized output shows the changes between these two at once.
	// Others ignore them.
	SyncOutputOn  = CSI + "?2026h"
	SyncOutputOff = CSI + "?2026l"

	UseAltScreen     = CSI + "?1049h" // Switches to the alternate screen buffer.
	UsePrimaryScreen = CSI + "?1049l" // Returns to the saved primary screen buffer.

	WindowTitleSave    = CSI + "22t"
	WindowTitleRestore = CSI + "23t"

	// Kitty keyboard protocol, see https://sw.kovidgoyal.net/kitty/keyboard-protocol/. Each screen
	// buffer has its own stack of modes. The mode is the sum of: 1 for codes without ambiguity,
	// 2 for repeats and releases, 4 for the key on a US keyboard, 8 for codes in place of
	// characters, and 16 for the character that the key types.
	KeyboardModePush  = CSI + ">31u"
	KeyboardModePop   = CSI + "<u"
	KeyboardModeQuery = CSI + "?u" // The terminal answers with CSI ? mode u, or not at all.

	FocusEventsOn  = CSI + "?1004h" // The terminal sends CSI I and CSI O when it gets and loses the focus.
	FocusEventsOff = CSI + "?1004l"

	WindowsTermReset = Esc + "!p" // Windows only.
)

// Fg24Bit returns the sequence for a 24-bit foreground color.
func Fg24Bit(r, g, b uint8) string { return CSI + "38;2;" + rgb(r, g, b) }

// Bg24Bit returns the sequence for a 24-bit background color.
func Bg24Bit(r, g, b uint8) string { return CSI + "48;2;" + rgb(r, g, b) }

// Fg8Bit returns the sequence for foreground color n of the xterm 256-color table.
func Fg8Bit(n uint8) string { return CSI + "38;5;" + strconv.Itoa(int(n)) + "m" }

// Bg8Bit returns the sequence for background color n of the xterm 256-color table.
func Bg8Bit(n uint8) string { return CSI + "48;5;" + strconv.Itoa(int(n)) + "m" }

// WindowTitle returns the sequence that sets the terminal window title.
func WindowTitle(title string) string { return OSC + "0;" + title + Bell }

// CursorPos returns the sequence that moves the cursor to column x and row y. Both
// are 0-based, while the positions in the sequence are 1-based.
func CursorPos(x, y int) string {
	return CSI + strconv.Itoa(y+1) + ";" + strconv.Itoa(x+1) + "H"
}

func rgb(r, g, b uint8) string {
	return strconv.Itoa(int(r)) + ";" + strconv.Itoa(int(g)) + ";" + strconv.Itoa(int(b)) + "m"
}
