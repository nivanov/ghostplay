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

// player is the brother that is played.
type player struct {
	body
	dir      int  // -1 or 1: where the player looks.
	ducking  bool // The box is low (big forms only).
	onGround bool
	skidding bool
	jump     int // Index in jumpClasses of the last jump or fall.
	airMax   int // Highest speed to the side in the air.
	runKeep  int // Ticks for which the run speed stays.
	early    int // Ticks for which a press of jump still counts.
	late     int // Ticks for which a jump in the air still counts.
	prevJump bool
	prevRun  bool
	safe     int // Ticks in which enemies can't hurt.
	comet    int // Ticks of the comet.
	series   int // Step of the series of stomps.
	lift     int // Index+1 of the lift that the player stands on.

	spring     int   // Ticks on a spring, from 1 (springs.go).
	springAt   point // Its cell.
	springHigh bool  // Jump was pressed in time.
}

// newPlayer returns a player that stands on the lower edge of a cell.
func newPlayer(at point, f form) player {
	p := player{dir: 1, onGround: true, airMax: walkSpeed}
	p.w, p.h = playerWidth, smallHeight
	if f != formSmall {
		p.h = bigHeight
	}
	p.x, p.y = at.col*tileSize+(tileSize-p.w)/2, (at.row+1)*tileSize
	return p
}

// standHeight is the height of the player when not ducking.
func (w *world) standHeight() int {
	if w.ps.form == formSmall {
		return smallHeight
	}
	return bigHeight
}

// canStand reports whether there is room to stand up.
func (w *world) canStand() bool {
	return !w.here().solidIn(w.p.x, w.p.y, w.p.w, w.standHeight())
}

// setDucking changes the box.
func (w *world) setDucking(duck bool) {
	w.p.ducking = duck
	if duck {
		w.p.h = duckHeight
	} else {
		w.p.h = w.standHeight()
	}
}

// updatePlayer moves the player by one tick.
func (w *world) updatePlayer(in action) {
	p := &w.p
	jumpPressed := in.jump && !p.prevJump
	runPressed := in.run && !p.prevRun
	p.prevJump, p.prevRun = in.jump, in.run
	if p.safe > 0 {
		p.safe--
	}
	if p.comet > 0 {
		p.comet--
		if p.comet == 0 {
			w.emit(evCometEnd, p.midX(), p.y, 0, 0)
		}
	}
	if jumpPressed {
		p.early = jumpEarly + 1
	}
	if w.updateFlue(in) || w.updateVine(in) {
		return
	}
	wet := w.swimming()
	switch {
	case w.updateSpring(jumpPressed):
	case wet:
		w.swim(in, jumpPressed)
	default:
		w.walkAndJump(in)
	}
	w.checkSpring()
	if w.swimming() != wet {
		w.crossSurface(in, !wet)
	}
	if runPressed && w.ps.form == formTinder && w.status == statusPlay {
		w.throwSpark()
	}
	if p.early > 0 {
		p.early--
	}
	if p.y-p.h >= rows*tileSize && !w.fellOut() {
		w.die(deathPit)
	}
}

// walkAndJump is the movement on land and in the air.
func (w *world) walkAndJump(in action) {
	p := &w.p
	if p.onGround {
		w.duckOrStand(in)
		w.steerOnGround(in)
	} else {
		w.steerInAir(in)
	}
	if p.early > 0 && (p.onGround || p.late > 0) {
		w.startJump()
	}
	w.movePlayerX()
	if p.onGround && !w.supported() {
		w.leaveGround()
	}
	if p.onGround {
		return
	}
	if p.late > 0 {
		p.late--
	}
	w.movePlayerY()
	if p.onGround {
		return
	}
	class := jumpClasses[p.jump]
	gravity := class.fall
	if p.vy < 0 && in.jump {
		gravity = class.held
	}
	p.vy += gravity
	if p.vy > maxFall {
		p.vy = fallReset
	}
}

