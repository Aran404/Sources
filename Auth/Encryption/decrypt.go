package encryption

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// Decrypt the Ceaser shift
func CaesarShiftRight(n *[]Big, shifts int) {
	deref := *n

	if len(deref) <= 1 {
		return
	}

	for shift := 0; shift < shifts; shift++ {
		last := deref[len(deref)-1]
		for i := len(deref) - 1; i > 0; i-- {
			deref[i] = deref[i-1]
		}
		deref[0] = last
	}
}

func Decrypt(encrypted string) string {
	std, _ := base64.StdEncoding.DecodeString(encrypted)
	encrypted = string(std)

	var (
		Decrypted    []byte
		Timestamp, _ = strconv.Atoi(strings.Split(strings.Split(encrypted, ".enc(")[1], ")")[0])
		Parsed       = strings.Split(strings.ReplaceAll(encrypted, "aran[", ""), "]")[0]
		Blocks       []Big
	)

	for _, b := range strings.Split(Parsed, "-") {
		var n int

		if strings.Contains(b, "N") {
			r := strings.ReplaceAll(b, "N", "-")
			n, _ = strconv.Atoi(r)
		} else {
			n, _ = strconv.Atoi(b)
		}

		Blocks = append(Blocks, Big(int64(n)-int64(Timestamp)))
	}

	for i, b := range Blocks {
		b = b >> Big((len(Blocks)&2)|len(Blocks))
		Blocks[i] = b

		if b%2 == 0 {
			Blocks[i] -= 1
		} else {
			Blocks[i] += 1
		}
	}

	CaesarShiftRight(&Blocks, func() (n int) {
		for _, b := range Blocks {
			n += int(b)
		}

		return n % len(Blocks)
	}())

	reversed := Reverse(interfaceSlice(Blocks))

	for i, v := range reversed {
		Blocks[i] = v.(Big)
	}

	for _, v := range Blocks {
		Decrypted = append(Decrypted, byte(v^2))
	}

	return string(Decrypted)
}
