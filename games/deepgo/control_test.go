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
	"time"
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

// keyTest plays a world with a control and a fake clock.
type keyTest struct {
	t   *testing.T
	w   *world
	c   control
	now time.Time
}

func newKeyTest(t *testing.T) *keyTest {
	w := newWorld(playTestRound(t), 1)
	sleep(w)
	return &keyTest{t: t, w: w, now: time.Unix(1000, 0)}
}

// pass lets the time go on, with a tick each 1/15 second.
func (k *keyTest) pass(d time.Duration) {
	const tick = time.Second / ticksPerSecond
	for end := k.now.Add(d); k.now.Add(tick).Before(end) || k.now.Add(tick).Equal(end); {
		k.now = k.now.Add(tick)
		k.w.tick(k.c.action(k.w))
	}
}

func (k *keyTest) press(d dir) { k.c.press(d, k.now) }

// hold holds a key down, with repeats of the terminal after the first delay.
func (k *keyTest) hold(d dir, delay, gap, length time.Duration) {
	k.press(d)
	k.pass(delay)
	for at := delay; at < length; at += gap {
		k.press(d)
		k.now = k.now.Add(gap)
		k.w.tick(k.c.action(k.w))
	}
}

func (k *keyTest) at() pos { return k.w.player.at }

func TestKeyPressKeepsMoving(t *testing.T) {
	k := newKeyTest(t)
	k.press(dirRight)
	k.pass(time.Second)
	if k.at().x < 6 || k.c.want != dirRight {
		t.Errorf("at %v going %v, want far to the right", k.at(), k.c.want)
	}
}

func TestKeyHeld(t *testing.T) {
	for _, gap := range []time.Duration{33 * time.Millisecond, 90 * time.Millisecond} {
		for _, delay := range []time.Duration{250 * time.Millisecond, 590 * time.Millisecond} {
			k := newKeyTest(t)
			k.hold(dirRight, delay, gap, delay+500*time.Millisecond)
			if k.c.heading() != dirRight {
				t.Errorf("gap %v, delay %v: the player has stopped", gap, delay)
			}
		}
	}
}

func TestKeySameAgainStops(t *testing.T) {
	k := newKeyTest(t)
	k.press(dirRight)
	k.pass(700 * time.Millisecond)
	k.press(dirRight)
	if k.c.heading() != dirNone {
		t.Fatal("the same key doesn't stop")
	}
	k.pass(time.Second)
	x := k.at().x
	k.pass(time.Second)
	if k.at().x != x || k.w.player.to != k.w.player.at {
		t.Errorf("the player still moves, at %v", k.at())
	}
	k.press(dirRight)
	if k.c.heading() != dirRight {
		t.Error("the key doesn't start the player again")
	}
}

func TestKeyStop(t *testing.T) {
	k := newKeyTest(t)
	k.press(dirRight)
	k.pass(200 * time.Millisecond)
	k.c.stop()
	k.pass(time.Second)
	if k.w.player.to != k.at() || k.at().x > 4 {
		t.Errorf("at %v after the stop", k.at())
	}
}

func TestKeyEarlyTurn(t *testing.T) {
	k := newKeyTest(t)
	k.press(dirRight)
	k.pass(200 * time.Millisecond)
	for k.w.canAct() {
		k.pass(time.Second / ticksPerSecond)
	}
	k.press(dirDown)
	to := k.w.player.to
	k.pass(time.Second)
	if k.at().x != to.x || k.at().y <= to.y {
		t.Errorf("at %v, want below %v", k.at(), to)
	}
}

func TestKeyThrowDuringStep(t *testing.T) {
	k := newKeyTest(t)
	k.press(dirRight)
	for range 10 {
		k.pass(time.Second / ticksPerSecond)
		if !k.w.canAct() {
			break
		}
	}
	k.c.throw()
	thrown := false
	for range 10 {
		k.pass(time.Second / ticksPerSecond)
		thrown = thrown || k.w.lantern.state != lanternHeld
	}
	if !thrown {
		t.Error("the lantern wasn't thrown")
	}
	x := k.at().x
	k.pass(time.Second)
	if k.at().x <= x {
		t.Errorf("the throw has stopped the player at %v", k.at())
	}
}

func TestKeyBlockedLooks(t *testing.T) {
	k := newKeyTest(t)
	k.press(dirUp) // The border is there.
	k.pass(300 * time.Millisecond)
	if k.w.player.look != dirUp || k.c.want != dirNone || k.at() != (pos{1, 1}) {
		t.Errorf("look %v, want %v, at %v", k.w.player.look, k.c.want, k.at())
	}
}
