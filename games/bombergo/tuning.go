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

// The numbers of the extras of the Normal mode. They are a first draft, to be tuned after playing. Times are
// in ticks, distances in tiles, and speeds in units per tick.
const (
	kickStage  = 6 // From this stage on, a brick hides the power-up.
	throwStage = 12

	kickSpeed    = 2
	iceKickSpeed = 3

	throwDist   = 3
	throwTicks  = 24
	bounceTicks = 8
	stunTicks   = 120

	firstHazardStage1 = 3 // The first stage of world 1 with a hazard.
	firstHazardStage  = 2 // The same for the other worlds.
	safeCorner        = 5 // Hazards are never at x and y below this.

	minGrassPatches, maxGrassPatches = 3, 5
	minGrassTiles, maxGrassTiles     = 6, 10
	fireSpreadTicks                  = 12
	fireTicks                        = 48

	minBelts, maxBelts     = 3, 5
	minBeltLen, maxBeltLen = 7, 11
	beltPlayerTicks        = 4 // For 1 unit.
	beltBombTicks          = 2

	icePercent                 = 35
	minIceTiles, maxIceTiles   = 8, 20
	numPortalPairs             = 2
	minPortalDist              = 10
	numCracks                  = 25
	crackTicks                 = 30
	holeTicks                  = 600
	comboBombPoints            = 100 // Times the square of the bombs.
	comboKillPoints            = 200 // Times bombs and kills.
	bossW, bossH               = 17, 11
	bossBricks                 = 16
	bossMinBombs, bossMinFlame = 3, 2

	bossHurtTicks      = 90
	bossMoveTicks      = 180
	bossWarnTicks      = 60
	bossRestTicks      = 90
	bossFastMoveTicks  = 120
	bossFastWarnTicks  = 45
	bossFastRestTicks  = 60
	bossStrikeTicks    = 32
	bossStepTicks      = 2 // For 1 unit.
	bossTries          = 10
	bossReactTicks     = 10 // The player needs them to see the warning.
	bossDeathTicks     = 240
	bossPoints         = 10_000 // Times the number of the world.
	bossJumpTicks      = 90     // From one jump of Surge to the next.
	bossFlashTicks     = 30     // The new place of a jump is shown for this long.
	bossMinJumpDist    = 4      // From the player.
	numSlag            = 3
	slagTicks          = 120
	slagRange          = 2
	slagLandTicks      = 8 // From the landing until it is a bomb.
	rayTicks           = 60
	ringTicks          = 8 // For which the ring is on each tile.
	numBossBelts       = 3
	bossGapTicks       = 600
	maxSlag            = 2 * numSlag
	maxBossHealth      = 8
	numBossAttackKinds = 4
)

// chainLevels are the numbers of bombs at which a chain gets to the next level of effects.
var chainLevels = [...]int{3, 5, 7, 10}

// bossRules are the differences between the bosses.
type bossRules struct {
	name   string
	health int
}

var bosses = [numWorlds + 1]bossRules{
	1: {"Thornmaw", 3},
	2: {"Slagjaw", 4},
	3: {"Permafrost", 5},
	4: {"Surge", 6},
	5: {"The Hollow", 8},
}
