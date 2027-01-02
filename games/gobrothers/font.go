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

// A small font of 3x5 dots, for the large letters of the screens and for the
// pictures of the snapshot test.

const (
	glyphW = 3
	glyphH = 5
)

// glyphs holds the rows of each letter, from the top, with 3 bits for each row.
var glyphs = map[rune]uint16{
	'0': 0o75557, '1': 0o26227, '2': 0o71747, '3': 0o71717, '4': 0o55711,
	'5': 0o74717, '6': 0o74757, '7': 0o71122, '8': 0o75757, '9': 0o75717,
	'A': 0o25755, 'B': 0o65656, 'C': 0o34443, 'D': 0o65556, 'E': 0o74647,
	'F': 0o74644, 'G': 0o34553, 'H': 0o55755, 'I': 0o72227, 'J': 0o11152,
	'K': 0o55655, 'L': 0o44447, 'M': 0o57755, 'N': 0o65555, 'O': 0o25552,
	'P': 0o65644, 'Q': 0o25563, 'R': 0o65655, 'S': 0o34216, 'T': 0o72222,
	'U': 0o55557, 'V': 0o55552, 'W': 0o55775, 'X': 0o55255, 'Y': 0o55222,
	'Z': 0o71247,
	'-': 0o00700, '+': 0o02720, '.': 0o00002, ',': 0o00024, ':': 0o02020,
	'!': 0o22202, '?': 0o61202, '/': 0o11244, '[': 0o64446, ']': 0o31113,
	'(': 0o24442, ')': 0o21112, '\'': 0o22000, '=': 0o07070, '_': 0o00007,
	'x': 0o00525, '<': 0o12421, '>': 0o42124, '|': 0o22222, '%': 0o51245,
}

// glyphDot reports whether the dot at x, y of a letter is set. Unknown letters
// are empty.
func glyphDot(r rune, x, y int) bool {
	bits, ok := glyphs[r]
	if !ok && r >= 'a' && r <= 'z' {
		bits = glyphs[r-'a'+'A']
	}
	return bits>>((glyphH-1-y)*3+(glyphW-1-x))&1 != 0
}
