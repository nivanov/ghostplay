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

// Numbers of the rules. Lengths are in dots, times in ticks, speeds in dots per second.
const (
	fieldW, fieldH = 96, 76
	tickRate       = 60
	ticksPerFrame  = 2

	skiffW, skiffH       = 9, 6
	skiffHitW, skiffHitH = 5, 4
	skiffY               = 70
	mastY                = 66 // Ring of the mast, where a bolt starts.
	maxSparks            = 12
	boltSparks           = 4 // Sparks that a bolt needs.
	overloadSparks       = 9
	maxLives             = 5
)

// creatureW and creatureH are the sizes of the pictures, by kind.
var (
	creatureW = [creatureKinds]int{drizzlet: 7, gustling: 7, murk: 9, hailback: 7, stormcrown: 9}
	creatureH = [creatureKinds]int{drizzlet: 6, gustling: 6, murk: 6, hailback: 6, stormcrown: 6}
)

// Skiff and shots.
const (
	startLives    = 3
	skiffSpeed    = 48
	skiffAccel    = 4 // Ticks to full speed.
	shotSpeed     = 120
	maxShots      = 3
	shotGap       = 8
	shotW, shotH  = 1, 3
	lostTicks     = 60  // The world goes on before a new skiff comes.
	safeTicks     = 120 // Nothing can hit a new skiff.
	firstLife     = 25000
	nextLifeEvery = 50000
	seaY          = 73 // First dot of the sea. Shots, sparks and hail end below it.
)

// Sparks and the bolt.
const (
	sparkFall      = 24
	sparkSway      = 2
	sparkSwayTicks = 90
	catchW         = skiffW + 4
	crownSparks    = 3
	firstTargetDX  = 20
	jumpDist       = 16
	jumpTicks      = 3
	boltDamage     = 3
	boltShotDist   = 5
	boltLinger     = 20 // Ticks that a bolt stays after its last jump.
	shotPoints     = 10 // For an enemy shot that a bolt removes.
	sparkPoints    = 20
	squadPoints    = 1000
	bossPoints     = 5000 // Times the number of the region.
)

// Order of a stage.
const (
	cardTicks   = 90
	arriveTicks = 5 * tickRate // The storm attacks then at the latest.
	clearTicks  = 120
)

// The storm. The radii differ from the first draft (14x7, 26x13, 38x19), where
// pictures of a full storm overlapped. The outer radius is 1/256 dot short of 39,
// so that a Murk at the edge stays in the field.
const (
	eyeX, eyeY = 48, 26
	eyeDrift   = 5
	driftTicks = 8 * tickRate
	turnTicks  = 24 * tickRate
	fewLeft    = 6 // Then the rings turn twice as fast, and all may dive.

	crownStill     = 3 * tickRate
	crownEvery     = 5 * tickRate
	crownPointsLit = 5
	crownShots     = 2 // More shots of a glowing diver.

	beamWidth = 14
	beamTicks = 6 * tickRate // For one way across the field.
)

var (
	ringRadiusX = [3]fix{12 * fixOne, 26 * fixOne, 39*fixOne - 1}
	ringRadiusY = [3]fix{8 * fixOne, 15 * fixOne, 23 * fixOne}
	ringSlots   = [3]int{6, 12, 16} // At most.
	ringDir     = [3]int{1, -1, 1}  // 1 is clockwise.
)

// Creatures and dives.
const (
	squadMin, squadMax = 3, 8
	squadApart         = 60 // Ticks between two squads on the same path.
	pathSpeed          = 48
	returnSpeed        = 48
	flashTicks         = 4

	warnTicks     = 24
	warnHailback  = 36
	steerPerSec   = 30 // Degrees.
	steerMax      = 60 // Degrees from straight down.
	steerFloor    = 58 // Divers don't steer below this height.
	overloadSteer = 150

	drizzletSpeed  = 34
	slalomDots     = 6
	slalomTicks    = 80
	gustlingSpeed  = 40
	loopBulge      = 14
	loopAim        = 10 // Dots per second that a loop follows the skiff.
	gustReach      = 14
	gustBelow      = 50
	gustPush       = 14
	murkSpeed      = 20
	murkDepth      = 48
	fogW, fogH     = 20, 8
	fogTicks       = 6 * tickRate
	hailbackSpeed  = 52
	hailSpeed      = 30
	hailAngle      = 25 // Degrees.
	hailW, hailH   = 2, 2
	enemyW, enemyH = 1, 2
	enemyShotGap   = 12
	firstShotAfter = 30 // Ticks of a dive.
	shotFloor      = 48 // Nothing shoots below this height.
	entryShotAfter = 40 // Ticks on the way in, and again after as many.
	betweenShots   = 14
)

var (
	creatureHealth = [creatureKinds]int{drizzlet: 1, gustling: 1, murk: 1, hailback: 2, stormcrown: 3}
	ringPoints     = [creatureKinds]int{drizzlet: 50, gustling: 80, murk: 120, hailback: 150, stormcrown: 400}
	divePoints     = [creatureKinds]int{drizzlet: 100, gustling: 160, murk: 240, hailback: 300, stormcrown: 400}
)

// Difficulty of stage s.
func maxDivers(s int) int      { return min(2+s/5, 7) }
func diveInterval(s int) int   { return max(90-3*s, 20) }
func maxEnemyShots(s int) int  { return min(5+s/3, 14) }
func enemyShotSpeed(s int) fix { return perTick(84+3*s) / 2 }

// fanSpeed is the speed of enemy shots in a boss fight. The skiff has to step
// between the shots of a fan, so they stay slower than those of the storms.
func fanSpeed(s int) fix { return perTick(72+s) / 2 }

// diveShots is the number of shots of a dive. A Drizzlet shoots from the start,
// the others from stage 8.
func diveShots(k creatureKind, s int) int {
	if k == drizzlet {
		return 1 + s/8
	}
	return (s + 2) / 8
}

// entryPercent is the chance that a creature shoots while it flies in.
func entryPercent(s int) int { return min(max(4*s-6, 0), 95) }

// aimPercent is how far a shot may lean toward the skiff, as a part of its fall.
func aimPercent(s int) int { return min(max(2*s-6, 0), 55) }

func diveSpeed(base, s int) fix {
	return perTick(base) * fix(100+s) / 100
}

// Calms.
const (
	calmFigures     = 5
	calmPerFigure   = 8
	calmFigureTicks = 5 * tickRate
	calmSparkGap    = 30
	calmSparkPoints = 50 // Times the number of the figure.
	figurePoints    = 1000
	perfectPoints   = 10000
	calmCarry       = 8
)

// partSizes are the sizes of boss parts, in dots, by kind.
var partSizes = [...][2]int{
	partBody:   {40, 20},
	partLid:    {22, 6},
	partSpout:  {12, 8},
	partIcicle: {5, 10},
	partEyes:   {16, 6},
	partCoil:   {30, 18},
	partCoda:   {30, 18},
	partWire:   {36, 10},
	partIris:   {12, 10},
}

// bossPartSize returns the size of a part.
func bossPartSize(kind partKind) (w, h int) { return partSizes[kind][0], partSizes[kind][1] }

// bossPartSizeOf is bossPartSize with the sizes that differ for one boss. The
// icicles of The Chandelier are wide enough to close the whole crown.
func bossPartSizeOf(boss bossKind, kind partKind) (w, h int) {
	switch {
	case boss == bossEye && kind == partBody:
		return 44, 24
	case boss == bossChandelier && kind == partIcicle:
		return 7, 10
	}
	return bossPartSize(kind)
}
