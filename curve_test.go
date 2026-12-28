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
	"math"
	"testing"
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

// The expected values are from PolynomialFunctionLagrangeForm in Apache Commons Math 3.6.1,
// which the Scala version uses.
func TestLagrangePoly(t *testing.T) {
	four := map[float32]float32{
		0: 1.5, 1: 1.2283334, 2: 0.9962302, 3: 0.8, 5: 0.50039685, 7: 0.3, 11: 0.078730166,
		15: -0.1, 20: -0.62341267,
	}
	tests := []struct {
		name   string
		points [][2]float32
		want   map[float32]float32
	}{
		{"line", [][2]float32{{0, 1}, {10, 2}}, map[float32]float32{-3: 0.7, 0: 1, 5: 1.5, 10: 2, 20: 3}},
		{"curve", [][2]float32{{0, 1.5}, {3, 0.8}, {7, 0.3}, {15, -0.1}}, four},
		{"unsorted", [][2]float32{{7, 0.3}, {0, 1.5}, {15, -0.1}, {3, 0.8}}, four},
	}
	for _, tt := range tests {
		first := tt.points[0]
		f := LagrangePoly(tt.points)
		if tt.points[0] != first {
			t.Errorf("%s: the points were reordered", tt.name)
		}
		tt.points[0] = [2]float32{100, 100} // Must not change f.
		for x, want := range tt.want {
			// Commons Math gets its points as doubles, and here they are float32 values.
			if got := f(x); math.Abs(float64(got-want)) > 1e-6 {
				t.Errorf("%s: f(%v) = %v, want %v", tt.name, x, got, want)
			}
		}
	}
}

func TestLinearGradientFunc(t *testing.T) {
	next := LinearGradientFunc(1, 3, 4)
	want := []float32{1, 1.5, 2, 2.5}
	for i := range 9 {
		if got := next(); got != want[i%4] {
			t.Errorf("value %d = %v, want %v", i, got, want[i%4])
		}
	}
}

func TestCurvePanics(t *testing.T) {
	nan := float32(math.NaN())
	expectPanic(t, "no points", func() { LagrangePoly(nil) })
	expectPanic(t, "one point", func() { LagrangePoly([][2]float32{{1, 1}}) })
	expectPanic(t, "same x", func() { LagrangePoly([][2]float32{{1, 1}, {2, 1}, {1, 2}}) })
	expectPanic(t, "NaN x", func() { LagrangePoly([][2]float32{{1, 1}, {nan, 1}}) })
	expectPanic(t, "no steps", func() { LinearGradientFunc(1, 2, 0) })
	expectPanic(t, "negative steps", func() { LinearGradientFunc(1, 2, -1) })
}
