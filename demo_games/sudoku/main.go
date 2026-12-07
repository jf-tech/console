package main

import (
	"fmt"
	"math/rand"
	"path"
	"strings"
	"time"

	"github.com/jf-tech/console/cgame"
	"github.com/jf-tech/console/cgame/assets"
	"github.com/jf-tech/console/cterm"
	"github.com/jf-tech/console/cutil"
	"github.com/jf-tech/console/cwin"
	"github.com/jf-tech/console/cwin/ccomp"
)

func main() {
	for (&myGame{}).main() == assets.GameResultReplay {
	}
}

type myGame struct {
	g             *cgame.Game
	winArenaFrame cwin.Win
	winArena      cwin.Win
	winDiffLB     *ccomp.ListBox
	winStats      cwin.Win
	winInstr      cwin.Win

	diff     Difficulty
	puzzle   Board
	play     Board
	solution Board
	given    [n][n]bool

	curR, curC int
	status     string
	newPuzzle  bool
}

func (m *myGame) main() assets.GameResult {
	var err error
	m.g, err = cgame.Init(cterm.TermBox)
	if err != nil {
		return assets.GameResultSystemFailure
	}
	defer m.g.Close()

	m.diff = Easy
	m.g.SoundMgr.AvoidSameClipConcurrentPlaying()
	m.gameSetup()
	m.startPuzzle(m.diff)

	for {
		m.newPuzzle = false
		m.g.WinSys.SetFocus(m.winArenaFrame)
		m.redraw()

		won := false
		m.g.Run(assets.GameOverKeys, nil, func(ev cterm.Event) cwin.EventResponse {
			if m.newPuzzle {
				return cwin.EventLoopStop
			}
			if m.play.isCompleteValid() {
				won = true
				return cwin.EventLoopStop
			}
			if ev.Type != cterm.EventKey {
				return cwin.EventHandled
			}
			focusedLB := m.g.WinSys.GetFocused() != nil && m.g.WinSys.GetFocused().Same(m.winDiffLB)
			if focusedLB {
				// ListBox handles arrows/enter; 's' returns focus to the board.
				if ev.Ch == 's' {
					m.g.WinSys.SetFocus(m.winArenaFrame)
					m.status = ""
					m.redraw()
					return cwin.EventHandled
				}
				return cwin.EventNotHandled
			}

			switch ev.Key {
			case cterm.KeyArrowUp:
				m.moveCursor(-1, 0)
			case cterm.KeyArrowDown:
				m.moveCursor(1, 0)
			case cterm.KeyArrowLeft:
				m.moveCursor(0, -1)
			case cterm.KeyArrowRight:
				m.moveCursor(0, 1)
			case cterm.KeyBackspace2:
				m.clearCell()
			}
			switch ev.Ch {
			case '1', '2', '3', '4', '5', '6', '7', '8', '9':
				m.placeDigit(int(ev.Ch - '0'))
			case '0', ' ', 'x', 'X':
				m.clearCell()
			case 's':
				m.winDiffLB.SetSelected(int(m.diff))
				m.g.WinSys.SetFocus(m.winDiffLB)
				m.status = "Select difficulty, Enter to start"
				m.redraw()
				return cwin.EventHandled
			case 'n', 'N':
				m.startPuzzle(m.diff)
			case 'h', 'H':
				m.hint()
			}
			m.redraw()
			if m.play.isCompleteValid() {
				won = true
				return cwin.EventLoopStop
			}
			if m.newPuzzle {
				return cwin.EventLoopStop
			}
			return cwin.EventHandled
		})

		if m.g.IsGameOver() {
			break
		}
		if m.newPuzzle {
			continue
		}
		if won {
			_, _ = m.g.SoundMgr.PlayMP3(sfxYouWon, 0, 1)
			return assets.DisplayYouWonDialog(m.g)
		}
	}
	return assets.DisplayGameOverDialog(m.g)
}

