package validator

import (
	"context"
	"os"
	"strings"
	"testing"
)

// Reproductions for upstream issue 1354 "Map validation failing with ISO Codes".
//
// The reported configuration is a `map[string]string` of translations keyed by
// ISO 3166-1 alpha-2 codes, validated with:
//
//	`validate:"min=1,dive,keys,iso3166_1_alpha2,endkeys,required"`

// issue1354Translations is the reporter's field: a translation bundle keyed by
// ISO 3166-1 alpha-2 country codes.
type issue1354Translations struct {
	Translations map[string]string `validate:"min=1,dive,keys,iso3166_1_alpha2,endkeys,required"`
}

// loadIssue1354Translations reads the reported-shape fixture: one
// "<ISO 3166-1 alpha-2 code>\t<label>" record per line.
func loadIssue1354Translations(t *testing.T) map[string]string {
	t.Helper()

	b, err := os.ReadFile("testdata/issue1354_translations.tsv")
	if err != nil {
		t.Fatalf("failed to read fixture: %s", err)
	}

	translations := make(map[string]string)

	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			t.Fatalf("malformed fixture record %q", line)
		}
		translations[parts[0]] = parts[1]
	}

	if len(translations) == 0 {
		t.Fatal("fixture is empty")
	}

	return translations
}

// TestIssue1354MapKeysIso3166Alpha2 runs the exact tag from the report against
// a map whose every key is a correct ISO 3166-1 alpha-2 code. Every key is
// valid, so validation must succeed.
func TestIssue1354MapKeysIso3166Alpha2(t *testing.T) {
	validate := New()

	translations := loadIssue1354Translations(t)
	translations["US"] = "Hello"
	translations["IN"] = "नमस्ते"
	translations["DE"] = "Hallo"

	if err := validate.Struct(issue1354Translations{Translations: translations}); err != nil {
		t.Fatalf("expected valid ISO 3166-1 alpha-2 map keys to pass, got: %s", err)
	}
}

// TestIssue1354MapKeysIso3166Alpha2StructValues is the same reported
// configuration with struct values instead of plain strings, which is the
// common shape for a translation bundle and exercises the map 'keys' branch of
// traverseField for nested structs.
func TestIssue1354MapKeysIso3166Alpha2StructValues(t *testing.T) {
	type bundle struct {
		Locale string `validate:"required"`
		Text   string `validate:"required,min=1"`
	}

	type payload struct {
		Bundles map[string]bundle `validate:"min=1,dive,keys,iso3166_1_alpha2,endkeys"`
	}

	validate := New()

	err := validate.Struct(payload{Bundles: map[string]bundle{
		"US": {Locale: "en-US", Text: "Hello"},
		"IN": {Locale: "en-IN", Text: "नमस्ते"},
		"DE": {Locale: "de-DE", Text: "Hallo"},
	}})
	if err != nil {
		t.Fatalf("expected valid ISO 3166-1 alpha-2 map keys with struct values to pass, got: %s", err)
	}
}

// TestIssue1354PostcodeIso3166Alpha2FieldWithIsoMapKeys reproduces the ISO
// code lookup behind the map validation reported in issue 1354: a postcode
// validated against a sibling ISO 3166-1 alpha-2 country field, alongside a
// map keyed by ISO 3166-1 alpha-2 codes. The postcode regexes must be
// initialised for this to pass on a process that has not run any other
// postcode validation before it.
func TestIssue1354PostcodeIso3166Alpha2FieldWithIsoMapKeys(t *testing.T) {
	type address struct {
		Country  string `validate:"required,iso3166_1_alpha2"`
		Postcode string `validate:"required,postcode_iso3166_alpha2_field=Country"`
	}

	type payload struct {
		Address      address           `validate:"required"`
		Translations map[string]string `validate:"min=1,dive,keys,iso3166_1_alpha2,endkeys,required"`
	}

	validate := New()

	err := validate.Struct(payload{
		Address:      address{Country: "US", Postcode: "90210"},
		Translations: map[string]string{"US": "Hello", "DE": "Hallo"},
	})
	if err != nil {
		t.Fatalf("expected valid postcode and ISO 3166-1 alpha-2 map keys to pass, got: %s", err)
	}
}

// The checks below pin down behaviour of the reported configuration that must
// not change while the map 'keys' path is being touched.

