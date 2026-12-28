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
	"fmt"
	"maps"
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

func TestCache(t *testing.T) {
	var queue []func()
	c := newCache(func(change func()) { queue = append(queue, change) })
	check := func(when string, want map[string]any) {
		t.Helper()
		if got := maps.Collect(c.All()); !maps.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", when, got, want)
		}
	}
	endFrame := func() {
		for _, change := range queue {
			change()
		}
		queue = nil
	}

	c.Put("a", 1)
	c.Put("b", "x")
	c.Put("a", 2)
	check("before the end of the frame", nil)
	endFrame()
	check("after Put", map[string]any{"a": 2, "b": "x"})
	if v, ok := c.Get("a"); !ok || v != 2 {
		t.Errorf("Get(a) = %v, %t", v, ok)
	}
	if v, ok := c.Get("c"); ok {
		t.Errorf("Get(c) = %v", v)
	}

	c.Remove("a")
	c.Remove("c")
	check("before the end of the frame", map[string]any{"a": 2, "b": "x"})
	endFrame()
	check("after Remove", map[string]any{"b": "x"})

	c.Put("a", 1)
	c.Clear()
	c.Put("d", nil)
	check("before the end of the frame", map[string]any{"b": "x"})
	endFrame()
	check("after Clear", map[string]any{"d": nil})
	if _, ok := c.Get("d"); !ok {
		t.Error("Get should find a nil value")
	}

	c.Put("a", 1)
	c.Put("b", 2)
	c.RemoveFunc(func(key string, value any) bool { return key == "a" || value == nil })
	c.MapValues(func(key string, value any) any { return fmt.Sprint(key, value) })
	check("before the end of the frame", map[string]any{"d": nil})
	endFrame()
	check("after RemoveFunc and MapValues", map[string]any{"b": "b2"})

	if c.IsEmpty() {
		t.Error("the cache should not be empty")
	}
	c.reset()
	check("after reset", nil)
	if !c.IsEmpty() {
		t.Error("the cache should be empty")
	}
}
