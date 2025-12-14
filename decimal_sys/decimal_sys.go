package decimalsys

import (
	"strconv"

	hexsys "github.com/John-Dembaremba/number_systems/hex_sys"
)

// Divider performs integer division and returns both the quotient and remainder.
//
// dividend is the number being divided.
// divisor is the number used to divide the dividend.
//
// The function returns:
//   - quotient: the result of integer division
//   - remainder: the remainder after division
func Divider(dividend, divisor int)(quotient int, remainder int){
	return dividend / divisor, dividend % divisor
}

// DecimalToBinary converts a decimal (base-10) integer into its binary
// (base-2) string representation.
//
// The function repeatedly divides the dividend by 2 and collects the
// remainder at each step. Each remainder represents a binary digit.
// The binary string is constructed by prepending each remainder, since
// the least significant bit is produced first.
//
// If dividend is 0, the function returns "0".
//
// Example:
//   DecimalToBinary(13) returns "1101"
func DecimalToBinary(dividend int)(string, error){
	if dividend == 0{
		return "0", nil
	}

	quotient := dividend
	binary := ""

	for quotient > 0{
		q, r := Divider(quotient, 2)
		quotient = q
		binary = strconv.Itoa(r) + binary
	}
	return binary, nil
}

func DecimalToHexDecimal(decNum int)(string, error){
	if decNum == 0{
		return "0", nil
	}

	quotient := decNum
	hex := ""

	for quotient > 0{
		q, r := Divider(quotient, 16)
		quotient = q
		if r > 10{
			hr, err := hexsys.DecimalToHexLetter(r)
			if err != nil{
				return "", err
			}
			hex = hr + hex
		}else{
			hex = strconv.Itoa(r)+hex
		}
	} 
	return hex, nil
}