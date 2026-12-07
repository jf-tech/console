package main

import (
	"fmt"
	"math/rand"
)

const (
	n    = 9
	box  = 3
	cells = n * n
)

// Difficulty selects how many clues remain in a generated puzzle.
type Difficulty int

const (
	Easy Difficulty = iota
	Medium
	Hell
)

func (d Difficulty) String() string {
	switch d {
	case Easy:
		return "Easy"
	case Medium:
		return "Medium"
	case Hell:
		return "Hell"
	default:
		return fmt.Sprintf("Difficulty(%d)", int(d))
	}
}

// Target clue counts. Hell aims low; generator may leave a few more if
// uniqueness would otherwise break.
func (d Difficulty) clueTarget() int {
	switch d {
	case Easy:
		return 40
	case Medium:
		return 32
	case Hell:
		return 24
	default:
		return 40
	}
}

// Board is a 9x9 sudoku grid. 0 means empty; values are 1..9.
type Board [n][n]int

func (b Board) clone() Board {
	return b
}

func (b *Board) set(r, c, v int) {
	b[r][c] = v
}

func (b Board) get(r, c int) int {
	return b[r][c]
}

func (b Board) clueCount() int {
	count := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if b[r][c] != 0 {
				count++
			}
		}
	}
	return count
}

// conflicts reports whether placing v at (r,c) would break sudoku rules,
// ignoring the cell's current value.
func (b Board) conflicts(r, c, v int) bool {
	if v < 1 || v > 9 {
		return true
	}
	for i := 0; i < n; i++ {
		if i != c && b[r][i] == v {
			return true
		}
		if i != r && b[i][c] == v {
			return true
		}
	}
	br, bc := (r/box)*box, (c/box)*box
	for rr := br; rr < br+box; rr++ {
		for cc := bc; cc < bc+box; cc++ {
			if (rr != r || cc != c) && b[rr][cc] == v {
				return true
			}
		}
	}
	return false
}

// isValidPartial returns true when every non-empty cell is legal vs others.
func (b Board) isValidPartial() bool {
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			v := b[r][c]
			if v == 0 {
				continue
			}
			if b.conflicts(r, c, v) {
				return false
			}
		}
	}
	return true
}

// isCompleteValid is a finished, rule-correct board.
func (b Board) isCompleteValid() bool {
	if b.clueCount() != cells {
		return false
	}
	return b.isValidPartial()
}

func (b Board) findEmpty() (int, int, bool) {
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if b[r][c] == 0 {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}

func shuffledDigits(rng *rand.Rand) []int {
	ds := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	rng.Shuffle(len(ds), func(i, j int) { ds[i], ds[j] = ds[j], ds[i] })
	return ds
}

// fillComplete fills an empty board into a random complete valid solution.
func fillComplete(b *Board, rng *rand.Rand) bool {
	r, c, ok := b.findEmpty()
	if !ok {
		return true
	}
	for _, v := range shuffledDigits(rng) {
		if b.conflicts(r, c, v) {
			continue
		}
		b[r][c] = v
		if fillComplete(b, rng) {
			return true
		}
		b[r][c] = 0
	}
	return false
}

// countSolutions counts solutions of b up to limit (typically 2 for uniqueness).
func countSolutions(b *Board, limit int) int {
	if limit <= 0 {
		return 0
	}
	r, c, ok := b.findEmpty()
	if !ok {
		return 1
	}
	found := 0
	for v := 1; v <= 9; v++ {
		if b.conflicts(r, c, v) {
			continue
		}
		b[r][c] = v
		found += countSolutions(b, limit-found)
		b[r][c] = 0
		if found >= limit {
			return found
		}
	}
	return found
}

func hasUniqueSolution(puzzle Board) bool {
	tmp := puzzle
	return countSolutions(&tmp, 2) == 1
}

// Generate creates a puzzle with a unique solution for the given difficulty.
// Returns the playable puzzle, the full solution, and a given-mask (true = fixed clue).
func Generate(d Difficulty, rng *rand.Rand) (puzzle, solution Board, given [n][n]bool) {
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	solution = Board{}
	if !fillComplete(&solution, rng) {
		panic("failed to generate a complete sudoku solution")
	}
	if !solution.isCompleteValid() {
		panic("generated solution is not a valid sudoku")
	}

	puzzle = solution
	type pos struct{ r, c int }
	order := make([]pos, 0, cells)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			order = append(order, pos{r, c})
		}
	}
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })

	target := d.clueTarget()
	for _, p := range order {
		if puzzle.clueCount() <= target {
			break
		}
		saved := puzzle[p.r][p.c]
		puzzle[p.r][p.c] = 0
		if !hasUniqueSolution(puzzle) {
			puzzle[p.r][p.c] = saved
		}
	}

	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if puzzle[r][c] != 0 {
				given[r][c] = true
			}
		}
	}
	if !puzzle.isValidPartial() {
		panic("generated puzzle has rule conflicts")
	}
	if !hasUniqueSolution(puzzle) {
		panic("generated puzzle does not have a unique solution")
	}
	return puzzle, solution, given
}
