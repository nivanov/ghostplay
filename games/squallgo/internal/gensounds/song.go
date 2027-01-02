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
	"fmt"
	"math"
	"strings"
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

// The voices of a track: melody, harmony, bass and drums.
const (
	lead = iota
	harmony
	bass
	percussion
	numVoices
)

var voiceNames = [numVoices]string{"lead", "harmony", "bass", "drums"}

// part is a section of a track: the notation of each voice.
type part [numVoices]string

type track struct {
	key   key
	name  string
	bpm   float64
	parts map[string]part
	order []string
	// The instruments of the 3 tone voices, and others for some parts.
	voices [3]instrument
	other  map[string][3]instrument
	// The echo of the second pulse voice.
	echo, echoGain float64 // Delay in sixteenths, volume of each repeat.
	isLoop         bool
	tail           float64 // Seconds after the last note, for tracks that are played once.
}

// The RMS level of all tracks, and where the soft limiter starts and ends.
const (
	musicRMS  = 0.12
	limitFrom = 0.6
	limitTo   = 0.87
)

// sixteenth returns the number of samples of a sixteenth.
func (t track) sixteenth() float64 { return musicRate * 60 / t.bpm / 4 }

// events returns the events of all voices over the whole track, and its length in sixteenths.
func (t track) events() ([numVoices][]event, int, error) {
	var all [numVoices][]event
	length := 0
	for _, name := range t.order {
		p, ok := t.parts[name]
		if !ok {
			return all, 0, fmt.Errorf("unknown part %q", name)
		}
		partLength := 0
		for v, text := range p {
			events, n, err := parse(text, v == percussion)
			if err != nil {
				return all, 0, fmt.Errorf("part %s, %s: %w", name, voiceNames[v], err)
			}
			if v == 0 {
				partLength = n
			} else if n != partLength {
				return all, 0, fmt.Errorf("part %s: %s has %d sixteenths, %s has %d",
					name, voiceNames[v], n, voiceNames[0], partLength)
			}
			for _, e := range events {
				e.start += length
				all[v] = append(all[v], e)
			}
		}
		length += partLength
	}
	return all, length, nil
}

// partStarts returns the sixteenth at which each entry of the order starts.
func (t track) partStarts() []int {
	var starts []int
	pos := 0
	for _, name := range t.order {
		starts = append(starts, pos)
		_, n, _ := parse(t.parts[name][lead], false)
		pos += n
	}
	return starts
}

func (t track) render() ([]float64, error) {
	events, length, err := t.events()
	if err != nil {
		return nil, err
	}
	spu := t.sixteenth()
	at := func(unit int) int { return int(math.Round(float64(float64(unit) * spu))) }
	n := at(length) + int(float64(t.tail*musicRate))
	voice := func() canvas { return canvas{make([]float64, n), t.isLoop} }
	mix := voice()

	starts := t.partStarts()
	for v := range percussion {
		c := voice()
		section := 0
		for _, e := range events[v] {
			for section+1 < len(starts) && e.start >= starts[section+1] {
				section++
			}
			in := t.voices[v]
			if o, ok := t.other[t.order[section]]; ok {
				in = o[v]
			}
			c.note(in, e, at(e.start), at(e.start+e.length)-at(e.start))
		}
		for i, x := range c.s {
			mix.add(i, x)
			if v != harmony || t.echoGain == 0 {
				continue
			}
			gain := t.echoGain
			for k := 1; gain > 0.05; k++ {
				mix.add(i+k*int(float64(t.echo*spu)), float64(x*gain))
				gain *= t.echoGain
			}
		}
	}

	hits := map[byte][]float64{}
	for _, e := range events[percussion] {
		for i := range len(e.drums) {
			name := e.drums[i]
			d := drums[name]
			s := hits[name]
			if s == nil {
				s = d.samples(uint64(name))
				hits[name] = s
			}
			for k, x := range s {
				mix.add(at(e.start)+k, float64(x*0.3))
			}
		}
	}
	lowPass(mix.s, musicRate, 7000, t.isLoop)
	master(mix.s, t.isLoop)
	return mix.s, nil
}

// master removes the DC offset, brings the track to the common RMS level and limits its peaks.
func master(s []float64, isLoop bool) {
	if !isLoop {
		n := musicRate / 50
		for i := range n {
			s[len(s)-1-i] *= float64(i) / float64(n)
			s[i] *= min(1, float64(i)/40)
		}
	}
	mean := 0.0
	for _, v := range s {
		mean += v / float64(len(s))
	}
	sum := 0.0
	for i := range s {
		s[i] -= mean
		sum += float64(s[i] * s[i])
	}
	gain := musicRMS / math.Sqrt(sum/float64(len(s)))
	for i, v := range s {
		v *= gain
		if a := math.Abs(v); a > limitFrom {
			const knee = limitTo - limitFrom
			v = math.Copysign(limitFrom+float64(knee*math.Tanh((a-limitFrom)/knee)), v)
		}
		s[i] = v
	}
}

// drumTable returns a line for a looped track: its name, its length in seconds, and the
// start and strength of each drum hit that distant lightning answers. The game reads it.
func (t track) drumTable() (string, error) {
	events, length, err := t.events()
	if err != nil {
		return "", err
	}
	seconds := t.sixteenth() / musicRate
	var b strings.Builder
	fmt.Fprintf(&b, "%s %.4f", t.name, float64(length)*seconds)
	for _, e := range events[percussion] {
		strength := 0.0
		for i := range len(e.drums) {
			strength = max(strength, drums[e.drums[i]].flash)
		}
		if strength > 0 {
			fmt.Fprintf(&b, " %.4f:%g", float64(e.start)*seconds, strength)
		}
	}
	b.WriteByte('\n')
	return b.String(), nil
}

// tracks returns all music.
func tracks() []track {
	return []track{
		title(), region1(), region2(), region3(), region4(), region5(), calm(), boss(), ending(),
		startJingle(), wonJingle(), lostJingle(), overJingle(),
	}
}
