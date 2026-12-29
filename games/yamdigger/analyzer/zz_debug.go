package analyzer

import "fmt"

// Debug is temporary.
func Debug(l *Level) {
	var v View
	l.Start(1).Look(&v)
	g := &v.Grid
	w := newWays(g)
	byP := w.reach(v.Player.id())
	byG := w.reach(l.Guards[0].id(), l.Guards[1].id())
	hit := func(r *[numPlaces]bool, c int) bool {
		for _, p := range touching(c) {
			if r[p] {
				return true
			}
		}
		return false
	}
	ys := yamsOf(g)
	for _, y := range ys {
		p, gd := hit(byP, y), hit(byG, y)
		d := w.reach(touching(y)...)[l.Door.id()]
		if !p || !d {
			fmt.Printf("  %s yam %d,%d player %t guard %t todoor %t\n", l.Name, y/Height, y%Height, p, gd, d)
		}
	}
	n := 0
	for i, a := range ys {
		for _, b := range ys[:i] {
			if !hit(w.reach(touching(a)...), b) && !hit(w.reach(touching(b)...), a) && hit(byP, a) && hit(byP, b) {
				if n++; n <= 6 {
					fmt.Printf("  %s conflict %d,%d - %d,%d guards %t %t\n", l.Name, a/Height, a%Height, b/Height, b%Height, hit(byG, a), hit(byG, b))
				}
			}
		}
	}
	fmt.Printf("%s conflicts %d\n", l.Name, n)
}

var Trace bool

func (s *solver) trace(ps []*position) {
	w := &walker{solver: s}
	for i, p := range choose(&ps, 1, func(p *position) uint64 { return p.yams }) {
		if i == 3 {
			break
		}
		fmt.Printf("   at %v tick %d left %d score %d guards %v:", p.view.Player, p.view.Ticks, p.view.YamsLeft, p.score, p.view.Guards)
		for _, y := range yamsOf(&p.view.Grid) {
			fmt.Printf(" %d,%d", y/Height, y%Height)
		}
		fmt.Print("\n      targets")
		for _, t := range s.plan.targets(&p.view, s.tries) {
			f := w.walk(p, goal{target: t})
			fmt.Printf(" %d,%d:%d(q%d,o%d)", t/Height, t%Height, len(f), len(w.queue), w.order)
			w.order = 0
		}
		fmt.Println()
		if i == 0 && ShowGrid {
			for y := range Height {
				fmt.Printf("%2d ", y)
				for x := range Width {
					ch := " #%^[]$~"[p.view.Grid[x][y]]
					if (Point{x, y}) == p.view.Player {
						ch = '@'
					}
					fmt.Printf("%c", ch)
				}
				fmt.Println()
			}
		}
	}
}

var ShowGrid = true

func DebugSolve(l *Level, seed uint64, beam, tries, steps, sweeps int, greed float32) string {
	var v View
	l.Start(1).Look(&v)
	Trace = true
	Greed = greed
	s := solver{level: l, beam: beam, tries: tries, steps: steps, sweeps: sweeps, plan: newPlanner(&v.Grid, l.Door)}
	win, fewest := s.solve(seed)
	if win != nil {
		return fmt.Sprintf("%s WIN %d ticks", l.Name, win.tick)
	}
	return fmt.Sprintf("%s fewest %d", l.Name, fewest)
}

var Greed float32 = 1.3
