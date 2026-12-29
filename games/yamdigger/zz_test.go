package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nivanov/ghostplay/games/yamdigger/analyzer"
)

func TestZZ(t *testing.T) {
	levels, _ := embeddedLevels()
	var seed uint64
	var beam, tries, steps, sweeps int
	greed := float32(1.3)
	fmt.Sscan(os.Getenv("ZP"), &seed, &beam, &tries, &steps, &sweeps, &greed)
	for _, m := range strings.Fields(os.Getenv("ZM")) {
		var n int
		fmt.Sscan(m, &n)
		s := time.Now()
		fmt.Println(analyzer.DebugSolve(analyzerLevel(levels[numWarmups+n-1]), seed, beam, tries, steps, sweeps, greed), time.Since(s).Round(time.Millisecond))
	}
}
