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

// This file is the contract between the rules, the drawing, the sound and the bot.
// The world has no import of the engine and no floats.

// fix is a position or a speed in 1/256 dot. Speeds are per tick.
type fix int32

const fixOne fix = 256

// dots returns the dot that contains f.
func (f fix) dots() int { return int(f >> 8) }

// toFix returns the fixed point value of a number of dots.
func toFix(dots int) fix { return fix(dots) * fixOne }

// vec is a point or a speed.
type vec struct{ x, y fix }

// rect is a box in dots. x and y are its top left dot.
type rect struct{ x, y, w, h int }

func (r rect) hits(o rect) bool {
	return r.x < o.x+o.w && o.x < r.x+r.w && r.y < o.y+o.h && o.y < r.y+r.h
}

// boxAt returns the box of w x h dots around a center.
func boxAt(p vec, w, h int) rect { return rect{p.x.dots() - w/2, p.y.dots() - h/2, w, h} }

// action is what the player does in a tick.
type action struct {
	dir        int // -1, 0 or 1.
	fire, bolt bool
}

// skiffState is what the player takes from one stage to the next.
type skiffState struct {
	lives, score, sparks int
	nextLife             int // Score for the next life. 0 is the first limit of the rules.
}

type stageKind uint8

const (
	stageStorm stageKind = iota
	stageCalm
	stageBoss
)

type bossKind uint8

const (
	bossNone bossKind = iota
	bossKettle
	bossChandelier
	bossMurk
	bossCoil // Coil and Coda.
	bossEye
)

type creatureKind uint8

const (
	drizzlet creatureKind = iota
	gustling
	murk
	hailback
	stormcrown
	creatureKinds // Number of kinds.
)

// creatureState is what a creature does now.
type creatureState uint8

const (
	stWaiting  creatureState = iota // Its squad hasn't sent it yet. Not on the field.
	stArriving                      // On the path of its squad.
	stSlot                          // In its slot, or in the eye.
	stWarning                       // Shakes in its slot before a dive.
	stDiving
	stReturning // Flies back to its slot.
)

// creature is one creature of the storm. Dead ones are removed from world.creatures.
type creature struct {
	id     int // Order of creation. Never changes, and decides ties.
	kind   creatureKind
	state  creatureState
	pos    vec // Center.
	vel    vec // Movement in the last tick.
	health int
	timer  int  // Ticks in the state.
	flash  int  // Ticks that it is still white after a hit.
	glow   bool // Chosen by the Stormcrown.
	hidden bool // Behind fog, only the eyes can be seen.
	ring   int  // 0 inner, 1 middle, 2 outer, -1 the eye.
	slot   int
	squad  int
	brain  brain
}

// shot is a shot of the skiff, or of an enemy. pos is the center.
type shot struct{ pos, vel vec }

// spark falls toward the sea.
type spark struct {
	pos    vec
	age    int
	figure int // Number of its figure in a calm, from 1. 0 in a storm.
}

// hailstone is a piece of a Hailback.
type hailstone struct{ pos, vel vec }

// fogBank hides creatures. pos is the center.
type fogBank struct {
	pos  vec
	w, h int
	left int // Ticks until it is gone.
}

// boltRun is a bolt that still jumps, or has just ended.
type boltRun struct {
	from    vec   // Ring of the mast.
	hits    []vec // Targets that were hit so far.
	targets int   // Targets that the sparks allow.
	total   int   // Targets that it will reach. 5 and 6 run in slow motion.
	timer   int   // Ticks until the next jump.
	done    bool
	plan    []boltTarget // All targets, in order.
	next    int          // Index in plan of the next jump.
}

// boltTarget is a creature or a part of a boss that a bolt will hit.
type boltTarget struct {
	part bool
	id   int // Of the creature, or the index of the part.
}

type partKind uint8

const (
	partBody partKind = iota
	partLid
	partSpout
	partIcicle
	partEyes // A pair of eyes.
	partCoil
	partCoda
	partWire
	partIris
)

// bossPart is a part of a boss with its own box.
type bossPart struct {
	kind  partKind
	pos   vec // Center.
	w, h  int
	open  bool // It can be hurt now.
	solid bool // It stops shots, also when it can't be hurt.
	alive bool
	real  bool // For the pairs of eyes of Mother Murk: the one that blinks.
	blink bool // Its eyes are closed for a moment.
	flash int
	timer int // Ticks in its state, for the drawing.
}

type threatKind uint8

const (
	threatColumn threatKind = iota // Hot rain of Old Kettle.
	threatIcicle
	threatFan    // Warning of a fan of shots. The shots are in world.enemyShots.
	threatCharge // Runs on the sea.
	threatSwoop  // Mother Murk.
)

// threat is an attack of a boss. While warn is above 0 it only shows where it will
// hit. After that, its box destroys the skiff.
type threat struct {
	kind     threatKind
	pos, vel vec // Center and movement.
	w, h     int
	warn     int // Ticks until it hits.
	warnAll  int // Length of the warning.
	left     int // Ticks until it ends, after the warning.
	// A charge doesn't hurt between these columns of the field. A fan keeps the
	// place where its middle shot reaches the skiff in vel.x, as an offset from
	// pos, and the distance between two shots there in w.
	gapLo, gapHi int
}

type phase uint8

const (
	phCard phase = iota // The card is shown. Fire and bolt do nothing.
	phArrive
	phAttack
	phClear // No creature is left, sparks still fall.
	phWon
	phOver // No life is left.
)

type eventKind uint8

const (
	evShot    eventKind = iota
	evHit               // A shot without a kill. kind is set.
	evKill              // kind and points are set. n is the place in the bolt, 0 for a shot.
	evWarning           // A creature starts to shake.
	evDive              // kind is set.
	evEnemyShot
	evShotGone  // An enemy shot was removed by a bolt.
	evSpark     // Caught. n is the number of sparks after it.
	evSparkLost // It touched the sea.
	evBolt      // Starts. n is the number of targets that it will reach.
	evBoltJump  // n is the place of the target, from 1.
	evBoltEnd   // n is the number of targets.
	evNoBolt    // The bolt key was pressed, and nothing happened.
	evOverload  // Starts.
	evOverloadEnd
	evGust // A Gustling starts to push the skiff.
	evFog
	evHailBreak
	evCrownChooses
	evCrownKilled // All rings stand still.
	evCrownResume // The rings turn again.
	evSquadBonus
	evSkiffLost
	evSkiffNew
	evLife         // One life more.
	evFigure       // A figure of a calm is complete. n is its number.
	evPerfect      // All sparks of a calm.
	evAttackBegins // The storm attacks.
	evBossAppears
	evBossWarning // threat is set.
	evBossAttack  // threat is set.
	evBossHit
	evBossPhase
	evBossPart // A part is gone. part is set.
	evBossOpens
	evBossCloses
	evBossKilled
	evClear
	evWon
	evOver
	evBell     // The bell of a stage rings, and a dive may start.
	eventKinds // Number of kinds.
)

// event is something that happened in a tick, for the sound and the effects. x and y are in dots.
type event struct {
	kind     eventKind
	x, y     int
	creature creatureKind
	threat   threatKind
	part     partKind
	n        int
	points   int
}

// skiff is the player. Its center is always at the same height.
type skiff struct {
	x        fix // Center.
	vx       fix
	alive    bool
	safe     int // Ticks in which nothing can hit it.
	gone     int // Ticks since it was lost.
	cooldown int
	sparks   int
	push     fix // From Gustlings, in this tick.
}
