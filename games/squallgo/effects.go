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
	"math/rand/v2"

	gp "github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/shaders"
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

// Effects of the events, and stormLook, which holds all parts of the weather.
// They have their own random numbers and never change the world.

const (
	maxParticles = 500
	flashFrames  = 2 // Longest flash.
	flashesASec  = 3
	sparkOrbit   = 14 // Frames that a caught spark flies around the ring.
	chainFrames  = 2 * skyFPS
)

// flasher enforces the limits of the flashes: at most 2 frames, and at most 3 in
// a second.
type flasher struct {
	now    int
	starts [flashesASec]int // Frames of the last flashes, plus 1.
	left   int
	color  shaders.RGB
	lit    bool // The frame before this one was lit.
}

// flash starts a flash and reports whether the limits allow it.
func (f *flasher) flash(color shaders.RGB, frames int) bool {
	oldest := 0
	for i, s := range f.starts {
		if s < f.starts[oldest] {
			oldest = i
		}
	}
	if f.left > 0 || f.lit || (f.starts[oldest] != 0 && f.now-(f.starts[oldest]-1) < skyFPS) {
		return false
	}
	f.starts[oldest] = f.now + 1
	f.left, f.color = min(max(frames, 1), flashFrames), color
	return true
}

// on reports whether the screen is lit in this frame.
func (f *flasher) on() bool { return f.left > 0 }

func (f *flasher) step() {
	f.now++
	f.lit = f.left > 0
	f.left = max(f.left-1, 0)
}

// flashShader makes the whole screen brighter during a flash.
type flashShader struct{ f *flasher }

// Render implements [gp.Shader].
func (s *flashShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	if !s.f.on() {
		return
	}
	c := ctx.Canvas()
	for x, y := range ctx.CameraFrame().Points() {
		at := c.ZPixel(x, y)
		if at.Z >= skyTopZ {
			continue
		}
		px := at.Px
		if px.Char != ' ' && px.Fg != skyDanger {
			px = px.WithFg(shaders.ToRGB(px.Fg).Mix(s.f.color, 0.6).Color())
		}
		if bg, ok := px.Bg(); ok {
			px = px.WithBg(shaders.ToRGB(bg).Mix(s.f.color, 0.55).Color())
		}
		c.DrawPixel(px, x, y, at.Z)
	}
}

// fxParticle is one moving character, in characters and characters per frame.
type fxParticle struct {
	x, y, vx, vy float32
	gravity      float32
	drag         float32 // Part of the speed that is lost in each frame.
	turn         float32 // Angle by which the speed turns in each frame.
	age, life    int
	chars        string // The character changes with the age.
	from, to     shaders.RGB
	sinks        bool // It makes a ring when it falls into the sea.
}

type fxFlare struct {
	x, y, radius float32
	color        shaders.RGB
	age, life    int
}

type fxOrbit struct {
	x, y float32 // Where it was caught.
	age  int
}

type fxPiece struct {
	x, y, vx, vy float32
	ch           rune
	color        shaders.RGB
	row          int // Row of the sea where it swims.
}

type fxChain struct {
	x, y, w, h float32
	age        int
}

type fxRings struct {
	x, y   float32
	rx, ry [3]float32 // In columns and rows, 0 without slots.
	age    int
	life   int
}

// skyFX has the particles and other effects of events.
type skyFX struct {
	flasher flasher

	parts  []fxParticle
	flares []fxFlare
	orbits []fxOrbit
	pieces []fxPiece
	chains []fxChain
	rings  *fxRings

	shakeLeft   int
	shakeAmount float32

	overload      bool
	mastX, mastY  float32
	arcs          skyInk
	arcDots       []boltDot
	rayX, rayY    float32
	rayAge, rayTo int

	view  fieldView
	frame int
	sea   *seaView
	rng   *rand.Rand
}

func newSkyFX(sea *seaView) *skyFX {
	return &skyFX{sea: sea, rng: rand.New(rand.NewPCG(rand.Uint64(), 5))}
}

func (fx *skyFX) random(a, b float32) float32 { return a + fx.rng.Float32()*(b-a) }

