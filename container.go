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
	"slices"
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

// container has game objects with unique IDs, in the order they were added. The zero value
// is an empty container. It is not safe for concurrent use.
type container[T interface {
	ID() string
	HasAnyTag(tags ...string) bool
}] struct {
	// A slice and not a map, because objects with the same z-index are drawn in this
	// order. The order of a Go map changes on each iteration, so they would flicker.
	objs []T
}

// add adds obj. It returns an error if there is already an object with the same ID.
func (c *container[T]) add(obj T) error {
	if c.index(obj.ID()) >= 0 {
		return fmt.Errorf("duplicate game object ID %q", obj.ID())
	}
	c.objs = append(c.objs, obj)
	return nil
}

// get returns the object with the given ID. The second result is false if there is none.
func (c *container[T]) get(id string) (T, bool) {
	if i := c.index(id); i >= 0 {
		return c.objs[i], true
	}
	var none T
	return none, false
}

// remove removes and returns the object with the given ID. The second result is false if
// there is none.
func (c *container[T]) remove(id string) (T, bool) {
	obj, ok := c.get(id)
	if ok {
		i := c.index(id)
		c.objs = slices.Delete(c.objs, i, i+1)
	}
	return obj, ok
}

// values returns a new slice with all objects, so objects can be added and removed while
// iterating over it.
func (c *container[T]) values() []T { return slices.Clone(c.objs) }

// withAnyTag returns the objects that have at least one of the given tags.
func (c *container[T]) withAnyTag(tags ...string) []T {
	var res []T
	for _, obj := range c.objs {
		if obj.HasAnyTag(tags...) {
			res = append(res, obj)
		}
	}
	return res
}

func (c *container[T]) index(id string) int {
	return slices.IndexFunc(c.objs, func(obj T) bool { return obj.ID() == id })
}
