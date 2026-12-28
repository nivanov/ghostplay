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
	"math"
	"time"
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

// maxRate is the highest playback rate.
const maxRate = 8

// Player plays a clip on a mixer. A new player is stopped, with the volume 1, the balance 0 and
// the rate 1. The methods can be called from any goroutine.
type Player struct {
	mix  *Mixer
	clip *Clip

	// The fields below are guarded by mix.mu.
	volume, balance, rate float64

	playing bool
	loop    bool
	onEnd   func()
	pos     float64 // Position in frames of the clip.

	// The volume is multiplied by level, which goes up or down by levelStep on each frame of
	// the output during a fade. A negative levelStep means that the player will stop.
	level, levelStep float64
}

// NewPlayer returns a player for the given clip.
func (m *Mixer) NewPlayer(clip *Clip) *Player {
	return &Player{mix: m, clip: clip, volume: 1, rate: 1, level: 1}
}

// Play plays the clip from the current position, once or in a loop. If it is already playing, it
// goes on with the new settings. If onEnd is not nil, it is called on its own goroutine each time
// the end is reached.
func (p *Player) Play(loop bool, fadeIn time.Duration, onEnd func()) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	p.play(loop, fadeIn, onEnd)
}

// Replay is like Play, but from the start.
func (p *Player) Replay(loop bool, fadeIn time.Duration, onEnd func()) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	p.stop()
	p.play(loop, fadeIn, onEnd)
}

// Resume plays the clip from the current position with the settings of the last Play. They are
// cleared when the player stops.
func (p *Player) Resume(fadeIn time.Duration) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	p.play(p.loop, fadeIn, p.onEnd)
}

// Toggle pauses the player if it is playing, and resumes it otherwise.
func (p *Player) Toggle(fadeIn time.Duration) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	if p.playing {
		p.playing = false
	} else {
		p.play(p.loop, fadeIn, p.onEnd)
	}
}

// Pause stops the player at the current position.
func (p *Player) Pause() {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	p.playing = false
}

// Stop fades out, stops the player and rewinds it. The end callback is not called.
func (p *Player) Stop(fadeOut time.Duration) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	frames := outputFrames(fadeOut)
	if !p.playing || p.level == 0 || frames < 1 {
		p.stop()
		return
	}
	p.levelStep = -p.level / frames
}

func (p *Player) play(loop bool, fadeIn time.Duration, onEnd func()) {
	p.loop, p.onEnd = loop, onEnd
	if frames := outputFrames(fadeIn); frames >= 1 {
		p.level, p.levelStep = 0, 1/frames
	} else if p.levelStep < 0 {
		p.level, p.levelStep = 1, 0 // Cancel the fade-out.
	}
	p.playing = true
	p.mix.add(p)
}

func (p *Player) stop() {
	p.playing, p.loop, p.onEnd = false, false, nil
	p.pos = 0
	p.level, p.levelStep = 1, 0
}

func outputFrames(d time.Duration) float64 { return d.Seconds() * sampleRate }

// IsPlaying reports whether the player is playing. It is true during a fade-out.
func (p *Player) IsPlaying() bool {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	return p.playing
}

// Position returns the current position in the clip.
func (p *Player) Position() time.Duration {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	return p.clip.timeAt(p.pos)
}

// Seek sets the position, limited to the duration of the clip.
func (p *Player) Seek(d time.Duration) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	p.pos = clamp(d.Seconds()*float64(p.clip.rate), 0, float64(len(p.clip.frames)))
}

// Volume returns the volume. Fades don't change it.
func (p *Player) Volume() float64 { return p.get(&p.volume) }

// SetVolume sets the volume, limited to the range from 0 to 1.
func (p *Player) SetVolume(v float64) { p.set(&p.volume, v, 0, 1) }

// AdjustVolume adds delta to the volume.
func (p *Player) AdjustVolume(delta float64) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	p.volume = clamp(p.volume+delta, 0, 1)
}

// Balance returns the balance.
func (p *Player) Balance() float64 { return p.get(&p.balance) }

// SetBalance sets the balance, limited to the range from -1 (left) to 1 (right).
func (p *Player) SetBalance(v float64) { p.set(&p.balance, v, -1, 1) }

// Rate returns the playback rate.
func (p *Player) Rate() float64 { return p.get(&p.rate) }

// SetRate sets the playback rate, limited to the range from 0 to 8.
func (p *Player) SetRate(v float64) { p.set(&p.rate, v, 0, maxRate) }

func (p *Player) get(field *float64) float64 {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	return *field
}

func (p *Player) set(field *float64, v, lo, hi float64) {
	p.mix.mu.Lock()
	defer p.mix.mu.Unlock()
	*field = clamp(v, lo, hi)
}

// addTo adds the next frames of the clip to out. The mixer must be locked.
func (p *Player) addTo(out [][2]float64) {
	step := p.rate * float64(p.clip.rate) / sampleRate
	left := p.volume * min(1, 1-p.balance)
	right := p.volume * min(1, 1+p.balance)
	end := float64(len(p.clip.frames))
	for i := range out {
		if p.pos >= end {
			if p.onEnd != nil && p.levelStep >= 0 {
				go p.onEnd()
			}
			if !p.loop {
				p.stop()
				return
			}
			p.pos = math.Mod(p.pos, end)
		}
		if step > 0 { // At the rate 0 there is silence.
			f := p.clip.at(p.pos)
			out[i][0] += f[0] * left * p.level
			out[i][1] += f[1] * right * p.level
		}
		p.pos += step
		if p.levelStep != 0 {
			p.level += p.levelStep
			if p.level <= 0 {
				p.stop()
				return
			}
			if p.level >= 1 {
				p.level, p.levelStep = 1, 0
			}
		}
	}
}

// at returns the frame at the given position, from -1 to 1. Between two frames it uses cubic
// interpolation (Catmull-Rom).
func (c *Clip) at(pos float64) [2]float64 {
	i := int(pos)
	t := pos - float64(i)
	frame := func(i int) [2]int16 { return c.frames[min(max(i, 0), len(c.frames)-1)] }
	f0, f1, f2, f3 := frame(i-1), frame(i), frame(i+1), frame(i+2)
	var res [2]float64
	for ch := range res {
		a, b, c, d := float64(f0[ch]), float64(f1[ch]), float64(f2[ch]), float64(f3[ch])
		res[ch] = (b + t/2*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))) / (1 << 15)
	}
	return res
}
