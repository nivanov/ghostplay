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

// leg is a part of the way through the game: a stage, or what comes after it.
type leg uint8

const (
	legStage leg = iota
	legBoss
	legBonus
	legEnding
)

const maxScore = 999_999_999

// round is a game from the first stage to the ending, or until the lives are over.
type round struct {
	rules      *rules
	stage      int
	leg        leg
	lives      int
	score      int
	powers     powers
	bossHealth int // What is left from the tries before, or 0 for a new boss.
}

func newRound(r *rules, stage int, p powers) round {
	return round{rules: r, stage: stage, lives: r.lives, powers: p}
}

// newWorld returns the world for the next try.
func (r *round) newWorld(seed uint64) *world {
	switch r.leg {
	case legBoss:
		return newBossWorld(r.rules, r.stage, r.powers, seed, r.bossHealth)
	case legBonus:
		return newBonusWorld(r.rules, r.stage, r.powers, seed)
	default:
		return newWorld(r.rules, r.stage, r.powers, seed)
	}
}

func (r *round) add(points int) { r.score = min(r.score+points, maxScore) }

// win goes on after a world that the player has won.
func (r *round) win(w *world) {
	r.powers = w.powers
	r.bossHealth = 0
	if r.leg != legBonus {
		r.lives = min(r.lives+1, maxLives)
	}
	hasBoss := !r.rules.isClassic && r.stage%10 == 0
	hasBonus := r.stage%5 == 0 && r.stage < numStages
	switch {
	case r.leg == legStage && hasBoss:
		r.leg = legBoss
	case r.leg != legBonus && hasBonus:
		r.leg = legBonus
	case r.stage == numStages:
		r.leg = legEnding
	default:
		r.leg, r.stage = legStage, r.stage+1
	}
}

// skip goes on after a world that the player hasn't finished. There is no new life. The power-ups of a skipped
// stage count as taken, because the later stages need them.
func (r *round) skip(w *world) {
	isStage, stage, lives, p := r.leg == legStage, r.stage, r.lives, r.powers
	r.win(w)
	r.lives = lives
	if isStage {
		p.addStage(r.rules, stage) // To those from the start of the stage, so that none counts twice.
		p.Mystery = w.powers.Mystery
		r.powers = p
	}
}

// lose takes a life after a death.
func (r *round) lose(w *world) {
	r.powers = w.powers.afterDeath(r.rules)
	if w.kind == kindBoss {
		r.bossHealth = max(w.extras.boss.health, 1) // They can die together.
	}
	r.lives--
}

func (r *round) isOver() bool { return r.lives <= 0 }

// restart gives the player new lives after the end of the game. They start the same stage again.
func (r *round) restart() { r.lives, r.score, r.bossHealth = r.rules.lives, 0, 0 }

// powersAt returns the power-ups of a player who took all of them before a stage.
func powersAt(r *rules, stage int) powers {
	p := startPowers()
	for s := 1; s < stage; s++ {
		p.addStage(r, s)
	}
	return p
}

// addStage gives the player all power-ups of a stage that stay.
func (p *powers) addStage(r *rules, stage int) {
	if up := stages[stage-1].power; up != powerMystery {
		p.add(up)
	}
	if !r.isClassic {
		p.Kick = p.Kick || stage >= kickStage
		p.Throw = p.Throw || stage >= throwStage
	}
}
