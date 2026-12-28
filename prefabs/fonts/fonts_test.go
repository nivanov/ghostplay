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

package fonts

import (
	"io/fs"
	"slices"
	"testing"

	"github.com/nivanov/ghostplay"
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

// TestFonts is a port of CPFIGLetFontTests, which loads all fonts.
func TestFonts(t *testing.T) {
	var got []string
	for _, font := range All() {
		got = append(got, font.Origin())
		for ch := '!'; ch <= '~'; ch++ {
			font.Render(string(ch), ghostplay.ColorWhite)
		}
	}
	want, err := fs.Glob(files, "*.flf")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	slices.Sort(want)
	if len(got) != 277 || !slices.Equal(got, want) {
		t.Errorf("there are variables for %d fonts\n%q\nwant\n%q", len(got), got, want)
	}
}

func TestByHeight(t *testing.T) {
	if got := ByHeight(25); len(got) != 1 || got[0] != Doh() {
		t.Errorf("ByHeight(25) = %v, want only Doh", got)
	}
	if got := ByHeight(100); len(got) != 0 {
		t.Errorf("ByHeight(100) = %v, want none", got)
	}
}

func TestFontIsLoadedOnce(t *testing.T) {
	if Ogre().Origin() != "Ogre.flf" || Ogre() != Ogre() {
		t.Error("Ogre() must return the same font on each call")
	}
}