func (fx *skyFX) add(p fxParticle) {
	if len(fx.parts) < maxParticles {
		fx.parts = append(fx.parts, p)
	}
}

// spray adds n particles that fly away from a point. y speeds are halved,
// because a character is twice as high as it is wide.
func (fx *skyFX) spray(n int, x, y, lo, hi float32, p fxParticle) {
	for range n {
		a, v := fx.random(0, 6.2832), fx.random(lo, hi)
		q := p
		q.x, q.y = x+skyCos(a)*1.5, y+skySin(a)*0.75
		q.vx, q.vy = p.vx+skyCos(a)*v, p.vy+skySin(a)*v/2
		q.life = max(int(float32(p.life)*fx.random(0.65, 1.25)), 2)
		fx.add(q)
	}
}

func (fx *skyFX) flare(x, y, radius float32, color shaders.RGB, life int) {
	if len(fx.flares) < 48 {
		fx.flares = append(fx.flares, fxFlare{x, y, radius, color, 0, life})
	}
}

// burst turns a creature into what it is made of. (x, y) is its center in the scene.
func (fx *skyFX) burst(kind creatureKind, x, y float32) {
	switch kind {
	case drizzlet: // Drops.
		fx.spray(20, x, y, 0.25, 0.85, fxParticle{gravity: 0.045, vy: -0.15, drag: 0.04, life: 24,
			chars: "Oo.'", from: skyDrizzlet.Mix(skyWhite, 0.5), to: skyDrizzlet.Scale(0.55), sinks: true})
		fx.flare(x, y, 10, skyDrizzlet, 8)
	case gustling: // A gust that turns.
		for i := range 30 {
			a := float32(i%3)*2.094 + float32(i/3)*0.28
			v := 0.22 + float32(i/3)*0.045
			fx.add(fxParticle{x: x + skyCos(a), y: y + skySin(a)/2, vx: skyCos(a) * v, vy: skySin(a) * v / 2,
				turn: 0.17, drag: 0.02, life: 22 + i/3, chars: "@~-.", from: skyGustling.Mix(skyWhite, 0.3), to: skyGustling.Scale(0.45)})
		}
		fx.flare(x, y, 11, skyGustling, 9)
	case murk: // Fog.
		fx.spray(34, x, y, 0.05, 0.42, fxParticle{vy: -0.03, drag: 0.07, life: 36,
			chars: "▓▒▒░░", from: skyMurk, to: skyMurk.Scale(0.4)})
		fx.flare(x, y, 9, skyMurk, 8)
	case hailback: // Ice splinters.
		for _, ch := range []string{"/'.", "\\'.", "<*.", ">+.", "*+."} {
			fx.spray(5, x, y, 0.5, 1.3, fxParticle{gravity: 0.035, drag: 0.07, life: 20,
				chars: ch, from: skyWhite, to: skyHailback.Scale(0.6), sinks: true})
		}
		fx.flare(x, y, 12, skyHailback, 6)
	case stormcrown: // A crown that falls apart.
		for i := range 5 { // Its points.
			dx := float32(i-2) * 2
			fx.add(fxParticle{x: x + dx, y: y - 1.5, vx: dx * 0.055, vy: -0.3 - fx.random(0, 0.15) + 0.03*dx*dx/4,
				gravity: 0.03, life: 45, chars: "AA^>v<^>v'", from: skyCrown.Mix(skyWhite, 0.4), to: skyCrown.Scale(0.7), sinks: true})
		}
		for _, dx := range []float32{-4, -2, 0, 2, 4} { // The band.
			fx.add(fxParticle{x: x + dx, y: y, vx: dx * 0.05, vy: -0.08, gravity: 0.025, life: 34,
				chars: "==-.", from: skyCrown, to: skyCrown.Scale(0.5), sinks: true})
		}
		fx.spray(26, x, y, 0.2, 0.9, fxParticle{gravity: 0.012, drag: 0.08, life: 30,
			chars: "*+..", from: skySpark, to: skyCrown.Scale(0.5)})
		fx.flare(x, y, 18, skyCrown, 14)
	}
}

