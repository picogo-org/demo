// Can Cat Catch? (CCC) pits a clockwise cat against a counterclockwise mouse.
package main

import "toy"

const (
	mouse   uint8 = 0
	cat     uint8 = 1
	keep    uint8 = 0
	inward  uint8 = 1
	outward uint8 = 2

	roadColor   uint8 = 0
	wallColor   uint8 = 2
	cheeseColor uint8 = 13
	mouseColor  uint8 = 12
	catColor    uint8 = wallColor // cat uses wall color to stand apart (NES/GBC/CT486-CGA)

	mazeRight  uint8 = 30
	mazeBottom uint8 = 22

	// Cat lane-change triggers on the top edge: inward at the x=22 gap
	// on lane 0, outward at the x=9 gap on lane 1 (see drawMaze gaps).
	catInwardX  uint8 = 22
	catInwardY  uint8 = 1
	catOutwardX uint8 = 9
	catOutwardY uint8 = 3
)

var runnerX, runnerY, runnerLane [2]uint8
var runnerLaneLocked [2]uint8
var cheese [96]uint8
var remaining uint16

//picogo:tinyscore "1~3~5~1'"
var mouseWinTune toy.Melody

//picogo:tinyscore "5~3~2~1"
var catWinTune toy.Melody

func cheeseIndex(x, y uint8) uint8 {
	return y<<2 | x>>3
}

func cheeseMask(x uint8) uint8 {
	return uint8(1) << (x & 7)
}

func eatCheese(x, y uint8) {
	index := cheeseIndex(x, y)
	mask := cheeseMask(x)
	if cheese[index]&mask != 0 {
		cheese[index] &^= mask
		remaining--
	}
}

func queueRoad(slot, x, y uint8) {
	color := roadColor
	if cheese[cheeseIndex(x, y)]&cheeseMask(x) != 0 {
		color = cheeseColor
	}
	toy.SetSpritePixel(slot, x, y, color)
}

func addCheese(x, y uint8) {
	cheese[cheeseIndex(x, y)] |= cheeseMask(x)
	remaining++
	toy.Plot(x, y)
}

func drawMaze() {
	toy.Clear()
	var i uint8 //picogo:fast
	for i = 0; i < 96; i++ {
		cheese[i] = 0
	}
	remaining = 0
	for edge := uint8(0); edge <= 6; edge += 2 {
		toy.Color(wallColor)
		toy.Hline(edge, mazeRight-edge, edge)
		toy.Hline(edge, mazeRight-edge, mazeBottom-edge)
		toy.Vline(edge, edge, mazeBottom-edge)
		toy.Vline(mazeRight-edge, edge, mazeBottom-edge)
		if edge == 2 || edge == 4 {
			toy.Color(roadColor)
			toy.Plot(9, edge)
			toy.Plot(22, edge)
			toy.Plot(9, mazeBottom-edge)
			toy.Plot(22, mazeBottom-edge)
			toy.Plot(edge, 8)
			toy.Plot(edge, 15)
			toy.Plot(mazeRight-edge, 8)
			toy.Plot(mazeRight-edge, 15)
		}
	}
	toy.Color(cheeseColor)
	for edge := uint8(1); edge <= 5; edge += 2 {
		for x := edge; x <= mazeRight-edge; x += 2 {
			addCheese(x, edge)
			addCheese(x, mazeBottom-edge)
		}
		for y := edge + 2; y < mazeBottom-edge; y += 2 {
			addCheese(edge, y)
			addCheese(mazeRight-edge, y)
		}
	}
}

func drawRunners() {
	toy.SetSpritePixel(2, runnerX[mouse], runnerY[mouse], mouseColor)
	toy.SetSpritePixel(3, runnerX[cat], runnerY[cat], catColor)
	toy.UpdateSprite()
}

// changeLane crosses the gap between two neighboring lane centerlines.
func changeLane(runner, request uint8) bool {
	if runnerLaneLocked[runner] != 0 {
		return false
	}
	lane := runnerLane[runner]
	edge := 1 + lane + lane
	x := runnerX[runner]
	y := runnerY[runner]

	// Inward moves toward the maze center, outward away from it; the
	// sign flips between the top/bottom and left/right edges.
	if (x == 9 || x == 22) && y == edge {
		if request == outward {
			y -= 2
		} else {
			y += 2
		}
	} else if (x == 9 || x == 22) && y == mazeBottom-edge {
		if request == outward {
			y += 2
		} else {
			y -= 2
		}
	} else if (y == 8 || y == 15) && x == edge {
		if request == outward {
			x -= 2
		} else {
			x += 2
		}
	} else if (y == 8 || y == 15) && x == mazeRight-edge {
		if request == outward {
			x += 2
		} else {
			x -= 2
		}
	} else {
		return false
	}
	if request == keep || (request == inward && lane == 2) || (request == outward && lane == 0) {
		return false
	}
	// Keep the junction closed to new requests until two forward steps.
	runnerLaneLocked[runner] = 2
	runnerX[runner] = x
	runnerY[runner] = y
	if request == inward {
		runnerLane[runner]++
	} else {
		runnerLane[runner]--
	}
	return true
}

