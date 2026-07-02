# convert-decimal-to-thai-text

Function to convert a decimal value to Thai text with a "baht" currency suffix.

## Overview

Converts a `decimal.Decimal` value into Thai baht text format.

- Integer amounts append `ถ้วน` (exact/no satang)
- Fractional amounts convert the decimal part into `สตางค์` (satang)

**Examples:**

| Input | Output |
|---|---|
| 1234 | หนึ่งพันสองร้อยสามสิบสี่บาทถ้วน |
| 33333.75 | สามหมื่นสามพันสามร้อยสามสิบสามบาทเจ็ดสิบห้าสตางค์ |

## Project Structure

```
convert-decimal-to-thai-text/
├── go.mod
├── go.sum
├── Makefile
├── README.md
├── main.go
└── convertText/
    ├── convertText.go
    └── convertText_test.go
```

## Requirements

- Go 1.21+

## Getting Started

**Clone the repository:**

```bash
git clone https://github.com/bonusseaw/convert-decimal-to-thai-text.git
cd convert-decimal-to-thai-text
```

**Install dependencies:**

```bash
go mod download
```

## Usage

**Run the example:**

```bash
make run
```

**Run tests:**

```bash
make test
```

## Integration

The `convertText` package is designed to be imported and used independently within any Go service.

```go
import "github.com/bonusseaw/convert-decimal-to-thai-text/convertText"

amount := decimal.NewFromFloat(1234.50)
text := convertText.ConvertDecimalToThaiText(amount)
// → "หนึ่งพันสองร้อยสามสิบสี่บาทห้าสิบสตางค์"
```

For example, in an HTTP service it can be exposed as an endpoint:

```go
func BahtTextHandler(w http.ResponseWriter, r *http.Request) {
    amount, _ := decimal.NewFromString(r.URL.Query().Get("amount"))
    w.Write([]byte(convertText.ConvertDecimalToThaiText(amount)))
}
```

Or used directly in a billing/invoice service to format currency output before rendering or storing.