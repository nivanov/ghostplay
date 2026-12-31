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

// The size of an arena in tiles, and of a tile in units.
const (
	arenaW   = 31
	arenaH   = 13
	maxCells = arenaW * arenaH
	tileUnit = 16
	halfUnit = tileUnit / 2 // The center of a tile.
)

// The numbers of the 1985 game. Times are in ticks.
const (
	ticksPerSecond = 60

	numStages  = 50
	numWorlds  = 5
	numTypes   = 8
	maxEnemies = 10
	maxBombs   = 10
	maxFlame   = 5
	maxLives   = 99

	fuseTicks       = 160
	stepTicks       = 4 // From one step of the flames to the next.
	bonusStepTicks  = 2 // The same in a bonus stage.
	flameSteps      = 8
	brickSteps      = 7
	deathTicks      = 128
	corpseTicks     = 250 // For which a killed enemy keeps its place.
	waitTicks       = 30  // For which a new enemy waits.
	mysteryTicks    = 2040
	timeUnitTicks   = 64
	stageTime       = 200 // In units of time.
	bonusTime       = 30
	killWindowTicks = 60 // In which more kills give more points.
	powerPoints     = 1000
	secretTicks     = 512
	walkTicks       = 992 // Without a stop, for a secret bonus.
	numSecretBombs  = 248
	numExitHits     = 3
)

// rules are the differences between the two modes.
type rules struct {
	name       string
	isClassic  bool // Turns off all extras.
	lives      int
	keepsPower bool // Whether the player has all power-ups after a death.
}

var (
	classicRules = &rules{name: "Classic", isClassic: true, lives: 3}
	normalRules  = &rules{name: "Normal", lives: 5, keepsPower: true}
)

// power is a power-up. The first ones have the numbers of the 1985 game.
type power uint8

const (
	powerNone power = iota
	powerBomb
	powerFlame
	powerSpeed
	powerWallPass
	powerDetonator
	powerBombPass
	powerFlamePass
	powerMystery
	powerKick // Only in the Normal mode, like the next one.
	powerThrow
	numPowers
)

var powerNames = [numPowers]string{
	"", "Bomb", "Flame", "Speed", "Wall pass", "Detonator", "Bomb pass", "Flame pass", "Mystery", "Kick", "Throw",
}

func (p power) String() string { return powerNames[p] }

// powers are the power-ups that the player has.
type powers struct {
	Bombs     int  `json:"bombs"` // How many bombs can lie at once.
	Flame     int  `json:"flame"` // The range in tiles.
	Speed     bool `json:"speed"`
	WallPass  bool `json:"wallPass"`
	Detonator bool `json:"detonator"`
	BombPass  bool `json:"bombPass"`
	FlamePass bool `json:"flamePass"`
	Kick      bool `json:"kick"`
	Throw     bool `json:"throw"`
	Mystery   int  `json:"mystery"` // Ticks for which nothing kills the player.
}

func startPowers() powers { return powers{Bombs: 1, Flame: 1} }

// add gives the player a power-up.
func (p *powers) add(up power) {
	switch up {
	case powerBomb:
		p.Bombs = min(p.Bombs+1, maxBombs)
	case powerFlame:
		p.Flame = min(p.Flame+1, maxFlame)
	case powerSpeed:
		p.Speed = true
	case powerWallPass:
		p.WallPass = true
	case powerDetonator:
		p.Detonator = true
	case powerBombPass:
		p.BombPass = true
	case powerFlamePass:
		p.FlamePass = true
	case powerMystery:
		p.Mystery = mysteryTicks
	case powerKick:
		p.Kick = true
	case powerThrow:
		p.Throw = true
	}
}

// afterDeath returns what is left after a death.
func (p powers) afterDeath(r *rules) powers {
	p.Mystery = 0
	if !r.keepsPower {
		p.WallPass, p.Detonator, p.BombPass, p.FlamePass = false, false, false, false
	}
	return p
}

// enemyType is one of the 8 types, from 1. The zero value is no enemy.
type enemyType uint8

const (
	noEnemy enemyType = iota
	typePuff
	typeDrip
	typeKeg
	typeGrin
	typeGloop
	typeWisp
	typeFang
	typeSpark
)

