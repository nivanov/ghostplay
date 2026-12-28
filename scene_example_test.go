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

package ghostplay_test

import (
	"fmt"

	"github.com/nivanov/ghostplay"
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

// hello is a scene object that draws a text in the top left corner.
type hello struct{ ghostplay.BaseSceneObject }

func (h *hello) Rect() ghostplay.Rect { return ghostplay.NewRect(0, 0, ghostplay.MustDim(5, 1)) }
func (h *hello) Z() int               { return 0 }
func (h *hello) Render(ctx ghostplay.SceneObjectContext) {
	ctx.Canvas().DrawPixels(ghostplay.StyledString("Hello", ghostplay.ColorBlack), 0, 0, 0)
}

// titleScene is a scene with a lifecycle callback.
type titleScene struct{ *ghostplay.BaseScene }

func (s titleScene) OnActivate() { fmt.Println("start the music") }

func ExampleScene() {
	bgPx := ghostplay.NewPixelBg(' ', ghostplay.ColorBlack, ghostplay.ColorWhite)
	obj := &hello{ghostplay.NewBaseSceneObject("hello")}

	var sc ghostplay.Scene = titleScene{ghostplay.NewScene("title", ghostplay.Dim{}, bgPx, obj)}
	fmt.Println(sc.ID())
	// Output: title
}
