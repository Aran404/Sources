package client

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"log"
	"os"
	"time"
)

func LoopIntegrity(saved string) {
	for {
		if !CheckIntegrity(saved) {
			log.Fatal("integrity check failed")
		}
		
		time.Sleep(time.Millisecond * 10)
	}
}

func CheckIntegrity(saved string) bool {
	executable, err := os.Executable()

	if err != nil {
		log.Fatal(err)
	}

	hash, err := GetMD5(executable)

	if err != nil {
		log.Fatal(err)
	}

	return hash == saved
}

func GetMD5(path string) (string, error) {
	file, err := os.Open(path)

	if err != nil {
		return "", err
	}

	defer file.Close()

	hash := md5.New()

	_, err = io.Copy(hash, file)

	if err != nil {
		return "", err
	}

	bytes := hash.Sum(nil)
	signature := hex.EncodeToString(bytes)

	return signature, nil
}
