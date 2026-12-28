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

import "time"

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

// BaseContext has the methods that are the same in all contexts. A context is what the engine
// passes to scene objects, animations and input callbacks on each frame.
type BaseContext interface {
	// Log returns the log of the game.
	Log() *Log

	// GameCache returns the cache that is kept until the game ends. Scenes can use it to pass
	// data to each other.
	GameCache() *Cache

	// SceneCache returns the cache that is emptied when the game switches to another scene.
	SceneCache() *Cache

	// Frame returns the number of the frame since the start of the game. The first frame is 0.
	Frame() int64

	// SceneFrame returns the number of the frame since the start of the current scene. The first
	// frame is 0, and it is 0 again each time the game switches to the scene.
	SceneFrame() int64

	// GameStart returns the time when the game started.
	GameStart() time.Time

	// SceneStart returns the time when the current scene started.
	SceneStart() time.Time

	// FrameStart returns the time when the current frame started. It stays the same for the whole
	// frame, so use it instead of [time.Now] to keep all scene objects on the same time.
	FrameStart() time.Time
}
