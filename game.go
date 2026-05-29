package main

import "encoding/binary"

type Cell byte

const (
	Air Cell = 0 // empty
	Bat Cell = 1 // bat (obstacle that moves)
	Gem Cell = 2 // gem (must collect all)
	Obs Cell = 3 // wall
)

type Direction int

const (
	DirUp Direction = iota
	DirDown
	DirLeft
	DirRight
)

func (d Direction) String() string {
	switch d {
	case DirUp:
		return "DirUp"
	case DirDown:
		return "DirDown"
	case DirLeft:
		return "DirLeft"
	case DirRight:
		return "DirRight"
	default:
		return "Unknown"
	}
}

type Game struct {
	Board  []Cell // row-major, Height*Width
	Target [2]int // {row, col}
	GemCnt int
	Height int
	Width  int
}

func (g *Game) Key() string {
	buf := make([]byte, 8+8+8+len(g.Board))
	binary.LittleEndian.PutUint64(buf[0:], uint64(g.Target[0])<<32|uint64(g.Target[1]))
	binary.LittleEndian.PutUint64(buf[8:], uint64(g.GemCnt))
	binary.LittleEndian.PutUint64(buf[16:], uint64(g.Height)<<32|uint64(g.Width))
	for i, c := range g.Board {
		buf[24+i] = byte(c)
	}
	return string(buf)
}

func BuildGame(h, w int, target [2]int, cellAt func(r, c int) Cell) Game {
	board := make([]Cell, h*w)
	gems := 0
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			cell := cellAt(r, c)
			if cell == Gem {
				gems++
			}
			board[r*w+c] = cell
		}
	}
	return Game{Board: board, Target: target, GemCnt: gems, Height: h, Width: w}
}

func ParseBoard(h, w int, s string) Game {
	var target [2]int
	proto := make([]Cell, h*w)
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			ch := s[r*w+c]
			switch ch {
			case '#':
				proto[r*w+c] = Obs
			case '%':
				proto[r*w+c] = Bat
			case '@':
				proto[r*w+c] = Gem
			case '*':
				proto[r*w+c] = Air
				target = [2]int{r, c}
			default:
				proto[r*w+c] = Air
			}
		}
	}
	return BuildGame(h, w, target, func(r, c int) Cell { return proto[r*w+c] })
}

type StateKind int

const (
	Ongoing StateKind = iota
	Won
	Lost
)

type State struct {
	Kind StateKind
	Game Game
}

func (s *State) Key() string {
	if s.Kind == Lost {
		return "LOST"
	}
	return string(rune(s.Kind)) + s.Game.Key()
}

func movable(c Cell) bool {
	return c == Gem || c == Bat
}

func MoveGame(g Game, dir Direction) State {
	if g.GemCnt < 1 {
		return State{Kind: Won, Game: g}
	}

	board := make([]Cell, len(g.Board))
	copy(board, g.Board)
	gemCnt := g.GemCnt
	h, w := g.Height, g.Width

	valid := func(r, c int) bool {
		return r >= 0 && r < h && c >= 0 && c < w
	}
	idx := func(r, c int) int { return r*w + c }

	nextPos := func(r, c int) (int, int) {
		switch dir {
		case DirUp:
			return r - 1, c
		case DirDown:
			return r + 1, c
		case DirLeft:
			return r, c - 1
		default: // DirRight
			return r, c + 1
		}
	}

	type excKind int
	const (
		excNone excKind = iota
		excWon
		excLost
	)
	exc := excNone
	var wonBoard []Cell

	var chain func(r, c int)
	chain = func(r, c int) {
		if exc != excNone {
			return
		}
		if !valid(r, c) {
			return
		}
		this := board[idx(r, c)]
		if !movable(this) {
			return
		}
		nr, nc := nextPos(r, c)
		if !valid(nr, nc) {
			return
		}
		that := board[idx(nr, nc)]
		switch {
		case that == Air:
			if [2]int{nr, nc} == g.Target {
				if this == Bat {
					exc = excLost
					return
				}
				// Gem reaches the target
				board[idx(r, c)] = Air
				gemCnt--
				if gemCnt == 0 {
					exc = excWon
					wonBoard = make([]Cell, len(board))
					copy(wonBoard, board)
				}
			} else {
				board[idx(nr, nc)] = this
				board[idx(r, c)] = Air
				chain(nr, nc)
			}
		case that == Obs:
			// blocked, do nothing
		default:
			chain(nr, nc)
			that2 := board[idx(nr, nc)]
			if !movable(that2) {
				chain(r, c)
			}
		}
	}

	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			chain(r, c)
			if exc != excNone {
				break
			}
		}
		if exc != excNone {
			break
		}
	}

	switch exc {
	case excLost:
		return State{Kind: Lost}
	case excWon:
		return State{Kind: Won, Game: Game{
			Board:  wonBoard,
			Target: g.Target,
			GemCnt: 0,
			Height: h,
			Width:  w,
		}}
	default:
		newGame := Game{Board: board, Target: g.Target, GemCnt: gemCnt, Height: h, Width: w}
		if gemCnt == 0 {
			return State{Kind: Won, Game: newGame}
		}
		return State{Kind: Ongoing, Game: newGame}
	}
}

func ShowGame(g Game) string {
	h, w := g.Height, g.Width
	out := make([]byte, 0, h*(w+1))
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if [2]int{r, c} == g.Target {
				out = append(out, '*')
			} else {
				switch g.Board[r*w+c] {
				case Air:
					out = append(out, '.')
				case Bat:
					out = append(out, '%')
				case Gem:
					out = append(out, '@')
				case Obs:
					out = append(out, '#')
				}
			}
		}
		out = append(out, '\n')
	}
	return string(out[:len(out)-1]) // trim trailing newline
}
