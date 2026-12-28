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

// Shader changes pixels on the canvas after all scene objects are drawn, for effects such as
// light, shadows and transitions. Shaders are attached to scene objects. See
// [SceneObject.Shaders].
//
// A shader can change the area of its object or the full screen. Attach full-screen shaders to
// one object without a picture, so that their order is known. If that object is invisible, its
// shaders are called after the shaders of all visible objects.
//
// The engine doesn't manage shaders. One shader can be attached to several objects.
type Shader interface {
	// Render is called on each frame, also when the object is invisible or outside the camera
	// frame. The owner of ctx is the object that the shader is attached to, and objRect is its
	// area on the canvas. inCamera is true if at least a part of the object is inside the camera
	// frame.
	Render(ctx SceneObjectContext, objRect Rect, inCamera bool)
}

// ShaderFunc is a function that is a [Shader].
type ShaderFunc func(ctx SceneObjectContext, objRect Rect, inCamera bool)

// Render calls f.
func (f ShaderFunc) Render(ctx SceneObjectContext, objRect Rect, inCamera bool) {
	f(ctx, objRect, inCamera)
}
