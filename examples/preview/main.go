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

// Command preview shows the prefab images and animations in the terminal:
//
//	go run ./examples/preview alien
//
// Without a name it lists them. Press Q or Ctrl-C to exit.
//
// If the terminal is too small, the right and bottom sides are cut off.
package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/nivanov/ghostplay"
	"github.com/nivanov/ghostplay/prefabs/images"
	"github.com/nivanov/ghostplay/prefabs/images/ani"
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

// preview is an image, or an animation if it has the size of a frame.
type preview struct {
	img            *ghostplay.Image
	frameW, frameH int
}

var previews = map[string]preview{
	"alien":  {img: images.Alien},
	"castle": {img: images.Castle},
	"saturn": {img: images.Saturn},
	"dancer": {ani.Dancer, 6, 4},
	"globe":  {ani.SpinningGlobe, 47, 23},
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
	img := p.img.TrimBg()
	if p.frameW == 0 {
		return ghostplay.PreviewImage(img)
	}
	frames, err := img.Split(p.frameW, p.frameH)
	if err != nil {
		return err
	}
	strip := ghostplay.NewFilmStrip("ani", time.Second/5, ghostplay.LoopForward, frames...)
	return ghostplay.PreviewAnimation(strip, frames[0].Dim())
}
