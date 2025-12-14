package test

import (
	"testing"

	hexsys "github.com/John-Dembaremba/number_systems/hex_sys"
)

func TestHexToDecimal(t *testing.T) {
	testCases := []struct{
		name string
		hexNum string
		expectedDec int
	}{
		{
			name: "1F14 to decimal",
			hexNum: "1F14",
			expectedDec: 7956,
		},
		{
			name: "CD4 to decimal",
			hexNum: "CD4",
			expectedDec: 3284,
		},
	}

	for _, tc := range testCases{
		t.Run(tc.name, func(t *testing.T) {
			dn, err := hexsys.HexToDecimal(tc.hexNum)

			if err != nil{
				t.Errorf("expected no error, got %v", err)
			}

			if dn != tc.expectedDec{
				t.Errorf("expected %v, got %v\n", tc.expectedDec, dn)
			}
		})
	}
}
