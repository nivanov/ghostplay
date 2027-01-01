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
	"math"
	"slices"
	"strings"
	"unicode"

	gp "github.com/nivanov/ghostplay"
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

// wallHit is what a particle does when it gets to a wall.
type wallHit uint8

const (
	hitNothing wallHit = iota // It flies through.
	hitEnd                    // It disappears.
	hitBounce
)

// particle is one moving character. The position is the one in the area of its [effects], and the
// speeds are in characters per frame. Characters and colors change with the age, from the first to the
// last one.
type particle struct {
	x, y    float32
	vx, vy  float32
	gravity float32 // Is added to vy on each frame.
	drag    float32 // Part of the speed that is lost on each frame.
	sway    float32 // How far it swings to the sides.
	life    int     // In frames.
	chars   string  // '■', '▪' and '·' are a large, a small and a tiny dot, see [dotChar]. Others stay as they are.
	colors  []gp.Color
	z       int
	hit     wallHit
	onEnd   func(x, y float32) // Called at the end of its life or when it hits a wall. Can be nil.

	runes []rune // chars.
	fx    *effects
	round int // Round of fx in which it was made.
	age   int
	phase float32 // Of the swinging.
}

// Update implements [gp.Particle].
func (p *particle) Update(gp.SceneObjectContext) {
	p.age++
	p.vy += p.gravity
	p.vx *= 1 - p.drag
	p.vy *= 1 - p.drag
	x := p.x + p.vx + p.sway*sin(float32(p.age)*0.25+p.phase)
	y := p.y + p.vy
	switch {
	case p.hit == hitEnd && p.fx.isWall(x, y):
		p.age = p.life
	case p.hit == hitBounce:
		if p.fx.isWall(x, p.y) {
			x, p.vx = p.x, p.vx*-0.5
		}
		if p.fx.isWall(x, y) {
			y, p.vy, p.vx = p.y, p.vy*-0.4, p.vx*0.6
		}
		p.x, p.y = x, y
	default:
		p.x, p.y = x, y
	}
	if p.age == p.life && p.onEnd != nil && p.round == p.fx.round {
		p.onEnd(p.x, p.y)
	}
}

// X implements [gp.Particle].
func (p *particle) X() int { return p.fx.area.X + floor(p.x) }

// Y implements [gp.Particle].
func (p *particle) Y() int { return p.fx.area.Y + floor(p.y) }

// Z implements [gp.Particle].
func (p *particle) Z() int { return p.z }

// Pixel implements [gp.Particle].
func (p *particle) Pixel() gp.Pixel {
	age := min(max(p.age-1, 0), p.life-1)
	if p.age >= p.life || !p.fx.area.Contains(p.X(), p.Y()) {
		return gp.XRayPixel
	}
	ch := p.runes[age*len(p.runes)/p.life]
	dot := dotChar(ch, p.x, p.y)
	isBehind := dot != ch || ch == '·' || ch <= unicode.MaxASCII // Lines and blocks are in front.
	if isBehind && p.fx.hides != nil && p.fx.hides(floor(p.x), floor(p.y)) {
		return gp.XRayPixel
	}
	return gp.NewPixel(dot, gradient(p.colors, float32(age)/float32(p.life)))
}

// dotChar returns the character for a dot at a position. Large and small dots are in one of the halves or
// quarters of the character, so that they move in smaller steps than characters. Other characters stay.
func dotChar(ch rune, x, y float32) rune {
	isRight, isLower := x-float32(floor(x)) >= 0.5, y-float32(floor(y)) >= 0.5
	switch {
	case ch == '■' && isLower:
		return '▄'
	case ch == '■':
		return '▀'
	case ch != '▪':
		return ch
	case isRight && isLower:
		return '▗'
	case isRight:
		return '▝'
	case isLower:
		return '▖'
	default:
		return '▘'
	}
}

// IsAlive implements [gp.Particle].
func (p *particle) IsAlive() bool { return p.age < p.life && p.round == p.fx.round }

// flash is a light that goes out by itself.
type flash struct {
	x, y, radius float32
	light        rgb
	age, life    int
}

// wave is a ring that grows around a point. If it has a push, it bends what is behind it.
type wave struct {
	x, y, radius float32 // The radius is the one at the end, in columns.
	light        rgb
	push         float32 // In columns.
	age, life    int
}

