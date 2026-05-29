package main

import (
	"strings"
	"testing"
)

func mustGame(h, w int, s string) Game {
	return ParseBoard(h, w, s)
}

func boardStr(g Game) string {
	return ShowGame(g)
}

func TestWallsDoNotMove(t *testing.T) {
	game := mustGame(3, 5,
		"@@@@."+
			"####."+
			"....*")
	before := boardStr(game)
	s := MoveGame(game, DirDown)
	if s.Kind != Ongoing {
		t.Fatalf("expected ongoing, got %v", s.Kind)
	}
	after := boardStr(s.Game)
	if before != after {
		t.Errorf("walls moved!\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestGemFallsDown(t *testing.T) {
	game := mustGame(3, 3,
		".@."+
			"..."+
			".*.")
	s := MoveGame(game, DirDown)
	if s.Kind != Won {
		t.Errorf("expected Won, got %v", s.Kind)
	}
}

func TestBatReachesTargetIsLost(t *testing.T) {
	game := mustGame(1, 5, "@.%.*")
	s := MoveGame(game, DirRight)
	if s.Kind != Lost {
		t.Errorf("expected Lost, got %v (GemCnt=%d)", s.Kind, s.Game.GemCnt)
	}
}

func TestGemBlockedByWall(t *testing.T) {
	game := mustGame(3, 3,
		".@."+
			".#."+
			".*.")
	before := boardStr(game)
	s := MoveGame(game, DirDown)
	if s.Kind != Ongoing {
		t.Fatalf("expected ongoing, got %v", s.Kind)
	}
	if boardStr(s.Game) != before {
		t.Errorf("gem moved through wall\nbefore:\n%s\nafter:\n%s", before, boardStr(s.Game))
	}
}

func TestGemPushesGem(t *testing.T) {
	game := mustGame(1, 4, ".@@*")
	s := MoveGame(game, DirRight)
	if s.Kind != Won {
		t.Errorf("expected Won, got %v (gemCnt=%d)", s.Kind, s.Game.GemCnt)
	}
}

func TestGemPushesGemBothWin(t *testing.T) {
	game := mustGame(1, 3, "@@*")
	s := MoveGame(game, DirRight)
	if s.Kind != Won {
		t.Errorf("expected Won, got %v (gemCnt=%d)", s.Kind, s.Game.GemCnt)
	}
}

func TestSolveSimple(t *testing.T) {
	game := mustGame(3, 3,
		".@."+
			"..."+
			".*.")
	states, dirs := Solve(game)
	if states == nil {
		t.Fatal("expected a solution")
	}
	if len(dirs) != 1 || dirs[0] != DirDown {
		t.Errorf("expected [DirDown], got %v", dirs)
	}
	if states[len(states)-1].Kind != Won {
		t.Errorf("last state should be Won")
	}
}

func TestSolveImpossible(t *testing.T) {
	game := mustGame(3, 3,
		"#@#"+
			"###"+
			".*.")
	states, dirs := Solve(game)
	if states != nil || dirs != nil {
		t.Error("expected no solution")
	}
}

func TestSolveCase36_1(t *testing.T) {
	w, h := 6, 8
	rows := []string{
		"..#%%#",
		"......",
		"......",
		"......",
		"..*...",
		"......",
		"......",
		"@%...#",
	}
	flat := strings.Join(rows, "")
	game := ParseBoard(h, w, flat)

	states, dirs := Solve(game)
	if states == nil {
		t.Fatal("expected a solution for case 36-1")
	}
	last := states[len(states)-1]
	if last.Kind != Won {
		t.Errorf("expected Won, got %v", last.Kind)
	}
	_ = dirs
	t.Logf("Solved in %d steps", len(dirs))
}

func TestSolveCase36_2(t *testing.T) {
	w, h := 8, 6
	rows := []string{
		"......##",
		"......%@",
		"......%@",
		"..*...%#",
		".#......",
		"........",
	}
	flat := strings.Join(rows, "")
	game := ParseBoard(h, w, flat)

	states, dirs := Solve(game)
	if states == nil {
		t.Fatal("expected a solution for case 36-2")
	}
	last := states[len(states)-1]
	if last.Kind != Won {
		t.Errorf("expected Won, got %v", last.Kind)
	}
	t.Logf("Solved in %d steps", len(dirs))
}

func TestSolveCase37_1(t *testing.T) {
	w, h := 6, 8
	rows := []string{
		"......",
		".@....",
		"......",
		"......",
		"..*...",
		"......",
		"......",
		".#.%@.",
	}
	flat := strings.Join(rows, "")
	game := ParseBoard(h, w, flat)

	states, dirs := Solve(game)
	if states == nil {
		t.Fatal("expected a solution for case 37-1")
	}
	if states[len(states)-1].Kind != Won {
		t.Errorf("expected Won")
	}
	t.Logf("Solved in %d steps", len(dirs))
}
