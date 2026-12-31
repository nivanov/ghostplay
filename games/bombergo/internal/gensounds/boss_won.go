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

func bossWon() track {
	return jingle("boss_won", 132, part{
		"C5:2 E5:2 G5:2 C6:2 G5:3 C5:3 D5:2 E5:4 B5:2 A5:2 C6:12",
		"C4+E4+G4:8 E4+G4+C5:8 E4+G4+C5:4 F4+A4+C5:2 F4+A4+D5:2 E4+G4+C5:12",
		"C3:2 C3:2 C3:2 C3:2 C3:3 C3:3 G2:2 C3:4 F2:2 F2:2 C3:12",
		"s:2 s:2 s:2 s:2 k:3 k:3 s:2 k+m:4 m:2 t:2 c+k:12",
	})
}
