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

package term

import (
	"fmt"
	"os"
	"syscall"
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

// Output modes of the Windows console, see
// https://learn.microsoft.com/en-us/windows/console/setconsolemode.
const (
	enableProcessedOutput           = 0x1
	enableVirtualTerminalProcessing = 0x4
)

var setConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

// enableEscapes turns on escape sequences in the output, which the Windows console otherwise may
// print as text. The returned function restores the previous mode.
func enableEscapes(out *os.File) (restore func() error, err error) {
	h := syscall.Handle(out.Fd())
	var mode uint32
	if err := syscall.GetConsoleMode(h, &mode); err != nil {
		return nil, fmt.Errorf("console output mode: %w", err)
	}
	if err := setMode(h, mode|enableProcessedOutput|enableVirtualTerminalProcessing); err != nil {
		return nil, fmt.Errorf("console without escape sequences: %w", err)
	}
	return func() error { return setMode(h, mode) }, nil
}

func setMode(h syscall.Handle, mode uint32) error {
	if ok, _, err := setConsoleMode.Call(uintptr(h), uintptr(mode)); ok == 0 {
		return err
	}
	return nil
}
