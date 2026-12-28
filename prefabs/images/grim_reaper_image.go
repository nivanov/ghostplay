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

import "github.com/nivanov/ghostplay"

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

// GrimReaper is the Grim Reaper, 70x36. The art is from https://www.asciiart.eu.
var GrimReaper = ghostplay.ImageFromLines(ghostplay.ArtLines(`
      |                                           .""--..__
      |                     _                     []       `+"`"+``+"`"+`-.._
      |                  .'`+"`"+` `+"`"+`'.                  ||__           `+"`"+`-._
      |                 /    ,-.\                 ||_ `+"`"+``+"`"+``+"`"+`---..__     `+"`"+`-.
      |                /    /x:x\\               /|//}          `+"`"+``+"`"+`--._  `+"`"+`.
      |                |    |:::||              |////}                `+"`"+`-. \
      |                |    |:::||             //'///                    `+"`"+`.\
      |                |    |:::||            //  ||'                      `+"`"+`|
      |                /    |:::|/        _,-//\  ||
      |               /`+"`"+`    |:::|`+"`"+`-,__,-'`+"`"+`  |/  \ ||
      |             /`+"`"+`  |   |'' ||           \   |||
      |           /`+"`"+`    \   |   ||            |  /||
      |         |`+"`"+`       |  |   |)            \ | ||
      |        |          \ |   /      ,.__    \| ||
      |        /           `+"`"+`         /`+"`"+`    `+"`"+`\   | ||
      |       |                     /        \  / ||
      |       |                     |        | /  ||
      |       /         /           |        `+"`"+`(   ||
      |      /          .           /          )  ||
      |     |            \          |     ________||
      |    /             |          /     `+"`"+`-------.|
      |   |\            /          |              ||
      |   \/`+"`"+`-._       |           /              ||
      |    //   `+"`"+`.    /`+"`"+`           |              ||
      |   //`+"`"+`.    `+"`"+`. |             \              ||
      |  ///\ `+"`"+`-._  )/             |              ||
      | //// )   .(/               |              ||
      | ||||   ,'`+"`"+` )               /              //
      | ||||  /                    /             ||
      | `+"`"+`\\`+"`"+` /`+"`"+`                    |             //
      |     |`+"`"+`                     \            ||
      |    /                        |           //
      |  /`+"`"+`                          \         //
      |/`+"`"+`                            |        ||
      |`+"`"+`-.___,-.      .-.        ___,'        (/
      |         `+"`"+`---'`+"`"+`   `+"`"+`'----'`+"`"+`
    `), func(ch rune, _, _ int) ghostplay.Pixel {
	if ch == 'x' {
		return ghostplay.NewPixel(ch, ghostplay.ColorRed1)
	}
	return ghostplay.NewPixel(ch, ghostplay.ColorDarkBlue)
})
