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
	"fmt"
	"io/fs"
	"iter"
	"path"
	"sync"
	"time"

	"github.com/nivanov/ghostplay/internal/audio"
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

// Sound is a sound effect or a piece of music. Load it with [LoadSound].
//
// Sounds play in the background, and any number of them can play at the same time. One sound
// can't overlap with itself: to play the same file twice at once, load it twice. The methods can
// be called from any goroutine.
//
// Many methods have a fade duration. Use 0 to start or stop without a fade.
type Sound struct {
	GameObject
	origin string
	clip   *audio.Clip
	player *audio.Player
}

// sounds has all sounds that are not closed.
var sounds struct {
	mu  sync.Mutex
	all container[*Sound]
}

// soundMixer opens the audio device when the first sound is loaded.
var soundMixer = sync.OnceValue(func() *audio.Mixer {
	m := &audio.Mixer{}
	if err := m.Open(); err != nil {
		RootLog().Warnf("Sounds will not be heard: %v", err)
	}
	return m
})

// LoadSound loads a sound from a file in fsys, which can be an [embed.FS] or, for a folder on
// disk, [os.DirFS]. The format depends on the file extension: .wav, .mp3, .ogg (Vorbis) or .flac.
// The tags are for [Sounds] and [StopSounds].
//
// For music that is played with [Sound.Loop], prefer the other formats to .mp3. MP3 files have a
// short silence at the start and the end, which is heard as a gap.
//
// The whole sound is decoded into memory, about 10 MB per minute. Load sounds before the game
// starts, because a long one can take longer than a frame.
//
// If the computer has no audio device, there is a warning in the log, and the game can use the
// sound as usual.
func LoadSound(fsys fs.FS, name string, tags ...string) (*Sound, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("load sound: %w", err)
	}
	clip, err := audio.Decode(data, path.Ext(name))
	if err != nil {
		return nil, fmt.Errorf("load sound %s: %w", name, err)
	}
	return newSound(soundMixer(), clip, name, tags...)
}

func newSound(m *audio.Mixer, clip *audio.Clip, origin string, tags ...string) (*Sound, error) {
	s := &Sound{NewGameObject("", tags...), origin, clip, m.NewPlayer(clip)}
	sounds.mu.Lock()
	defer sounds.mu.Unlock()
	return s, sounds.all.add(s)
}

// Sounds returns the sounds that have at least one of the given tags, or all sounds if there are
// no tags. Closed sounds are not included.
func Sounds(tags ...string) []*Sound {
	sounds.mu.Lock()
	defer sounds.mu.Unlock()
	if len(tags) == 0 {
		return sounds.all.values()
	}
	return sounds.all.withAnyTag(tags...)
}

// StopSounds calls [Sound.Stop] for the sounds that have at least one of the given tags, or for
// all sounds if there are no tags.
func StopSounds(fadeOut time.Duration, tags ...string) {
	for _, s := range Sounds(tags...) {
		s.Stop(fadeOut)
	}
}

// Close stops the sound and frees its memory once the game has no references to it. Don't use the
// sound afterwards. Sounds that are used until the game ends don't need to be closed.
func (s *Sound) Close() {
	s.Stop(0)
	sounds.mu.Lock()
	defer sounds.mu.Unlock()
	sounds.all.remove(s.ID())
}

// Origin returns the name of the file that the sound was loaded from.
func (s *Sound) Origin() string { return s.origin }

// Play plays the sound once. If it was paused, it goes on from there. If it is already playing, it
// is not started again, see [Sound.Replay]. At the end it is rewound.
func (s *Sound) Play(fadeIn time.Duration) { s.player.Play(false, fadeIn, nil) }

// PlayFunc is like [Sound.Play] and calls onEnd on a new goroutine when the end is reached. It is
// not called if the sound is stopped before that.
func (s *Sound) PlayFunc(fadeIn time.Duration, onEnd func(*Sound)) {
	s.player.Play(false, fadeIn, func() { onEnd(s) })
}

// Replay plays the sound once from the start, also if it is already playing.
func (s *Sound) Replay(fadeIn time.Duration) { s.player.Replay(false, fadeIn, nil) }

// Loop plays the sound again and again until it is stopped. If it was paused, it goes on from
// there.
func (s *Sound) Loop(fadeIn time.Duration) { s.player.Play(true, fadeIn, nil) }

// LoopFunc is like [Sound.Loop] and calls onEnd on a new goroutine each time the end is reached.
func (s *Sound) LoopFunc(fadeIn time.Duration, onEnd func(*Sound)) {
	s.player.Play(true, fadeIn, func() { onEnd(s) })
}

// FadeIn plays the sound from the current position. A paused loop goes on as a loop, and a stopped
// sound is played once.
func (s *Sound) FadeIn(d time.Duration) { s.player.Resume(d) }

// Toggle pauses the sound if it is playing. Otherwise it is the same as [Sound.FadeIn].
func (s *Sound) Toggle(fadeIn time.Duration) { s.player.Toggle(fadeIn) }

// Pause pauses the sound.
func (s *Sound) Pause() { s.player.Pause() }

// Stop stops and rewinds the sound. Playing it during the fade-out cancels the fade-out.
func (s *Sound) Stop(fadeOut time.Duration) { s.player.Stop(fadeOut) }

// IsPlaying reports whether the sound is playing. It is true during a fade-out.
func (s *Sound) IsPlaying() bool { return s.player.IsPlaying() }

// Duration returns the duration of the sound at the normal rate.
func (s *Sound) Duration() time.Duration { return s.clip.Duration() }

// SampleRate returns the number of samples per second of [Sound.Samples].
func (s *Sound) SampleRate() int { return s.clip.Rate() }

// Samples iterates over the left and right samples of the whole sound, from -1 to 1, for example to
// analyze or draw it. Both are the same if the sound is mono. The volume, balance and rate have no
// effect on them.
func (s *Sound) Samples() iter.Seq2[float32, float32] { return s.clip.Samples() }

// Position returns the current position in the sound.
func (s *Sound) Position() time.Duration { return s.player.Position() }

// Seek sets the position. If the sound is not playing, it will start from there. The position is
// limited to the duration of the sound.
func (s *Sound) Seek(pos time.Duration) { s.player.Seek(pos) }

// Rewind is the same as Seek(0).
func (s *Sound) Rewind() { s.Seek(0) }

// Volume returns the volume, from 0 to 1. It is 1 for a new sound. Fades don't change it.
func (s *Sound) Volume() float64 { return s.player.Volume() }

// SetVolume sets the volume. It is limited to the range from 0 to 1.
func (s *Sound) SetVolume(vol float64) { s.player.SetVolume(vol) }

// AdjustVolume adds delta, which can be negative, to the volume.
func (s *Sound) AdjustVolume(delta float64) { s.player.AdjustVolume(delta) }

// Balance returns the balance between the left and the right side, see [Sound.SetBalance].
func (s *Sound) Balance() float64 { return s.player.Balance() }

// SetBalance sets the balance. At -1 only the left side is heard, at 1 only the right side, and at
// 0, the default, both. It is limited to that range.
func (s *Sound) SetBalance(bal float64) { s.player.SetBalance(bal) }

// Rate returns the playback rate, see [Sound.SetRate].
func (s *Sound) Rate() float64 { return s.player.Rate() }

// SetRate sets the playback rate. The default is 1, and 2 is twice as fast and one octave higher.
// It is limited to the range from 0 to 8. At 0 the sound stands still, but is not paused.
func (s *Sound) SetRate(rate float64) { s.player.SetRate(rate) }
