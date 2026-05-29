package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const version = "1.0.0"

func printBanner() {
	fmt.Fprintln(os.Stderr, "╔══════════════════════════════════════╗")
	fmt.Fprintln(os.Stderr, "║      Gem Seeker Solver  v"+version+"       ║")
	fmt.Fprintln(os.Stderr, "╠══════════════════════════════════════╣")
	fmt.Fprintln(os.Stderr, "║  Symbols:  . air   # wall            ║")
	fmt.Fprintln(os.Stderr, "║            @ gem   % bat   * target  ║")
	fmt.Fprintln(os.Stderr, "║  Goal: deliver all @ to * via        ║")
	fmt.Fprintln(os.Stderr, "║        gravity shifts (U/D/L/R)      ║")
	fmt.Fprintln(os.Stderr, "║  % hitting * = instant loss          ║")
	fmt.Fprintln(os.Stderr, "╠══════════════════════════════════════╣")
	fmt.Fprintln(os.Stderr, "║  Input format (stdin):               ║")
	fmt.Fprintln(os.Stderr, "║    T          — number of test cases ║")
	fmt.Fprintln(os.Stderr, "║    W H        — width and height     ║")
	fmt.Fprintln(os.Stderr, "║    <H lines>  — board rows           ║")
	fmt.Fprintln(os.Stderr, "╚══════════════════════════════════════╝")
	fmt.Fprintln(os.Stderr)
}

func main() {
	printBanner()
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var ncases int
	fmt.Fscan(reader, &ncases)

	for caseNum := 1; caseNum <= ncases; caseNum++ {
		var w, h int
		fmt.Fscan(reader, &w, &h)

		var sb strings.Builder
		for r := 0; r < h; r++ {
			var line string
			fmt.Fscan(reader, &line)
			sb.WriteString(line)
		}
		flat := sb.String()

		fmt.Fprintf(writer, "Test case %d:\n", caseNum)

		game := ParseBoard(h, w, flat)
		states, dirs := Solve(game)

		if states == nil {
			fmt.Fprintln(writer, "no")
			continue
		}

		fmt.Fprintln(writer, "yes")
		fmt.Fprintln(writer, "Initial state:")
		fmt.Fprintln(writer, ShowGame(states[0].Game))
		fmt.Fprintln(writer)

		for i, d := range dirs {
			fmt.Fprintf(writer, "Step %d: Apply gravity %s\n", i+1, d.String())
			fmt.Fprintln(writer, ShowGame(states[i+1].Game))
			fmt.Fprintln(writer)
		}
		fmt.Fprintln(writer, "Won!")
	}
}
