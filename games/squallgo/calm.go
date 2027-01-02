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

// A calm: sparks fall in 5 figures, and nothing attacks.

// calmX returns where spark i of a figure starts to fall, in dots.
func calmX(figure, i int) int {
	t := int32(i)
	switch figure {
	case 1: // A slow wave.
		return 48 + int(sine(t*turnFull/8)*30/unit)
	case 2: // Steps from one side to the other.
		return 14 + 10*i
	case 3: // A zigzag that gets wider.
		return 48 + (2*(i&1)-1)*(3+i)
	case 4: // Two arcs.
		return 78 - int(sine(t*turnHalf/7)*58/unit)
	}
	// A fast wave.
	return 48 + int(sine(t*turnFull/5)*24/unit)
}

// stepCalm drops the sparks of a calm.
func (w *world) stepCalm() {
	if w.st.kind != stageCalm {
		return
	}
	if w.phase == phArrive {
		w.setPhase(phAttack)
	}
	if w.phase != phAttack {
		return
	}
	t := w.timer - 1
	f, i := t/calmFigureTicks, t%calmFigureTicks
	if f >= calmFigures || i%calmSparkGap != 0 || i/calmSparkGap >= calmPerFigure {
		return
	}
	x := calmX(f+1, i/calmSparkGap)
	w.sparks = append(w.sparks, spark{pos: vec{toFix(x), 0}, figure: f + 1})
}

// calmDone reports that all figures have fallen.
func (w *world) calmDone() bool {
	last := (calmFigures-1)*calmFigureTicks + (calmPerFigure-1)*calmSparkGap + 1
	return w.phase == phAttack && w.timer > last && len(w.sparks) == 0
}

func (w *world) caughtInCalm(s spark) {
	w.caught++
	f := s.figure - 1
	if w.figureGot[f]++; w.figureGot[f] == calmPerFigure {
		w.figures++
		w.emit(evFigure, s.pos, event{n: s.figure, points: figurePoints})
		w.addScore(figurePoints)
	}
	if w.caught == calmFigures*calmPerFigure {
		w.emit(evPerfect, s.pos, event{points: perfectPoints})
		w.addScore(perfectPoints)
	}
}
