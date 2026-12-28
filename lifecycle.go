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

// LifecycleState is the state of a scene or a scene object. See [Lifecycle].
type LifecycleState int

const (
	// StateInit is the state of an object that has not been started.
	StateInit LifecycleState = iota

	// StateStarted is the state after the object was started, which happens at most once,
	// when the engine first finds the object.
	StateStarted

	// StateActive is the state while the scene is playing.
	StateActive

	// StateInactive is the state after the engine has switched to another scene.
	StateInactive

	// StateStopped is the state after the game has ended or the object was removed. An
	// object is stopped at most once.
	StateStopped
)

// Lifecycle has the state of a scene or a scene object and is embedded in their types:
//
//	StateInit --> StateStarted --> StateActive --> StateInactive --> StateStopped
//	                                    ^                |
//	                                    +----------------+
//
// When a scene starts to play, the engine starts the scene and its objects, if they were
// not started before, and activates them. When the game switches to another scene, it
// deactivates them. When the game ends or an object is removed, it stops them.
//
// To load and release resources, collect stats and so on, define OnStart, OnActivate,
// OnDeactivate or OnStop on the type that embeds Lifecycle. The methods here do nothing. If
// the type embeds another type that has its own version, call that version too.
type Lifecycle struct {
	state LifecycleState
}

// State returns the current state. In a callback it is already the new state.
func (l *Lifecycle) State() LifecycleState { return l.state }

// OnStart is called when the object is started, at most once.
func (l *Lifecycle) OnStart() {}

// OnActivate is called each time the object is activated.
func (l *Lifecycle) OnActivate() {}

// OnDeactivate is called each time the object is deactivated.
func (l *Lifecycle) OnDeactivate() {}

// OnStop is called when the object is stopped, at most once.
func (l *Lifecycle) OnStop() {}

func (l *Lifecycle) setState(s LifecycleState) { l.state = s }

// lifecycleObject is a pointer to a type that embeds [Lifecycle]. The functions below need
// the whole object, because methods of Lifecycle can't call the callbacks of the type that
// embeds it.
type lifecycleObject interface {
	State() LifecycleState
	OnStart()
	OnActivate()
	OnDeactivate()
	OnStop()
	setState(s LifecycleState)
}

func startObject(o lifecycleObject) {
	o.setState(StateStarted)
	o.OnStart()
}

func activateObject(o lifecycleObject) {
	o.setState(StateActive)
	o.OnActivate()
}

func deactivateObject(o lifecycleObject) {
	o.setState(StateInactive)
	o.OnDeactivate()
}

func stopObject(o lifecycleObject) {
	o.setState(StateStopped)
	o.OnStop()
}
