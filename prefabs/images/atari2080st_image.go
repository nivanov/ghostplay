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

package images

import gp "github.com/nivanov/ghostplay"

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

// Atari2080ST is an Atari 2080ST computer, 66x17. The art is from
// https://www.asciiart.eu.
var Atari2080ST = gp.ImageFromLines(gp.ArtLines(`
      |.__________________________________________________.
      |||////////////////////////////////////////////////||
      |||////////////////////////////////////////////////||
      |||////////////////////////////////////////////////||
      |||////////////////////////////////////////////////||    ___.
      |||////////////////////////////////////////////////||   /    \
      |!__________________________________________________!  |      |
      ||...__.__.__.__.__.__.__.__.__.__..atr.ATARI.2080ST|  |      |
      ||__/~//~//~//~//~//~//~//~//~//~/____________xx____|  |  .---|---.
      ||.______________________________________________...|  |  |...|...|
      ||.[][][][][][][][][][][][][][][~~].[~][~].[][][][].|  |  |---'---|
      ||.[~][][][][][][][][][][][][]].][].[][][].[][][][].|  |  |.......|
      ||.[~~][][][][][][][][][][][][~~][].[][][].[][][][].|  |  |.......|
      ||.[~][][][][][][][][][][][][~]............[][][][].|  |  |..atr..|
      ||....[~][~~~~~~~~~~~~~~~~][~].............[~~][][].|  |   \_____/
      ||__________________________________________________|  ;
      |                                                 \___/
      `), func(ch rune, _, _ int) gp.Pixel {
	switch ch {
	case ' ':
		return gp.XRayPixel
	case '.':
		return gp.NewPixel(' ', gp.ColorBlack)
	case 'A', 'T', 'S', 'R', 'I':
		return gp.NewPixel(ch, gp.ColorBlue)
	case '2', '0', '8':
		return gp.NewPixel(ch, gp.ColorNavy)
	case '[', ']':
		return gp.NewPixel(ch, gp.ColorSilver)
	case 'x':
		return gp.NewPixel('-', gp.ColorGrey93)
	case 'a':
		return gp.NewPixel('/', gp.ColorRed)
	case 't':
		return gp.NewPixel('|', gp.ColorRed)
	case 'r':
		return gp.NewPixel('\\', gp.ColorRed)
	case '~':
		return gp.NewPixel('_', gp.ColorGrey93)
	default:
		return gp.NewPixel(ch, gp.ColorGrey)
	}
})