var (
	// Compact cells keep a full 9x9 board readable in a typical terminal.
	xscale         = 3
	yscale         = 1
	winArenaW      = n*xscale + (n - 1) // digits + thin separators
	winArenaH      = n*yscale + (n - 1)
	winArenaFrameW = 1 + winArenaW + 1
	winArenaFrameH = 1 + winArenaH + 1
	winSideW       = 28
	winDiffH       = 5
	winStatsH      = 6
	winInstrH      = winArenaFrameH - winDiffH - winStatsH
	winGameW       = winArenaFrameW + 1 + winSideW
	winGameH       = winArenaFrameH

	attrGridThin = cwin.Attr{Fg: cterm.ColorDarkGray}
	attrGridThick = cwin.Attr{Fg: cterm.ColorWhite}
	attrGiven     = cwin.Attr{Fg: cterm.ColorLightYellow}
	attrUser      = cwin.Attr{Fg: cterm.ColorLightCyan}
	attrEmpty     = cwin.Attr{Fg: cterm.ColorDarkGray}
	// Bright yellow cursor stands out on the default black background.
	attrCursor = cwin.Attr{Fg: cterm.ColorBlack, Bg: cterm.ColorYellow}
	// Wrong entries keep the digit but sit on a red background.
	attrWrong = cwin.Attr{Fg: cterm.ColorWhite, Bg: cterm.ColorLightRed}
	// Wrong + cursor: keep red, bump contrast with yellow foreground.
	attrWrongCursor = cwin.Attr{Fg: cterm.ColorYellow, Bg: cterm.ColorLightRed}

	sfxFile = func(relpath string) string {
		return path.Join(cutil.GetCurFileDir(), relpath)
	}
	sfxMove    = sfxFile("resources/move.mp3")
	sfxWrong   = sfxFile("resources/wrong.mp3")
	sfxCorrect = sfxFile("resources/correct.mp3")
	sfxYouWon  = sfxFile("resources/you-won.mp3")
)

func (m *myGame) gameSetup() {
	winSysClientR := m.g.WinSys.SysWin().ClientRect()
	winGame := m.g.WinSys.CreateWin(nil, cwin.WinCfg{
		R: cwin.Rect{
			X: (winSysClientR.W - winGameW) / 2,
			Y: (winSysClientR.H - winGameH) / 2,
			W: winGameW,
			H: winGameH,
		},
		Name:     "game",
		NoBorder: true,
	})
	m.winArenaFrame = m.g.WinSys.CreateWin(winGame, cwin.WinCfg{
		R:    cwin.Rect{X: 0, Y: 0, W: winArenaFrameW, H: winArenaFrameH},
		Name: "Sudoku",
	})
	m.winArena = m.g.WinSys.CreateWin(m.winArenaFrame, cwin.WinCfg{
		R:        cwin.Rect{X: 0, Y: 0, W: winArenaW, H: winArenaH},
		Name:     "arena",
		NoBorder: true,
	})

	m.winDiffLB = ccomp.CreateListBox(m.g.WinSys, winGame, ccomp.ListBoxCfg{
		WinCfg: cwin.WinCfg{
			R: cwin.Rect{
				X: winArenaFrameW + 1,
				Y: 0,
				W: winSideW,
				H: winDiffH,
			},
			Name: "Difficulty",
		},
		Items:            []string{Easy.String(), Medium.String(), Hell.String()},
		EnterKeyToSelect: true,
		OnSelect: func(idx int, _ string) {
			m.diff = Difficulty(idx)
			m.startPuzzle(m.diff)
			m.newPuzzle = true
			m.g.WinSys.SetFocus(m.winArenaFrame)
		},
	})
	m.winDiffLB.SetSelected(int(m.diff))

	m.winStats = m.g.WinSys.CreateWin(winGame, cwin.WinCfg{
		R: cwin.Rect{
			X: winArenaFrameW + 1,
			Y: winDiffH,
			W: winSideW,
			H: winStatsH,
		},
		Name: "Status",
	})
	m.winInstr = m.g.WinSys.CreateWin(winGame, cwin.WinCfg{
		R: cwin.Rect{
			X: winArenaFrameW + 1,
			Y: winDiffH + winStatsH,
			W: winSideW,
			H: winInstrH,
		},
		Name:       "Keyboard",
		ClientAttr: cwin.Attr{Bg: cterm.ColorBlue},
	})
	m.winInstr.SetText(strings.Trim(`
Arrows : move
1-9    : place digit
0/Del  : clear cell
 'h'   : hint one cell
 'n'   : new puzzle
 's'   : difficulty
ESC,'q': quit
`, "\n"))

	m.g.WinSys.Update()
	m.g.Resume()
}

func (m *myGame) startPuzzle(d Difficulty) {
	m.diff = d
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	m.puzzle, m.solution, m.given = Generate(d, rng)
	m.play = m.puzzle
	m.curR, m.curC = 0, 0
	// Prefer starting on an editable empty cell.
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if !m.given[r][c] {
				m.curR, m.curC = r, c
				r, c = n, n
			}
		}
	}
	m.status = fmt.Sprintf("New %s puzzle", d.String())
	m.winArenaFrame.SetTitle("Sudoku - %s", d.String())
	m.winDiffLB.SetSelected(int(d))
}

func (m *myGame) moveCursor(dr, dc int) {
	nr, nc := m.curR+dr, m.curC+dc
	if nr < 0 || nr >= n || nc < 0 || nc >= n {
		return
	}
	m.curR, m.curC = nr, nc
	m.status = ""
	_, _ = m.g.SoundMgr.PlayMP3(sfxMove, 0, 1)
}

