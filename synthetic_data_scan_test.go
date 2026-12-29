package faker_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-faker"
)

type scanFinding struct {
	path string
	line int
	col  int
	kind string
}

var (
	scanReIBAN       = regexp.MustCompile(`\b[A-Z]{2}\d{2}[A-Z0-9]{11,30}\b`)
	scanReCard       = regexp.MustCompile(`\b(?:4\d{12}(?:\d{3})?|5[1-5]\d{14}|2(?:22[1-9]|2[3-9]\d|[3-6]\d{2}|7[01]\d|720)\d{12}|3[47]\d{13}|6011\d{12}|35(?:28|89)\d{12}|\d{4}[-\s]\d{4}[-\s]\d{4}[-\s]\d{3,4})\b`)
	scanRePhoneE164  = regexp.MustCompile(`(?:^|[^0-9A-Za-z_+])\+[1-9]\d{7,14}\b`)
	scanRePhoneNANPA = regexp.MustCompile(`\b(?:\(\d{3}\)\s*\d{3}-\d{4}|\d{3}-\d{3}-\d{4})\b`)
	scanReSSN        = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)
	scanReNINO       = regexp.MustCompile(`\b[A-CEGHJ-PR-TW-Z]{2}\d{6}[A-D]\b`)
	scanReFRNIR      = regexp.MustCompile(`\b[12]\s?\d{2}\s?(?:0[1-9]|1[0-2])\s?(?:\d{2}|2[AB])\s?\d{3}\s?\d{3}\s?\d{2}\b`)
	scanReVAT        = regexp.MustCompile(`\b(?:NL\d{9}B\d{2}|BE\s?0\d{9}|FR\s?\d{2}\s?\d{3}\s?\d{3}\s?\d{3}|GB(?:GD|HA)\d{3}|GB\d{3}\s\d{4}\s\d{1,2})\b`)
	scanReDigits9    = regexp.MustCompile(`\b\d{9}\b`)
	scanReDigits11   = regexp.MustCompile(`\b\d{11}\b`)
)

func scanContentForPlaintextIdentifiers(relPath, content string) []scanFinding {
	var findings []scanFinding
	isFixture := strings.Contains(relPath, "testdata/conformance/")
	base := filepath.Base(relPath)
	isRNGFixture := base == "rng.json" || base == "base.json" || base == "mt19937_test.go"

	for idx, line := range strings.Split(content, "\n") {
		lineNo := idx + 1

		for _, loc := range scanReIBAN.FindAllStringIndex(line, -1) {
			candidate := line[loc[0]:loc[1]]
			if faker.IBANIsValid(candidate) {
				findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "iban"})
			}
		}

		for _, loc := range scanReCard.FindAllStringIndex(line, -1) {
			raw := line[loc[0]:loc[1]]
			var digits strings.Builder
			for i := range len(raw) {
				if raw[i] >= '0' && raw[i] <= '9' {
					digits.WriteByte(raw[i])
				}
			}
			ds := digits.String()
			if len(ds) >= 13 && len(ds) <= 19 && faker.LuhnIsValid(ds) {
				isBarcode := isFixture && (strings.Contains(line, "barcode-") ||
					strings.Contains(line, `"expected": "978`) ||
					strings.Contains(line, `"expected": "979`))
				if !isBarcode {
					findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "credit_card"})
				}
			}
		}

		for _, loc := range scanRePhoneE164.FindAllStringIndex(line, -1) {
			findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "phone_e164"})
		}

		for _, loc := range scanRePhoneNANPA.FindAllStringIndex(line, -1) {
			findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "phone_nanpa"})
		}

		for _, loc := range scanReSSN.FindAllStringIndex(line, -1) {
			findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "national_id_ssn"})
		}

		for _, loc := range scanReNINO.FindAllStringIndex(line, -1) {
			findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "national_id_nino"})
		}

		for _, loc := range scanReFRNIR.FindAllStringIndex(line, -1) {
			if faker.IsValidFRNIR(line[loc[0]:loc[1]]) {
				findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "national_id_fr_nir"})
			}
		}

		for _, loc := range scanReVAT.FindAllStringIndex(line, -1) {
			cand := line[loc[0]:loc[1]]
			if !strings.HasPrefix(cand, "GB") || faker.IsValidGBVAT(cand) {
				findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "vat_number"})
			}
		}

		if !isRNGFixture && !strings.Contains(line, "timestamp") && !strings.Contains(line, "fixed_now") {
			for _, loc := range scanReDigits9.FindAllStringIndex(line, -1) {
				cand := line[loc[0]:loc[1]]
				if faker.IsValidBSN(cand) && strings.Contains(line, `"`) &&
					!strings.Contains(line, "latitude") && !strings.Contains(line, "longitude") {
					findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "national_id_bsn_shaped"})
				}
			}
			for _, loc := range scanReDigits11.FindAllStringIndex(line, -1) {
				cand := line[loc[0]:loc[1]]
				if faker.IsValidBERRN(cand) {
					mm, _ := strconv.Atoi(cand[2:4])
					dd, _ := strconv.Atoi(cand[4:6])
					if mm >= 1 && mm <= 12 && dd >= 1 && dd <= 31 {
						findings = append(findings, scanFinding{relPath, lineNo, loc[0] + 1, "national_id_be_rrn_shaped"})
					}
				}
			}
		}
	}

	return findings
}

