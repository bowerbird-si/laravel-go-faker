package faker_test

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-faker"
)

const conformanceFixedNow int64 = 1700000000

type fixtureFile struct {
	FormatVersion int               `json:"format_version"`
	Cases         []json.RawMessage `json:"cases"`
}

func loadFixtureFile(t *testing.T, name string) []json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("unmarshal fixture %s: %v", name, err)
	}
	if len(f.Cases) == 0 {
		t.Fatalf("fixture %s has 0 cases", name)
	}
	return f.Cases
}

// TestConformanceRNG verifies every case in testdata/conformance/rng.json.
func TestConformanceRNG(t *testing.T) {
	t.Parallel()

	type rngCase struct {
		ID       string  `json:"id"`
		Seed     int64   `json:"seed"`
		Op       string  `json:"op"`
		Min      int64   `json:"min"`
		Max      int64   `json:"max"`
		Count    int     `json:"count"`
		Expected []int64 `json:"expected"`
	}

	raws := loadFixtureFile(t, "rng.json")
	for _, raw := range raws {
		var tc rngCase
		if err := json.Unmarshal(raw, &tc); err != nil {
			t.Fatalf("decode rng case: %v", err)
		}
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			rng := faker.NewMT19937(tc.Seed)
			got := make([]int64, tc.Count)
			for i := range tc.Count {
				switch tc.Op {
				case "raw":
					got[i] = rng.NextInt31()
				case "range":
					got[i] = rng.IntRange(tc.Min, tc.Max)
				default:
					t.Fatalf("unknown rng op %q", tc.Op)
				}
			}
			if !reflect.DeepEqual(got, tc.Expected) {
				t.Fatalf("%s mismatch:\ngot  %v\nwant %v", tc.ID, got, tc.Expected)
			}
		})
	}
}

// TestConformanceModifiers verifies every case in testdata/conformance/modifiers.json.
func TestConformanceModifiers(t *testing.T) {
	t.Parallel()

	type modCase struct {
		ID       string          `json:"id"`
		Locale   string          `json:"locale"`
		Seed     int64           `json:"seed"`
		Method   string          `json:"method"`
		Args     []any           `json:"args"`
		Expected json.RawMessage `json:"expected"`
	}

	raws := loadFixtureFile(t, "modifiers.json")
	for _, raw := range raws {
		var tc modCase
		if err := json.Unmarshal(raw, &tc); err != nil {
			t.Fatalf("decode modifier case: %v", err)
		}
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			g, err := faker.New(
				faker.WithLocale(tc.Locale),
				faker.WithSeed(tc.Seed),
				faker.WithClock(func() time.Time { return time.Unix(conformanceFixedNow, 0).UTC() }),
			)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			switch tc.ID {
			case "modifier-unique-digits-and-overflow":
				var want struct {
					Values         []int `json:"values"`
					OverflowOn11th bool  `json:"overflow_on_11th"`
				}
				if err := json.Unmarshal(tc.Expected, &want); err != nil {
					t.Fatal(err)
				}
				u := g.Unique()
				got := make([]int, 0, 10)
				for range 10 {
					d, err := u.RandomDigit()
					if err != nil {
						t.Fatalf("unique digit error: %v", err)
					}
					got = append(got, d)
				}
				if !reflect.DeepEqual(got, want.Values) {
					t.Fatalf("unique digits mismatch: got %v, want %v", got, want.Values)
				}
				_, err := u.RandomDigit()
				if want.OverflowOn11th && !errors.Is(err, faker.ErrOverflow) {
					t.Fatalf("expected ErrOverflow on 11th draw, got %v", err)
				}

			case "modifier-unique-reset":
				var want struct {
					First3     []int `json:"first3"`
					AfterReset []int `json:"after_reset"`
				}
				if err := json.Unmarshal(tc.Expected, &want); err != nil {
					t.Fatal(err)
				}
				u := g.Unique()
				first3 := make([]int, 3)
				for i := range 3 {
					d, err := u.RandomDigit()
					if err != nil {
						t.Fatal(err)
					}
					first3[i] = d
				}
				u = g.Unique(faker.WithUniqueReset())
				after := make([]int, 2)
				for i := range 2 {
					d, err := u.RandomDigit()
					if err != nil {
						t.Fatal(err)
					}
					after[i] = d
				}
				if !reflect.DeepEqual(first3, want.First3) || !reflect.DeepEqual(after, want.AfterReset) {
					t.Fatalf("unique reset mismatch: got (%v, %v), want (%v, %v)", first3, after, want.First3, want.AfterReset)
				}

			case "modifier-optional-weights":
				var want struct {
					Weight05        []*int `json:"weight_0_5"`
					Weight00Default int    `json:"weight_0_0_default"`
					Weight10        int    `json:"weight_1_0"`
				}
				if err := json.Unmarshal(tc.Expected, &want); err != nil {
					t.Fatal(err)
				}
				got := make([]*int, len(want.Weight05))
				for i := range got {
					v, ok, err := faker.OptionalCall(g.Optional(faker.WithWeight(0.5)), 0, func() (int, error) {
						return g.RandomDigit(), nil
					})
					if err != nil {
						t.Fatal(err)
					}
					if ok {
						val := v
						got[i] = &val
					}
				}
				if !reflect.DeepEqual(got, want.Weight05) {
					t.Fatalf("optional 0.5 mismatch")
				}
				g.Seed(tc.Seed)
				v0, _, _ := faker.OptionalCall(g.Optional(faker.WithWeight(0.0)), -1, func() (int, error) {
					return g.RandomDigit(), nil
				})
				if v0 != want.Weight00Default {
					t.Fatalf("optional 0.0 = %d, want %d", v0, want.Weight00Default)
				}
				g.Seed(tc.Seed)
				v1, ok1, _ := faker.OptionalCall(g.Optional(faker.WithWeight(1.0)), -1, func() (int, error) {
					return g.RandomDigit(), nil
				})
				if !ok1 || v1 != want.Weight10 {
					t.Fatalf("optional 1.0 = (%d, %v), want (%d, true)", v1, ok1, want.Weight10)
				}

			case "modifier-valid-even-and-overflow":
				var want struct {
					Evens                []int `json:"evens"`
					OverflowOnImpossible bool  `json:"overflow_on_impossible"`
				}
				if err := json.Unmarshal(tc.Expected, &want); err != nil {
					t.Fatal(err)
				}
				got := make([]int, len(want.Evens))
				for i := range got {
					v, err := faker.ValidCall(func(d int) bool { return d%2 == 0 }, faker.DefaultMaxRetries, func() (int, error) {
						return g.RandomDigit(), nil
					})
					if err != nil {
						t.Fatal(err)
					}
					got[i] = v
				}
				if !reflect.DeepEqual(got, want.Evens) {
					t.Fatalf("valid evens mismatch: got %v, want %v", got, want.Evens)
				}
				_, err := faker.ValidCall(func(int) bool { return false }, 50, func() (int, error) {
					return g.RandomDigit(), nil
				})
				if want.OverflowOnImpossible && !errors.Is(err, faker.ErrOverflow) {
					t.Fatalf("expected ErrOverflow, got %v", err)
				}

			default:
				got, err := dispatchConformanceCall(g, tc.Method, tc.Args)
				if err != nil {
					t.Fatalf("dispatch %s: %v", tc.Method, err)
				}
				assertJSONEqual(t, tc.ID, got, tc.Expected)
			}
		})
	}
}

