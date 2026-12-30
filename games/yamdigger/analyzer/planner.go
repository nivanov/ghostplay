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

package analyzer

import (
	"cmp"
	"slices"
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

// planner knows the ways in the map as it is at the start, and uses them to judge a game.
type planner struct {
	door   int
	shafts []shaft
	places [numPlaces]costs          // As [from][to].
	yams   [numCells][numCells]int16 // From touching one cell to touching another one.
}

func newPlanner(g *Grid, door Point) *planner {
	p := &planner{door: door.id()}
	w := newWays(g)
	p.shafts = w.shafts
	var f finder
	for from := range p.places {
		f.from(w, &p.places[from], nil, from)
	}
	// The way from where the player shoots to a shaft can go through another shaft.
	for range 2 {
		walks := p.places
		for from := range p.places {
			f.from(w, &p.places[from], &walks, from)
		}
	}
	for from := range p.yams {
		for to := range p.yams[from] {
			best := noWay
			for _, place := range touching(from) {
				best = min(best, p.places[place].touch(to))
			}
			p.yams[from][to] = int16(best)
		}
	}
	return p
}

func yamsOf(g *Grid) []int {
	var yams []int
	for x := range g {
		for y, c := range g[x] {
			if c == Yam {
				yams = append(yams, cellID(x, y))
			}
		}
	}
	return yams
}

// targets returns up to n yams to go to next: near ones, from which the others can still be reached. If all
// yams are gone it is the door.
func (p *planner) targets(v *View, n int) []int {
	yams := yamsOf(&v.Grid)
	switch {
	case v.YamsLeft == 0:
		return []int{p.door}
	case len(yams) == 0:
		return []int{waitTarget}
	}
	from := &p.places[v.Player.id()]
	cost := map[int]int{}
	for _, yam := range yams {
		c := from.touch(yam)
		for _, other := range yams {
			if p.yams[yam][other] == noWay {
				c += costDoomed
			}
		}
		cost[yam] = c
	}
	slices.SortStableFunc(yams, func(a, b int) int { return cmp.Compare(cost[a], cost[b]) })
	return yams[:min(n, len(yams))]
}

// rest returns about how many ticks the player needs for the rest of the level. It is the length of the
// shortest tree that connects the player, the nearest yams that open the door, and the door.
func (p *planner) rest(v *View) int {
	const maxLink = 400
	yams := yamsOf(&v.Grid)
	from := &p.places[v.Player.id()]
	total := 150 * max(v.YamsLeft-len(yams), 0) // Those that the guards have.
	link := make([]int, len(yams))
	for i, yam := range yams {
		link[i] = from.touch(yam)
		if link[i] == noWay {
			total += costDoomed
		}
		if p.yams[yam][p.door] == noWay {
			total += costDoomed
		}
		for _, other := range yams[:i] {
			if p.yams[yam][other] == noWay && p.yams[other][yam] == noWay {
				total += costDoomed
			}
		}
		link[i] = min(link[i], maxLink)
	}
	toDoor := noWay
	for range min(v.YamsLeft, len(yams)) {
		next := 0
		for i := range yams {
			if link[i] < link[next] {
				next = i
			}
		}
		yam := yams[next]
		total += link[next]
		toDoor = min(toDoor, int(p.yams[yam][p.door]))
		last := len(yams) - 1
		yams[next], link[next] = yams[last], link[last]
		yams, link = yams[:last], link[:last]
		for i, other := range yams {
			there, back := min(p.yams[yam][other], maxLink), min(p.yams[other][yam], maxLink)
			link[i] = min(link[i], int(there+back)/2)
		}
	}
	if toDoor == noWay {
		toDoor = from.touch(p.door)
	}
	return total + toDoor
}

// opening is one or two bricks that the player can shoot before going somewhere else.
type opening struct {
	row, min, max int
}

func (o opening) isOpen(g *Grid) bool { return g[o.min][o.row] != Brick && g[o.max][o.row] != Brick }

// openings returns up to n openings that can help to get to a yam or to get away from it, the nearest first:
// shafts, and bricks that hold back lava.
func (p *planner) openings(v *View, n int) []opening {
	cost := map[opening]int{}
	from := &p.places[v.Player.id()]
	add := func(o opening, places []shootPlace) {
		if o.isOpen(&v.Grid) {
			return
		}
		for _, s := range places {
			if c := int(from[s.place]) + s.cost; c < noWay {
				if old, ok := cost[o]; !ok || c < old {
					cost[o] = c
				}
			}
		}
	}
	for i := range p.shafts {
		s := &p.shafts[i]
		add(opening{s.row, s.min, s.max}, s.shootFrom)
	}
	for x := 1; x < Width-1; x++ {
		for y := 1; y < Height-1; y++ {
			if v.Grid[x][y] == Brick && (v.Grid[x+1][y] == Lava || v.Grid[x][y-1] == Lava) {
				s := shaft{row: y, min: x, max: x}
				s.findShootPlaces(&v.Grid)
				add(opening{y, x, x}, s.shootFrom)
			}
		}
	}
	all := make([]opening, 0, len(cost))
	for o := range cost {
		all = append(all, o)
	}
	slices.SortFunc(all, func(a, b opening) int {
		return cmp.Or(cmp.Compare(cost[a], cost[b]), cmp.Compare(a.row, b.row), cmp.Compare(a.min, b.min), cmp.Compare(a.max, b.max))
	})
	return all[:min(n, len(all))]
}
