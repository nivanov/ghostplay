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

import "slices"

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

// NewKeyboardSprite returns an off-screen sprite with a random ID that calls f for each key press.
// If only some keys are needed, [NewKeySprite] is shorter.
//
// As for all scene objects, f is not called while another object has the keyboard focus. See
// [SceneObjectContext.KeyboardEvent].
func NewKeyboardSprite(f func(ctx SceneObjectContext, key KeyboardKey), tags ...string) *OffScreenSprite {
	return NewUpdateSprite(func(ctx SceneObjectContext) {
		if evt, ok := ctx.KeyboardEvent(); ok {
			f(ctx, evt.Key)
		}
	}, tags...)
}

// NewKeySprite is like [NewKeyboardSprite], but calls f only for the given keys. This one ends the
// game when Q is pressed:
//
//	ghostplay.NewKeySprite(ghostplay.SceneObjectContext.ExitGame, ghostplay.KeyLoQ, ghostplay.KeyUpQ)
func NewKeySprite(f func(ctx SceneObjectContext), keys ...KeyboardKey) *OffScreenSprite {
	return NewKeyboardSprite(func(ctx SceneObjectContext, key KeyboardKey) {
		if slices.Contains(keys, key) {
			f(ctx)
		}
	})
}
