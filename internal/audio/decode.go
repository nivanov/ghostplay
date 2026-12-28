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

package audio

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"iter"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/vorbis"
	"github.com/gopxl/beep/v2/wav"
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

// Clip is a decoded sound. It doesn't change, so several players can share it.
//
// The whole sound is in memory, 4 bytes per frame, which is about 10 MB per minute. In return,
// seeking is exact and nothing is decoded while the sound plays.
type Clip struct {
	frames [][2]int16 // Left and right samples.
	rate   int        // Frames per second.
}

// Duration returns the duration at the normal playback rate.
func (c *Clip) Duration() time.Duration { return c.timeAt(float64(len(c.frames))) }

// Rate returns the number of frames per second.
func (c *Clip) Rate() int { return c.rate }

// Samples iterates over the left and right samples of all frames, from -1 to 1.
func (c *Clip) Samples() iter.Seq2[float32, float32] {
	return func(yield func(left, right float32) bool) {
		for _, f := range c.frames {
			if !yield(float32(f[0])/(1<<15), float32(f[1])/(1<<15)) {
				return
			}
		}
	}
}

func (c *Clip) timeAt(frame float64) time.Duration {
	return time.Duration(frame / float64(c.rate) * float64(time.Second))
}

// Decode decodes the data of a sound file. The extension selects the format: .wav, .mp3, .ogg
// (Vorbis) or .flac.
func Decode(data []byte, ext string) (clip *Clip, err error) {
	var decode func(io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error)
	switch ext {
	case ".wav":
		decode = func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) { return wav.Decode(r) }
	case ".mp3":
		decode = mp3.Decode
	case ".ogg":
		decode = vorbis.Decode
	case ".flac":
		decode = func(r io.ReadCloser) (beep.StreamSeekCloser, beep.Format, error) { return flac.Decode(r) }
	default:
		return nil, fmt.Errorf("unsupported extension %q, must be .wav, .mp3, .ogg or .flac", ext)
	}

	// Some of the decoders panic on damaged files.
	defer func() {
		if r := recover(); r != nil {
			clip, err = nil, fmt.Errorf("file is damaged: %v", r)
		}
	}()
	src, format, err := decode(io.NopCloser(bytes.NewReader(data)))
	if err != nil {
		return nil, err
	}
	if format.SampleRate <= 0 {
		return nil, fmt.Errorf("invalid sample rate %d", format.SampleRate)
	}

	var frames [][2]int16
	if ext == ".wav" {
		// The length is in the header, but it can be wrong. A frame has at least one byte.
		frames = make([][2]int16, 0, min(max(src.Len(), 0), len(data)))
	}
	buf := make([][2]float64, 4096)
	for {
		n, ok := src.Stream(buf)
		for _, f := range buf[:n] {
			frames = append(frames, [2]int16{toInt16(f[0]), toInt16(f[1])})
		}
		if !ok || n == 0 { // The WAV decoder returns 0 and true forever if the file is cut off.
			break
		}
	}
	if err := src.Err(); err != nil {
		return nil, err
	}
	if len(frames) == 0 {
		return nil, errors.New("file has no sound")
	}
	return &Clip{frames, int(format.SampleRate)}, nil
}

func toInt16(v float64) int16 { return int16(clamp(v*(1<<15), -1<<15, 1<<15-1)) }

// clamp returns v limited to the range from lo to hi, and lo if v is not a number.
func clamp(v, lo, hi float64) float64 {
	if !(v >= lo) {
		return lo
	}
	return min(v, hi)
}