// label is a short text that goes up and fades out.
type label struct {
	text string // Only ASCII.
	x, y int    // Where it starts.
	age  int
}

const labelTime = gp.FPS // Frames for which a label is visible.

// effects has the particles, lights, waves and labels of a scene. It is the emitter of the scene's particle
// sprite. Effects only depend on the world and never change it.
type effects struct {
	gp.BaseParticleEmitter
	area    gp.Rect             // Where the particles are visible. (0, 0) of a particle is its corner.
	wall    func(x, y int) bool // Whether there is a wall in the area. Can be nil.
	hides   func(x, y int) bool // Whether dots and ASCII particles are behind something in the area. Can be nil.
	tick    int                 // Frames since the start.
	round   int                 // Changes when all effects are deleted.
	queue   []gp.Particle       // For the next frame.
	flashes []flash
	waves   []wave
	labels  []label // [fieldShader] draws them.
	shake   int     // Frames for which the picture still shakes.
}

func newEffects() *effects {
	fx := &effects{BaseParticleEmitter: gp.NewBaseParticleEmitter("")}
	fx.Resume()
	return fx
}

// newSprite returns the sprite that shows the particles.
func (fx *effects) newSprite() *gp.ParticleSprite {
	return gp.NewParticleSprite([]gp.ParticleEmitter{fx}, gp.ParticleSpriteOptions{ID: "particles"})
}

// Emit implements [gp.ParticleEmitter].
func (fx *effects) Emit(gp.BaseContext) []gp.Particle {
	ps := fx.queue
	fx.queue = nil
	return ps
}

// clear deletes all effects.
func (fx *effects) clear() {
	fx.round++
	fx.queue, fx.flashes, fx.waves, fx.labels, fx.shake = nil, nil, nil, nil, 0
}

// update has to be called on each frame.
func (fx *effects) update() {
	fx.tick++
	fx.shake = max(fx.shake-1, 0)
	for i := range fx.flashes {
		fx.flashes[i].age++
	}
	fx.flashes = slices.DeleteFunc(fx.flashes, func(f flash) bool { return f.age >= f.life })
	for i := range fx.waves {
		fx.waves[i].age++
	}
	fx.waves = slices.DeleteFunc(fx.waves, func(w wave) bool { return w.age >= w.life })
	for i := range fx.labels {
		fx.labels[i].age++
	}
	fx.labels = slices.DeleteFunc(fx.labels, func(l label) bool { return l.age >= labelTime })
}

func (fx *effects) isWall(x, y float32) bool { return fx.wall != nil && fx.wall(floor(x), floor(y)) }

// add adds a particle.
func (fx *effects) add(p particle) {
	p.fx, p.round, p.runes = fx, fx.round, []rune(p.chars)
	p.phase = random(0, 2*math.Pi)
	fx.queue = append(fx.queue, &p)
}

// burst adds n particles like p that fly from its position in all directions, with up to the given speed
// in rows per frame. They live for different times, up to that of p. The speed of p is added. Every second one
// has squares instead of ASCII characters, so that a burst is always a mix of both.
func (fx *effects) burst(n int, speed float32, p particle) {
	life := float32(p.life)
	vx, vy := p.vx, p.vy
	mixed := [2]string{p.chars, squares(p.chars)}
	for i := range n {
		p.chars = mixed[i%2]
		angle, v := random(0, 2*math.Pi), speed*random(0.25, 1)
		p.vx, p.vy = vx+2*v*cos(angle), vy+v*sin(angle)
		p.life = max(int(life*random(0.5, 1)), 2)
		fx.add(p)
	}
}

// squares returns chars with dots in place of the ASCII characters.
func squares(chars string) string {
	return strings.Map(func(ch rune) rune {
		switch {
		case ch > unicode.MaxASCII:
			return ch
		case strings.ContainsRune(".,'", ch):
			return '·'
		default:
			return '▪'
		}
	}, chars)
}

// gather adds n particles like p that fly to its position from the given distance in rows.
func (fx *effects) gather(n int, dist float32, p particle) {
	x, y, life := p.x, p.y, float32(p.life)
	for range n {
		angle, d := random(0, 2*math.Pi), dist*random(0.5, 1)
		p.x, p.y = x+2*d*cos(angle), y+d*sin(angle)
		p.vx, p.vy = (x-p.x)/life, (y-p.y)/life
		fx.add(p)
	}
}