// explosion is a burst of fire colors, for bosses and the skiff.
func (fx *skyFX) explosion(x, y float32) {
	fx.spray(22, x, y, 0.2, 1.1, fxParticle{gravity: 0.015, drag: 0.09, life: 22,
		chars: "#*+:.", from: skySpark, to: skyThemes[3].accent.Mix(skyViolet, 0.4)})
	fx.spray(8, x, y, 0.05, 0.25, fxParticle{vy: -0.07, drag: 0.04, life: 30,
		chars: "▒░░", from: skyMurk.Scale(0.8), to: skyMurk.Scale(0.3)})
	fx.flare(x, y, 15, skySpark.Mix(skyThemes[3].accent, 0.5), 10)
}

// chain lets explosions run over a box for 2 seconds, when a boss is killed.
func (fx *skyFX) chain(x, y, w, h float32) {
	fx.chains = append(fx.chains, fxChain{x: x, y: y, w: w, h: h})
}

// sparkCaught lets a spark fly from (x, y) around the ring of the mast.
func (fx *skyFX) sparkCaught(x, y float32) {
	if len(fx.orbits) < 12 {
		fx.orbits = append(fx.orbits, fxOrbit{x: x, y: y})
	}
}

// mast sets where the ring of the mast is now, and whether the skiff has an
// overload. Call it in each frame.
func (fx *skyFX) mast(x, y float32, overload bool) { fx.mastX, fx.mastY, fx.overload = x, y, overload }

// wreck throws pieces of the skiff that swim on the sea until clearWreck.
func (fx *skyFX) wreck(x, y float32) {
	for i, ch := range []rune{'▄', '▀', '/', '\\', '_', '=', '▖', '|', '▗', 'o'} {
		col := skySkiff
		if i == 2 || i == 3 {
			col = skyFins
		}
		fx.pieces = append(fx.pieces, fxPiece{x: x + fx.random(-2, 2), y: y + fx.random(-1, 1),
			vx: fx.random(-0.55, 0.55), vy: fx.random(-0.7, -0.15), ch: ch, color: col, row: 1 + fx.rng.IntN(3)})
	}
	fx.spray(24, x, y, 0.3, 1.1, fxParticle{gravity: 0.04, drag: 0.05, life: 22,
		chars: "*+:.", from: skyWhite, to: skyBlue.Scale(0.6), sinks: true})
	fx.flare(x, y, 20, skySkiff, 12)
}

func (fx *skyFX) clearWreck() { fx.pieces = fx.pieces[:0] }

// rays lets light fall on (x, y) for some frames, when a stage is won.
func (fx *skyFX) rays(x, y float32, frames int) {
	fx.rayX, fx.rayY, fx.rayAge, fx.rayTo = x, y, 0, frames
}

// ringLines draws the rings of the storm as thin lines of light for a moment.
func (fx *skyFX) ringLines(x, y float32, rx, ry [3]float32) {
	fx.rings = &fxRings{x: x, y: y, rx: rx, ry: ry, life: 30}
}

// shake moves rows of the picture for some frames. amount is from 0 to 1.
func (fx *skyFX) shake(frames int, amount float32) {
	if fx.shakeLeft == 0 || amount >= fx.shakeAmount {
		fx.shakeLeft, fx.shakeAmount = max(frames, fx.shakeLeft), amount
	}
}

func (fx *skyFX) shaking() (bool, float32) {
	switch {
	case fx.shakeLeft > 0:
		return true, fx.shakeAmount
	case fx.overload:
		return true, 0.12
	}
	return false, 0
}

// clear removes all effects. The limits of the flashes stay.
func (fx *skyFX) clear() {
	fx.parts, fx.flares, fx.orbits, fx.pieces, fx.chains = fx.parts[:0], fx.flares[:0], fx.orbits[:0], fx.pieces[:0], fx.chains[:0]
	fx.rings, fx.shakeLeft, fx.overload, fx.rayTo, fx.arcDots = nil, 0, false, 0, fx.arcDots[:0]
}

