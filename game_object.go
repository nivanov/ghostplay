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

// GameObject has the ID and tags of a scene, sprite, image or another part of a game. It
// is embedded in their types. Tags are used to group objects. Neither can be changed.
//
// Two objects with the same ID are the same object. Create it with [NewGameObject],
// because the zero value has an empty ID.
type GameObject struct {
	id   string
	tags []string
}

// NewGameObject returns an object with the given ID and tags. If id is empty, the object
// gets a random one from [GUID6].
func NewGameObject(id string, tags ...string) GameObject {
	if id == "" {
		id = GUID6()
	}
	return GameObject{id, slices.Compact(slices.Sorted(slices.Values(tags)))}
}

// ID returns the unique ID.
func (o GameObject) ID() string { return o.id }

// Tags returns a copy of the tags, sorted and without duplicates.
func (o GameObject) Tags() []string { return slices.Clone(o.tags) }

// HasAnyTag reports whether the object has at least one of the given tags.
func (o GameObject) HasAnyTag(tags ...string) bool {
	return slices.ContainsFunc(tags, func(tag string) bool { return slices.Contains(o.tags, tag) })
}
