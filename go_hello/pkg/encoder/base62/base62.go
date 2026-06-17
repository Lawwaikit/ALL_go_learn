package base62

import (
	"errors"
	"math"
)

const base = 62
const characterSet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func Encode(num uint64) string {
	if num == 0 {
		return string(characterSet[0])
	}
	var result []byte
	for num > 0 {
		remainder := num % base
		result = append(result, characterSet[remainder])
		num = num / base

	}
	//反转字节顺序
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return string(result)
}

func Decode(str string) (uint64, error) {
	var num uint64
	for _, char := range str {
		pos := findCharIndex(char)
		if pos == -1 {
			return 0, errors.New("invalid character")
		}
		if num > (math.MaxUint64-uint64(pos))/base {
			return 0, errors.New("value out of range")
		}
		num = num*base + uint64(pos)
	}
	return num, nil
}

func findCharIndex(c rune) int {
	for i, ch := range characterSet {
		if ch == c {
			return i
		}
	}
	return -1
}
