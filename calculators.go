package faker

import (
	"fmt"
	"strconv"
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

// IsValidBSN reports whether s is a 9-digit Dutch Burgerservicenummer (BSN)
// satisfying the Dutch 11-proof checksum.
func IsValidBSN(s string) bool {
	if len(s) != 9 {
		return false
	}
	sum := 0
	for i := range 9 {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		d := int(s[i] - '0')
		if i == 8 {
			sum -= d
		} else {
			sum += (9 - i) * d
		}
	}
	return sum > 0 && sum%11 == 0
}

// IsValidBERRN reports whether s is an 11-digit Belgian Rijksregisternummer
// satisfying the mod-97 checksum (for 1900s or 2000s births).
func IsValidBERRN(s string) bool {
	if len(s) != 11 {
		return false
	}
	for i := range 11 {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	base, err := strconv.ParseInt(s[:9], 10, 64)
	if err != nil {
		return false
	}
	check, err := strconv.ParseInt(s[9:], 10, 64)
	if err != nil {
		return false
	}
	if 97-(base%97) == check {
		return true
	}
	base2000, err := strconv.ParseInt("2"+s[:9], 10, 64)
	if err != nil {
		return false
	}
	return 97-(base2000%97) == check
}

// IsValidBEVAT reports whether s is a Belgian VAT number ("BE0..." or "BE 0...")
// satisfying the mod-97 check.
func IsValidBEVAT(s string) bool {
	cleaned := strings.ReplaceAll(strings.TrimPrefix(s, "BE"), " ", "")
	if len(cleaned) != 10 {
		return false
	}
	for i := range 10 {
		if cleaned[i] < '0' || cleaned[i] > '9' {
			return false
		}
	}
	base, err := strconv.ParseInt(cleaned[:8], 10, 64)
	if err != nil {
		return false
	}
	check, err := strconv.ParseInt(cleaned[8:], 10, 64)
	if err != nil {
		return false
	}
	return 97-(base%97) == check
}

// IsValidFRNIR reports whether s is a 15-character French NIR/INSEE number
// (spaces optional) satisfying the mod-97 key check (including 2A/2B Corsica).
func IsValidFRNIR(s string) bool {
	cleaned := strings.ReplaceAll(s, " ", "")
	if len(cleaned) != 15 {
		return false
	}
	body := cleaned[:13]
	keyStr := cleaned[13:]
	key, err := strconv.ParseInt(keyStr, 10, 64)
	if err != nil {
		return false
	}
	if strings.Contains(body, "2A") {
		body = strings.ReplaceAll(body, "2A", "19")
	} else if strings.Contains(body, "2B") {
		body = strings.ReplaceAll(body, "2B", "18")
	}
	val, err := strconv.ParseInt(body, 10, 64)
	if err != nil {
		return false
	}
	return 97-(val%97) == key
}

// IsValidFRVAT reports whether s is a French VAT number ("FRXX..." or spaced)
// satisfying the SIREN Luhn and mod-97 key checks.
func IsValidFRVAT(s string) bool {
	cleaned := strings.ReplaceAll(strings.TrimPrefix(s, "FR"), " ", "")
	if len(cleaned) != 11 {
		return false
	}
	key, err := strconv.ParseInt(cleaned[:2], 10, 64)
	if err != nil {
		return false
	}
	sirenStr := cleaned[2:]
	if !LuhnIsValid(sirenStr) {
		return false
	}
	sirenVal, err := strconv.ParseInt(sirenStr, 10, 64)
	if err != nil {
		return false
	}
	return (12+3*(sirenVal%97))%97 == key
}

// IsValidGBVAT reports whether s is a UK VAT number ("GB..." standard, branch,
// government, or health authority) matching FakerPHP's UK VAT rules.
func IsValidGBVAT(s string) bool {
	if !strings.HasPrefix(s, "GB") {
		return false
	}
	rest := strings.TrimPrefix(s, "GB")
	if strings.HasPrefix(rest, "GD") || strings.HasPrefix(rest, "HA") {
		if len(rest) != 5 || rest[2] < '0' || rest[2] > '9' {
			return false
		}
		n, err := strconv.Atoi(rest[2:])
		if err != nil {
			return false
		}
		if strings.HasPrefix(rest, "GD") {
			return n >= 0 && n <= 499
		}
		return n >= 500 && n <= 999
	}
	if len(rest) > 15 {
		return false
	}
	if strings.Contains(rest, " ") {
		fields := strings.Split(rest, " ")
		if (len(fields) != 3 && len(fields) != 4) || len(fields[0]) != 3 || len(fields[1]) != 4 || (len(fields[2]) != 1 && len(fields[2]) != 2) || (len(fields) == 4 && len(fields[3]) != 3) {
			return false
		}
		if len(fields[2]) == 1 {
			fields[2] = "0" + fields[2]
		}
		rest = strings.Join(fields, "")
	}
	digits := rest
	if len(digits) != 9 && len(digits) != 12 {
		return false
	}
	for i := range len(digits) {
		if digits[i] < '0' || digits[i] > '9' {
			return false
		}
	}
	return enGBMod97(digits[:7], true) == digits[7:9]
}

// IsValidUSRouting reports whether s is a 9-digit US ABA bank routing number
// satisfying the 7/3/9 weighted mod-10 checksum.
func IsValidUSRouting(s string) bool {
	if len(s) != 9 {
		return false
	}
	for i := range 9 {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	check := (7*(int(s[0]-'0')+int(s[3]-'0')+int(s[6]-'0')) +
		3*(int(s[1]-'0')+int(s[4]-'0')+int(s[7]-'0')) +
		9*(int(s[2]-'0')+int(s[5]-'0'))) % 10
	return check == int(s[8]-'0')
}
