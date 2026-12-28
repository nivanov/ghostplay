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

// Package audio decodes and plays sounds.
package audio

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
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
	sampleRate = 44100 // Frames per second of the output. Most sound files have the same rate.
	frameSize  = 8     // Bytes per frame of the output: two 32-bit floats.

	// bufferTime is the size of each of the two buffers between the mixer and the device. With
	// smaller buffers sounds start earlier, but they can crackle on a busy computer.
	bufferTime = 25 * time.Millisecond
)

// Mixer plays several players at the same time. It is an endless [io.Reader] with stereo sound as
// 32-bit little-endian floats. The zero value is ready to use.
type Mixer struct {
	mu      sync.Mutex
	playing []*Player
	buf     [][2]float64

	device *oto.Player // Kept here because oto closes a player that is garbage collected.
}

// Open plays the mixer on the default audio device. It can be called only once per process. If
// there is no device, it returns an error, but the players go on without a sound, so that their
// positions change and their callbacks are called.
func (m *Mixer) Open() error {
	err := m.openDevice()
	if err != nil {
		go m.playSilently()
	}
	return err
}

func (m *Mixer) openDevice() error {
	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   sampleRate,
		ChannelCount: 2,
		Format:       oto.FormatFloat32LE,
		BufferSize:   bufferTime,
	})
	if err != nil {
		return fmt.Errorf("audio device: %w", err)
	}
	<-ready
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("audio device: %w", err)
	}
	m.device = ctx.NewPlayer(m)
	m.device.SetBufferSize(int(outputFrames(bufferTime)) * frameSize)
	m.device.Play()
	return nil
}

func (m *Mixer) playSilently() {
	start := time.Now()
	var done int64 // Bytes.
	for range time.Tick(bufferTime) {
		total := int64(outputFrames(time.Since(start))) * frameSize
		io.CopyN(io.Discard, m, total-done)
		done = total
	}
}

// add adds p if it is not there yet. The mixer must be locked.
func (m *Mixer) add(p *Player) {
	if !slices.Contains(m.playing, p) {
		m.playing = append(m.playing, p)
	}
}

// Read fills b with the next frames. It never returns an error.
func (m *Mixer) Read(b []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := len(b) / frameSize
	if n > len(m.buf) {
		m.buf = make([][2]float64, n)
	}
	buf := m.buf[:n]
	clear(buf)
	for _, p := range m.playing {
		if p.playing {
			p.addTo(buf)
		}
	}
	m.playing = slices.DeleteFunc(m.playing, func(p *Player) bool { return !p.playing })

	for i, f := range buf {
		for ch, v := range f {
			bits := math.Float32bits(float32(clamp(v, -1, 1)))
			binary.LittleEndian.PutUint32(b[i*frameSize+ch*4:], bits)
		}
	}
	return n * frameSize, nil
}