func advance(runner uint8) {
	edge := 1 + runnerLane[runner] + runnerLane[runner]
	x := runnerX[runner]
	y := runnerY[runner]
	// On the top edge, the mouse runs left and the cat runs right.
	// Runners only travel on lane centerlines and changeLane only switches
	// lanes at gaps, so the final else covers the right (mouse) / left (cat)
	// edge going up; any other position here would mean a lane invariant bug.
	if runner == mouse {
		if y == edge && x > edge {
			x--
		} else if x == edge && y < mazeBottom-edge {
			y++
		} else if y == mazeBottom-edge && x < mazeRight-edge {
			x++
		} else if x == mazeRight-edge && y > edge {
			y-- // right edge going up
		}
		// Any other position breaks the lane invariant; hold still
		// rather than silently drifting off-lane.
	} else {
		if y == edge && x < mazeRight-edge {
			x++
		} else if x == mazeRight-edge && y < mazeBottom-edge {
			y++
		} else if y == mazeBottom-edge && x > edge {
			x--
		} else if x == edge && y > edge {
			y-- // left edge going up
		}
		// Any other position breaks the lane invariant; hold still
		// rather than silently drifting off-lane.
	}
	runnerX[runner] = x
	runnerY[runner] = y
	if runnerLaneLocked[runner] != 0 {
		runnerLaneLocked[runner]--
	}
}

func moveCat() {
	request := keep
	if runnerX[cat] == catInwardX && runnerY[cat] == catInwardY {
		request = inward
	} else if runnerX[cat] == catOutwardX && runnerY[cat] == catOutwardY {
		request = outward
	}
	if !changeLane(cat, request) {
		advance(cat)
	}
}

// A/D queue a switch at the next usable gap. Poll throughout the frame delay.
func waitFrame(request uint8) uint8 {
	var tick uint8  //picogo:fast
	var delay uint8 //picogo:fast
	for tick = 0; tick < 30; tick++ {
		key := toy.InKey() | 0x20 // 0x20 folds 'A'/'D' to 'a'/'d' (case-insensitive)
		if key == 'a' {
			request = inward
		} else if key == 'd' {
			request = outward
		}
		for delay = 0; delay < 72; delay++ {
		}
	}
	return request
}

func playRound() bool {
	drawMaze()
	runnerX[mouse] = 15
	runnerY[mouse] = mazeBottom - 1
	runnerLane[mouse] = 0
	runnerLaneLocked[mouse] = 0
	runnerX[cat] = 15
	runnerY[cat] = 3
	runnerLane[cat] = 1
	runnerLaneLocked[cat] = 0
	eatCheese(runnerX[mouse], runnerY[mouse])
	drawRunners()

	request := keep
	skipCat := false
	for {
		request = waitFrame(request)
		px := runnerX[mouse]
		py := runnerY[mouse]
		cx := runnerX[cat]
		cy := runnerY[cat]
		if runnerLaneLocked[mouse] != 0 {
			advance(mouse)
		} else if changeLane(mouse, request) {
			request = keep
		} else {
			// Not at a usable gap (or request invalid there): keep the
			// request queued for the next gap; advance one step.
			advance(mouse)
		}
		if !skipCat {
			moveCat()
		}
		skipCat = !skipCat
		queueRoad(0, px, py)
		queueRoad(1, cx, cy)
		drawRunners()

		// A shared tile or a head-on swap means the cat caught the mouse.
		if runnerX[mouse] == runnerX[cat] && runnerY[mouse] == runnerY[cat] {
			return false
		}
		if runnerX[mouse] == cx && runnerY[mouse] == cy && runnerX[cat] == px && runnerY[cat] == py {
			return false
		}
		eatCheese(runnerX[mouse], runnerY[mouse])
		if remaining == 0 {
			return true
		}
	}
}

func showResult(mouseWon bool) {
	if mouseWon {
		toy.Color(mouseColor)
		toy.Line(12, 11, 15, 14)
		toy.Line(15, 14, 20, 9)
		toy.PlayOnce(mouseWinTune)
	} else {
		toy.Color(catColor)
		toy.Line(13, 9, 18, 14)
		toy.Line(18, 9, 13, 14)
		toy.PlayOnce(catWinTune)
	}
	for toy.InKey() != 0 {
	}
	for {
		key := toy.Key()
		if key == 'z' || key == 'Z' || key == 13 {
			return
		}
	}
}

func main() {
	toy.Gr()
	for {
		showResult(playRound())
	}
}
