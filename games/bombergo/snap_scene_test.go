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

import (
	"testing"

	gp "github.com/nivanov/ghostplay"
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

// TestSnapScenes writes pictures of the title screen, the cards and the last screens.
func TestSnapScenes(t *testing.T) {
	if *snapDir == "" {
		t.Skip("needs -snap")
	}
	title := newTitleScene(start{rules: normalRules}, &audio{}, openSave(""), false)
	for _, size := range [][2]int{{96, 32}, {186, 50}} {
		title.OnActivate()
		c := newTestContext(size[0], size[1], title.BaseScene, title.objs...)
		c.wait(50)
		c.snap(t, "title-a"+string(rune('0'+size[1]/10)))
		c.wait(250)
		c.snap(t, "title-b"+string(rune('0'+size[1]/10)))
	}
	g := newTestGame(normalRules, 10)
	g.round.leg = legBoss
	card := g.card().(*cardScene)
	c := newTestContext(96, 32, card.BaseScene, &cardSprite{gp.NewCanvasSprite("card", card.draw, nil), card})
	c.wait(30)
	c.snap(t, "card")
	over := newOverScene(g).(*endScene)
	c = newTestContext(120, 40, over.BaseScene, over.objs...)
	c.wait(60)
	c.snap(t, "over")
	end := newEndingScene(g).(*endScene)
	c = newTestContext(120, 40, end.BaseScene, end.objs...)
	c.wait(100)
	c.snap(t, "end-a")
	c.wait(1000)
	c.snap(t, "end-b")
}