func (fx *skyFX) update(v fieldView) {
	fx.view = v
	fx.frame++
	fx.flasher.step()
	fx.shakeLeft = max(fx.shakeLeft-1, 0)
	water := float32(v.water())
	n := 0
	for _, p := range fx.parts {
		p.age++
		if p.turn != 0 {
			c, s := skyCos(p.turn), skySin(p.turn)
			p.vx, p.vy = p.vx*c-p.vy*2*s, (p.vx*s+p.vy*2*c)/2
		}
		p.vy += p.gravity
		p.vx *= 1 - p.drag
		p.vy *= 1 - p.drag
		p.x += p.vx
		p.y += p.vy
		if p.sinks && p.vy > 0 && p.y >= water+1 {
			if fx.sea != nil && fx.rng.IntN(3) == 0 {
				fx.sea.ripple(p.x, fx.rng.IntN(3), 0.6)
			}
			continue
		}
		if p.age < p.life {
			fx.parts[n] = p
			n++
		}
	}
	fx.parts = fx.parts[:n]
	n = 0
	for _, f := range fx.flares {
		if f.age++; f.age < f.life {
			fx.flares[n] = f
			n++
		}
	}
	fx.flares = fx.flares[:n]
	n = 0
	for _, o := range fx.orbits {
		if o.age++; o.age < sparkOrbit {
			fx.orbits[n] = o
			n++
		} else {
			fx.flare(fx.mastX, fx.mastY, 7, skySpark, 6)
		}
	}
	fx.orbits = fx.orbits[:n]
	n = 0
	for _, c := range fx.chains {
		if c.age%5 == 0 {
			fx.explosion(c.x+fx.random(0, c.w), c.y+fx.random(0, c.h))
		}
		if c.age%15 == 0 {
			fx.shake(6, 0.5)
		}
		if c.age++; c.age < chainFrames {
			fx.chains[n] = c
			n++
		}
	}
	fx.chains = fx.chains[:n]
	for i := range fx.pieces {
		p := &fx.pieces[i]
		surface := water + float32(p.row)
		if p.y < surface || p.vy < 0 {
			p.vy += 0.05
			p.x += p.vx
			p.y += p.vy
			if p.y >= surface && p.vy > 0 {
				p.y, p.vy = surface, 0
				if fx.sea != nil {
					fx.sea.ripple(p.x, p.row, 0.8)
				}
			}
		} else {
			p.vx *= 0.95
			p.x += p.vx*0.5 + 0.03*skySin(float32(fx.frame)*0.05+float32(i))
		}
	}
	if fx.rings != nil {
		if fx.rings.age++; fx.rings.age >= fx.rings.life {
			fx.rings = nil
		}
	}
	if fx.rayTo > 0 {
		if fx.rayAge++; fx.rayAge >= fx.rayTo {
			fx.rayTo = 0
		}
	}
	if !fx.overload {
		fx.arcDots = fx.arcDots[:0]
	} else if fx.frame%renewFrames == 0 {
		fx.arcDots = fx.arcDots[:0]
		for range 2 {
			ex := fx.mastX + fx.random(-9, 9)
			ey := water + fx.random(1, 4)
			mx, my := (fx.mastX+ex)/2+fx.random(-2, 2), fx.mastY-fx.random(0, 2)
			fx.arcDots = skyJag(fx.arcDots, fx.rng, fx.mastX, fx.mastY*2, mx, my*2, 0.6, false)
			fx.arcDots = skyJag(fx.arcDots, fx.rng, mx, my*2, ex, ey*2, 0.6, true)
		}
	}
}

