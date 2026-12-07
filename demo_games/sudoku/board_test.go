package main

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConflictsDetectsRowColBox(t *testing.T) {
	var b Board
	b[0][0] = 5
	assert.True(t, b.conflicts(0, 1, 5), "same row")
	assert.True(t, b.conflicts(1, 0, 5), "same col")
	assert.True(t, b.conflicts(1, 1, 5), "same box")
	assert.True(t, b.conflicts(0, 3, 5), "same row other box")
	assert.True(t, b.conflicts(3, 0, 5), "same col other box")
	assert.False(t, b.conflicts(3, 3, 5), "different row/col/box ok")
	assert.False(t, b.conflicts(0, 0, 5), "same cell ignored for peers")
}

func TestFillCompleteIsValidSudoku(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	var b Board
	require.True(t, fillComplete(&b, rng))
	assert.True(t, b.isCompleteValid())
	assert.Equal(t, cells, b.clueCount())
}

func TestGenerateUniqueAndConsistent(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for _, d := range []Difficulty{Easy, Medium, Hell} {
		d := d
		t.Run(d.String(), func(t *testing.T) {
			puzzle, solution, given := Generate(d, rng)
			require.True(t, solution.isCompleteValid())
			require.True(t, puzzle.isValidPartial())
			require.True(t, hasUniqueSolution(puzzle))
			assert.GreaterOrEqual(t, puzzle.clueCount(), d.clueTarget()-2,
				"clue count should be near target")
			assert.LessOrEqual(t, puzzle.clueCount(), cells-1)

			// Givens match puzzle; solution agrees with every clue.
			for r := 0; r < n; r++ {
				for c := 0; c < n; c++ {
					if puzzle[r][c] == 0 {
						assert.False(t, given[r][c])
						continue
					}
					assert.True(t, given[r][c])
					assert.Equal(t, puzzle[r][c], solution[r][c],
						"clue (%d,%d) must match solution", r, c)
				}
			}

			// Solving the puzzle must recover the generated solution.
			solved := puzzle
			require.Equal(t, 1, countSolutions(&solved, 2))
			tmp := puzzle
			require.True(t, fillFromPuzzle(&tmp))
			assert.Equal(t, solution, tmp)
		})
	}
}

func TestGenerateNoDuplicateClues(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	puzzle, _, _ := Generate(Hell, rng)
	// Explicitly scan rows/cols/boxes for duplicate non-zeros.
	for r := 0; r < n; r++ {
		seen := map[int]bool{}
		for c := 0; c < n; c++ {
			v := puzzle[r][c]
			if v == 0 {
				continue
			}
			require.False(t, seen[v], "duplicate %d in row %d", v, r)
			seen[v] = true
		}
	}
	for c := 0; c < n; c++ {
		seen := map[int]bool{}
		for r := 0; r < n; r++ {
			v := puzzle[r][c]
			if v == 0 {
				continue
			}
			require.False(t, seen[v], "duplicate %d in col %d", v, c)
			seen[v] = true
		}
	}
	for br := 0; br < n; br += box {
		for bc := 0; bc < n; bc += box {
			seen := map[int]bool{}
			for r := br; r < br+box; r++ {
				for c := bc; c < bc+box; c++ {
					v := puzzle[r][c]
					if v == 0 {
						continue
					}
					require.False(t, seen[v], "duplicate %d in box (%d,%d)", v, br, bc)
					seen[v] = true
				}
			}
		}
	}
}

// fillFromPuzzle deterministically fills empties (digits 1..9 in order).
func fillFromPuzzle(b *Board) bool {
	r, c, ok := b.findEmpty()
	if !ok {
		return true
	}
	for v := 1; v <= 9; v++ {
		if b.conflicts(r, c, v) {
			continue
		}
		b[r][c] = v
		if fillFromPuzzle(b) {
			return true
		}
		b[r][c] = 0
	}
	return false
}
