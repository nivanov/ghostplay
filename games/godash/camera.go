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

import gp "github.com/nivanov/ghostplay"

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
	cellW = 4 // The size of a cell in characters.
	cellH = 2
	hudH  = 2 // Rows of the status line and the line above it.

	focusID = "player"
	panStep = 2 // Columns per frame. It is half as many rows.
)

// focusSprite is the invisible object that the camera follows. It is where the player is drawn.
type focusSprite struct {
	gp.BaseSceneObject
	rect gp.Rect
}

func newFocusSprite() *focusSprite {
	return &focusSprite{BaseSceneObject: gp.NewBaseSceneObject(focusID)}
}

// Rect implements [gp.SceneObject].
func (s *focusSprite) Rect() gp.Rect { return s.rect }

// Z implements [gp.SceneObject].
func (s *focusSprite) Z() int { return 0 }

func (s *focusSprite) moveTo(x, y int) { s.rect = gp.NewRect(x, y, gp.MustDim(cellW, cellH)) }

// visibleDim returns the size of the visible part of a cave in cells.
func (c *cave) visibleDim() (w, h int) {
	return c.visible[2] - c.visible[0] + 1, c.visible[3] - c.visible[1] + 1
}

// sceneDim returns the size of the scene for a cave. The rows at the bottom are for the status line, which
// would always hide the last row of the cave without them.
func (c *cave) sceneDim() gp.Dim {
	w, h := c.visibleDim()
	return gp.MustDim(w*cellW, h*cellH+hudH)
}

// setUpCamera lets a camera follow the player.
func setUpCamera(cam *gp.Camera) {
	cam.SetFocusTrackID(focusID)
	cam.SetPanningStepX(panStep)
	cam.SetPanningStepY(panStep / 2)
	// The camera goes on until the player is in the center, and shows what is ahead.
	cam.SetMinPanningX(false)
	cam.SetMinPanningY(false)
}

// focusInsets returns the insets of the focus frame for the visible part of the scene.
func focusInsets(frame gp.Rect) gp.Insets {
	in := gp.NewInsets(frame.Width()/4, frame.Height()/4)
	return in.WithBottom(in.Bottom + hudH)
}

// hudRect returns the place of the status line and the line above it.
func hudRect(frame gp.Rect) gp.Rect {
	return gp.NewRect(frame.X, frame.Y+frame.Height()-hudH, gp.MustDim(frame.Width(), hudH))
}

// caveRect returns the part of the frame above the status line.
func caveRect(frame gp.Rect) gp.Rect {
	return gp.NewRect(frame.X, frame.Y, gp.MustDim(frame.Width(), frame.Height()-hudH))
}
