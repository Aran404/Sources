// https://gist.github.com/miguelmota/3ea9286bd1d3c2a985b67cac4ba2130a

package crypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"log"
)

const (
	BitSize = 2048 // Industry Standard
)

func NewKeyPair() (hasher *Private, err error) {
	hasher = new(Private)

	private, err := rsa.GenerateKey(rand.Reader, int(BitSize))

	if err != nil {
		return
	}

	hasher.PrivateKey = private
	hasher.PublicKey = &private.PublicKey

	return
}

func LoadKeyPair(private, public []byte) (hasher *Private, err error) {
	hasher = new(Private)

	if private == nil || public == nil {
		return nil, errors.New("nil values are not allowed")
	}

	privateKey, err := BytesToPrivateKey(private)

	if err != nil {
		log.Fatal(err)
	}

	publicKey, err := BytesToPublicKey(public)

	if err != nil {
		log.Fatal(err)
	}

	hasher.PrivateKey = privateKey
	hasher.PublicKey = publicKey

	return
}

func BytesToPrivateKey(priv []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(priv)

	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	if block.Headers["Proc-Type"] == "4,ENCRYPTED" {
		if block.Headers["DEK-Info"] == "" {
			return nil, errors.New("missing DEK-Info in encrypted PEM block")
		}

		b, err := x509.DecryptPEMBlock(block, nil)

		if err != nil {
			return nil, err
		}

		block.Bytes = b
		block.Headers = nil
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)

	if err != nil {
		return nil, err
	}

	return key, nil
}

func BytesToPublicKey(pub []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pub)

	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	if block.Headers["Proc-Type"] == "4,ENCRYPTED" {
		if block.Headers["DEK-Info"] == "" {
			return nil, errors.New("missing DEK-Info in encrypted PEM block")
		}

		b, err := x509.DecryptPEMBlock(block, nil)

		if err != nil {
			return nil, err
		}

		block.Bytes = b
		block.Headers = nil
	}

	ifc, err := x509.ParsePKIXPublicKey(block.Bytes)

	if err != nil {
		return nil, err
	}

	key, ok := ifc.(*rsa.PublicKey)

	if !ok {
		return nil, errors.New("parsed key is not an RSA public key")
	}

	return key, nil
}

func (p *Private) PrivToBytes() []byte {
	private := pem.EncodeToMemory(
		&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: x509.MarshalPKCS1PrivateKey(p.PrivateKey),
		},
	)

	p.PrivateKeyBytes = private

	return private
}

func (p *Private) PubToBytes() ([]byte, error) {
	pubASN1, err := x509.MarshalPKIXPublicKey(p.PublicKey)

	if err != nil {
		return nil, err
	}

	public := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PUBLIC KEY",
		Bytes: pubASN1,
	})

	p.PublicKeyBytes = public

	return public, nil
}

// Public Key
func (p *Private) Encrypt(msg []byte) ([]byte, error) {
	hash := sha512.New()

	ciphertext, err := rsa.EncryptOAEP(hash, rand.Reader, p.PublicKey, msg, nil)

	if err != nil {
		return nil, err
	}

	return ciphertext, nil
}

// Private Key
func (p *Private) Decrypt(msg []byte) ([]byte, error) {
	hash := sha512.New()

	plaintext, err := rsa.DecryptOAEP(hash, rand.Reader, p.PrivateKey, msg, nil)

	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

func (p *Private) SignPayload(msg []byte) ([]byte, error) {
	hashed := sha512.Sum512(msg)

	signature, err := rsa.SignPKCS1v15(rand.Reader, p.PrivateKey, crypto.SHA512, hashed[:])

	if err != nil {
		return nil, err
	}

	return signature, nil
}

func (p *Private) VerifyPayload(signature string, payload []byte) bool {
	hashed := sha512.Sum512(payload)

	err := rsa.VerifyPKCS1v15(p.PublicKey, crypto.SHA512, hashed[:], []byte(signature))

	return err == nil
}
