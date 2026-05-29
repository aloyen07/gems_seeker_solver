package main

func Solve(g Game) ([]State, []Direction) {
	if g.GemCnt == 0 {
		panic("solve: gems == 0")
	}

	start := State{Kind: Ongoing, Game: g}

	neighbors := func(s State, f func(Direction, State)) {
		if s.Kind != Ongoing {
			return
		}
		for _, d := range []Direction{DirRight, DirLeft, DirUp, DirDown} {
			next := MoveGame(s.Game, d)
			if next.Kind != Lost {
				f(d, next)
			}
		}
	}

	stop := func(s State) bool {
		return s.Kind == Won
	}

	res := Dijk(start, neighbors, stop)
	if !res.found {
		return nil, nil
	}

	states, dirs, _ := Recon(res)
	return states, dirs
}
