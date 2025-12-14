package test

import (
	"testing"

	decimalsys "github.com/John-Dembaremba/number_systems/decimal_sys"
)

func TestDivider(t *testing.T) {
	testCases := []struct{
		name string
		dividend int
		divisor int
		wantedQuotient int
		wantedRemainder int
	}{
		{
			name: "divide 75 by 2",
			dividend: 75,
			divisor: 2,
			wantedQuotient: 37,
			wantedRemainder: int(1),
		},
		{
			name: "divide 1 by 2",
			dividend: 1,
			divisor: 2,
			wantedQuotient: 0,
			wantedRemainder: int(1),
		},
		{
			name: "divide 18 by 2",
			dividend: 18,
			divisor: 2,
			wantedQuotient: 9,
			wantedRemainder: int(0),
		},
		{
			name: "divide 7956 by 16",
			dividend: 7956,
			divisor: 16,
			wantedQuotient: 497,
			wantedRemainder: int(4),
		},
		{
			name: "divide 497 by 16",
			dividend: 497,
			divisor: 16,
			wantedQuotient: 31,
			wantedRemainder: int(1),
		},
		{
			name: "divide 31 by 16",
			dividend: 31,
			divisor: 16,
			wantedQuotient: 1,
			wantedRemainder: int(15),
		},
		{
			name: "divide 1 by 16",
			dividend: 1,
			divisor: 16,
			wantedQuotient: 0,
			wantedRemainder: int(1),
		},
	}

	for _, tc := range testCases{
		t.Run(tc.name, func(t *testing.T) {
			q, r := decimalsys.Divider(tc.dividend, tc.divisor)

			if q != tc.wantedQuotient{
				t.Errorf("expects quotient %v, got %v", tc.wantedQuotient, q)
			}

			if r != tc.wantedRemainder{
				t.Errorf("expect remainder %v, got %v", tc.wantedRemainder, r)
			}
		})
	}
}

func TestDecimalToBinary(t *testing.T) {
	testCases := []struct{
		name string
		dividend int
		expectedBinaryNum string
	}{
		{
			name: "0 to Binary",
			dividend: int(0),
			expectedBinaryNum: "0",
		},
		{
			name: "75 to Binary",
			dividend: int(75),
			expectedBinaryNum: "1001011",
		},
		{
			name: "339 to Binary",
			dividend: int(339),
			expectedBinaryNum: "101010011",
		},
		{
			name: "10 to Binary",
			dividend: int(10),
			expectedBinaryNum: "1010",
		},
		{
			name: "11 to Binary",
			dividend: int(11),
			expectedBinaryNum: "1011",
		},
		{
			name: "12 to Binary",
			dividend: int(12),
			expectedBinaryNum: "1100",
		},
		{
			name: "13 to Binary",
			dividend: int(13),
			expectedBinaryNum: "1101",
		},
		{
			name: "14 to Binary",
			dividend: int(14),
			expectedBinaryNum: "1110",
		},
	} 

	for _, tc := range testCases{
		t.Run(tc.name, func(t *testing.T) {
			bn, error := decimalsys.DecimalToBinary(tc.dividend)
			if bn != tc.expectedBinaryNum{
				t.Errorf("expected %v, got %v", tc.expectedBinaryNum, bn)
			}

			if error != nil{
				t.Errorf("expected no error, got %v", error)
			}
		})
	}
}

func TestDecimalToHexDecimal(t *testing.T) {
	testCases := []struct{
		name string
		decNum int
		expectedHexNum string
	}{
		{
			name: "7956 to hex",
			decNum: 7956,
			expectedHexNum: "1F14",
		},
		{
			name: "3284 to hex",
			decNum: 3284,
			expectedHexNum: "CD4",
		},
	}

	for _, tc := range testCases{
		t.Run(tc.name, func(t *testing.T) {
			hexNum, err := decimalsys.DecimalToHexDecimal(tc.decNum)
			
			if err != nil{
				t.Errorf("expected no error, got %v", err)
			}

			if hexNum != tc.expectedHexNum{
				t.Errorf("expected %v, got %v", tc.expectedHexNum, hexNum)
			}

		})
	}
}