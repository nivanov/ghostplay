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

// Gensounds synthesizes the music and the sound effects of DeepGo and writes them as WAV files. Run it from
// the root of the repository:
//
//	go run ./games/deepgo/internal/gensounds
package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"log"
	"os"
	"path/filepath"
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

// files returns the content of all WAV files by name. The same code gives the same bytes.
func files() map[string][]byte {
	all := map[string][]byte{}
	for _, s := range songs() {
		all[s.name+".wav"] = encode(s.render().mix, musicRate)
	}
	for name, s := range effects() {
		all[name+".wav"] = encode(s, effectRate)
	}
	return all
}

// encode returns a WAV file with 16 bits and one channel.
func encode(s []float64, rate int) []byte {
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) } // A buffer has no errors.
	b.WriteString("RIFF")
	le(uint32(36 + 2*len(s)))
	b.WriteString("WAVEfmt ")
	le([]uint32{16})
	le([]uint16{1, 1})
	le([]uint32{uint32(rate), uint32(2 * rate)})
	le([]uint16{2, 16})
	b.WriteString("data")
	le(uint32(2 * len(s)))
	for _, v := range s {
		le(int16(max(-1, min(1, v)) * 32767))
	}
	return b.Bytes()
}

func main() {
	out := flag.String("out", "games/deepgo/sounds", "folder for the WAV files")
	flag.Parse()
	for name, data := range files() {
		if err := os.WriteFile(filepath.Join(*out, name), data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
}
