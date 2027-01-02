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

// A path of a squad is a Catmull-Rom curve through control points. It is kept as
// points along the curve with their distance from the start.

const pathSteps = 32 // Points for each part of a curve.

type path struct {
	name  string
	pts   []vec
	dist  []fix // From the start to each point.
	speed fix   // Of a creature on it, per tick.
}

func (p *path) length() fix { return p.dist[len(p.dist)-1] }

// at returns the point at a distance from the start.
func (p *path) at(d fix) vec {
	lo, hi := 0, len(p.pts)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if p.dist[mid] < d {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == 0 {
		return p.pts[0]
	}
	a, b := p.pts[lo-1], p.pts[lo]
	seg := p.dist[lo] - p.dist[lo-1]
	f := min(d-p.dist[lo-1], seg)
	if seg == 0 {
		return b
	}
	return vec{a.x + fix(int64(b.x-a.x)*int64(f)/int64(seg)), a.y + fix(int64(b.y-a.y)*int64(f)/int64(seg))}
}

// pathPoints are the control points of the left paths, in dots. The right ones are mirrored.
var pathPoints = []struct {
	name   string
	points [][2]int
}{
	{"hook", [][2]int{{-8, 10}, {18, 5}, {52, 10}, {72, 28}, {58, 50}, {32, 48}, {28, 30}}},
	{"spiral", [][2]int{{10, -10}, {10, 14}, {24, 42}, {50, 54}, {74, 36}, {64, 12}, {40, 12}, {36, 30}}},
	{"wave", [][2]int{{-8, 30}, {10, 12}, {28, 40}, {46, 12}, {64, 40}, {82, 22}, {66, 10}}},
	{"dive-in", [][2]int{{24, -10}, {26, 14}, {18, 40}, {36, 58}, {62, 52}, {64, 34}, {50, 24}}},
	{"figure", [][2]int{{-8, 48}, {20, 42}, {48, 26}, {72, 10}, {86, 26}, {70, 42}, {48, 28}, {28, 12}}},
	{"low-pass", [][2]int{{-8, 40}, {12, 56}, {46, 59}, {78, 56}, {86, 36}, {66, 22}}},
	// Comes up from the sea beside the field.
	{"undertow", [][2]int{{-10, 84}, {-10, 70}, {-9, 54}, {8, 46}, {32, 54}, {58, 48}, {68, 34}, {50, 20}, {24, 26}}},
}

var paths = buildPaths()

// pathIndex returns the path with a name such as "hook-left".
func pathIndex(name string) (int, bool) {
	for i := range paths {
		if paths[i].name == name {
			return i, true
		}
	}
	return 0, false
}

func buildPaths() []path {
	var all []path
	for _, def := range pathPoints {
		for _, side := range []string{"-left", "-right"} {
			ctrl := make([]vec, len(def.points))
			for i, q := range def.points {
				x := q[0]
				if side == "-right" {
					x = fieldW - x
				}
				ctrl[i] = vec{toFix(x), toFix(q[1])}
			}
			all = append(all, buildPath(def.name+side, ctrl))
		}
	}
	return all
}

func buildPath(name string, c []vec) path {
	p := path{name: name, pts: []vec{c[0]}, dist: []fix{0}}
	for i := 0; i < len(c)-1; i++ {
		p0, p1, p2, p3 := c[max(i-1, 0)], c[i], c[i+1], c[min(i+2, len(c)-1)]
		for k := int64(1); k <= pathSteps; k++ {
			q := vec{catmull(p0.x, p1.x, p2.x, p3.x, k), catmull(p0.y, p1.y, p2.y, p3.y, k)}
			last := p.pts[len(p.pts)-1]
			p.dist = append(p.dist, p.length()+length(q.x-last.x, q.y-last.y))
			p.pts = append(p.pts, q)
		}
	}
	// A short path is flown more slowly, so that each one takes at least pathTicks on the field.
	p.speed = min(perTick(pathSpeed), p.onField()/pathTicks)
	return p
}

// onField returns the length of the part that is on the field.
func (p *path) onField() fix {
	var sum fix
	for i := 1; i < len(p.pts); i++ {
		if inField(p.pts[i]) {
			sum += p.dist[i] - p.dist[i-1]
		}
	}
	return sum
}

// catmull returns the value of a Catmull-Rom curve at k/pathSteps between p1 and p2.
func catmull(p0, p1, p2, p3 fix, k int64) fix {
	const n = int64(pathSteps)
	a, b, c, d := int64(p0), int64(p1), int64(p2), int64(p3)
	v := 2*b*n*n*n + (c-a)*k*n*n + (2*a-5*b+4*c-d)*k*k*n + (3*b-a-3*c+d)*k*k*k
	return fix(v / (2 * n * n * n))
}
