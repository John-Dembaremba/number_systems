package test

import (
	"testing"

	binarysys "github.com/John-Dembaremba/number_systems/binary_sys"
)

func TestBinaryToDecimal(t *testing.T) {
	testCases := []struct{
		name string
		binNum string
		decNum int
	}{
		{
			name: "1011010 to decimal number",
			binNum: "1011010",
			decNum: 90,

		},
		{
			name: "101010011 to decimal number",
			binNum: "101010011",
			decNum: 339,

		},
	}

	for _, tc := range testCases{
		t.Run(tc.name, func(t *testing.T) {
			dn := binarysys.BinaryToDecimal(tc.binNum)

			if dn != tc.decNum{
				t.Errorf("expected %v, got %v", tc.decNum, dn)
			}
		})
	}
}

func TestBinaryToHex(t *testing.T) {
	testCases := []struct{
		name string
		binNum string
		expectedHex string
	}{
		{
			name: "1111100010100 to hex",
			binNum: "1111100010100",
			expectedHex: "1F14",
		},
		{
			name: "1101111110 to hex",
			binNum: "1101111110",
			expectedHex: "37E",
		},
	}

	for _, tc := range testCases{
		t.Run(tc.name, func(t *testing.T) {
			hx, err := binarysys.BinaryToHex(tc.binNum)
			if err != nil{
				t.Errorf("expected no error, got %v", err)
			}

			if hx != tc.expectedHex{
				t.Errorf("expected %v, got %v", tc.expectedHex, hx)
			}
		})
	}
}