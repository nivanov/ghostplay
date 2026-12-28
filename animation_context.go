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

// AnimationContext is what [Animation.KeyFrame] uses to work with the game and with the scene
// object that shows the animation.
type AnimationContext interface {
	BaseContext

	// ID returns the ID of the scene object that shows the animation.
	ID() string

	// X returns the x-coordinate of the scene object.
	X() int

	// Y returns the y-coordinate of the scene object.
	Y() int

	// Z returns the z-index of the scene object.
	Z() int

	// SendMessage is the same as [SceneObjectContext.SendMessage].
	SendMessage(id string, msgs ...any)

	// ReceiveMessages returns the messages sent to the scene object since the last call, oldest
	// first. The scene object itself doesn't get them again.
	ReceiveMessages() []any
}
