package encryption

import (
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

/*
	Something I made purely for fun.
*/

type Big uint64

func Reverse(r []interface{}) (rev []interface{}) {
	for i := len(r) - 1; i >= 0; i-- {
		rev = append(rev, r[i])
	}

	return
}

func CaesarShiftLeft(n *[]Big, shifts int) {
	deref := *n

	if len(deref) <= 1 {
		return
	}

	for shift := 0; shift < shifts; shift++ {
		first := deref[0]
		for i := 0; i < len(deref)-1; i++ {
			deref[i] = deref[i+1]
		}
		deref[len(deref)-1] = first
	}
}

func Encrypt(message string) string {
	var (
		Shifted []Big
		Parsed  []byte = []byte(message)
		Epoch   int64  = 2e10
		Time    int64  = time.Now().Unix()
	)

	for _, b := range Parsed {
		Shifted = append(Shifted, Big(b^2))
	}

	reversed := Reverse(interfaceSlice(Shifted))

	for i, v := range reversed {
		Shifted[i] = v.(Big)
	}

	CaesarShiftLeft(&Shifted, func() (n int) {
		for _, b := range Shifted {
			n += int(b)
		}

		// Skip extra steps
		return n % len(Shifted)
	}())

	for i, b := range Shifted {
		if b%2 == 0 {
			Shifted[i] -= 1
		} else {
			Shifted[i] += 1
		}
	}

	for i, b := range Shifted {
		Shifted[i] = b << Big((len(Shifted)&2)|len(Shifted))
	}

	var Encoded = strings.Builder{}

	Encoded.WriteString("aran[")

	for i, part := range Shifted {
		fmt.Println(int64(part) + (Time - Epoch))
		p := fmt.Sprint(int64(part) + (Time - Epoch))

		p = strings.ReplaceAll(fmt.Sprint(p), "-", "N")

		Encoded.WriteString(fmt.Sprint(p) + func() string {
			if i+1 != len(Shifted) {
				return "-"
			}

			return ""
		}())
	}

	Encoded.WriteString("].enc(" + fmt.Sprint(Time-Epoch) + ")")

	return base64.StdEncoding.EncodeToString([]byte(Encoded.String()))
}

func interfaceSlice(slice []Big) []interface{} {
	result := make([]interface{}, len(slice))

	for i, v := range slice {
		result[i] = v
	}

	return result
}
