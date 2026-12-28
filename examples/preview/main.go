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

// Command preview shows the prefab images, animations and videos in the terminal:
//
//	go run ./examples/preview alien
//
// Without a name it lists them. Press Q or Ctrl-C to exit.
//
// If the terminal is too small, the right and bottom sides are cut off.
package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/images"
	"github.com/nivanov/ghostplay/prefabs/images/ani"
	"github.com/nivanov/ghostplay/prefabs/images/circles"
	"github.com/nivanov/ghostplay/prefabs/videos"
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

// preview is an image, an animation if it has the size of a frame, or a video.
type preview struct {
	img            *ghostplay.Image
	frameW, frameH int
	interval       time.Duration // Time between frames of an animation, 200ms if zero.
	vid            ghostplay.Video
}

var previews = map[string]preview{
	"aardvark":    {img: images.Aardvark},
	"alien":       {img: images.Alien},
	"alienPlanet": {img: images.AlienPlanet},
	"amiga":       {img: images.Amiga},
	"arrow":       {img: images.Arrow},
	"astronaut1":  {img: images.Astronaut1},
	"astronaut2":  {img: images.Astronaut2},
	"atari2080ST": {img: images.Atari2080ST},
	"banana":      {img: images.Banana},
	"bat":         {img: images.Bat},
	"bear":        {img: images.Bear},
	"bed":         {img: images.Bed},
	"beetle":      {img: images.Beetle},
	"brickN":      {img: images.BrickN},
	"brickW":      {img: images.BrickW},
	"cactus":      {img: images.Cactus},
	"calculator":  {img: images.Calculator},
	"capsule":     {img: images.Capsule},
	"car":         {img: images.Car},
	"castle":      {img: images.Castle},
	"circle1a":    {img: circles.Circle1a},
	"circle1b":    {img: circles.Circle1b},
	"circle1c":    {img: circles.Circle1c},
	"circle2a":    {img: circles.Circle2a},
	"circle2b":    {img: circles.Circle2b},
	"circle3":     {img: circles.Circle3},
	"circle4":     {img: circles.Circle4},
	"circle5":     {img: circles.Circle5},
	"circle6":     {img: circles.Circle6},
	"circle9":     {img: circles.Circle9},
	"cloud":       {img: images.Cloud},
	"crown":       {img: images.Crown},
	"cubes":       {img: images.Cubes},
	"dog":         {img: images.Dog},
	"dolphin":     {img: images.Dolphin},
	"flamingo":    {img: images.Flamingo},
	"gameBoy":     {img: images.GameBoy},
	"gingerbread": {img: images.Gingerbread},
	"globe":       {img: images.Globe},
	"grimReaper":  {img: images.GrimReaper},
	"guitar":      {img: images.Guitar},
	"helicopter":  {img: images.Helicopter},
	"iceCream":    {img: images.IceCream},
	"knife":       {img: images.Knife},
	"lander":      {img: images.Lander},
	"moon1":       {img: images.Moon1},
	"moon2":       {img: images.Moon2},
	"motorcycle":  {img: images.Motorcycle},
	"mouse":       {img: images.Mouse},
	"oceanLiner":  {img: images.OceanLiner},
	"plane":       {img: images.Plane},
	"rocket1":     {img: images.Rocket1},
	"rocket2":     {img: images.Rocket2},
	"satellite1":  {img: images.Satellite1},
	"satellite2":  {img: images.Satellite2},
	"satellite3":  {img: images.Satellite3},
	"saturn":      {img: images.Saturn},
	"shield":      {img: images.Shield},
	"skull":       {img: images.Skull},
	"spaceShip":   {img: images.SpaceShip},
	"speck":       {img: images.Speck},
	"sunGlasses":  {img: images.SunGlasses},
	"sword":       {img: images.Sword},
	"telescope":   {img: images.Telescope},
	"tnt":         {img: images.Tnt},
	"tornado":     {img: images.Tornado},
	"truck":       {img: images.Truck},
	"umbrella":    {img: images.Umbrella},

	"biking":        {img: ani.Biking, frameW: 66, frameH: 11},
	"bird":          {img: ani.Bird, frameW: 5, frameH: 3},
	"cube":          {img: ani.Cube, frameW: 13, frameH: 7},
	"curve":         {img: ani.Curve, frameW: 14, frameH: 6, interval: 150 * time.Millisecond},
	"dancer":        {img: ani.Dancer, frameW: 6, frameH: 4},
	"hand":          {img: ani.Hand, frameW: 25, frameH: 17},
	"logoCat":       {img: ani.LogoCat, frameW: 9, frameH: 3},
	"macarena1":     {img: ani.Macarena1, frameW: 3, frameH: 3},
	"macarena2":     {img: ani.Macarena2, frameW: 3, frameH: 3},
	"macarena3":     {img: ani.Macarena3, frameW: 3, frameH: 4},
	"macarena4":     {img: ani.Macarena4, frameW: 3, frameH: 3},
	"macarena5":     {img: ani.Macarena5, frameW: 3, frameH: 3},
	"pointMan":      {img: ani.PointMan, frameW: 6, frameH: 5},
	"runner":        {img: ani.Runner, frameW: 7, frameH: 4, interval: time.Second / 10},
	"somersault":    {img: ani.Somersault, frameW: 6, frameH: 3},
	"spinningGlobe": {img: ani.SpinningGlobe, frameW: 47, frameH: 23},

	"moon": {vid: videos.Moon},
}

func main() {
	names := strings.Join(slices.Sorted(maps.Keys(previews)), ", ")
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: preview <name>\nnames: %s\n", names)
		os.Exit(2)
	}
	p, ok := previews[os.Args[1]]
	if !ok {
		fmt.Fprintf(os.Stderr, "preview: unknown name %q\nnames: %s\n", os.Args[1], names)
		os.Exit(2)
	}
	if err := run(p); err != nil {
		fmt.Fprintln(os.Stderr, "preview:", err)
		os.Exit(1)
	}
}

func run(p preview) error {
	if p.vid != nil {
		return ghostplay.PreviewVideo(p.vid)
	}
	img := p.img.TrimBg()
	if p.frameW == 0 {
		return ghostplay.PreviewImage(img)
	}
	frames, err := img.Split(p.frameW, p.frameH)
	if err != nil {
		return err
	}
	strip := ghostplay.NewFilmStrip("ani", cmp.Or(p.interval, time.Second/5), ghostplay.LoopForward, frames...)
	return ghostplay.PreviewAnimation(strip, frames[0].Dim())
}