// TestConformanceBaseProvider verifies every case in testdata/conformance/base.json.
func TestConformanceBaseProvider(t *testing.T) {
	t.Parallel()
	runPlainConformanceFile(t, "base.json")
}

// TestConformanceCoreProviders verifies every case in testdata/conformance/core-providers.json.
func TestConformanceCoreProviders(t *testing.T) {
	for country, want := range map[string]string{"": "America/Resolute", "AU": "Australia/Hobart"} {
		g, err := faker.New(faker.WithSeed(42))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := g.Timezone(country); err != nil || got != want {
			t.Fatalf("timezone(%q) = %q, %v", country, got, err)
		}
	}
	t.Parallel()
	runPlainConformanceFile(t, "core-providers.json")
}

// TestConformanceLocales verifies every case in testdata/conformance/locales.json.
func TestConformanceLocales(t *testing.T) {
	t.Parallel()
	runPlainConformanceFile(t, "locales.json")
}

// TestConformancePersonalIdentifiers verifies every case in
// testdata/conformance/personal-identifiers.json by SHA-256 hash, length,
// format regex, and checksum — never comparing or logging plaintext values.
func TestConformancePersonalIdentifiers(t *testing.T) {
	t.Parallel()

	type piCase struct {
		ID              string `json:"id"`
		Locale          string `json:"locale"`
		Seed            int64  `json:"seed"`
		Method          string `json:"method"`
		Args            []any  `json:"args"`
		Mode            string `json:"mode"`
		SHA256          string `json:"sha256"`
		Length          int    `json:"length"`
		FormatPattern   string `json:"format_pattern"`
		Checksum        string `json:"checksum"`
		FixedNow        *int64 `json:"fixed_now"`
		GenderSeqParity *int   `json:"gender_seq_parity"`
	}

	raws := loadFixtureFile(t, "personal-identifiers.json")
	for _, raw := range raws {
		var tc piCase
		if err := json.Unmarshal(raw, &tc); err != nil {
			t.Fatalf("decode pi case: %v", err)
		}
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			nowTS := conformanceFixedNow
			if tc.FixedNow != nil {
				nowTS = *tc.FixedNow
			}
			g, err := faker.New(
				faker.WithLocale(tc.Locale),
				faker.WithSeed(tc.Seed),
				faker.WithClock(func() time.Time { return time.Unix(nowTS, 0).UTC() }),
			)
			if err != nil {
				t.Fatalf("New(%s): %v", tc.Locale, err)
			}
			val, err := dispatchConformanceCall(g, tc.Method, tc.Args)
			if err != nil {
				t.Fatalf("dispatch %s/%s: %v", tc.Locale, tc.Method, err)
			}
			str, ok := val.(string)
			if !ok {
				t.Fatalf("%s returned non-string %T", tc.ID, val)
			}

			gotHash := sha256Hex(str)
			if tc.Mode != "invariant" {
				if tc.SHA256 == "" || gotHash != tc.SHA256 {
					// Never log plaintext generated identifier.
					t.Errorf("%s sha256 mismatch: got %s (len=%d), want %s (len=%d)", tc.ID, gotHash, len(str), tc.SHA256, tc.Length)
				}
			}
			if tc.GenderSeqParity != nil && len(str) >= 9 {
				seq, err := strconv.Atoi(str[6:9])
				if err != nil || seq%2 != *tc.GenderSeqParity {
					t.Errorf("%s gender seq parity mismatch (sha256=%s)", tc.ID, gotHash)
				}
			}
			if tc.Length > 0 && len(str) != tc.Length {
				t.Errorf("%s length mismatch: got %d, want %d", tc.ID, len(str), tc.Length)
			}
			if tc.FormatPattern != "" {
				re, err := compilePHPRegex(tc.FormatPattern)
				if err != nil {
					t.Fatalf("%s compile regex %q: %v", tc.ID, tc.FormatPattern, err)
				}
				if !re.MatchString(str) {
					t.Errorf("%s output failed format regex %s (sha256=%s)", tc.ID, tc.FormatPattern, gotHash)
				}
			}
			if !verifyChecksum(tc.Checksum, str) {
				t.Errorf("%s output failed checksum %q (sha256=%s)", tc.ID, tc.Checksum, gotHash)
			}
		})
	}
}

