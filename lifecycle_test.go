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

// lifecycleLog writes down the state that each callback gets.
type lifecycleLog struct {
	Lifecycle
	calls []lifecycleCall
}

type lifecycleCall struct {
	name  string
	state LifecycleState
}

func (l *lifecycleLog) add(name string) { l.calls = append(l.calls, lifecycleCall{name, l.State()}) }
func (l *lifecycleLog) OnStart()        { l.add("start") }
func (l *lifecycleLog) OnActivate()     { l.add("activate") }
func (l *lifecycleLog) OnDeactivate()   { l.add("deactivate") }
func (l *lifecycleLog) OnStop()         { l.add("stop") }

func TestLifecycle(t *testing.T) {
	var o lifecycleLog
	if o.State() != StateInit {
		t.Errorf("the first state is %d", o.State())
	}
	startObject(&o)
	activateObject(&o)
	deactivateObject(&o)
	activateObject(&o)
	deactivateObject(&o)
	stopObject(&o)
	want := []lifecycleCall{
		{"start", StateStarted},
		{"activate", StateActive},
		{"deactivate", StateInactive},
		{"activate", StateActive},
		{"deactivate", StateInactive},
		{"stop", StateStopped},
	}
	if !slices.Equal(o.calls, want) {
		t.Errorf("got %v, want %v", o.calls, want)
	}
}

// A type can define only some of the callbacks, or none.
func TestLifecycleDefaults(t *testing.T) {
	var o struct{ Lifecycle }
	for _, f := range []func(lifecycleObject){startObject, activateObject, deactivateObject, stopObject} {
		f(&o)
	}
	if o.State() != StateStopped {
		t.Errorf("the last state is %d", o.State())
	}
}
