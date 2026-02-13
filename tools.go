package toolkit

import (
	"crypto/rand"
)

const randomStringSource = "+abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_+"

// Tools is the type used to instatiate this module any variable of this type will have access all the methods  with the receiver
type Tools struct{}

func (t *Tools) RandomString(n int) string {
	s, r := make([]rune, n), []rune(randomStringSource)
	//fmt.Print(s, r)
	for i := range s {
		//fmt.Printf("value of r and  len(r) %v %v", r, len(r))
		p, _ := rand.Prime(rand.Reader, len(r))
		//fmt.Println("value of p :", p)
		x, y := p.Uint64(), uint64(len(r))
		//fmt.Println("value of x and y :", x, y)
		s[i] = r[x%y]
		//fmt.Println("value of s ", s[i])

	}
	return string(s)
}
