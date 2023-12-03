package main

import (
	"fmt"

	crypto "github.com/Aran404/auth-poc/Internal/Crypto"
)

func main() {
	a, _ := crypto.NewKeyPair()
	b := a.PrivToBytes()
	c, _ := a.PubToBytes()
	fmt.Println(b, c)
	fmt.Println(crypto.LoadKeyPair(b, c))
}
