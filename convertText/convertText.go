package convertText

import (
	"github.com/shopspring/decimal"
)

var numberToThaiText = []string{
	"ศูนย์",
	"หนึ่ง",
	"สอง",
	"สาม",
	"สี่",
	"ห้า",
	"หก",
	"เจ็ด",
	"แปด",
	"เก้า",
}

type position struct {
	value int64
	text  string
}

var positions = []position{
	{100000, "แสน"},
	{10000, "หมื่น"},
	{1000, "พัน"},
	{100, "ร้อย"},
}

func ConvertDecimalToThaiText(amount decimal.Decimal) string {
	integerPart := amount.IntPart()
	fractionalPart := amount.Sub(decimal.NewFromInt(integerPart)).Mul(decimal.NewFromInt(100)).IntPart()

	var thaiText string
	if integerPart == 0 {
		thaiText = numberToThaiText[0]
	} else {
		thaiText = convertIntegerToThaiText(integerPart)
	}

	if fractionalPart > 0 {
		thaiText += "บาท" + convertIntegerToThaiText(fractionalPart) + "สตางค์"
	} else {
		thaiText += "บาทถ้วน"
	}
	return thaiText
}

func convertIntegerToThaiText(number int64) string {
	var thaiText string

	if number >= 1000000 {
		thaiText += convertIntegerToThaiText(number/1000000) + "ล้าน"
		number %= 1000000
	}

	for _, p := range positions {
		if number >= p.value {
			thaiText += numberToThaiText[int(number/p.value)] + p.text
			number %= p.value
		}
	}

	thaiText += convertTensAndUnitsToThaiText(number, thaiText != "")

	return thaiText
}

func convertTensAndUnitsToThaiText(number int64, hasPrefix bool) string {
	var thaiText string

	tens := number / 10
	units := number % 10

	switch tens {
	case 0:
	case 1:
		thaiText += "สิบ"
	case 2:
		thaiText += "ยี่สิบ"
	default:
		thaiText += numberToThaiText[int(tens)] + "สิบ"
	}

	switch units {
	case 0:
	case 1:
		if hasPrefix || tens > 0 {
			thaiText += "เอ็ด"
		} else {
			thaiText += "หนึ่ง"
		}
	default:
		thaiText += numberToThaiText[int(units)]
	}

	return thaiText
}
