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

// snap writes what is on the screen as text: a character and its two colors for each position.
func (c *testContext) snap(t testing.TB, name string) {
	t.Helper()
	var sb strings.Builder
	fmt.Fprintln(&sb, c.camera.Width(), c.camera.Height())
	for y := c.camera.Y; y <= c.camera.YMax(); y++ {
		for x := c.camera.X; x <= c.camera.XMax(); x++ {
			px := c.canvas.ZPixel(x, y).Px
			bg, _ := px.Bg()
			fg := px.Fg
			if gp.Uses8BitColors() {
				fg, bg = xterm(fg), xterm(bg)
			}
			fmt.Fprintf(&sb, "%d %06x %06x\n", px.Char, fg.RGB(), bg.RGB())
		}
	}
	if err := os.WriteFile(*snapDir+"/"+name+".snap", []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// xterm returns the color that a terminal with 256 colors shows.
func xterm(c gp.Color) gp.Color {
	n := int(c.Xterm())
	if n >= 232 {
		v := uint8(8 + 10*(n-232))
		return gp.NewColor(v, v, v)
	}
	if n < 16 {
		return c
	}
	n -= 16
	f := func(v int) uint8 {
		if v == 0 {
			return 0
		}
		return uint8(55 + 40*v)
	}
	return gp.NewColor(f(n/36), f(n/6%6), f(n%6))
}

// skipIntro plays the scene until the player can move.
func (c *testContext) skipIntro(s *playScene) {
	for s.phase == phaseIntro {
		c.wait(1)
	}
}
