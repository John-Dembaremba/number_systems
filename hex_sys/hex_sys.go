package hexsys

import (
	"errors"
	"math"
	"strings"
	"unicode"
)

var HexLetters [6]string = [6]string{"A", "B", "C", "D", "E", "F"}

func DecimalToHexLetter(decNum int)(string, error){
	m := make(map[int]string)
	hxl := HexLetters
	m[10] = hxl[0]
	m[11] = hxl[1]
	m[12] = hxl[2]
	m[13] = hxl[3]
	m[14] = hxl[4]
	m[15] = hxl[5]

	for key, value := range m{
		if key == decNum{
			return value, nil
		}
	}
	return "", errors.New("invalid hex decimal representation")
}

func HexLetterToDecimal(hexL string)(int, error){
	m := make(map[int]string)
	hxl := HexLetters
	m[10] = hxl[0]
	m[11] = hxl[1]
	m[12] = hxl[2]
	m[13] = hxl[3]
	m[14] = hxl[4]
	m[15] = hxl[5]

	for key, value := range m{
		if value == strings.ToUpper(hexL){
			return key, nil
		}
	}
	return 0, errors.New("invalid hex decimal representation")
}

func HexToDecimal(hexNum string)(int, error){
	maxPSW := len(hexNum) - 1
	decNum := 0

	for _, runeDigit := range hexNum{
		var dg int
		if unicode.IsLetter(runeDigit){
			dc, err := HexLetterToDecimal(string(runeDigit))
			if err != nil{
				return 0, err
			}
			dg = dc 
		}else{
			dg = int(runeDigit - '0')
		}
		
		num := dg * int(math.Pow(16, float64(maxPSW)))
		decNum = decNum + num
		maxPSW = maxPSW - 1
	}
	return decNum, nil
}

