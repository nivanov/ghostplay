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

func TestGameObject(t *testing.T) {
	tags := []string{"pipe", "grass", "pipe"}
	o := NewGameObject("bird", tags...)
	tags[0] = "changed"
	o.Tags()[0] = "changed"
	if o.ID() != "bird" || !slices.Equal(o.Tags(), []string{"grass", "pipe"}) {
		t.Errorf("ID = %q, Tags = %q", o.ID(), o.Tags())
	}
	if !o.HasAnyTag("building", "pipe") {
		t.Error("should have one of the tags")
	}
	if o.HasAnyTag("building") || o.HasAnyTag() {
		t.Error("should not have any of the tags")
	}
}

func TestGameObjectRandomID(t *testing.T) {
	a, b := NewGameObject(""), NewGameObject("")
	if len(a.ID()) != 6 || a.ID() == b.ID() {
		t.Errorf("IDs = %q, %q, want different ones with 6 characters", a.ID(), b.ID())
	}
	if len(a.Tags()) != 0 {
		t.Errorf("Tags = %q, want none", a.Tags())
	}
}