func runPlainConformanceFile(t *testing.T, filename string) {
	t.Helper()
	type plainCase struct {
		ID       string          `json:"id"`
		Locale   string          `json:"locale"`
		Seed     int64           `json:"seed"`
		Method   string          `json:"method"`
		Args     []any           `json:"args"`
		Expected json.RawMessage `json:"expected"`
	}

	raws := loadFixtureFile(t, filename)
	for _, raw := range raws {
		var tc plainCase
		if err := json.Unmarshal(raw, &tc); err != nil {
			t.Fatalf("decode %s case: %v", filename, err)
		}
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			locale := tc.Locale
			if locale == "" {
				locale = faker.DefaultLocale
			}
			g, err := faker.New(
				faker.WithLocale(locale),
				faker.WithSeed(tc.Seed),
				faker.WithClock(func() time.Time { return time.Unix(conformanceFixedNow, 0).UTC() }),
			)
			if err != nil {
				t.Fatalf("New(%s): %v", locale, err)
			}
			got, err := dispatchConformanceCall(g, tc.Method, tc.Args)
			if err != nil {
				t.Fatalf("dispatch %s (%s): %v", tc.ID, tc.Method, err)
			}
			if locale == "nl_NL" && tc.Method == "realText" {
				other, err := faker.New(faker.WithLocale("nl_BE"), faker.WithSeed(tc.Seed))
				if err != nil {
					t.Fatal(err)
				}
				want, err := dispatchConformanceCall(other, tc.Method, tc.Args)
				var php string
				if err != nil || json.Unmarshal(tc.Expected, &php) != nil || got == php || got != want {
					t.Fatal("expected Belgian Dutch corpus")
				}
				return
			}
			assertJSONEqual(t, tc.ID, got, tc.Expected)
		})
	}
}

func assertJSONEqual(t *testing.T, id string, got any, wantRaw json.RawMessage) {
	t.Helper()
	var want any
	if err := json.Unmarshal(wantRaw, &want); err != nil {
		t.Fatalf("%s unmarshal want: %v", id, err)
	}
	gotBytes, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("%s marshal got: %v", id, err)
	}
	var gotNorm any
	if err := json.Unmarshal(gotBytes, &gotNorm); err != nil {
		t.Fatalf("%s unmarshal got: %v", id, err)
	}
	if !jsonValuesEqual(gotNorm, want) {
		t.Errorf("%s mismatch:\ngot  %s\nwant %s", id, string(gotBytes), string(wantRaw))
	}
}

