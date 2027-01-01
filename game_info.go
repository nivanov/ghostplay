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
	"unicode"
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

// GameInfo describes a game to the engine. Create it with [NewGameInfo], which sets the
// default values, and then change the fields that need other values.
type GameInfo struct {
	// Name is shown in the window title. The folder with the log and other files of the
	// game is also named after it, so a game with a new name doesn't find its old files.
	Name string

	Version string // Shown in the window title. See https://semver.org.
	TermBg  Color  // Color of the terminal around the scene.

	// MinDim is the smallest terminal that the game can run in. In a smaller one it doesn't
	// start. The zero value is no minimum.
	MinDim Dim

	// KeyReleases asks the terminal to report when keys are released, so that the game can use
	// [SceneObjectContext.IsKeyDown] and [SceneObjectContext.LastKeyDown]. Not all terminals can
	// do it, so the game also needs controls for the others. See
	// [SceneObjectContext.HasKeyReleases].
	KeyReleases bool
}

// NewGameInfo returns a game with the given name, version 1.0.0, the color [ColorDfltBg]
// no minimum dimension and no key releases.
func NewGameInfo(name string) GameInfo {
	return GameInfo{Name: name, Version: "1.0.0", TermBg: ColorDfltBg}
}

// id returns the name in lower case, with _ for spaces and without other characters that
// are not letters or digits. It is used in file paths. It is empty if nothing is left.
func (g GameInfo) id() string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ' || r == '_':
			return '_'
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			return unicode.ToLower(r)
		}
		return -1
	}, g.Name)
}
