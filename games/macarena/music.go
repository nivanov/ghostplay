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
	"math"
	"math/cmplx"
	"time"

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

const (
	numBands   = 32   // Of the equalizer, from low to high tones.
	fftSize    = 2048 // In samples, a power of 2.
	lowTone    = 90   // In Hz.
	highTone   = 7000
	levelRange = 4.2 // Between silence and the loudest sound of a band, as a natural logarithm.

	// The beat of the sound. TestBeats compares it with the spectrum.
	beatsPerMinute = 110
	firstBeat      = 0.37 // In seconds.
)

// spectrum is what can be heard at each frame of the music. It is calculated before the game starts, and
// starts over when the music does.
type spectrum struct {
	levels [][numBands]float32 // From 0 to 1, for each frame.
}

func newSpectrum(snd *gp.Sound) *spectrum {
	var samples []float64
	for left, right := range snd.Samples() {
		samples = append(samples, float64(left+right)/2)
	}
	rate := snd.SampleRate()
	n := max(int(snd.Duration()*gp.FPS/time.Second), 1)
	s := &spectrum{levels: make([][numBands]float32, n)}

	var loudest [numBands]float64
	logs := make([][numBands]float64, n)
	buf := make([]complex128, fftSize)
	for i := range logs {
		for j := range buf {
			buf[j] = 0
			if k := i*rate/gp.FPS + j; k < len(samples) {
				buf[j] = complex(samples[k]*(0.5-0.5*math.Cos(2*math.Pi*float64(j)/fftSize)), 0)
			}
		}
		fft(buf)
		for b := range numBands {
			from := toneOf(b) * fftSize / float64(rate)
			to := max(toneOf(b+1)*fftSize/float64(rate), from+1)
			sum := 0.0
			for j := int(from); j < int(to); j++ {
				sum += cmplx.Abs(buf[j])
			}
			logs[i][b] = sum / float64(int(to)-int(from))
			loudest[b] = max(loudest[b], logs[i][b])
		}
	}
	for i := range logs {
		for b, v := range logs[i] {
			if v > 0 {
				s.levels[i][b] = float32(max(1+math.Log(v/loudest[b])/levelRange, 0))
			}
		}
	}
	return s
}

// toneOf returns the lowest tone of a band in Hz.
func toneOf(band int) float64 {
	return lowTone * math.Pow(float64(highTone)/lowTone, float64(band)/numBands)
}

// isBeat reports whether a beat starts at a frame.
func isBeat(frame int) bool {
	beatAt := func(frame int) int { // Number of the last beat before the end of the frame.
		return int(math.Floor((float64(frame+1)/gp.FPS - firstBeat) * beatsPerMinute / 60))
	}
	return beatAt(frame) >= 0 && beatAt(frame) > beatAt(frame-1)
}

// frameAt returns the frame of the music at a time since it has started.
func (s *spectrum) frameAt(elapsed time.Duration) int {
	return int(max(elapsed, 0)*gp.FPS/time.Second) % len(s.levels)
}

// fft is the fast Fourier transform. The length of a must be a power of 2.
func fft(a []complex128) {
	n := len(a)
	if n == 1 {
		return
	}
	even, odd := make([]complex128, n/2), make([]complex128, n/2)
	for i := range even {
		even[i], odd[i] = a[2*i], a[2*i+1]
	}
	fft(even)
	fft(odd)
	for i := range even {
		t := cmplx.Rect(1, -2*math.Pi*float64(i)/float64(n)) * odd[i]
		a[i], a[i+n/2] = even[i]+t, even[i]-t
	}
}