func (m *myGame) placeDigit(v int) {
	if m.given[m.curR][m.curC] {
		m.status = "Can't change a given clue"
		_, _ = m.g.SoundMgr.PlayMP3(sfxWrong, 0, 1)
		return
	}
	m.play[m.curR][m.curC] = v
	if m.cellWrong(m.curR, m.curC) {
		m.status = fmt.Sprintf("%d is wrong", v)
		_, _ = m.g.SoundMgr.PlayMP3(sfxWrong, 0, 1)
		return
	}
	m.status = ""
	_, _ = m.g.SoundMgr.PlayMP3(sfxCorrect, 0, 1)
}

func (m *myGame) clearCell() {
	if m.given[m.curR][m.curC] {
		m.status = "Can't clear a given clue"
		_, _ = m.g.SoundMgr.PlayMP3(sfxWrong, 0, 1)
		return
	}
	m.play[m.curR][m.curC] = 0
	m.status = ""
}

func (m *myGame) hint() {
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if m.play[r][c] == 0 {
				m.play[r][c] = m.solution[r][c]
				m.curR, m.curC = r, c
				m.status = fmt.Sprintf("Hint: %d at (%d,%d)", m.solution[r][c], r+1, c+1)
				_, _ = m.g.SoundMgr.PlayMP3(sfxCorrect, 0, 1)
				return
			}
		}
	}
	m.status = "No empty cells"
}

func cellOrigin(r, c int) (int, int) {
	return c*(xscale+1), r*(yscale+1)
}

func (m *myGame) redraw() {
	m.drawGrid()
	m.drawDigits()
	filled := m.play.clueCount()
	m.winStats.SetText(fmt.Sprintf(strings.Trim(`
Difficulty: %s
Filled: %d / %d
Cursor: r%d c%d
%s
`, "\n"),
		m.diff.String(),
		filled, cells,
		m.curR+1, m.curC+1,
		m.status))
	m.g.WinSys.Update()
}

func (m *myGame) drawGrid() {
	m.winArena.FillClient(m.winArena.ClientRect().ToOrigin(), cwin.Chx{Ch: ' ', Attr: cwin.Attr{}})
	// Vertical separators.
	for c := 1; c < n; c++ {
		x := c*(xscale+1) - 1
		attr := attrGridThin
		ch := '│'
		if c%box == 0 {
			attr = attrGridThick
			ch = '║'
		}
		m.winArena.FillClient(cwin.Rect{X: x, Y: 0, W: 1, H: winArenaH}, cwin.Chx{Ch: ch, Attr: attr})
	}
	// Horizontal separators.
	for r := 1; r < n; r++ {
		y := r*(yscale+1) - 1
		attr := attrGridThin
		ch := '─'
		if r%box == 0 {
			attr = attrGridThick
			ch = '═'
		}
		for x := 0; x < winArenaW; x++ {
			cur := m.winArena.GetClient(x, y)
			out := ch
			if cur.Ch == '│' || cur.Ch == '║' {
				if r%box == 0 && x%((xscale+1)*box) == (xscale+1)*box-1 {
					out = '╬'
				} else if r%box == 0 {
					out = '╪'
				} else if cur.Ch == '║' {
					out = '╫'
				} else {
					out = '┼'
				}
			}
			attrUse := attr
			if out == '╬' || out == '╪' || out == '╫' || cur.Ch == '║' {
				attrUse = attrGridThick
			}
			m.winArena.PutClient(x, y, cwin.Chx{Ch: out, Attr: attrUse})
		}
	}
}

// cellWrong is true for a user-entered digit that conflicts with peers
// or does not match the unique solution.
func (m *myGame) cellWrong(r, c int) bool {
	if m.given[r][c] {
		return false
	}
	v := m.play[r][c]
	if v == 0 {
		return false
	}
	if v != m.solution[r][c] {
		return true
	}
	return m.play.conflicts(r, c, v)
}

func (m *myGame) drawDigits() {
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			ox, oy := cellOrigin(r, c)
			v := m.play[r][c]
			ch := '·'
			attr := attrEmpty
			wrong := m.cellWrong(r, c)
			cursor := r == m.curR && c == m.curC
			if v != 0 {
				ch = rune('0' + v)
				if m.given[r][c] {
					attr = attrGiven
				} else if wrong {
					attr = attrWrong
				} else {
					attr = attrUser
				}
			}
			if cursor {
				if wrong {
					attr = attrWrongCursor
				} else {
					attr = attrCursor
					if v == 0 {
						ch = '·'
					}
				}
			}
			// Center digit in the 3-wide cell.
			m.winArena.PutClient(ox, oy, cwin.Chx{Ch: ' ', Attr: attr})
			m.winArena.PutClient(ox+1, oy, cwin.Chx{Ch: ch, Attr: attr})
			m.winArena.PutClient(ox+2, oy, cwin.Chx{Ch: ' ', Attr: attr})
		}
	}
}
