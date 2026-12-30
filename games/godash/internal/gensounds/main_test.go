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
	"encoding/binary"
	"math"
	"testing"
	"testing/fstest"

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

func TestEffects(t *testing.T) {
	all := effects()
	if len(all) != 17 {
		t.Fatalf("got %d effects, want 17", len(all))
	}
	for name, s := range all {
		if len(s) == 0 {
			t.Errorf("%s: no samples", name)
			continue
		}
		peak, sum, step := 0.0, 0.0, 0.0
		for i, v := range s {
			peak = max(peak, math.Abs(v))
			sum += v
			if i > 0 {
				step = max(step, math.Abs(v-s[i-1]))
			}
		}
		if peak < 0.1 || peak > 0.7+1e-9 {
			t.Errorf("%s: peak %g", name, peak)
		}
		if mean := sum / float64(len(s)); math.Abs(mean) > 0.001 {
			t.Errorf("%s: DC offset %g", name, mean)
		}
		first, last := s[0], s[len(s)-1]
		if name == "amoeba.wav" || name == "magic.wav" {
			if d := math.Abs(first - last); d > step+1e-9 {
				t.Errorf("%s: step %g at the loop point, %g inside", name, d, step)
			}
		} else if math.Abs(first) > 0.001 || math.Abs(last) > 0.001 {
			t.Errorf("%s: starts at %g and ends at %g", name, first, last)
		}

		data := encode(s)
		if string(data[:4]) != "RIFF" || string(data[8:16]) != "WAVEfmt " ||
			int(binary.LittleEndian.Uint32(data[4:])) != len(data)-8 ||
			int(binary.LittleEndian.Uint32(data[40:])) != 2*len(s) || len(data) != 44+2*len(s) {
			t.Errorf("%s: invalid header", name)
		}
		snd, err := gp.LoadSound(fstest.MapFS{name: {Data: data}}, name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if n := int(snd.Duration().Seconds()*rate + 0.5); snd.SampleRate() != rate || n != len(s) {
			t.Errorf("%s: loaded %d samples at %d Hz", name, n, snd.SampleRate())
		}
		snd.Close()
	}
}
