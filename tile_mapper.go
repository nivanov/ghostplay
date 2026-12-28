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

// LayoutTiles returns the scene objects for a tile map. The map is an image where each pixel stands
// for one tile, and all tiles have the size tileDim.
//
// tile is called for each pixel of the map, with the position of the top left corner of its tile in
// the scene. It returns the object for the tile, or false if there is none. The tile for the pixel at
// (0, 0) is at (x, y).
func LayoutTiles(
	x, y int, tileMap *Image, tileDim Dim, tile func(px PosPixel, x, y int) (SceneObject, bool),
) []SceneObject {
	var objs []SceneObject
	for a, b := range tileMap.Rect().Points() {
		px := PosPixel{tileMap.Pixel(a, b), a, b}
		if obj, ok := tile(px, x+a*tileDim.w, y+b*tileDim.h); ok {
			objs = append(objs, obj)
		}
	}
	return objs
}
