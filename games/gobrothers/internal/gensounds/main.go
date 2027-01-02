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

// Gensounds synthesizes the music and the sound effects of GoBrothers and writes them as WAV
// files. Run it from the root of the repository:
//
//	go run ./games/gobrothers/internal/gensounds
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sync"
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

// sound is the content of one file.
type sound struct {
	rate int
	s    []float64
}

// generate makes all sounds by file name, each in its own goroutine.
func generate() (map[string]sound, error) {
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		firstErr error
	)
	all := map[string]sound{}
	add := func(name string, rate int, render func() ([]float64, error)) {
		wg.Go(func() {
			s, err := render()
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = fmt.Errorf("%s: %w", name, err)
			}
			all[name+".wav"] = sound{rate, s}
		})
	}
	for _, t := range tracks() {
		add(t.name, musicRate, t.render)
	}
	for name, f := range effects() {
		add(name, effectRate, func() ([]float64, error) { return f(), nil })
	}
	wg.Wait()
	return all, firstErr
}

// encode returns the samples as a 16-bit mono WAV file.
func encode(snd sound) []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	size := uint32(2 * len(snd.s))
	b.WriteString("RIFF")
	b.Write(le.AppendUint32(nil, 36+size))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{
		uint32(16),           // Size of the format chunk.
		uint16(1), uint16(1), // PCM, one channel.
		uint32(snd.rate), uint32(2 * snd.rate), // Samples and bytes per second.
		uint16(2), uint16(16), // Bytes and bits per sample.
	} {
		binary.Write(&b, le, v) // Writing to a buffer can't fail.
	}
	b.WriteString("data")
	b.Write(le.AppendUint32(nil, size))
	for _, v := range snd.s {
		b.Write(le.AppendUint16(nil, uint16(int16(math.Round(float64(v*math.MaxInt16))))))
	}
	return b.Bytes()
}

func main() {
	out := flag.String("out", "games/gobrothers/sounds", "folder for the WAV files")
	flag.Parse()
	all, err := generate()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	for name, snd := range all {
		if err := os.WriteFile(filepath.Join(*out, name), encode(snd), 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