// breakArt lets the parts of a shape fly apart.
func (fx *effects) breakArt(a art, x, y int, colors []gp.Color, speed float32) {
	for dy, row := range a.glyphs {
		for dx, ch := range []rune(row) {
			if ch == ' ' {
				continue
			}
			for range 3 {
				fx.add(particle{
					x: float32(x+dx) + 0.5, y: float32(y+dy) + 0.5,
					vx: speed * random(-2, 2), vy: speed * random(-1.6, 0.3), gravity: 0.035,
					life: int(random(20, 40)), chars: "■■▪", colors: colors, z: fxZ, hit: hitBounce,
				})
			}
		}
	}
}

func (fx *effects) flash(x, y, radius float32, light rgb, life int) {
	fx.flashes = append(fx.flashes, flash{x: x, y: y, radius: radius, light: light, life: life})
}

func (fx *effects) wave(x, y, radius float32, light rgb, push float32, life int) {
	fx.waves = append(fx.waves, wave{x: x, y: y, radius: radius, light: light, push: push, life: life})
}

func (fx *effects) label(text string, x, y int) {
	fx.labels = append(fx.labels, label{text: text, x: x, y: y})
}

// addFlashes adds the light of the flashes to m, which has the size of the area.
func (fx *effects) addFlashes(m *lightMap) {
	for _, f := range fx.flashes {
		m.add(f.x, f.y, f.radius, f.light.scale(1-float32(f.age)/float32(f.life)))
	}
}

// ember adds a spark that goes up from lava and is gone after 1 to 2 seconds.
func (fx *effects) ember(x, y float32) {
	fx.add(particle{
		x: x, y: y, vx: random(-0.03, 0.03), vy: random(-0.22, -0.08), sway: random(0, 0.12),
		life: int(random(30, 60)), chars: "▪▪*+*''.", colors: emberColors, z: emberZ, hit: hitEnd,
	})
}

// lavaBubble adds a bubble on the lava that grows and bursts.
func (fx *effects) lavaBubble(x, y float32) {
	fx.add(particle{
		x: x, y: y, life: 15, chars: "·▪oo■", colors: emberColors[:2], z: emberZ,
		onEnd: func(x, y float32) {
			fx.flash(x, y, 10, lavaLight.scale(0.6), 8)
			fx.burst(6, 0.2, particle{
				x: x, y: y - 0.5, vy: -0.3, gravity: 0.03, life: 24, chars: "▪*+'.", colors: emberColors, z: emberZ, hit: hitEnd,
			})
		},
	})
}

// sparkle adds a star that twinkles once.
func (fx *effects) sparkle(x, y float32, colors []gp.Color, z int) {
	fx.add(particle{x: x, y: y, vy: -0.04, life: 14, chars: "·+*+·", colors: colors, z: z})
}

// firework adds a rocket that explodes after some time.
func (fx *effects) firework(x, y float32) {
	hue := random(0, 1)
	c := gp.ColorFromHSB(hue, 0.8, 1)
	colors := []gp.Color{playerPx.Fg, c, c, c.Darker(0.8)}
	fx.add(particle{
		x: x, y: y, vx: random(-0.15, 0.15), vy: random(-1.1, -0.8), drag: 0.02, life: int(random(16, 26)),
		chars: "│", colors: []gp.Color{yamPx.Fg, lostColor}, z: emberZ,
		onEnd: func(x, y float32) {
			fx.flash(x, y, 36, toRGB(c).scale(0.9), 14)
			fx.burst(46, 0.55, particle{
				x: x, y: y, gravity: 0.008, drag: 0.05, life: 44, chars: "■▪**+··", colors: colors, z: emberZ,
			})
		},
	})
}

func random(a, b float32) float32 { return gp.RandFloat(a, b) }

// chance returns true with the given probability.
func chance(p float32) bool { return random(0, 1) < p }

func sin(x float32) float32  { return float32(math.Sin(float64(x))) }
func cos(x float32) float32  { return float32(math.Cos(float64(x))) }
func sqrt(x float32) float32 { return float32(math.Sqrt(float64(x))) }
func floor(x float32) int    { return int(math.Floor(float64(x))) }