// typeRules is how a type of enemy behaves.
type typeRules struct {
	name        string
	passesBrick bool
	lookLimit   uint8 // How often it looks for the player, for types 1 to 6.
	looksInCol  bool
	looksInRow  bool
}

var enemyTypes = [numTypes + 1]typeRules{
	typePuff:  {"Puff", false, 20, true, true},
	typeDrip:  {"Drip", false, 150, true, false},
	typeKeg:   {"Keg", false, 150, false, true},
	typeGrin:  {"Grin", false, 200, true, true},
	typeGloop: {"Gloop", true, 200, true, true},
	typeWisp:  {"Wisp", true, 20, true, true},
	typeFang:  {"Fang", false, 0, true, true},
	typeSpark: {"Spark", true, 0, true, true},
}

func (t enemyType) String() string { return enemyTypes[t].name }

// moves reports whether an enemy of this type moves in a tick.
func (t enemyType) moves(tick int) bool {
	switch t {
	case typePuff, typeWisp:
		return tick%2 != 0
	case typeDrip, typeKeg:
		return tick%4 != 0
	case typeGloop:
		return tick%4 == 0
	default:
		return true
	}
}

// killPoints are the points for a kill. The first 8 are those of the types, and each further kill in a short
// time gives those of the next position.
var killPoints = [...]int{
	100, 200, 400, 800, 1000, 2000, 4000, 8000,
	10000, 20000, 40000, 80000, 100000, 200000, 400000, 800000,
}

// stageRules are the enemies and the power-up of a stage.
type stageRules struct {
	enemies [numTypes]uint8 // How many of each type.
	power   power
}

// exitType is the type of the enemies that come when a flame hits the exit.
func (s *stageRules) exitType() enemyType { return enemyType(s.power) }

