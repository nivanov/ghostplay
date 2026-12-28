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

// KeyboardEvent is a key press.
type KeyboardEvent struct {
	Key        KeyboardKey
	SameAsLast bool      // Whether the last event had the same key.
	Frame      int64     // Number of the frame with this event.
	Time       time.Time // Start of that frame.
	LastFrame  int64     // Number of the frame with the last event, or 0 if there was none.
	LastTime   time.Time // Start of that frame, or the zero time if there was none.
}

// IsRepeated reports whether the same key was also pressed on the previous frame. This is
// usually the case while a key is held down.
func (e KeyboardEvent) IsRepeated() bool { return e.SameAsLast && e.Frame-e.LastFrame == 1 }
