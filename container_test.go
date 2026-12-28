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

import (
	"slices"
	"testing"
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

func TestContainer(t *testing.T) {
	// A type that embeds GameObject, as scenes and sprites do.
	type sprite struct{ GameObject }
	newSprite := func(id string, tags ...string) *sprite { return &sprite{NewGameObject(id, tags...)} }

	var c container[*sprite]
	bird, pipe, grass := newSprite("bird"), newSprite("pipe", "ground", "tall"), newSprite("grass", "ground")
	for _, s := range []*sprite{bird, pipe, grass} {
		if err := c.add(s); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.add(newSprite("pipe")); err == nil {
		t.Error("adding a duplicate ID should return an error")
	}

	all := c.values()
	if want := []*sprite{bird, pipe, grass}; !slices.Equal(all, want) {
		t.Errorf("values = %v, want %v", all, want)
	}
	if got := c.withAnyTag("ground", "tall"); !slices.Equal(got, []*sprite{pipe, grass}) {
		t.Errorf("withAnyTag = %v", got)
	}
	if got := c.withAnyTag("sky"); len(got) != 0 {
		t.Errorf("withAnyTag for an unknown tag = %v", got)
	}

	if got, ok := c.get("pipe"); !ok || got != pipe {
		t.Errorf("get = %v, %v", got, ok)
	}
	if got, ok := c.remove("pipe"); !ok || got != pipe {
		t.Errorf("remove = %v, %v", got, ok)
	}
	if _, ok := c.get("pipe"); ok {
		t.Error("a removed object should not be found")
	}
	if _, ok := c.remove("pipe"); ok {
		t.Error("removing an object twice should return false")
	}
	if got := c.values(); !slices.Equal(got, []*sprite{bird, grass}) {
		t.Errorf("values after remove = %v", got)
	}
	if !slices.Equal(all, []*sprite{bird, pipe, grass}) {
		t.Error("remove should not change a slice returned earlier")
	}
	if err := c.add(pipe); err != nil {
		t.Errorf("adding a removed object again: %v", err)
	}
}