// stages has the 50 stages.
var stages = [numStages]stageRules{
	{[numTypes]uint8{6, 0, 0, 0, 0, 0, 0, 0}, powerFlame},     // 1
	{[numTypes]uint8{3, 3, 0, 0, 0, 0, 0, 0}, powerBomb},      // 2
	{[numTypes]uint8{2, 2, 2, 0, 0, 0, 0, 0}, powerDetonator}, // 3
	{[numTypes]uint8{1, 1, 2, 2, 0, 0, 0, 0}, powerSpeed},     // 4
	{[numTypes]uint8{0, 4, 3, 0, 0, 0, 0, 0}, powerBomb},      // 5
	{[numTypes]uint8{0, 2, 3, 2, 0, 0, 0, 0}, powerBomb},      // 6
	{[numTypes]uint8{0, 2, 3, 0, 2, 0, 0, 0}, powerFlame},     // 7
	{[numTypes]uint8{0, 1, 2, 4, 0, 0, 0, 0}, powerDetonator}, // 8
	{[numTypes]uint8{0, 1, 1, 4, 0, 1, 0, 0}, powerBombPass},  // 9
	{[numTypes]uint8{0, 1, 1, 1, 1, 3, 0, 0}, powerWallPass},  // 10
	{[numTypes]uint8{0, 1, 2, 3, 1, 1, 0, 0}, powerBomb},      // 11
	{[numTypes]uint8{0, 1, 1, 1, 1, 4, 0, 0}, powerBomb},      // 12
	{[numTypes]uint8{0, 0, 3, 3, 0, 2, 0, 0}, powerDetonator}, // 13
	{[numTypes]uint8{0, 0, 0, 0, 7, 0, 1, 0}, powerBombPass},  // 14
	{[numTypes]uint8{0, 0, 1, 3, 0, 3, 1, 0}, powerFlame},     // 15
	{[numTypes]uint8{0, 0, 0, 3, 0, 4, 1, 0}, powerWallPass},  // 16
	{[numTypes]uint8{0, 0, 5, 0, 0, 2, 1, 0}, powerBomb},      // 17
	{[numTypes]uint8{3, 3, 0, 0, 0, 0, 2, 0}, powerBombPass},  // 18
	{[numTypes]uint8{1, 1, 3, 0, 1, 0, 2, 0}, powerBomb},      // 19
	{[numTypes]uint8{0, 1, 1, 1, 1, 2, 2, 0}, powerDetonator}, // 20
	{[numTypes]uint8{0, 0, 0, 0, 3, 4, 2, 0}, powerBombPass},  // 21
	{[numTypes]uint8{0, 0, 4, 3, 0, 1, 1, 0}, powerDetonator}, // 22
	{[numTypes]uint8{0, 0, 2, 2, 2, 2, 1, 0}, powerBomb},      // 23
	{[numTypes]uint8{0, 0, 1, 1, 2, 4, 1, 0}, powerDetonator}, // 24
	{[numTypes]uint8{0, 2, 1, 1, 2, 2, 1, 0}, powerBombPass},  // 25
	{[numTypes]uint8{1, 1, 1, 1, 2, 2, 1, 0}, powerMystery},   // 26
	{[numTypes]uint8{1, 1, 0, 0, 1, 5, 1, 0}, powerFlame},     // 27
	{[numTypes]uint8{0, 1, 3, 3, 0, 1, 1, 0}, powerBomb},      // 28
	{[numTypes]uint8{0, 0, 0, 0, 5, 2, 2, 0}, powerDetonator}, // 29
	{[numTypes]uint8{0, 0, 3, 2, 2, 1, 1, 0}, powerFlamePass}, // 30
	{[numTypes]uint8{0, 2, 2, 2, 2, 2, 0, 0}, powerWallPass},  // 31
	{[numTypes]uint8{0, 1, 1, 3, 0, 4, 1, 0}, powerBomb},      // 32
	{[numTypes]uint8{0, 0, 2, 2, 1, 3, 2, 0}, powerDetonator}, // 33
	{[numTypes]uint8{0, 0, 2, 3, 0, 3, 2, 0}, powerMystery},   // 34
	{[numTypes]uint8{0, 0, 2, 1, 1, 3, 2, 0}, powerBombPass},  // 35
	{[numTypes]uint8{0, 0, 2, 2, 0, 3, 3, 0}, powerFlamePass}, // 36
	{[numTypes]uint8{0, 0, 2, 1, 1, 3, 3, 0}, powerDetonator}, // 37
	{[numTypes]uint8{0, 0, 2, 2, 0, 3, 3, 0}, powerFlame},     // 38
	{[numTypes]uint8{0, 0, 1, 1, 2, 2, 4, 0}, powerWallPass},  // 39
	{[numTypes]uint8{0, 0, 1, 2, 0, 3, 4, 0}, powerMystery},   // 40
	{[numTypes]uint8{0, 0, 1, 1, 1, 3, 4, 0}, powerDetonator}, // 41
	{[numTypes]uint8{0, 0, 0, 1, 1, 3, 5, 0}, powerWallPass},  // 42
	{[numTypes]uint8{0, 0, 0, 1, 1, 2, 6, 0}, powerBombPass},  // 43
	{[numTypes]uint8{0, 0, 0, 1, 1, 2, 6, 0}, powerDetonator}, // 44
	{[numTypes]uint8{0, 0, 0, 0, 2, 2, 6, 0}, powerMystery},   // 45
	{[numTypes]uint8{0, 0, 0, 0, 2, 2, 6, 0}, powerWallPass},  // 46
	{[numTypes]uint8{0, 0, 0, 0, 2, 2, 6, 0}, powerBombPass},  // 47
	{[numTypes]uint8{0, 0, 0, 0, 1, 2, 6, 1}, powerDetonator}, // 48
	{[numTypes]uint8{0, 0, 0, 0, 2, 1, 6, 1}, powerFlamePass}, // 49
	{[numTypes]uint8{0, 0, 0, 0, 2, 1, 5, 2}, powerMystery},   // 50
}

// numBricks returns the number of the normal bricks in a stage.
func numBricks(stage int) int { return 50 + 2*stage }

// worldOf returns the number of the world of a stage, from 1.
func worldOf(stage int) int { return (stage-1)/10 + 1 }

// secret is a hidden item with its own condition.
type secret uint8

const (
	secretTarget secret = iota
	secretMask
	secretFounder
	secretConsole
	secretSoda
	secretWrecker
	numSecrets
)

var (
	secretPoints = [numSecrets]int{10_000, 20_000, 10_000_000, 500_000, 30_000, 20_000_000}
	secretNames  = [numSecrets]string{"Target", "Mask", "Founder", "Console", "Soda", "Wrecker"}
)

// secretOf returns the secret item of a stage.
func secretOf(stage int) secret {
	n := stage % 8
	if n >= int(numSecrets) {
		n &= 1
	}
	return secret(n)
}