// TestIssue1354InvalidMapKeyStillFails pins that key validation really runs:
// a bogus key must still be rejected by iso3166_1_alpha2.
func TestIssue1354InvalidMapKeyStillFails(t *testing.T) {
	validate := New()

	err := validate.Struct(issue1354Translations{Translations: map[string]string{
		"US": "Hello",
		"XX": "Nope",
	}})
	if err == nil {
		t.Fatal("expected an error for the invalid map key XX")
	}

	errs, ok := err.(ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T", err)
	}

	if len(errs) != 1 {
		t.Fatalf("expected exactly 1 error, got %d: %s", len(errs), errs)
	}

	e := errs[0]
	if e.Tag() != "iso3166_1_alpha2" {
		t.Fatalf("expected tag iso3166_1_alpha2, got %s", e.Tag())
	}

	if want := "issue1354Translations.Translations[XX]"; e.Namespace() != want {
		t.Fatalf("expected namespace %s, got %s", want, e.Namespace())
	}

	if e.Value() != "XX" {
		t.Fatalf("expected the offending key as the error value, got %v", e.Value())
	}
}

// TestIssue1354ValueRequiredAfterEndKeysStillFails pins that the value side of
// the reported tag string is still enforced after the key tags end.
func TestIssue1354ValueRequiredAfterEndKeysStillFails(t *testing.T) {
	validate := New()

	err := validate.Struct(issue1354Translations{Translations: map[string]string{"US": ""}})
	if err == nil {
		t.Fatal("expected an error for the empty translation value")
	}

	errs, ok := err.(ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T", err)
	}

	if len(errs) != 1 || errs[0].Tag() != "required" || errs[0].Namespace() != "issue1354Translations.Translations[US]" {
		t.Fatalf("expected a single required error on Translations[US], got %s", errs)
	}
}

// TestIssue1354MinOneStillFailsOnEmptyMap pins the `min=1` part of the reported
// tag string.
func TestIssue1354MinOneStillFailsOnEmptyMap(t *testing.T) {
	validate := New()

	err := validate.Struct(issue1354Translations{Translations: map[string]string{}})
	if err == nil {
		t.Fatal("expected an error for an empty translations map")
	}

	errs, ok := err.(ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T", err)
	}

	if len(errs) != 1 || errs[0].Tag() != "min" || errs[0].Param() != "1" {
		t.Fatalf("expected a single min=1 error, got %s", errs)
	}
}

// TestIssue1354Iso3166Alpha2VarStillRejectsNonCodes pins the standalone tag
// behaviour the map key validation delegates to.
func TestIssue1354Iso3166Alpha2VarStillRejectsNonCodes(t *testing.T) {
	validate := New()

	if err := validate.Var("PL", "iso3166_1_alpha2"); err != nil {
		t.Fatalf("expected PL to be a valid iso3166_1_alpha2 code, got: %s", err)
	}

	for _, invalid := range []string{"POL", "AA", "US ", "us", ""} {
		if err := validate.Var(invalid, "iso3166_1_alpha2"); err == nil {
			t.Fatalf("expected %q to be rejected by iso3166_1_alpha2", invalid)
		}
	}
}

// TestIssue1354MapKeysIso3166Alpha2CtxEntryPoints runs the reported
// configuration through the context aware entry points users wire up in
// request handlers.
func TestIssue1354MapKeysIso3166Alpha2CtxEntryPoints(t *testing.T) {
	validate := New()
	ctx := context.Background()

	translations := map[string]string{"US": "Hello", "IN": "नमस्ते", "DE": "Hallo"}

	if err := validate.StructCtx(ctx, issue1354Translations{Translations: translations}); err != nil {
		t.Fatalf("StructCtx: expected valid ISO 3166-1 alpha-2 map keys to pass, got: %s", err)
	}

	if err := validate.StructPartial(issue1354Translations{Translations: translations}, "Translations"); err != nil {
		t.Fatalf("StructPartial: expected valid ISO 3166-1 alpha-2 map keys to pass, got: %s", err)
	}

	if err := validate.StructFiltered(issue1354Translations{Translations: translations}, func(_ []byte) bool {
		return false
	}); err != nil {
		t.Fatalf("StructFiltered: expected valid ISO 3166-1 alpha-2 map keys to pass, got: %s", err)
	}
}
