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

// All numbers of the rules. Positions and speeds are in subs: a tile is 16
// units and a unit is 4096 subs. Speeds are in subs per tick, accelerations in
// subs per tick and tick, times in ticks unless the name says otherwise.

// Units, tiles and time.
const (
	unit      = 4096
	tileUnits = 16
	tileSize  = tileUnits * unit

	rows      = 13 // Height of each area in tiles.
	viewTiles = 16 // Width of the logical view.

	ticksPerSecond   = 60
	ticksPerFrame    = 2
	maxTicksPerFrame = 2
	timerTicks       = 24  // Ticks in a unit of time.
	hurryTime        = 100 // Units of time at which the warning is played.
)

// Scrolling and who is awake, as distances from the left edge of the view.
const (
	scrollLead      = 7 * tileSize  // The view follows the player from here.
	wakeDistance    = 18 * tileSize // An enemy wakes when it is nearer than this.
	dropDistance    = 4 * tileSize  // Removed when farther than this to the left.
	shellDrop       = 20 * tileSize // A kicked shell is removed when farther to the right.
	arrivalLead     = 2 * tileSize  // Place of the player in the view after a flue or a halfway start.
	maxScrollBudget = tileSize      // No body moves as far as this in a tick, so nothing tunnels.
)

// Running and jumping. Don't change these: levels, bot and feel depend on them.
const (
	walkSpeed     = 6400
	runSpeed      = 10496
	walkAccel     = 152 // Below walkSpeed.
	runAccel      = 228 // From walkSpeed on.
	friction      = 208 // Without a key.
	skidDecel     = 416
	turnSpeed     = 2304 // Below it a skid ends and the player turns.
	runKeepTicks  = 10   // The run speed stays this long after the run key is released.
	iceDivisor    = 2    // Ice halves speeding up and slowing down.
	jumpEarly     = 6    // A press this long before the landing still counts.
	jumpLate      = 4    // A jump this long after walking off an edge still counts.
	jumpSlowBelow = 4096 // Start speeds that choose the values of a jump.
	jumpFastFrom  = 9472
	maxFall       = 18432
	fallReset     = 16384
)

// jumpClass holds the values of a jump, chosen by the speed at its start.
type jumpClass struct{ speed, held, fall int }

var jumpClasses = [4]jumpClass{
	{16384, 512, 1792},
	{16384, 480, 1536},
	{20480, 640, 2304},
	{0, springGravity, springGravity}, // After a spring: the same with and without the key.
}

// The player. Sizes are in subs.
const (
	playerWidth      = 10 * unit
	smallHeight      = 12 * unit
	bigHeight        = 26 * unit
	duckHeight       = 12 * unit
	cornerReach      = 4 * unit // Head against a corner: moved aside up to this.
	stepUp           = 2 * unit // A run goes onto a ledge that is this much higher than the feet.
	duckPush         = unit     // Pushed on below a low ceiling.
	safeTicks        = 120      // After a hit.
	hitFreeze        = 30
	growFreeze       = 40
	growSteps        = 3
	stompBounce      = 16384
	cometTicks       = 720
	deathFreeze      = 30
	deathJump        = 16384
	deathGravity     = 768
	startLives       = 3
	maxLives         = 99
	maxPoints        = 9999990
	chimesForLife    = 100
	chimeSeriesTicks = 120 // A chime within this time of the last one sounds higher.
)

// Blocks.
const (
	bumpHeight     = 8 * unit
	bumpTicks      = 16
	manyChimeTicks = 240
	brickPoints    = 50
	chimePoints    = 200
	itemPoints     = 1000
)

// Things to collect.
const (
	itemWidth     = 12 * unit
	itemHeight    = 12 * unit
	itemEmerge    = 32 // Ticks to come out of a block.
	loafSpeed     = 4096
	itemGravity   = 768
	itemBumpJump  = 12288
	cometSpeed    = 4096
	cometHopSpeed = 14336
)

// Sparks.
const (
	maxSparks    = 2
	sparkSize    = 6 * unit
	sparkSpeed   = 16384
	sparkGravity = 1536
	sparkBounce  = 11520 // Gives a height of 12 units with sparkGravity.
	sparkFall    = 16384
)