// duckOrStand handles the Down key on the ground, and the push below a low
// ceiling.
func (w *world) duckOrStand(in action) {
	p := &w.p
	switch {
	case in.duck && w.ps.form != formSmall:
		if !p.ducking {
			w.emit(evDuck, p.midX(), p.y, 0, 0)
		}
		w.setDucking(true)
	case p.ducking && w.canStand():
		w.setDucking(false)
	case p.ducking:
		nx := p.x + p.dir*duckPush
		if !w.here().solidIn(nx, p.y, p.w, p.h) && nx >= w.scroll {
			p.x = nx
		} else {
			p.dir = -p.dir // A dead end: out to the other side.
		}
	}
}

// steerOnGround changes the speed on the ground.
func (w *world) steerOnGround(in action) {
	p := &w.p
	if in.run {
		p.runKeep = runKeepTicks + 1 // It counts down from the next tick on.
	} else if p.runKeep > 0 {
		p.runKeep--
	}
	dir := in.dir
	if p.ducking {
		dir = 0
	}
	div := 1
	if w.onIce() {
		div = iceDivisor
	}
	speed, way := abs(p.vx), sign(p.vx)
	skidding := false
	switch {
	case dir == 0:
		speed = max(speed-friction/div, 0)
	case way != 0 && way != dir:
		if speed < turnSpeed {
			speed, p.dir = 0, dir
		} else {
			skidding = true
			speed = max(speed-skidDecel/div, 0)
		}
	default:
		p.dir, way = dir, dir
		highest := walkSpeed
		if in.run || p.runKeep > 0 {
			highest = runSpeed
		}
		switch {
		case speed > highest:
			speed = max(speed-friction/div, highest)
		case speed < walkSpeed:
			speed = min(speed+walkAccel/div, highest)
		default:
			speed = min(speed+runAccel/div, highest)
		}
	}
	if skidding && !p.skidding {
		w.emit(evSkid, p.midX(), p.y, way, 0)
	}
	p.skidding = skidding
	p.vx = way * speed
}

// steerInAir changes the speed in the air. Without a key it stays.
func (w *world) steerInAir(in action) {
	p := &w.p
	if in.dir == 0 {
		return
	}
	speed := p.vx * in.dir // Negative when steering against the movement.
	accel := walkAccel
	if abs(speed) >= walkSpeed {
		accel = runAccel
	}
	if speed < p.airMax {
		speed = min(speed+accel, p.airMax)
	}
	p.vx = speed * in.dir
}

// startJump begins a jump. The speed to the side chooses its values.
func (w *world) startJump() {
	p := &w.p
	w.takeOff()
	p.vy = -jumpClasses[p.jump].speed
	p.early, p.late = 0, 0
	kind := evJumpSmall
	if w.ps.form != formSmall {
		kind = evJumpBig
	}
	w.emit(kind, p.midX(), p.y, 0, 0)
}

// takeOff sets what depends on the speed at the start of a jump or a fall.
func (w *world) takeOff() {
	p := &w.p
	speed := abs(p.vx)
	switch {
	case speed < jumpSlowBelow:
		p.jump = 0
	case speed < jumpFastFrom:
		p.jump = 1
	default:
		p.jump = 2
	}
	p.airMax = walkSpeed
	if speed > walkSpeed {
		p.airMax = runSpeed
	}
	p.onGround, p.skidding, p.lift = false, false, 0
}

// leaveGround is a walk off an edge.
func (w *world) leaveGround() {
	w.takeOff()
	w.p.vy, w.p.late = 0, jumpLate+1
}

// supported reports whether the player stands on a tile or a lift.
func (w *world) supported() bool {
	return w.here().supported(&w.p.body) || w.onLift()
}

// onIce reports whether the player stands on ice.
func (w *world) onIce() bool {
	p, a := &w.p, w.here()
	return a.tileAt(p.midX()>>16, p.y>>16) == tileIce
}

