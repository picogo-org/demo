// Play Twinkle, Twinkle, Little Star through the PC Engine toy package.
package main

import "toy"

//picogo:tinyscore "1155665 0 4433221 0"
var star toy.Melody

func main() {
	toy.Play(star)
}
