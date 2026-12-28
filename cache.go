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
	"iter"
	"maps"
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

// Cache has data that a game shares between frames and between scene objects, by key. The
// engine creates two caches. The game cache is kept until the game ends, so scenes can use it
// to pass data to each other. The scene cache is emptied when the game switches to another
// scene. Both are only in memory.
//
// Put, Remove and Clear take effect at the end of the current frame, in the order of the
// calls. Until then all scene objects, including the one that made the change, get the old
// data.
//
// A Cache is not safe for concurrent use.
type Cache struct {
	data  map[string]any
	delay func(change func()) // Makes the engine call change at the end of the frame.
}

func newCache(delay func(change func())) *Cache {
	return &Cache{map[string]any{}, delay}
}

// Get returns the value for the given key, or false if there is none. To get a value of
// a certain type, use a type assertion:
//
//	v, _ := cache.Get("score")
//	score, ok := v.(int) // ok is false if there is no value or it is not an int.
func (c *Cache) Get(key string) (any, bool) {
	v, ok := c.data[key]
	return v, ok
}

// All returns an iterator over the keys and values. The order is different each time.
func (c *Cache) All() iter.Seq2[string, any] { return maps.All(c.data) }

// Put sets the value for the given key at the end of the frame.
func (c *Cache) Put(key string, value any) { c.delay(func() { c.data[key] = value }) }

// Remove removes the given key at the end of the frame.
func (c *Cache) Remove(key string) { c.delay(func() { delete(c.data, key) }) }

// Clear removes all keys at the end of the frame.
func (c *Cache) Clear() { c.delay(c.reset) }

// reset removes all keys immediately.
func (c *Cache) reset() { clear(c.data) }
