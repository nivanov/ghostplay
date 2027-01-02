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
	"slices"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/particles"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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
	demoStepTime = 2 // In frames.
	demoMaxSize  = 45
	demoMinSize  = 8
)

// demo is a snake that finds its way to the yams on the title screen, around the text.
type demo struct {
	*garden
	fx      *particles.Effects
	blocked []gp.Rect // Where the text is, in characters.
	cells   []gp.Int2 // From the head to the tail.
	dir     gp.Int2   // Of the last step.
	yam     gp.Int2   // In cells.
	yams    swallowed // Inside the snake.
	parents []gp.Int2 // Of each cell in the last search.
	seen    []bool    // By the last search.
	queue   []gp.Int2 // Of the last search.
}

var directions = []gp.Int2{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}}

func add(a, b gp.Int2) gp.Int2 { return gp.Int2{X: a.X + b.X, Y: a.Y + b.Y} }

func newDemo(screen gp.Rect, blocked []gp.Rect, fx *particles.Effects) *demo {
	d := &demo{garden: newGarden(screen), fx: fx, blocked: blocked}
	d.restart()
	return d
}

func (d *demo) cols() int { return d.field.Width() / 2 }

func (d *demo) restart() {
	d.cells = d.cells[:0]
	for i := range demoMinSize {
		d.cells = append(d.cells, gp.Int2{X: demoMinSize - i, Y: 0})
	}
	d.dir, d.yams = gp.Int2{X: 1}, nil
	d.dropYam()
}

// isFree reports whether the snake can go to a cell. The tail moves away in time.
func (d *demo) isFree(cell gp.Int2) bool {
	if cell.X < 0 || cell.X >= d.cols() || cell.Y < 0 || cell.Y >= d.field.Height() {
		return false
	}
	return !d.isBlocked(cell) && !slices.Contains(d.cells[:len(d.cells)-1], cell)
}

func (d *demo) isBlocked(cell gp.Int2) bool {
	return slices.ContainsFunc(d.blocked, func(r gp.Rect) bool {
		return r.Contains(cell.X*2, cell.Y) || r.Contains(cell.X*2+1, cell.Y)
	})
}

func (d *demo) dropYam() {
	for range 200 { // In a tiny window there can be no space at all.
		d.yam = gp.Int2{X: gp.RandIntIncl(1, d.cols()-2), Y: gp.RandIntIncl(1, d.field.Height()-2)}
		if d.isFree(d.yam) {
			break
		}
	}
	growEffects(d.fx, d.yam.X*2, d.yam.Y)
}

// next returns the first step of the shortest way to the yam, or any free cell if there is no way.
func (d *demo) next() (gp.Int2, bool) {
	w, h := d.cols(), d.field.Height()
	if len(d.seen) != w*h {
		d.seen, d.parents = make([]bool, w*h), make([]gp.Int2, w*h)
	}
	for i := range d.seen {
		d.seen[i] = false
	}
	for _, cell := range d.cells[:len(d.cells)-1] {
		if cell.X < w && cell.Y < h {
			d.seen[cell.Y*w+cell.X] = true
		}
	}
	head := d.cells[0]
	d.queue = append(d.queue[:0], head)
	for i := 0; i < len(d.queue); i++ {
		cell := d.queue[i]
		if cell == d.yam {
			for d.parents[cell.Y*w+cell.X] != head {
				cell = d.parents[cell.Y*w+cell.X]
			}
			return cell, true
		}
		for _, dir := range directions {
			n := add(cell, dir)
			if n.X < 0 || n.X >= w || n.Y < 0 || n.Y >= h || d.seen[n.Y*w+n.X] || d.isBlocked(n) {
				continue
			}
			d.seen[n.Y*w+n.X] = true
			d.parents[n.Y*w+n.X] = cell
			d.queue = append(d.queue, n)
		}
	}
	for _, dir := range append([]gp.Int2{d.dir}, directions...) {
		if n := add(head, dir); d.isFree(n) {
			return n, true
		}
	}
	return head, false
}

// update has to be called on each frame.
func (d *demo) update() {
	d.garden.update(d.cells)
	d.yams.update(len(d.cells))
	if d.tick%demoStepTime != 0 {
		return
	}
	n, ok := d.next()
	if !ok {
		for i, cell := range d.cells {
			explodeCell(d.fx, cell, shaders.Gradient(bodyColors, float32(i)/float32(len(d.cells))))
		}
		d.restart()
		return
	}
	d.dir = gp.Int2{X: n.X - d.cells[0].X, Y: n.Y - d.cells[0].Y}
	hasEaten := n == d.yam
	if !hasEaten || len(d.cells) >= demoMaxSize {
		d.cells = d.cells[:len(d.cells)-1]
	}
	d.cells = slices.Insert(d.cells, 0, n)
	if hasEaten {
		d.yams = append(d.yams, 0)
		eatEffects(d.fx, n.X*2, n.Y)
		d.dropYam()
	}
}

func (d *demo) draw(c *gp.Canvas) {
	d.garden.draw(c)
	drawSnake(c, d.field, d.cells, snakeLook{dir: d.dir, tick: d.tick, yams: d.yams})
	drawYam(c, d.field, d.yam.X*2, d.yam.Y, d.tick)
}

// addLights adds the light of the snake and of the yam.
func (d *demo) addLights(m *shaders.LightMap) {
	headLight(m, d.cells[0])
	yamLight(m, d.yam.X*2, d.yam.Y, d.tick)
}

func headLight(m *shaders.LightMap, head gp.Int2) {
	m.Add(float32(head.X*2)+1, float32(head.Y)+0.5, 18, shaders.ToRGB(headColor).Scale(0.55))
}
