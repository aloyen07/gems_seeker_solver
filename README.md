# Gem Seeker Solver

This is a solver for the "Gem Seeker" puzzle game (from "Tomb of the Mask" mobile game"). The game involves navigating a field with various elements to achieve specific goals. The solver determines the sequence of moves required to win the game or identifies if winning is impossible.

---

## What's is "Gem Seeker"?

There is a field of size `W x H` with the following elements:

- `.` - empty cell (can be moved through)
- `#` - wall (immovable)
- `@` - gem (movable, must be delivered to the target cell)
- `%` - bat (movable, must not be delivered to the target cell, or else - you lose)
- `*` — target cell (the goal for gems, but a trap for bats)

On every turn, the player chooses one of the following directions:

- `DirUp`
- `DirDown`
- `DirLeft`
- `DirRight`

After choosing a direction, all movable elements (`@` and `%`) will move in that direction until they hit a wall (`#`) or another element. The player wins by delivering all gems (`@`) to the target cell (`*`) without allowing any bats (`%`) to enter the target cell.

### Condition for winning or losing:

- **Won**: all gems `@` delivered into `*`.
- **Lost**: any `%` delivered into `*`.
- If no solution exists, the solver outputs `no`.

---

## Input format

Input via `stdin`.

1. First line: number of the test cases `T`.
2. For every test case:
    - line: `W H` (width and height of the field)
    - after that `H` lines with size `W`.

Example:

```text
1
6 8
..#%%#
......
......
......
..*...
......
......
@%...#
```

## Building

To build this project, run this command:

```bash
go build gemsSeekerSolver
```

Output will be an executable named `gemsSeekerSolver`.

### Cross-platform build

This project can be built for ARM64 (ARMv8-A) devices (for example, Android), but firstly, for Termux. To do this, run bash script:

```bash
bash build_termux.sh -o MyOutputFileName
```