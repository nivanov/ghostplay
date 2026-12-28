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
	"cmp"
	"fmt"
	"math"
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

// LagrangePoly returns the Lagrange interpolating polynomial: a function that goes
// smoothly through all the given points. Each point is {x, y}, and the points can be in
// any order. Outside the points, and between them if there are many, the values can be far
// from those of the points. It panics if there are fewer than two points or if two of them
// have the same x.
//
//	// Slow down from 1 to 0.3 while x goes from 0 to 40.
//	speed := LagrangePoly([][2]float32{{0, 1}, {10, 0.5}, {40, 0.3}})
//
// See https://en.wikipedia.org/wiki/Lagrange_polynomial.
func LagrangePoly(points [][2]float32) func(x float32) float32 {
	if len(points) < 2 {
		panic("ghostplay: interpolation needs at least two points")
	}
	points = slices.Clone(points)
	slices.SortFunc(points, func(a, b [2]float32) int { return cmp.Compare(a[0], b[0]) })
	xs, ys := make([]float64, len(points)), make([]float64, len(points))
	for i, p := range points {
		if i > 0 && !(points[i-1][0] < p[0]) { // Also true for NaN.
			panic(fmt.Sprintf("ghostplay: interpolation points %v and %v need different x", points[i-1], p))
		}
		xs[i], ys[i] = float64(p[0]), float64(p[1])
	}
	return func(x float32) float32 { return float32(neville(xs, ys, float64(x))) }
}

// neville returns the value at x of the polynomial through the given points, which must be
// sorted. It is Neville's algorithm with the same steps as PolynomialFunctionLagrangeForm in
// Apache Commons Math. It starts with the y of the nearest point and adds corrections from c
// and d, which are the differences between polynomials through more and more points.
func neville(xs, ys []float64, x float64) float64 {
	nearest, minDist := 0, math.Inf(1)
	for i := range xs {
		if dist := math.Abs(x - xs[i]); dist < minDist {
			nearest, minDist = i, dist
		}
	}
	c, d := slices.Clone(ys), slices.Clone(ys)
	y := ys[nearest]
	for i := 1; i < len(xs); i++ {
		n := len(xs) - i
		for j := range n {
			w := (c[j+1] - d[j]) / (xs[j] - xs[i+j])
			// The conversions keep the compiler from fusing operations, which would change
			// the rounding on some CPUs.
			c[j] = float64((xs[j] - x) * w)
			d[j] = float64((xs[i+j] - x) * w)
		}
		if 2*nearest < n+1 {
			y += c[nearest]
		} else {
			nearest--
			y += d[nearest]
		}
	}
	return y
}

// LinearGradientFunc returns a function that returns the next of the given number of values
// going from f1 to f2 on each call, and starts over after the last one. The first value is
// f1 and the last one is a step away from f2. It panics if steps is not positive.
//
// For colors use [ColorGradientFunc].
func LinearGradientFunc(f1, f2 float32, steps int) func() float32 {
	if steps <= 0 {
		panic(fmt.Sprintf("ghostplay: invalid gradient steps %d: must be > 0", steps))
	}
	df := (f2 - f1) / float32(steps)
	i := 0
	return func() float32 {
		f := f1 + float32(float32(i)*df)
		i = (i + 1) % steps
		return f
	}
}
