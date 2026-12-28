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

package shaders

import (
	"fmt"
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

func rows(m *ghostplay.Array2D[int]) [][]int {
	rows := make([][]int, m.Dim().Height())
	for x, y := range m.Rect().Points() {
		rows[y] = append(rows[y], m.Get(x, y))
	}
	return rows
}

func TestSlideDirectionMatrix(t *testing.T) {
	tests := []struct {
		dir    SlideDirection
		w, h   int
		frames int
		want   string
	}{
		{SlideLeftToRight, 4, 2, 8, "[[2 4 6 8] [2 4 6 8]]"},
		{SlideRightToLeft, 4, 2, 8, "[[8 6 4 2] [8 6 4 2]]"},
		{SlideTopToBottom, 2, 4, 8, "[[2 2] [4 4] [6 6] [8 8]]"},
		{SlideTopToBottom, 4, 2, 8, "[[4 4 4 4] [8 8 8 8]]"},
		{SlideBottomToTop, 2, 4, 8, "[[8 8] [6 6] [4 4] [2 2]]"},
		{SlideHorCollapse, 1, 4, 8, "[[0] [4] [4] [0]]"},
		{SlideHorCollapse, 1, 5, 10, "[[0] [4] [8] [4] [0]]"},
		{SlideHorExpand, 1, 4, 8, "[[8] [4] [4] [8]]"},
		{SlideHorExpand, 1, 5, 10, "[[10] [6] [2] [6] [10]]"},
		{SlideVerCollapse, 5, 1, 10, "[[0 4 8 4 0]]"},
		{SlideVerExpand, 5, 1, 10, "[[10 6 2 6 10]]"},
		{SlideCentrifugal, 5, 3, 10, "[[10 9 8 9 10] [8 4 0 4 8] [10 9 8 9 10]]"},
		{SlideCentripetal, 5, 3, 10, "[[0 1 2 1 0] [2 6 10 6 2] [0 1 2 1 0]]"},
	}
	for _, tt := range tests {
		got := fmt.Sprint(rows(tt.dir.Matrix(ghostplay.MustDim(tt.w, tt.h), tt.frames)))
		if got != tt.want {
			t.Errorf("%v %dx%d: got %s, want %s", tt.dir, tt.w, tt.h, got, tt.want)
		}
	}
}

func TestSlideDirectionMatrixRandom(t *testing.T) {
	const w, h, frames = 40, 30, 1000
	for _, dir := range []SlideDirection{SlideRandom, SlideRandomVertLine, SlideRandomHorLine} {
		m := rows(dir.Matrix(ghostplay.MustDim(w, h), frames))
		sameRows, sameCols := true, true
		for y, row := range m {
			if slices.Min(row) < 0 || slices.Max(row) >= frames {
				t.Errorf("%v: row %d has values outside of [0,%d): %v", dir, y, frames, row)
			}
			sameRows = sameRows && slices.Equal(row, m[0])
			sameCols = sameCols && slices.Min(row) == slices.Max(row)
		}
		if sameRows != (dir == SlideRandomVertLine) || sameCols != (dir == SlideRandomHorLine) {
			t.Errorf("%v: all rows are the same: %t, all columns are the same: %t", dir, sameRows, sameCols)
		}
	}
}

func TestSlideDirections(t *testing.T) {
	dirs := SlideDirections()
	if len(dirs) != 13 || dirs[0].String() != "LEFT_TO_RIGHT" || dirs[12].String() != "RANDOM_HOR_LINE" {
		t.Errorf("got %v", dirs)
	}
	for _, dir := range dirs { // Empty areas have no pixels, but must not panic.
		dir.Matrix(ghostplay.Dim{}, 5)
		dir.Matrix(ghostplay.MustDim(1, 1), 1)
	}
	if got := SlideDirection(13).String(); got != "SlideDirection(13)" {
		t.Errorf("got %q for an unknown direction", got)
	}
}

func TestSlidePanics(t *testing.T) {
	opts := ghostplay.DurationShaderOptions{Duration: 10 * ghostplay.FrameTime, BgPx: bgPx}
	for name, f := range map[string]func(){
		"matrix direction": func() { SlideDirection(-1).Matrix(ghostplay.MustDim(1, 1), 1) },
		"matrix frames":    func() { SlideRandom.Matrix(ghostplay.MustDim(1, 1), 0) },
		"slide in":         func() { NewSlideInShader(13, opts) },
		"slide out":        func() { NewSlideOutShader(-1, opts) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			f()
		})
	}
}
