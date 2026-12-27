// Diagonal color bars through the Apple IIe toy package.
package main

import "toy"

func main() {
	toy.Gr()
	toy.Clear()

	var color uint8 = 1
	for {
		// Each diagonal has a constant x+y, from the top left to the bottom right.
		var diagonal uint8 //picogo:fast
		for diagonal = 0; diagonal <= 54; diagonal++ {
			left := uint8(0)
			if diagonal > 23 {
				left = diagonal - 23
			}
			right := diagonal
			if right > 31 {
				right = 31
			}

			toy.Color(color)
			toy.Line(left, diagonal-left, right, diagonal-right)
			color++
			if color == 16 {
				color = 1
			}

			// Frame pacing delay: busy-wait so each diagonal stays visible.
			var delay uint16
			for delay = 0; delay < 600; delay++ {
			}
		}
	}
}