// draw draws everything in front of the things of the field.
func (fx *skyFX) draw(c *gp.Canvas) {
	if r := fx.rings; r != nil {
		fade := 1 - skySmooth(0.5, 1, float32(r.age)/float32(r.life))
		col := skyCrown.Mix(skySpark, 0.5).Scale(0.3 + 0.3*fade).Color()
		for i := range 3 {
			if r.rx[i] <= 0 {
				continue
			}
			n := int(r.rx[i] * 7)
			for j := range n {
				a := float32(j) / float32(n) * 6.2832
				x, y := r.x+skyCos(a)*r.rx[i], (r.y+skySin(a)*r.ry[i])*2
				d := skyFloor(y)
				ch := '\''
				if d&1 != 0 {
					ch = '.'
				}
				if skyHash(j, i) >= 1-fade {
					c.DrawPixel(gp.NewPixel(ch, col), skyFloor(x), d>>1, zBolt)
				}
			}
		}
	}
	if len(fx.arcDots) > 0 {
		fx.arcs.reset(c.Width())
		for _, d := range fx.arcDots {
			fx.arcs.dot(d)
		}
		fx.arcs.draw(c, skySpark.Color(), skyBlue.Color(), zBolt, nil)
	}
	for i := range fx.parts {
		p := &fx.parts[i]
		runes := []rune(p.chars)
		t := float32(p.age) / float32(p.life)
		ch := runes[min(int(t*float32(len(runes))), len(runes)-1)]
		c.DrawPixel(gp.NewPixel(ch, p.from.Mix(p.to, t).Color()), skyFloor(p.x), skyFloor(p.y), zEffects)
	}
	for _, o := range fx.orbits {
		// First it flies to the ring, then around it.
		t := float32(o.age) / sparkOrbit
		near := min(t*2.5, 1)
		a := t * 14
		cx, cy := fx.mastX+skyCos(a)*3*near, fx.mastY+skySin(a)*1.2*near
		x, y := o.x+(cx-o.x)*near, o.y+(cy-o.y)*near
		c.DrawPixel(gp.NewPixel('*', skySpark.Color()), skyFloor(x), skyFloor(y), zEffects)
		if near >= 1 {
			b := a - 0.5
			c.DrawPixel(gp.NewPixel('.', skyBlue.Color()), skyFloor(fx.mastX+skyCos(b)*3), skyFloor(fx.mastY+skySin(b)*1.2), zEffects)
		}
	}
	for i, p := range fx.pieces {
		y := p.y
		if p.vy == 0 && (fx.frame/12+i)%3 == 0 {
			y += 0.6 // Bobbing.
		}
		c.DrawPixel(gp.NewPixel(p.ch, p.color.Color()), skyFloor(p.x), skyFloor(y), zEffects)
	}
}

// lights appends the light of the effects.
func (fx *skyFX) lights(l []skyLight) []skyLight {
	for _, f := range fx.flares {
		l = append(l, skyLight{f.x, f.y, f.radius, f.color, 0.5 * (1 - float32(f.age)/float32(f.life))})
	}
	if fx.overload {
		l = append(l, skyLight{fx.mastX, fx.mastY + 1, 12, skyBlue, 0.25 + 0.1*skyHash(fx.frame/skyStep, 9)})
	}
	if r := fx.rings; r != nil {
		l = append(l, skyLight{r.x, r.y, 30, skyCrown, 0.15 * (1 - float32(r.age)/float32(r.life))})
	}
	return l
}

// rayShader draws shafts of light that fall on the skiff.
type rayShader struct{ look *stormLook }

// Render implements [gp.Shader].
func (s *rayShader) Render(ctx gp.SceneObjectContext, _ gp.Rect, _ bool) {
	fx := s.look.fx
	if fx.rayTo == 0 || s.look.plain {
		return
	}
	c, frame := ctx.Canvas(), ctx.CameraFrame()
	age := fx.rayAge / skyStep * skyStep
	fade := skySmooth(0, 30, float32(age)) * (1 - skySmooth(float32(fx.rayTo-20), float32(fx.rayTo), float32(age)))
	warm := skySpark.Mix(skyThemes[0].accent, 0.35)
	bottom := min(skyFloor(fx.rayY)+2, s.look.view.h-1)
	for y := 0; y <= bottom; y++ {
		up := (fx.rayY - float32(y)) * 0.35 // The shafts come from the upper left.
		wide := 5 + max(up, 0)*0.9
		mid := fx.rayX - up
		for x := max(skyFloor(mid-wide), 0); x <= min(skyFloor(mid+wide), s.look.view.w-1); x++ {
			if !frame.Contains(x, y) {
				continue
			}
			at := c.ZPixel(x, y)
			if at.Z >= skyTopZ {
				continue
			}
			u := (float32(x) + 0.5 - mid) / wide // -1 to 1 across the light.
			a := (1 - u*u) * (0.55 + 0.45*skySin(u*11+1)) * fade * 0.2
			if a <= 0.005 {
				continue
			}
			px := at.Px
			if px.Char != ' ' && px.Fg != skyDanger {
				px = px.WithFg(shaders.ToRGB(px.Fg).Add(warm.Scale(a * 0.6)).Color())
			}
			if bg, ok := px.Bg(); ok {
				px = px.WithBg(shaders.ToRGB(bg).Add(warm.Scale(a)).Color())
			}
			c.DrawPixel(px, x, y, at.Z)
		}
	}
}

