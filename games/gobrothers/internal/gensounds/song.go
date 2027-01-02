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

// The voices of a track. In most tracks these are 2 pulse waves, a triangle for the bass, a
// bell and noise for the drums. The other voices are free, and a bell jingle uses up to 8.
const (
	lead = iota
	harmony
	bass
	bell
	extra1
	extra2
	extra3
	percussion
	numVoices
)

var voiceNames = [numVoices]string{"lead", "harmony", "bass", "bell", "extra1", "extra2", "extra3", "drums"}

// part is a section of a track: the notation of each voice. An empty voice is silent.
type part [numVoices]string

type track struct {
	name  string
	bpm   float64
	beat  int // Sixteenths for each beat of bpm: 4, or 6 in 6/8.
	bar   int // Sixteenths for each bar.
	key   key
	parts map[string]part
	order []string
	// The instruments of the tone voices.
	voices [percussion]instrument
	// The echo of the second pulse voice.
	echo, echoGain float64 // Delay in sixteenths, volume of each repeat.
	isLoop         bool
	tail           float64 // Seconds after the last note, for tracks that are played once.
}

// The RMS level of all tracks, and where the soft limiter starts and ends. limitTo is below
// -1 dBFS.
const (
	musicRMS  = 0.11
	limitFrom = 0.6
	limitTo   = 0.87
)

// sixteenth returns the number of samples of a sixteenth.
func (t track) sixteenth() float64 { return musicRate * 60 / t.bpm / float64(t.beat) }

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
			if text == "" {
				continue
			}
			events, n, err := parse(text, t.bar, v == percussion)
			if err != nil {
				return all, 0, fmt.Errorf("part %s, %s: %w", name, voiceNames[v], err)
			}
			if partLength == 0 {
				partLength = n
			} else if n != partLength {
				return all, 0, fmt.Errorf("part %s: %s has %d sixteenths, others have %d",
					name, voiceNames[v], n, partLength)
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

	for v := range percussion {
		if len(events[v]) == 0 {
			continue
		}
		c := voice()
		for _, e := range events[v] {
			c.note(t.voices[v], e, at(e.start), at(e.start+e.length)-at(e.start))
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
			s := hits[name]
			if s == nil {
				s = drums[name].samples(uint64(name))
				hits[name] = s
			}
			for k, x := range s {
				mix.add(at(e.start)+k, float64(x*0.3))
			}
		}
	}
	lowPass(mix.s, musicRate, 7500, t.isLoop)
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
	for i := range s {
		s[i] -= mean
	}
	// The limiter takes level away from tracks with high peaks, so the gain is found in steps.
	dry := append([]float64(nil), s...)
	gain := musicRMS / rms(dry)
	for range 6 {
		for i, v := range dry {
			v *= gain
			if a := math.Abs(v); a > limitFrom {
				const knee = limitTo - limitFrom
				v = math.Copysign(limitFrom+float64(knee*math.Tanh((a-limitFrom)/knee)), v)
			}
			s[i] = v
		}
		gain *= musicRMS / rms(s)
	}
}

func rms(s []float64) float64 {
	sum := 0.0
	for _, v := range s {
		sum += float64(v * v)
	}
	return math.Sqrt(sum / float64(len(s)))
}

// tracks returns all music.
func tracks() []track {
	list := []track{
		title(), surface(), night(), silent(), under(), water(), castle(), boss(), comet(), ending(),
		card(), rope(), lost(), over(), hurry(),
	}
	for n := 1; n <= 8; n++ {
		list = append(list, bellJingle(n))
	}
	return list
}
