package binarysys

import (
	"math"

	decimalsys "github.com/John-Dembaremba/number_systems/decimal_sys"
)

// BinaryToDecimal converts a binary number represented as a string into
// its decimal (base-10) integer equivalent.
//
// The function iterates over each bit in the binary string from left to right.
// For each bit:
//
//   - pnum represents the positional number (0 or 1) at the current position
//   - maxPSW represents the maximum position weight (2^n) for the current bit
//   - psNum is calculated as pnum multiplied by 2 raised to maxPSW
//   - decNum accumulates the sum of all positional values
//
// The position weight (maxPSW) is decremented on each iteration to reflect
// movement from the most significant bit to the least significant bit.
//
// If binNum is "0", the function returns 0.
//
// Example:
//   BinaryToDecimal("1101") returns 13
func BinaryToDecimal(binNum string)(int){
	if binNum == "0"{
		return 0
	}

	maxPSW := len(binNum) - 1
	decNum := 0
	for _,r := range binNum{
		pnum := int(r - '0')
		psNum := pnum*int(math.Pow(2, float64(maxPSW)))
		decNum = decNum + psNum
		maxPSW = maxPSW - 1
		
	}
	return decNum
}

func BinaryToHex(binNum string)(string, error){
	if binNum == "0"{
		return "0", nil
	}

	dc := BinaryToDecimal(binNum)
	hx, err := decimalsys.DecimalToHexDecimal(dc)
	if err != nil{
		return "0", nil
	}
	return hx, nil
}