// stormLook has all parts of the weather of a scene. In each frame the scene
// calls update, then drawBack before it draws the things of the field, and
// drawFront after it. shaders returns the shaders in their order.
type stormLook struct {
	view   fieldView
	frame  int
	plain  bool // 8-bit colors: a plain sky, and light changes only characters.
	sky    *skyView
	sea    *seaView
	rain   *rainView
	bolt   *boltView
	fx     *skyFX
	warp   *warpShader
	script *boltScript // Large letters, or nil.

	extra  []skyLight // Lights of the scene for this frame.
	lbuf   []skyLight
	paused bool // Everything stands still.
}

func newStormLook(region int) *stormLook {
	sea := &seaView{}
	k := &stormLook{sky: newSkyView(region), sea: sea, rain: newRainView(), bolt: newBoltView(), fx: newSkyFX(sea)}
	k.warp = &warpShader{look: k}
	k.setPlain(gp.Uses8BitColors())
	return k
}

// setPlain switches to the look for 8-bit colors.
func (k *stormLook) setPlain(on bool) {
	k.plain, k.sky.plain, k.sky.dirty = on, on, true
}

// update moves the weather by one frame in a scene of w x h characters.
func (k *stormLook) update(w, h int) {
	v := newFieldView(w, h)
	resized := v != k.view
	k.view = v
	k.extra = k.extra[:0]
	if k.paused && !resized {
		k.fx.flasher.step() // A flash must not stay.
		return
	}
	k.frame++
	k.sky.update(v)
	k.sea.update(v)
	k.rain.update(v, func(x float32) { k.sea.ripple(x, k.rain.rng.IntN(seaRows), 0.25) })
	k.bolt.update()
	k.fx.update(v)
	k.warp.update()
	if k.script != nil {
		k.script.update()
	}
}

// seaFrame is the frame of the waves of the mirror.
func (k *stormLook) seaFrame() int { return k.sea.frame }

// light adds a light of the scene for this frame, for example around the skiff.
func (k *stormLook) light(l skyLight) { k.extra = append(k.extra, l) }

func (k *stormLook) gatherLights() []skyLight {
	l := append(k.lbuf[:0], k.extra...)
	l = k.bolt.lights(l)
	l = k.fx.lights(l)
	if k.script != nil {
		l = k.script.lights(l)
	}
	k.lbuf = l
	return l
}

// strike shows the bolt along its points and bends the air at its targets.
func (k *stormLook) strike(points []skyPoint) {
	if k.bolt.strike(points) && len(points) > 1 {
		n := len(points)
		p := points[n-1]
		k.warp.bend(p.x, p.y, 10, 14)
	}
}

// gusts sets the places of the Gustlings that push now. They bend the rain and the air.
func (k *stormLook) gusts(points []skyPoint) {
	k.rain.bend(points)
	k.warp.gusts = append(k.warp.gusts[:0], points...)
}

// drawBack draws the sky, the sea and the rain.
func (k *stormLook) drawBack(c *gp.Canvas) {
	k.sky.draw(c)
	k.sea.draw(c, k.sky)
	k.rain.draw(c, k.sky)
}

// drawFront draws the letters of lightning, the bolt and the effects.
func (k *stormLook) drawFront(c *gp.Canvas) {
	if k.script != nil {
		k.script.draw(c)
	}
	k.bolt.draw(c)
	k.fx.draw(c)
}

// shaders returns the light, the rays, the mirror, the bending air and the flash.
func (k *stormLook) shaders() []gp.Shader {
	return []gp.Shader{&lightShader{look: k}, &rayShader{k}, &mirrorShader{look: k}, k.warp, &steadyShader{}, &flashShader{&k.fx.flasher}}
}
