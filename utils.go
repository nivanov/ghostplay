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
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"slices"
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

// aaChar returns the character that replaces ch when an image is antialiased. The flags
// tell which of the neighbors are not blank. The replacements are from
// https://codegolf.stackexchange.com/questions/5450/anti-aliasing-ascii-art
func aaChar(ch rune, top, left, bottom, right bool) rune {
	type neighbors struct{ top, left, bottom, right bool }
	switch (neighbors{top, left, bottom, right}) {
	case neighbors{bottom: true, right: true}:
		return 'd'
	case neighbors{bottom: true, left: true}:
		return 'b'
	case neighbors{top: true, left: true}:
		return 'F'
	case neighbors{top: true, right: true}:
		return 'Y'
	case neighbors{bottom: true}:
		return ';'
	case neighbors{top: true}:
		return 'V'
	case neighbors{left: true}:
		return '>'
	case neighbors{right: true}:
		return '<'
	case neighbors{}:
		return '@'
	}
	return ch
}

// splitLines splits s into lines without their line ends, which can be \n or \r\n. Empty
// lines at the end are dropped.
func splitLines(s string) []string {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r", ""), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// splitBy splits s at each separator. Two separators in a row have an empty part between
// them. The parts share memory with s, but appending to a part does not change s.
func splitBy[T any](s []T, isSep func(T) bool) [][]T {
	var parts [][]T
	for {
		i := slices.IndexFunc(s, isSep)
		if i < 0 {
			return append(parts, slices.Clip(s))
		}
		parts = append(parts, slices.Clip(s[:i]))
		s = s[i+1:]
	}
}

// trimBy returns s without the leading and trailing elements for which trim returns true.
// The result shares memory with s, but appending to it does not change s.
func trimBy[T any](s []T, trim func(T) bool) []T {
	for len(s) > 0 && trim(s[0]) {
		s = s[1:]
	}
	for len(s) > 0 && trim(s[len(s)-1]) {
		s = s[:len(s)-1]
	}
	return slices.Clip(s)
}

// gzipBytes compresses data in the gzip format.
func gzipBytes(data []byte) []byte {
	var buf bytes.Buffer // Writing to it never fails, so there are no errors to check.
	w := gzip.NewWriter(&buf)
	w.Write(data)
	w.Close()
	return buf.Bytes()
}

// gunzipBytes decompresses data in the gzip format.
func gunzipBytes(data []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("gunzip: %w", err)
	}
	res, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("gunzip: %w", err)
	}
	return res, nil
}
