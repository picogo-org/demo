package main

import "toy"

//picogo:tinyscore "1~~3~~5~~1'~~5~~1'"
var correct toy.Melody

// Each row of a digit uses three bits.
//
//picogo:readonly
var digitRows = [50]uint8{
	7, 5, 5, 5, 7,
	2, 6, 2, 2, 7,
	7, 1, 7, 4, 7,
	7, 1, 7, 1, 7,
	5, 5, 7, 1, 1,
	7, 4, 7, 1, 7,
	7, 4, 7, 5, 7,
	7, 1, 1, 1, 1,
	7, 5, 7, 5, 7,
	7, 5, 7, 1, 7,
}

func drawDigit(x, digit uint8) {
	color := digit + 1
	for row := uint8(0); row < 5; row++ {
		bits := digitRows[digit*5+row]
		for column := uint8(0); column < 3; column++ {
			toy.Color(0)
			if bits&4 != 0 {
				toy.Color(color)
			}
			toy.Plot(x+column, 4+row)
			bits <<= 1
		}
	}
}

func drawSmile() {
	toy.Color(0)
	for y := uint8(15); y <= 18; y++ {
		toy.Hline(14, 17, y)
	}
	toy.Color(13)
	toy.Hline(13, 18, 12)
	toy.Hline(13, 18, 21)
	toy.Vline(12, 13, 20)
	toy.Vline(19, 13, 20)
	toy.Plot(14, 15)
	toy.Plot(17, 15)
	toy.Plot(14, 17)
	toy.Plot(17, 17)
	toy.Hline(15, 16, 18)
}

// readKey consumes one press on controllers that report held buttons.
func readKey() uint8 {
	key := toy.Key()
	for toy.InKey() != 0 {
	}
	if key == 13 {
		return 'z'
	}
	return key
}

func increase(digit uint8) uint8 {
	if digit == 9 {
		return 0
	}
	return digit + 1
}

func decrease(digit uint8) uint8 {
	if digit == 0 {
		return 9
	}
	return digit - 1
}

func editAnswer(sum uint8) {
	var tens, ones uint8
	selected := uint8(1)
	for {
		drawDigit(22, tens)
		drawDigit(26, ones)
		toy.Color(0)
		toy.Hline(22, 28, 10)
		toy.Color(15)
		x := 22 + selected*4
		toy.Hline(x, x+2, 10)

		switch readKey() | 0x20 {
		case 'w':
			if selected == 0 {
				tens = increase(tens)
			} else {
				ones = increase(ones)
			}
		case 's':
			if selected == 0 {
				tens = decrease(tens)
			} else {
				ones = decrease(ones)
			}
		case 'a':
			selected = 0
		case 'd':
			selected = 1
		case 'z':
			if tens*10+ones == sum {
				return
			}
			toy.Color(1)
			toy.Line(14, 15, 17, 18)
			toy.Line(17, 15, 14, 18)
		}
	}
}

func main() {
	toy.Gr()
	for {
		left := toy.Rand(10)
		right := toy.Rand(10)
		toy.Clear()
		drawDigit(2, left)
		drawDigit(12, right)
		toy.Color(15)
		toy.Hline(7, 9, 6)
		toy.Vline(8, 5, 7)
		toy.Hline(17, 19, 5)
		toy.Hline(17, 19, 7)

		editAnswer(left + right)
		drawSmile()
		toy.PlayOnce(correct)
		readKey()
	}
}
