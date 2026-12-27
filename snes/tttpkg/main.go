package main

import "toy"

const (
	cross  uint8 = 1
	circle uint8 = 2
	draw   uint8 = 3
)

//picogo:tinyscore "1~~3~~5~~1'~~5~~1'"
var correct toy.Melody

//picogo:readonly
var cellX = [9]uint8{4, 11, 18, 4, 11, 18, 4, 11, 18}

//picogo:readonly
var cellY = [9]uint8{4, 4, 4, 11, 11, 11, 18, 18, 18}

//picogo:readonly
var lines = [24]uint8{
	0, 1, 2, 3, 4, 5, 6, 7, 8,
	0, 3, 6, 1, 4, 7, 2, 5, 8,
	0, 4, 8, 2, 4, 6,
}

//picogo:readonly
var markRows = [12]uint8{0, 0, 0, 5, 2, 5, 7, 5, 7, 7, 0, 7}

//picogo:readonly
var markColors = [4]uint8{0, 9, 7, 15}

var board [9]uint8

func drawBoard() {
	toy.Clear()
	toy.Color(5)
	toy.Vline(7, 1, 21)
	toy.Vline(14, 1, 21)
	toy.Hline(1, 21, 7)
	toy.Hline(1, 21, 14)
}

func drawMark(x, y, mark uint8) {
	start := mark + mark + mark
	for row := uint8(0); row < 3; row++ {
		bits := markRows[start+row]
		for column := uint8(0); column < 3; column++ {
			color := uint8(0)
			if bits&4 != 0 {
				color = markColors[mark]
			}
			toy.Color(color)
			toy.Plot(x+column-1, y+row-1)
			bits <<= 1
		}
	}
}

func drawResult(mark uint8, finished bool) {
	drawMark(27, 10, mark)
	if finished {
		toy.Color(15)
		toy.Hline(25, 29, 8)
		toy.Hline(25, 29, 12)
		toy.Vline(25, 9, 11)
		toy.Vline(29, 9, 11)
	}
}

func drawCursor(cell, color uint8) {
	toy.Color(color)
	x := cellX[cell]
	toy.Hline(x-1, x+1, cellY[cell]+2)
}

func won(player uint8) bool {
	for line := uint8(0); line < 24; line += 3 {
		if board[lines[line]] == player && board[lines[line+1]] == player && board[lines[line+2]] == player {
			return true
		}
	}
	return false
}

func winningCell(player uint8) uint8 {
	for cell := uint8(0); cell < 9; cell++ {
		if board[cell] == 0 {
			board[cell] = player
			wins := won(player)
			board[cell] = 0
			if wins {
				return cell
			}
		}
	}
	return 9
}

func computerMove(empty uint8) uint8 {
	if cell := winningCell(circle); cell < 9 {
		return cell
	}
	if cell := winningCell(cross); cell < 9 {
		return cell
	}
	choice := toy.Rand(empty)
	// Bounded: empty > 0 here, so the choice-th empty cell always exists before cell 9.
	for cell := uint8(0); cell < 9; cell++ {
		if board[cell] == 0 {
			if choice == 0 {
				return cell
			}
			choice--
		}
	}
	return 9
}

func readKey() uint8 {
	key := toy.Key()
	for toy.InKey() != 0 {
	}
	if key == 13 {
		return 'z'
	}
	return key | 0x20
}

func moveCursor(cell, key uint8) uint8 {
	switch key {
	case 'w':
		if cell >= 3 {
			return cell - 3
		}
	case 's':
		if cell < 6 {
			return cell + 3
		}
	case 'a':
		if cellX[cell] != 4 {
			return cell - 1
		}
	case 'd':
		if cellX[cell] != 18 {
			return cell + 1
		}
	}
	return cell
}

func placeMark(cell, player uint8) {
	board[cell] = player
	drawMark(cellX[cell], cellY[cell], player)
}

func playRound() uint8 {
	for cell := uint8(0); cell < 9; cell++ {
		board[cell] = 0
	}
	drawBoard()
	drawResult(cross, false)
	cell := uint8(4)
	drawCursor(cell, 15)

	for empty := uint8(9); ; {
		key := readKey()
		if key == 'z' && board[cell] == 0 {
			placeMark(cell, cross)
			empty--
			if won(cross) {
				return cross
			}
			if empty == 0 {
				return draw
			}
			placeMark(computerMove(empty), circle)
			empty--
			if won(circle) {
				return circle
			}
		}
		next := moveCursor(cell, key)
		if next != cell {
			drawCursor(cell, 0)
			cell = next
			drawCursor(cell, 15)
		}
	}
}

func main() {
	toy.Gr()
	for {
		winner := playRound()
		drawResult(winner, true)
		if winner == cross {
			toy.PlayOnce(correct)
		}
		for readKey() != 'z' {
		}
	}
}