func jsonValuesEqual(a, b any) bool {
	if fa, ok := a.(float64); ok {
		if fb, ok2 := b.(float64); ok2 {
			return math.Abs(fa-fb) <= 1e-9
		}
	}
	return reflect.DeepEqual(a, b)
}

func compilePHPRegex(pattern string) (*regexp.Regexp, error) {
	p := pattern
	flags := ""
	if len(p) >= 2 && p[0] == '/' {
		if last := strings.LastIndexByte(p, '/'); last > 0 {
			flags = p[last+1:]
			p = p[1:last]
		}
	}
	prefix := ""
	if strings.ContainsRune(flags, 'i') {
		prefix += "(?i)"
	}
	if strings.ContainsRune(flags, 's') {
		prefix += "(?s)"
	}
	return regexp.Compile(prefix + p)
}

func verifyChecksum(kind, val string) bool {
	switch kind {
	case "", "none":
		return true
	case "luhn":
		var digits strings.Builder
		for i := range len(val) {
			if val[i] >= '0' && val[i] <= '9' {
				digits.WriteByte(val[i])
			}
		}
		return faker.LuhnIsValid(digits.String())
	case "iban_mod97":
		return faker.IBANIsValid(val)
	case "bsn_11":
		return faker.IsValidBSN(val)
	case "be_rrn_mod97":
		return faker.IsValidBERRN(val)
	case "be_vat_mod97":
		return faker.IsValidBEVAT(val)
	case "fr_nir_mod97":
		return faker.IsValidFRNIR(val)
	case "fr_vat_mod97":
		return faker.IsValidFRVAT(val)
	case "gb_vat_mod97":
		return faker.IsValidGBVAT(val)
	case "us_routing":
		return faker.IsValidUSRouting(val)
	default:
		return false
	}
}

func argInt(args []any, idx int, def int) int {
	if idx >= len(args) || args[idx] == nil {
		return def
	}
	return int(args[idx].(float64))
}

func argInt64(args []any, idx int, def int64) int64 {
	if idx >= len(args) || args[idx] == nil {
		return def
	}
	return int64(args[idx].(float64))
}

func argFloat(args []any, idx int, def float64) float64 {
	if idx >= len(args) || args[idx] == nil {
		return def
	}
	return args[idx].(float64)
}

func argBool(args []any, idx int, def bool) bool {
	if idx >= len(args) || args[idx] == nil {
		return def
	}
	return args[idx].(bool)
}

func argString(args []any, idx int, def string) string {
	if idx >= len(args) || args[idx] == nil {
		return def
	}
	return args[idx].(string)
}

func argStringSlice(args []any, idx int) []string {
	raw := args[idx].([]any)
	out := make([]string, len(raw))
	for i, v := range raw {
		out[i] = fmt.Sprint(v)
	}
	return out
}

func argGender(args []any, idx int) faker.Gender {
	s := argString(args, idx, "")
	switch s {
	case "male":
		return faker.GenderMale
	case "female":
		return faker.GenderFemale
	default:
		return faker.GenderAny
	}
}

func parseFixtureTime(v any) (time.Time, error) {
	switch x := v.(type) {
	case float64:
		return time.Unix(int64(x), 0).UTC(), nil
	case string:
		if n, err := strconv.ParseInt(x, 10, 64); err == nil {
			return time.Unix(n, 0).UTC(), nil
		}
		for _, layout := range []string{
			"2006-01-02 15:04:05 MST",
			"2006-01-02 15:04:05",
			time.RFC3339,
		} {
			if t, err := time.Parse(layout, x); err == nil {
				return t.UTC(), nil
			}
		}
		return time.Time{}, fmt.Errorf("cannot parse time %q", x)
	default:
		return time.Unix(conformanceFixedNow, 0).UTC(), nil
	}
}

func parseFixtureDuration(s string) (time.Duration, error) {
	parts := strings.Fields(s)
	if len(parts) != 2 {
		return 0, fmt.Errorf("unsupported interval %q", s)
	}
	n, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, err
	}
	unit := strings.ToLower(strings.TrimSuffix(parts[1], "s"))
	switch unit {
	case "day":
		return time.Duration(n) * 24 * time.Hour, nil
	case "hour":
		return time.Duration(n) * time.Hour, nil
	case "minute":
		return time.Duration(n) * time.Minute, nil
	case "second":
		return time.Duration(n) * time.Second, nil
	default:
		return 0, fmt.Errorf("unsupported interval unit %q", parts[1])
	}
}

