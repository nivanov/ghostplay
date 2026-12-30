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

import "strings"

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

// element is what is in a cell of a cave.
type element uint8

const (
	elSpace element = iota
	elDirt
	elWall
	elSteel
	elMagicWall
	elBoulder
	elBoulderFalling
	elDiamond
	elDiamondFalling
	elFirefly // To the left. The next 3 are the ones up, to the right and down.
	_
	_
	_
	elButterfly // The same.
	_
	_
	_
	elAmoeba
	elPlayer
	elSlime
	elExpandingWall
	elInbox
	elBirth1
	elBirth2
	elBirth3
	elExitClosed
	elExitOpen
	elExplosion1
	elExplosion2
	elExplosion3
	elExplosion4
	elExplosion5
	elDiamondBirth1
	elDiamondBirth2
	elDiamondBirth3
	elDiamondBirth4
	elDiamondBirth5
	numElements
)

// scanned marks an element that was written during a tick, so that it doesn't move twice. A marked element
// isn't equal to the one without the mark and doesn't have its properties.
const scanned element = 1 << 7

// properties are bits.
type properties uint8

const (
	propRound      properties = 1 << iota // Boulders and diamonds roll off.
	propExplodes                          // Explodes when it is hit.
	propKillsFlies                        // Flies next to it explode.
	propAmoebaFood
	propMarked // Gets the mark when it is written.
)

// elementInfo has the properties of an element. cost is how long the original game needed for it in a tick,
// in microseconds.
type elementInfo struct {
	name  string // In cave files. Flies also have a letter for the direction.
	char  byte   // For the checksum of a cave.
	props properties
	cost  int
}

// The info of all elements, also with the mark. Then it is empty, except for the player.
var infos = func() (t [1 << 8]elementInfo) {
	const loose = propRound | propMarked
	t[elSpace] = elementInfo{"SPACE", ' ', propAmoebaFood, 0}
	t[elDirt] = elementInfo{"DIRT", '.', propAmoebaFood, 0}
	t[elWall] = elementInfo{"WALL", 'w', propRound, 0}
	t[elSteel] = elementInfo{"STEELWALL", 'W', 0, 0}
	t[elMagicWall] = elementInfo{"MAGICWALL", 'M', 0, 0}
	t[elBoulder] = elementInfo{"BOULDER", 'r', loose, 156}
	t[elBoulderFalling] = elementInfo{"", 0, propMarked, 156}
	t[elDiamond] = elementInfo{"DIAMOND", 'd', loose, 156}
	t[elDiamondFalling] = elementInfo{"", 0, propMarked, 156}
	for i := range element(4) {
		dir := string("lurd"[i])
		t[elFirefly+i] = elementInfo{"FIREFLY" + dir, "QoOq"[i], propExplodes | propMarked, 384}
		t[elButterfly+i] = elementInfo{"BUTTERFLY" + dir, "CbBc"[i], propExplodes | propMarked, 384}
	}
	t[elAmoeba] = elementInfo{"AMOEBA", 'a', propKillsFlies | propMarked, 260}
	t[elPlayer] = elementInfo{"", 0, propExplodes | propKillsFlies | propMarked, 32}
	t[elPlayer|scanned] = elementInfo{"", 0, propKillsFlies, 0}
	t[elSlime] = elementInfo{"SLIME", 's', 0, 211}
	t[elExpandingWall] = elementInfo{"HEXPANDINGWALL", 'x', propMarked, 111}
	t[elInbox] = elementInfo{"INBOX", 'P', 0, 0}
	t[elExitClosed] = elementInfo{"OUTBOX", 'X', 0, 0}
	for i := range element(5) {
		t[elExplosion1+i].cost = 280
		t[elDiamondBirth1+i].cost = 280
	}
	t[elExplosion1].props = propMarked
	t[elDiamondBirth1].props = propMarked
	return t
}()

func (e element) has(p properties) bool { return infos[e].props&p != 0 }

// isOneOf reports whether e is one of n elements that start with first, such as a fly in any direction.
func (e element) isOneOf(first, n element) bool { return e >= first && e < first+n }

func (e element) isFirefly() bool      { return e.isOneOf(elFirefly, 4) }
func (e element) isButterfly() bool    { return e.isOneOf(elButterfly, 4) }
func (e element) isExplosion() bool    { return e.isOneOf(elExplosion1, 5) }
func (e element) isDiamondBirth() bool { return e.isOneOf(elDiamondBirth1, 5) }
func (e element) isBirth() bool        { return e.isOneOf(elBirth1, 3) }
func (e element) isBoulder() bool      { return e == elBoulder || e == elBoulderFalling }
func (e element) isDiamond() bool      { return e == elDiamond || e == elDiamondFalling }

// parseElement returns the element with the given name in a cave file.
func parseElement(name string) (element, bool) {
	for e := range numElements {
		if n := infos[e].name; n != "" && strings.EqualFold(n, name) {
			return e, true
		}
	}
	return 0, false
}