// TestRepoContainsNoPlaintextPersonalIdentifiers scans source files, fixtures,
// docs, README, and tests to enforce the synthetic-data rule. On failure it
// reports ONLY path, line, column, and category — never the matched value.
func TestRepoContainsNoPlaintextPersonalIdentifiers(t *testing.T) {
	t.Parallel()

	var files []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".agents", ".claude", "vendor", "corpora":
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".go", ".md", ".json", ".toml", ".yml", ".yaml", ".txt":
			files = append(files, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk repo: %v", err)
	}

	var allFindings []scanFinding
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		allFindings = append(allFindings, scanContentForPlaintextIdentifiers(path, string(raw))...)
	}

	if len(allFindings) > 0 {
		var report strings.Builder
		report.WriteString("Plaintext personal-identifier-shaped values detected:\n")
		for _, f := range allFindings {
			fmt.Fprintf(&report, "  %s:%d:%d (%s)\n", f.path, f.line, f.col, f.kind)
		}
		t.Fatal(report.String())
	}
}

// TestSyntheticDataScannerCatchesGeneratedIdentifiersInMemory generates
// synthetic values in memory (never committed to disk) and confirms the scanner
// flags every category while reporting only location and kind.
func TestSyntheticDataScannerCatchesGeneratedIdentifiersInMemory(t *testing.T) {
	t.Parallel()

	g, err := faker.New(faker.WithSeed(42))
	if err != nil {
		t.Fatal(err)
	}
	sampleIBAN, err := g.IBAN(faker.WithIBANCountry("NL"))
	if err != nil {
		t.Fatal(err)
	}
	sampleCard, err := g.CreditCardNumber(faker.WithCardType("Visa"))
	if err != nil {
		t.Fatal(err)
	}
	samplePhone := g.E164PhoneNumber()
	sampleSSN, err := g.SSN()
	if err != nil {
		t.Fatal(err)
	}

	doc := fmt.Sprintf("a = %q\nb = %q\nc = %q\nd = %q\n", sampleIBAN, sampleCard, samplePhone, sampleSSN)
	hits := scanContentForPlaintextIdentifiers("<memory>", doc)
	found := map[string]bool{}
	for _, h := range hits {
		found[h.kind] = true
	}
	for _, want := range []string{"iban", "credit_card", "phone_e164", "national_id_ssn"} {
		if !found[want] {
			t.Errorf("scanner failed to flag category %q", want)
		}
	}
}