func dispatchConformanceCall(g *faker.Generator, method string, args []any) (any, error) {
	switch method {
	// Base
	case "randomDigit":
		return g.RandomDigit(), nil
	case "randomDigitNotNull":
		return g.RandomDigitNotNull(), nil
	case "randomDigitNotZero":
		return g.RandomDigitNotZero(), nil
	case "randomDigitNot":
		return g.RandomDigitNot(argInt(args, 0, 0)), nil
	case "numberBetween":
		return g.NumberBetween(argInt64(args, 0, 0), argInt64(args, 1, faker.MTGetRandMax)), nil
	case "randomNumber":
		if len(args) == 0 || args[0] == nil {
			return g.RandomNumber(), nil
		}
		return g.RandomNumberWith(argInt(args, 0, 0), argBool(args, 1, false))
	case "randomFloat":
		if len(args) == 0 || (args[0] == nil && (len(args) < 3 || args[2] == nil)) {
			return g.RandomFloat(), nil
		}
		dec := argInt(args, 0, 0)
		minVal := argFloat(args, 1, 0)
		maxVal := argFloat(args, 2, 0)
		return g.RandomFloatWith(dec, minVal, maxVal), nil
	case "passthrough":
		return faker.Passthrough(args[0]), nil
	case "randomLetter":
		return g.RandomLetter(), nil
	case "randomAscii":
		return g.RandomASCII(), nil
	case "randomElement":
		el, _ := faker.RandomElement(g, argStringSlice(args, 0))
		return el, nil
	case "randomElements":
		items := argStringSlice(args, 0)
		count := -1
		if len(args) >= 2 && args[1] != nil {
			count = argInt(args, 1, 1)
		}
		return faker.RandomElements(g, items, count, argBool(args, 2, false))
	case "randomKey":
		// Fixture JSON object {"k1":1,"k2":2,"k3":3,"k4":4}; keys in fixture order are k1..k4.
		m := args[0].(map[string]any)
		keys := make([]string, 0, len(m))
		for i := 1; i <= len(m); i++ {
			k := fmt.Sprintf("k%d", i)
			if _, ok := m[k]; ok {
				keys = append(keys, k)
			}
		}
		k, _ := faker.RandomKey(g, keys)
		return k, nil
	case "shuffleArray":
		return faker.ShuffleSlice(g, argStringSlice(args, 0)), nil
	case "shuffleString":
		return g.ShuffleString(argString(args, 0, "")), nil
	case "numerify":
		return g.Numerify(argString(args, 0, "###"))
	case "lexify":
		return g.Lexify(argString(args, 0, "????"))
	case "bothify":
		return g.Bothify(argString(args, 0, "## ??"))
	case "asciify":
		return g.Asciify(argString(args, 0, "****"))
	case "regexify":
		return g.Regexify(argString(args, 0, ""))
	case "toLower":
		return faker.ToLower(argString(args, 0, "")), nil
	case "toUpper":
		return faker.ToUpper(argString(args, 0, "")), nil
	case "parse":
		return g.Parse(argString(args, 0, ""))
	case "semver":
		return g.Semver(argBool(args, 0, false), argBool(args, 1, false)), nil

	// Lorem
	case "word":
		return g.Word(), nil
	case "words":
		nb := argInt(args, 0, 3)
		if argBool(args, 1, false) {
			return g.WordsText(nb), nil
		}
		return g.Words(nb), nil
	case "sentence":
		return g.SentenceWith(argInt(args, 0, 6), argBool(args, 1, true)), nil
	case "sentences":
		nb := argInt(args, 0, 3)
		if argBool(args, 1, false) {
			return g.SentencesText(nb), nil
		}
		return g.Sentences(nb), nil
	case "paragraph":
		return g.ParagraphWith(argInt(args, 0, 3), argBool(args, 1, true)), nil
	case "paragraphs":
		nb := argInt(args, 0, 3)
		if argBool(args, 1, false) {
			return g.ParagraphsText(nb), nil
		}
		return g.Paragraphs(nb), nil
	case "text":
		return g.Text(argInt(args, 0, 200))

	// Person
	case "name":
		return g.Name(argGender(args, 0)), nil
	case "firstName":
		return g.FirstName(argGender(args, 0)), nil
	case "firstNameMale":
		return g.FirstNameMale(), nil
	case "firstNameFemale":
		return g.FirstNameFemale(), nil
	case "lastName":
		return g.LastName(), nil
	case "title":
		return g.Title(argGender(args, 0)), nil
	case "titleMale":
		return g.TitleMale(), nil
	case "titleFemale":
		return g.TitleFemale(), nil
	case "suffix":
		return g.Suffix(), nil
	case "prefix":
		return g.Prefix(), nil
	case "ssn":
		return g.SSN()
	case "nino":
		return g.NINO()
	case "idNumber":
		return g.IDNumber()
	case "rrn":
		return g.RRN(argGender(args, 0))
	case "nir":
		return g.NIRFormatted(argBool(args, 1, false), argGender(args, 0))

	// Address
	case "cityPrefix":
		return g.CityPrefix(), nil
	case "citySuffix":
		return g.CitySuffix(), nil
	case "cityName":
		return g.CityName(), nil
	case "streetPrefix":
		return g.StreetPrefix(), nil
	case "streetSuffix":
		return g.StreetSuffix(), nil
	case "streetSuffixShort":
		return g.StreetSuffixShort(), nil
	case "streetSuffixLong":
		return g.StreetSuffixLong(), nil
	case "buildingNumber":
		return g.BuildingNumber(), nil
	case "secondaryAddress":
		return g.SecondaryAddress(), nil
	case "city":
		return g.City(), nil
	case "streetName":
		return g.StreetName(), nil
	case "streetAddress":
		return g.StreetAddress(), nil
	case "postcode":
		return g.Postcode(), nil
	case "state":
		return g.State(), nil
	case "stateAbbr":
		return g.StateAbbr(), nil
	case "county":
		return g.County(), nil
	case "region":
		return g.Region(), nil
	case "province":
		return g.Province(), nil
	case "department":
		num, name := g.Department()
		return map[string]string{num: name}, nil
	case "departmentName":
		return g.DepartmentName(), nil
	case "departmentNumber":
		s := g.DepartmentNumber()
		if len(s) > 0 && s[0] != '0' {
			if n, err := strconv.Atoi(s); err == nil {
				return n, nil
			}
		}
		return s, nil
	case "address":
		return g.Address(), nil
	case "country":
		return g.Country(), nil
	case "latitude":
		if len(args) >= 2 {
			return g.Latitude(argFloat(args, 0, -90), argFloat(args, 1, 90))
		}
		return g.Latitude()
	case "longitude":
		if len(args) >= 2 {
			return g.Longitude(argFloat(args, 0, -180), argFloat(args, 1, 180))
		}
		return g.Longitude()
	case "localCoordinates":
		c := g.LocalCoordinates()
		return map[string]float64{"latitude": c.Latitude, "longitude": c.Longitude}, nil

	// PhoneNumber
	case "phoneNumber":
		return g.PhoneNumber(), nil
	case "e164PhoneNumber":
		return g.E164PhoneNumber(), nil
	case "imei":
		return g.IMEI(), nil
	case "mobileNumber":
		return g.MobileNumber(), nil
	case "tollFreePhoneNumber":
		return g.TollFreePhoneNumber(), nil
	case "tollFreeAreaCode":
		return g.TollFreeAreaCode(), nil
	case "phoneNumberWithExtension":
		return g.PhoneNumberWithExtension(), nil
	case "areaCode":
		return g.AreaCode(), nil
	case "exchangeCode":
		return g.ExchangeCode(), nil
	case "serviceNumber":
		return g.ServiceNumber(), nil

	// Company
	case "company":
		return g.Company(), nil
	case "companySuffix":
		return g.CompanySuffix(), nil
	case "jobTitle":
		return g.JobTitle(), nil
	case "catchPhrase":
		return g.CatchPhrase(), nil
	case "bs":
		return g.BS(), nil
	case "ein":
		return g.EIN()
	case "vat":
		if len(args) > 0 {
			switch v := args[0].(type) {
			case bool:
				return g.VATFormatted(v)
			case string:
				return g.VATWithType(v)
			}
		}
		return g.VAT()
	case "btw":
		return g.BTW()
	case "siren":
		return g.SIREN(argBool(args, 0, true))
	case "siret":
		return g.SIRET(argBool(args, 0, true))

	// Internet
	case "email":
		return g.Email(), nil
	case "safeEmail":
		return g.SafeEmail(), nil
	case "freeEmail":
		return g.FreeEmail(), nil
	case "companyEmail":
		return g.CompanyEmail(), nil
	case "freeEmailDomain":
		return g.FreeEmailDomain(), nil
	case "safeEmailDomain":
		return g.SafeEmailDomain(), nil
	case "userName":
		return g.UserName(), nil
	case "password":
		return g.Password(argInt(args, 0, 6), argInt(args, 1, 20))
	case "domainName":
		return g.DomainName(), nil
	case "domainWord":
		return g.DomainWord(), nil
	case "tld":
		return g.TLD(), nil
	case "url":
		return g.URL(), nil
	case "slug":
		return g.SlugWith(argInt(args, 0, 6), argBool(args, 1, true)), nil
	case "ipv4":
		return g.IPv4(), nil
	case "ipv6":
		return g.IPv6(), nil
	case "localIpv4":
		return g.LocalIPv4(), nil
	case "macAddress":
		return g.MACAddress(), nil

	// DateTime
	case "unixTime":
		t, err := parseFixtureTime(argOrNil(args, 0))
		if err != nil {
			return nil, err
		}
		return g.UnixTime(t), nil
	case "dateTime":
		t, err := parseFixtureTime(argOrNil(args, 0))
		if err != nil {
			return nil, err
		}
		dt := g.DateTime(t)
		return map[string]any{"timestamp": dt.Unix(), "iso8601": dt.Format("2006-01-02T15:04:05-0700")}, nil
	case "dateTimeAD":
		t, err := parseFixtureTime(argOrNil(args, 0))
		if err != nil {
			return nil, err
		}
		dt := g.DateTimeAD(t)
		return map[string]any{"timestamp": dt.Unix(), "iso8601": dt.Format("2006-01-02T15:04:05-0700")}, nil
	case "iso8601":
		t, err := parseFixtureTime(argOrNil(args, 0))
		if err != nil {
			return nil, err
		}
		return g.ISO8601(t), nil
	case "date":
		t, err := parseFixtureTime(argOrNil(args, 1))
		if err != nil {
			return nil, err
		}
		return g.Date(argString(args, 0, "Y-m-d"), t), nil
	case "time":
		t, err := parseFixtureTime(argOrNil(args, 1))
		if err != nil {
			return nil, err
		}
		return g.Time(argString(args, 0, "H:i:s"), t), nil
	case "dateTimeBetween":
		start, err := parseFixtureTime(args[0])
		if err != nil {
			return nil, err
		}
		end, err := parseFixtureTime(args[1])
		if err != nil {
			return nil, err
		}
		dt, err := g.DateTimeBetween(start, end)
		if err != nil {
			return nil, err
		}
		return map[string]any{"timestamp": dt.Unix(), "iso8601": dt.Format("2006-01-02T15:04:05-0700")}, nil
	case "dateTimeInInterval":
		base, err := parseFixtureTime(args[0])
		if err != nil {
			return nil, err
		}
		dur, err := parseFixtureDuration(argString(args, 1, "+5 days"))
		if err != nil {
			return nil, err
		}
		dt := g.DateTimeInInterval(base, dur)
		return map[string]any{"timestamp": dt.Unix(), "iso8601": dt.Format("2006-01-02T15:04:05-0700")}, nil
	case "amPm":
		t, _ := parseFixtureTime(argOrNil(args, 0))
		return g.AMPM(t), nil
	case "dayOfMonth":
		t, _ := parseFixtureTime(argOrNil(args, 0))
		return g.DayOfMonth(t), nil
	case "dayOfWeek":
		t, _ := parseFixtureTime(argOrNil(args, 0))
		return g.DayOfWeek(t), nil
	case "month":
		t, _ := parseFixtureTime(argOrNil(args, 0))
		return g.Month(t), nil
	case "monthName":
		t, _ := parseFixtureTime(argOrNil(args, 0))
		return g.MonthName(t), nil
	case "year":
		t, _ := parseFixtureTime(argOrNil(args, 0))
		return g.Year(t), nil
	case "century":
		return g.Century(), nil
	case "timezone":
		if len(args) > 0 && args[0] != nil {
			return g.Timezone(argString(args, 0, ""))
		}
		return g.Timezone()

	// Payment
	case "creditCardType":
		return g.CreditCardType(), nil
	case "creditCardNumber":
		var opts []faker.CreditCardOption
		if t := argString(args, 0, ""); t != "" {
			opts = append(opts, faker.WithCardType(t))
		}
		if argBool(args, 1, false) {
			opts = append(opts, faker.WithCardFormatted(argString(args, 2, "-")))
		}
		return g.CreditCardNumber(opts...)
	case "iban":
		var opts []faker.IBANOption
		if cc := argString(args, 0, ""); cc != "" {
			opts = append(opts, faker.WithIBANCountry(cc))
		}
		if pref := argString(args, 1, ""); pref != "" {
			opts = append(opts, faker.WithIBANPrefix(pref))
		}
		if len(args) >= 3 && args[2] != nil {
			opts = append(opts, faker.WithIBANLength(argInt(args, 2, 0)))
		}
		return g.IBAN(opts...)
	case "swiftBicNumber":
		return g.SwiftBICNumber(), nil
	case "bankAccountNumber":
		return g.BankAccountNumber()
	case "bankRoutingNumber":
		return g.BankRoutingNumber()
	case "bank":
		return g.Bank()

	// Color
	case "hexColor":
		return g.HexColor(), nil
	case "safeHexColor":
		return g.SafeHexColor(), nil
	case "rgbColorAsArray":
		c := g.RGBColorAsArray()
		return []int{c[0], c[1], c[2]}, nil
	case "rgbColor":
		return g.RGBColor(), nil
	case "rgbCssColor":
		return g.RGBCSSColor(), nil
	case "rgbaCssColor":
		return g.RGBACSSColor(), nil
	case "safeColorName":
		return g.SafeColorName(), nil
	case "colorName":
		return g.ColorName(), nil
	case "hslColor":
		return g.HSLColor(), nil
	case "hslColorAsArray":
		c := g.HSLColorAsArray()
		return []int{c[0], c[1], c[2]}, nil

	// File, UUID, Barcode, Misc, Medical
	case "mimeType":
		return g.MimeType(), nil
	case "fileExtension":
		return g.FileExtension(), nil
	case "uuid":
		return g.UUID(), nil
	case "ean13":
		return g.EAN13(), nil
	case "ean8":
		return g.EAN8(), nil
	case "isbn10":
		return g.ISBN10(), nil
	case "isbn13":
		return g.ISBN13(), nil
	case "boolean":
		return g.Boolean(argInt(args, 0, 50)), nil
	case "md5":
		return g.MD5(), nil
	case "sha1":
		return g.SHA1(), nil
	case "sha256":
		return g.SHA256(), nil
	case "locale":
		return g.LocaleCode(), nil
	case "countryCode":
		return g.CountryCode(), nil
	case "countryISOAlpha3":
		return g.CountryISOAlpha3(), nil
	case "languageCode":
		return g.LanguageCode(), nil
	case "currencyCode":
		return g.CurrencyCode(), nil
	case "emoji":
		return g.Emoji(), nil
	case "bloodType":
		return g.BloodType(), nil
	case "bloodRh":
		return g.BloodRh(), nil
	case "bloodGroup":
		return g.BloodGroup(), nil

	// Text
	case "realText":
		return g.RealTextWith(argInt(args, 0, 200), argInt(args, 1, 2))
	case "realTextBetween":
		return g.RealTextBetween(argInt(args, 0, 160), argInt(args, 1, 200), argInt(args, 2, 2))

	// UserAgent
	case "macProcessor":
		return g.MacProcessor(), nil
	case "linuxProcessor":
		return g.LinuxProcessor(), nil
	case "chrome":
		return g.Chrome(), nil
	case "msedge":
		return g.MSEdge(), nil
	case "safari":
		return g.Safari(), nil
	case "opera":
		return g.Opera(), nil
	case "internetExplorer":
		return g.InternetExplorer(), nil
	case "windowsPlatformToken":
		return g.WindowsPlatformToken(), nil
	case "macPlatformToken":
		return g.MacPlatformToken(), nil
	case "iosMobileToken":
		return g.IOSMobileToken(), nil
	case "linuxPlatformToken":
		return g.LinuxPlatformToken(), nil

	// Biased
	case "biasedNumberBetween":
		var fn func(float64) float64
		switch argString(args, 2, "sqrt") {
		case "unbiased":
			fn = faker.BiasUnbiased
		case "linearLow":
			fn = faker.BiasLinearLow
		case "linearHigh":
			fn = faker.BiasLinearHigh
		default:
			fn = faker.BiasSqrt
		}
		return g.BiasedNumberBetween(argInt64(args, 0, 0), argInt64(args, 1, 100), fn)

	// HtmlLorem & Image
	case "randomHtml":
		return g.RandomHTML(argInt(args, 0, 4), argInt(args, 1, 4))
	case "imageUrl":
		var opts []faker.ImageURLOption
		if len(args) >= 2 {
			opts = append(opts, faker.WithImageSize(argInt(args, 0, 640), argInt(args, 1, 480)))
		}
		if len(args) >= 3 && args[2] != nil {
			opts = append(opts, faker.WithImageCategory(argString(args, 2, "")))
		}
		if len(args) >= 4 && args[3] != nil {
			opts = append(opts, faker.WithImageRandomize(argBool(args, 3, true)))
		}
		if len(args) >= 5 && args[4] != nil {
			opts = append(opts, faker.WithImageWord(argString(args, 4, "")))
		}
		if len(args) >= 6 && args[5] != nil {
			opts = append(opts, faker.WithImageGray(argBool(args, 5, false)))
		}
		if len(args) >= 7 && args[6] != nil {
			opts = append(opts, faker.WithImageFormat(argString(args, 6, "png")))
		}
		return g.ImageURL(opts...)

	default:
		return nil, fmt.Errorf("unhandled conformance method %q", method)
	}
}

func argOrNil(args []any, idx int) any {
	if idx >= len(args) {
		return nil
	}
	return args[idx]
}

func TestUKVATChecksumFormatMatchesPHP(t *testing.T) {
	g, err := faker.New(faker.WithLocale("en_GB"), faker.WithSeed(1))
	if err != nil {
		t.Fatal(err)
	}
	vat, err := g.VAT()
	if err != nil || !faker.IsValidGBVAT(vat) || fmt.Sprintf("%x", sha256.Sum256([]byte(vat))) != "e5e040aeb83391819dead6cd74ab23935fa884b0656b6be156fc42e399baff0f" {
		t.Fatal("VAT checksum format differs from PHP")
	}
}
