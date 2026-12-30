// Code: MIT License.
//
// PICOGO mascot: CC BY 4.0.
// Pixel-art adaptation of the Go Gopher
// originally designed by Renee French.
// https://go.dev/blog/gopher
// https://creativecommons.org/licenses/by/4.0/

// Draw the PICOGO logo on the Apple IIe GR screen.
package main

import "toy"

// Each directive contributes one row of 32 palette indices.
//
//picogo:string "06666666666666666666666666666660"
//picogo:string "76666000066666666666666000066667"
//picogo:string "66660FFFF06666666666660FFFF06666"
//picogo:string "6660000FFF066666666660000FFF0666"
//picogo:string "6600F000FFF06666666600F000FFF066"
//picogo:string "60F00000FFFF06666660F00000FFFF06"
//picogo:string "60F000F0FFFF06666660F000F0FFFF06"
//picogo:string "60FF000FFFFF06666660FF000FFFFF06"
//picogo:string "605FFFFFFFFF06666660FFFFFFFFF506"
//picogo:string "605FFFFFFFF5066666605FFFFFFFF506"
//picogo:string "670FFFFFFFF0666666660FFFFFFF5076"
//picogo:string "66055FFFF50766000066705FFFF55066"
//picogo:string "66700555507600550000670555500766"
//picogo:string "666770000760D000000D067000077666"
//picogo:string "66666777760DD000000DD06777766666"
//picogo:string "6666666660DDDD0000DDDD0666666666"
//picogo:string "6666666660DDDDD00DDDD80666666666"
//picogo:string "66666666608DDD8008DD880666666666"
//picogo:string "66666666670888000088807666666666"
//picogo:string "66666666667000500500076666666666"
//picogo:string "66666666666720F00F02766666666666"
//picogo:string "66666666666660F00F06666666666667"
//picogo:string "76666666666667000076666666666667"
//picogo:string "76666666666666777766666666666677"
var logo []uint8

func main() {
	toy.Gr()
	var offset uint16
	for y := uint8(0); y < 24; y++ {
		for x := uint8(0); x < 32; x++ {
			color := logo[offset]
			if color <= '9' {
				color -= '0'
			} else {
				color = color - 'A' + 10
			}
			toy.Color(color)
			toy.Plot(x, y)
			offset++
		}
	}
}
