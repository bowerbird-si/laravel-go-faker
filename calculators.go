package faker

import (
	"fmt"
	"strings"
)

// LuhnComputeCheckDigit computes the Luhn check digit for a numeric string.
//
// PHP equivalent: Faker\Calculator\Luhn::computeCheckDigit.
func LuhnComputeCheckDigit(partial string) (string, error) {
	if partial == "" {
		return "", fmt.Errorf("%w: luhn input must not be empty", ErrInvalidArgument)
	}
	for i := range len(partial) {
		if partial[i] < '0' || partial[i] > '9' {
			return "", fmt.Errorf("%w: luhn input must contain only ASCII digits", ErrInvalidArgument)
		}
	}
	check := luhnChecksum(partial + "0")
	if check == 0 {
		return "0", nil
	}
	return string(byte('0' + (10 - check))), nil
}

// LuhnIsValid reports whether number is a non-empty ASCII digit string that
// satisfies the Luhn checksum.
//
// PHP equivalent: Faker\Calculator\Luhn::isValid.
func LuhnIsValid(number string) bool {
	if number == "" {
		return false
	}
	for i := range len(number) {
		if number[i] < '0' || number[i] > '9' {
			return false
		}
	}
	return luhnChecksum(number) == 0
}

// LuhnGenerate appends the Luhn check digit to partial.
//
// PHP equivalent: Faker\Calculator\Luhn::generateLuhnNumber.
func LuhnGenerate(partial string) (string, error) {
	digit, err := LuhnComputeCheckDigit(partial)
	if err != nil {
		return "", err
	}
	return partial + digit, nil
}

func luhnChecksum(number string) int {
	length := len(number)
	sum := 0
	for i := length - 1; i >= 0; i -= 2 {
		sum += int(number[i] - '0')
	}
	for i := length - 2; i >= 0; i -= 2 {
		doubled := int(number[i]-'0') * 2
		if doubled >= 10 {
			sum += doubled/10 + doubled%10
		} else {
			sum += doubled
		}
	}
	return sum % 10
}

// IBANChecksum computes the two-digit ISO 13616 IBAN check digits for iban
// (which must be at least 5 characters long, e.g. "DE00...").
//
// PHP equivalent: Faker\Calculator\Iban::checksum.
func IBANChecksum(iban string) (string, error) {
	if len(iban) < 5 {
		return "", fmt.Errorf("%w: IBAN must be at least 5 characters", ErrInvalidArgument)
	}
	rearranged := strings.ToUpper(iban[4:] + iban[:2] + "00")
	var numeric strings.Builder
	numeric.Grow(len(rearranged) * 2)
	for i := range len(rearranged) {
		c := rearranged[i]
		switch {
		case c >= '0' && c <= '9':
			numeric.WriteByte(c)
		case c >= 'A' && c <= 'Z':
			val := int(c-'A') + 10
			numeric.WriteByte(byte('0' + val/10))
			numeric.WriteByte(byte('0' + val%10))
		default:
			return "", fmt.Errorf("%w: invalid IBAN character %q", ErrInvalidArgument, c)
		}
	}
	checksum := 98 - IBANMod97(numeric.String())
	return fmt.Sprintf("%02d", checksum), nil
}

// IBANMod97 computes mod 97 over an arbitrary-length ASCII digit string.
//
// PHP equivalent: Faker\Calculator\Iban::mod97.
func IBANMod97(number string) int {
	if number == "" {
		return 0
	}
	rem := 0
	for i := range len(number) {
		if number[i] < '0' || number[i] > '9' {
			continue
		}
		rem = (rem*10 + int(number[i]-'0')) % 97
	}
	return rem
}

// IBANIsValid reports whether iban has valid characters and matching ISO 13616
// check digits.
//
// PHP equivalent: Faker\Calculator\Iban::isValid.
func IBANIsValid(iban string) bool {
	if len(iban) < 5 {
		return false
	}
	got, err := IBANChecksum(iban)
	if err != nil {
		return false
	}
	return got == iban[2:4]
}

// EANChecksum computes the EAN-8 or EAN-13 check digit for digits (7 or 12 digits).
//
// PHP equivalent: Faker\Calculator\Ean::checksum.
func EANChecksum(digits string) (int, error) {
	if len(digits) == 0 {
		return 0, fmt.Errorf("%w: EAN input must not be empty", ErrInvalidArgument)
	}
	seq := [2]int{1, 3}
	if len(digits)+1 == 8 {
		seq = [2]int{3, 1}
	}
	sum := 0
	for i := range len(digits) {
		c := digits[i]
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%w: EAN input must contain only ASCII digits", ErrInvalidArgument)
		}
		sum += int(c-'0') * seq[i%2]
	}
	return (10 - sum%10) % 10, nil
}

// EANIsValid reports whether ean is a valid 8-digit or 13-digit EAN barcode.
//
// PHP equivalent: Faker\Calculator\Ean::isValid.
func EANIsValid(ean string) bool {
	if len(ean) != 8 && len(ean) != 13 {
		return false
	}
	for i := range len(ean) {
		if ean[i] < '0' || ean[i] > '9' {
			return false
		}
	}
	check, err := EANChecksum(ean[:len(ean)-1])
	if err != nil {
		return false
	}
	return check == int(ean[len(ean)-1]-'0')
}

// ISBN10Checksum computes the ISBN-10 check digit ("0"-"9" or "X") for a
// 9-digit prefix.
//
// PHP equivalent: Faker\Calculator\Isbn::checksum.
func ISBN10Checksum(input string) (string, error) {
	if len(input) != 9 {
		return "", fmt.Errorf("%w: ISBN-10 prefix length must be 9", ErrInvalidArgument)
	}
	sum := 0
	for i := range 9 {
		c := input[i]
		if c < '0' || c > '9' {
			return "", fmt.Errorf("%w: ISBN-10 prefix must contain only ASCII digits", ErrInvalidArgument)
		}
		sum += (10 - i) * int(c-'0')
	}
	res := (11 - sum%11) % 11
	if res == 10 {
		return "X", nil
	}
	return string(byte('0' + res)), nil
}

// ISBN10IsValid reports whether isbn is a valid 10-character ISBN-10 code.
//
// PHP equivalent: Faker\Calculator\Isbn::isValid.
func ISBN10IsValid(isbn string) bool {
	if len(isbn) != 10 {
		return false
	}
	check, err := ISBN10Checksum(isbn[:9])
	if err != nil {
		return false
	}
	return check == isbn[9:]
}
