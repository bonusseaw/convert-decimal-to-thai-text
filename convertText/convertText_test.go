package convertText

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestConvertDecimalToThaiText(t *testing.T) {
	tests := []struct {
		name           string
		input          decimal.Decimal
		expectedResult string
	}{
		{
			name:           "Success || zero value",
			input:          decimal.NewFromFloat(0),
			expectedResult: "ศูนย์บาทถ้วน",
		},
		{
			name:           "Success || single digit",
			input:          decimal.NewFromFloat(1),
			expectedResult: "หนึ่งบาทถ้วน",
		},
		{
			name:           "Success || tens without prefix (สิบ ไม่มี หนึ่ง นำหน้า)",
			input:          decimal.NewFromFloat(10),
			expectedResult: "สิบบาทถ้วน",
		},
		{
			name:           "Success || ยี่สิบ (ไม่ใช่ สองสิบ)",
			input:          decimal.NewFromFloat(20),
			expectedResult: "ยี่สิบบาทถ้วน",
		},
		{
			name:           "Success || เอ็ด when tens > 0",
			input:          decimal.NewFromFloat(21),
			expectedResult: "ยี่สิบเอ็ดบาทถ้วน",
		},
		{
			name:           "Success || เอ็ด when hasPrefix true",
			input:          decimal.NewFromFloat(101),
			expectedResult: "หนึ่งร้อยเอ็ดบาทถ้วน",
		},
		{
			name:           "Success || example from requirements #1",
			input:          decimal.NewFromFloat(1234),
			expectedResult: "หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน",
		},
		{
			name:           "Success || example from requirements #2 with สตางค์",
			input:          decimal.NewFromFloat(33333.75),
			expectedResult: "สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์",
		},
		{
			name:           "Success || ล้าน",
			input:          decimal.NewFromFloat(1000000),
			expectedResult: "หนึ่งล้านบาทถ้วน",
		},
		{
			name:           "Success || ล้านล้าน",
			input:          decimal.NewFromFloat(1000000000000),
			expectedResult: "หนึ่งล้านล้านบาทถ้วน",
		},
		{
			name:           "Success || integer zero with fractional part",
			input:          decimal.NewFromFloat(0.25),
			expectedResult: "ศูนย์บาทยี่สิบห้าสตางค์",
		},
		{
			name:           "Success || fractional part is สตางค์ single digit",
			input:          decimal.NewFromFloat(100.05),
			expectedResult: "หนึ่งร้อยบาทห้าสตางค์",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertDecimalToThaiText(tt.input)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestConvertTensAndUnitsToThaiText(t *testing.T) {
	tests := []struct {
		name           string
		number         int64
		hasPrefix      bool
		expectedResult string
	}{
		{
			name:           "Success || หนึ่ง when no prefix and no tens",
			number:         1,
			hasPrefix:      false,
			expectedResult: "หนึ่ง",
		},
		{
			name:           "Success || เอ็ด when hasPrefix true",
			number:         1,
			hasPrefix:      true,
			expectedResult: "เอ็ด",
		},
		{
			name:           "Success || สิบ without หนึ่ง prefix",
			number:         10,
			hasPrefix:      false,
			expectedResult: "สิบ",
		},
		{
			name:           "Success || สิบเอ็ด (tens > 0 forces เอ็ด)",
			number:         11,
			hasPrefix:      false,
			expectedResult: "สิบเอ็ด",
		},
		{
			name:           "Success || ยี่สิบ (ไม่ใช่ สองสิบ)",
			number:         20,
			hasPrefix:      false,
			expectedResult: "ยี่สิบ",
		},
		{
			name:           "Success || ยี่สิบเอ็ด",
			number:         21,
			hasPrefix:      false,
			expectedResult: "ยี่สิบเอ็ด",
		},
		{
			name:           "Success || regular tens",
			number:         50,
			hasPrefix:      false,
			expectedResult: "ห้าสิบ",
		},
		{
			name:           "Success || zero returns empty string",
			number:         0,
			hasPrefix:      false,
			expectedResult: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertTensAndUnitsToThaiText(tt.number, tt.hasPrefix)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}