// movePlayerX moves the player to the side. The left edge of the view and walls
// stop them, and a run goes onto a ledge that is barely higher than the feet.
func (w *world) movePlayerX() {
	p, a := &w.p, w.here()
	defer w.stopAtViewEdge()
	if p.vy >= 0 && abs(p.vx) > walkSpeed {
		top := (p.y - 1) >> 16 << 16
		if depth := p.y - top; depth > 0 && depth <= stepUp && a.solidIn(p.x+p.vx, p.y, p.w, p.h) &&
			!a.solidIn(p.x+p.vx, top, p.w, p.h) {
			p.x, p.y, p.vy = p.x+p.vx, top, 0
			w.land(0)
			return
		}
	}
	if _, hit := a.moveX(&p.body); hit {
		p.vx = 0
	}
}

// stopAtViewEdge keeps the player right of the left edge of the view.
func (w *world) stopAtViewEdge() {
	if p := &w.p; p.x < w.scroll {
		p.x, p.vx = w.scroll, 0
	}
}

// movePlayerY moves the player up or down: corners, blocks, lifts, landing.
func (w *world) movePlayerY() {
	p, a := &w.p, w.here()
	if p.vy < 0 {
		w.rise()
		return
	}
	speed := p.vy
	if w.landOnLift() {
		w.land(speed)
		return
	}
	if landed, _ := a.moveY(&p.body); landed {
		w.land(speed)
	}
}

// land puts the player on the ground.
func (w *world) land(speed int) {
	p := &w.p
	p.onGround, p.late, p.series = true, 0, 0
	w.emit(evLand, p.midX(), p.y, 0, speed/unit)
}

// rise moves the player up. A head against the corner of a block moves them
// aside, else the block is hit.
func (w *world) rise() {
	p, a := &w.p, w.here()
	ny := p.y + p.vy
	head, row := p.y-p.h, (ny-p.h)>>16
	// A hidden block counts only for a head that comes from below it.
	blocks := func(col int) bool {
		t := a.tileAt(col, row)
		return t.solid() || t.hidden() && head >= (row+1)<<16
	}
	left, right := p.x>>16, (p.x+p.w-1)>>16
	hitLeft, hitRight := blocks(left), blocks(right)
	if !hitLeft && !hitRight {
		p.y = ny
		return
	}
	if left != right && hitLeft != hitRight {
		var nx int
		if hitLeft {
			nx = right << 16
		} else {
			nx = right<<16 - p.w
		}
		if abs(nx-p.x) <= cornerReach && nx >= w.scroll && !a.solidIn(nx, p.y, p.w, p.h) {
			p.x, p.y = nx, ny
			return
		}
	}
	col := p.midX() >> 16
	if !blocks(col) {
		col = left
		if !hitLeft {
			col = right
		}
	}
	p.y, p.vy = (row+1)<<16+p.h, 0
	w.hitBlock(col, row, w.ps.form != formSmall)
}

// hurt is a hit by an enemy: a big player gets small, a small one loses a life.
func (w *world) hurt() {
	p := &w.p
	if p.safe > 0 || p.comet > 0 || (w.status != statusPlay && w.status != statusVine) {
		return
	}
	if w.ps.form == formSmall {
		w.die(deathHit)
		return
	}
	w.ps.form = formSmall
	w.setDucking(false)
	p.safe, w.freeze = safeTicks, hitFreeze
	w.emit(evHit, p.midX(), p.y, 0, 0)
}

// grow changes to a bigger form. Below a low ceiling the player ducks until
// they can stand.
func (w *world) grow(f form) {
	small := w.ps.form == formSmall
	w.ps.form = f
	if small {
		w.p.h = bigHeight
		if !w.canStand() {
			w.setDucking(true)
		}
		w.freeze = growFreeze
	}
}
