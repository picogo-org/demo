package main

import "toy"

//picogo:string "PRIMES: "
var label []uint8

//picogo:readonly
var square []uint8 = []uint8{1, 4, 9, 16, 25, 36, 49, 64, 81, 100, 121, 144, 169, 196, 225}

//picogo:fast
func sqr(n uint8) uint8 {
	var i uint8 //picogo:fast
	for i = range 15 {
		if n < square[i] {
			break
		}
	}
	return i
}

func main() {
	var count uint8 = 1 //picogo:fast
	var n uint8 = 3     //picogo:fast

	toy.Text()

	for {
		var divisor uint8 = 3 //picogo:fast
		var prime = true      //picogo:fast
		limit := sqr(n)       //picogo:fast
		for divisor <= limit {
			if n%divisor == 0 {
				prime = false
				break
			}
			divisor += 2
		}
		if prime {
			count++
		}
		if n == 255 {
			break
		}
		n += 2
	}

	toy.PutStr(label)
	toy.PutUint8(count)
	toy.Show()
}