// Enemies.
const (
	enemySpeed      = 2048
	enemyGravity    = 768
	enemyMaxFall    = 18432
	quest2SpeedNum  = 5 // Enemies walk 25% faster in the second quest.
	quest2SpeedDen  = 4
	squashTicks     = 30
	flipJump        = 12288
	flipSide        = 2048
	shellSpeed      = 12288
	shellCurlTicks  = 480
	shellWakeTicks  = 120 // The shell wiggles this long before it uncurls.
	shellGraceTicks = 10  // A kicked or stopped shell does not touch the player this long.
	shellSeries     = 3   // Index in seriesPoints at which a shell starts: 500.

	skipHopSpeed    = 10240
	skipFlyTiles    = 4
	skipFlyPeriod   = 240
	eelUpTicks      = 60
	eelDownTicks    = 60
	eelRiseTicks    = 16
	eelBlockReach   = 24 * unit
	tinkerWalk      = 2 * tileSize
	tinkerThrowMin  = 60
	tinkerThrowMax  = 180
	tinkerBurstGap  = 12
	tinkerBurstMax  = 3
	tinkerSeekTicks = 30 * ticksPerSecond
	magpieDrop      = 150
	magpieMaxBurrs  = 3
	magpieReturn    = 10 * ticksPerSecond
	magpieLeave     = 20 * tileSize // Before the end of the level.
	burrSpeed       = 3072
	kettleSpeed     = 6144
	mortarMin       = 120
	mortarMax       = 240
	mortarSafe      = 2 * tileSize
	jellySink       = 1024
	jellyPush       = 4096
	jellyPushTicks  = 30
	dartSlate       = 2048
	dartAmber       = 3072
	dartWave        = 8 * unit
	emberPeriod     = 120
	emberLow        = 5 // Height of a jump in tiles.
	emberHigh       = 9
	wheelTurn       = 180
	wheelFastTurn   = 120
	wheelSparks     = 6
	longWheelSparks = 12
	wheelSparkGap   = 8 * unit
	wheelSparkSize  = 6 * unit
	skipFlyPeak     = skipFlyTiles * tileSize
	eelLyingHeight  = 12 * unit
	tinkerHopMin    = 120 // Ticks between two hops.
	tinkerHopMax    = 300
	tinkerHopRows   = 5         // Highest hop up or down, in rows.
	tinkerHopClear  = 12 * unit // A hop up goes this far above the platform.
	tinkerHopDown   = 6144      // Speed of the small jump before a hop down.
	magpieSpeed     = 11264     // Faster than a run, so that the player can't leave it behind.
	magpieLead      = 40        // It aims where the player is in this many ticks.
	magpieEase      = 32        // Part of the way that it flies in a tick.
	magpieExitX     = 4096      // Speed when it leaves.
	magpieExitY     = 2048
	magpieBehind    = 2 * tileSize // Farthest that it stays left of the view.
	jellySinkMin    = 30           // Ticks that a jelly sinks at least.
	dartWaveTicks   = 128
	leapPeriod      = 120 // A dart that jumps out of the water.
	leapGravity     = 640 // Embers and leaping darts.
	spannerSpeedX   = 4096
	spannerJump     = 14336
	spannerGravity  = 640
	shotSize        = 8 * unit
)

// Wardens and castles.
const (
	wardenSize       = 32 * unit
	wardenSpeed      = 1536
	wardenWalk       = 4 * tileSize
	wardenHopMin     = 90
	wardenHopMax     = 180
	wardenHop        = 12288
	brineHop         = 18432
	wardenSparks     = 5 // Sparks that beat a Warden.
	wardenPoints     = 5000
	dimmerRingTicks  = 180
	ringWidth        = 24 * unit
	ringHeight       = 8 * unit
	ringSpeed        = 5120
	ringStartTiles   = 12 // Rings come from outside of the view from this far before the bridge.
	lampsOutTicks    = 60
	bridgeTileTicks  = 4
	bronzeSurfaceLow = 4 * unit // Feet this deep in bronze are lost.
)

// Flues, vines, springs and lifts.
const (
	flueTicks       = 48
	climbSpeed      = 3072
	vineGrowSpeed   = 2048
	springLowTiles  = 4
	springHighTiles = 9
	springWindow    = 8 // Ticks around the lowest point in which jump gives the high throw.
	springTicks     = 16
	springJump      = 3     // Index in jumpClasses.
	springGravity   = 1536  // With the two speeds it gives the two heights.
	springLowSpeed  = 27648 // springLowTiles.
	springHighSpeed = 41984 // springHighTiles.
	liftHeight      = 8 * unit
	liftSlowest     = 256 // At the ends of the way of a lift.
	liftEase        = 32  // One sub per tick faster for this many subs from an end.
	liftSpeed       = 2048
	liftFallAccel   = 256
	liftFallMax     = 8192
	liftPairAccel   = 128
	liftPairMax     = 6144
	liftRopePoints  = 1000
	quest2LiftNum   = 2 // Lifts are a third shorter in the second quest.
	quest2LiftDen   = 3
	loopNoteCount   = 8
)

// Water.
const (
	strokeSpeed     = 6144
	swimGravityHeld = 208
	swimGravity     = 160
	swimSpeed       = 4352
	sinkSpeed       = 8192
	surfaceRow      = 1
	currentPull     = 64
)

// The end of a level.
const (
	ropeSlideSpeed = 2 * unit
	timePoints     = 50 // For each unit of time.
	countPerTick   = 2  // Units of time that are counted in a tick.
	extraBellTicks = 30
	extraBellPoint = 500
	wonTicks       = 90
)

// ropeGrades give the points for the height of the grip on the bell rope, in
// units above the floor below the rope.
var ropeGrades = []struct{ below, points int }{
	{18, 100},
	{58, 400},
	{82, 800},
	{110, 2000},
}

const ropeTopPoints = 5000

// seriesPoints are given for stomps without touching the ground and for hits of
// one shell. After the last one, each further one gives a life.
var seriesPoints = [...]int{100, 200, 400, 500, 800, 1000, 2000, 4000, 5000, 8000}
