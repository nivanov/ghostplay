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

package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gp "github.com/nivanov/ghostplay"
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

var snapDir = flag.String("snap", "", "write pictures of scenes into this `folder`")

// snap writes what is on the screen as text: the size, then a character and its two colors for each
// position.
func (c *testContext) snap(t *testing.T, name string) {
	t.Helper()
	var sb strings.Builder
	fmt.Fprintln(&sb, c.canvas.Width(), c.canvas.Height())
	for y := range c.canvas.Height() {
		for x := range c.canvas.Width() {
			px := c.canvas.ZPixel(x, y).Px
			bg, _ := px.Bg()
			fmt.Fprintf(&sb, "%x %02x%02x%02x %02x%02x%02x\n", px.Char, px.Fg.R, px.Fg.G, px.Fg.B, bg.R, bg.G, bg.B)
		}
	}
	if err := os.WriteFile(filepath.Join(*snapDir, name+".snap"), []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestSnap writes pictures of the game. Use it to check a change of the art:
//
//	go test ./games/yamdigger -run TestSnap -snap /tmp/pictures
func TestSnap(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	levels, err := embeddedLevels()
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{1, 3, 4, 6, 8, 10} {
		s, ctx := newTestSceneOf(t, levels, fieldW, fieldH+hudH)
		s.round.level = n - 1
		s.startLevel()
		ctx.wait(2 * second)
		ctx.snap(t, fmt.Sprintf("level%02d-start", n))
		ctx.frame(gp.KeyRight)
		ctx.wait(10)
		ctx.frame(gp.KeyLoX)
		ctx.wait(7)
		ctx.snap(t, fmt.Sprintf("level%02d-play", n))
		s.world.doorOpen = true
		s.world.guards[0].hasYam = true
		ctx.wait(3 * second)
		ctx.snap(t, fmt.Sprintf("level%02d-door", n))
	}

	title := newTitleScene(levels, 0, silentAudio(t))
	title.OnActivate()
	t.Cleanup(title.OnDeactivate)
	ctx := newTestContext(fieldW, fieldH+hudH, title.screen, title.sparks, title.shaders)
	ctx.wait(5 * second)
	ctx.snap(t, "title")

	for _, isWon := range []bool{true, false} {
		s, ctx := newTestSceneOf(t, levels, fieldW, fieldH+hudH)
		ctx.wait(1)
		s.showEnd(isWon)
		ctx.wait(3 * second)
		ctx.snap(t, fmt.Sprintf("end-won-%t", isWon))
	}
}
