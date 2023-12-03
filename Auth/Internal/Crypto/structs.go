package crypto

import (
	"crypto/rsa"
	"hash"
)

type Private struct {
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey

	PrivateKeyBytes []byte
	PublicKeyBytes  []byte

	Key    string
	Hasher hash.Hash
}
