package validator

import (
	"testing"

	. "github.com/go-playground/assert/v2"
)

// Reproduces upstream issue 1325: required_without / excluded_with "not doing
// anything" with nested structs (value and pointer), with and without inner
// field validations.

type i1325LeafA struct {
	MyString string
}

type i1325LeafB struct {
	MyOtherString string
}

type i1325Earth struct {
	MyURLString string `validate:"required,url"`
}

type i1325Air struct {
	MyUUIDString string `validate:"required,uuid"`
}

// i1325ValueOuter is the reporter's OuterStruct / NoPointer: an XOR expressed
// with required_without + excluded_with between two value (non-pointer) structs.
type i1325ValueOuter struct {
	A i1325LeafA `validate:"required_without=B,excluded_with=B"`
	B i1325LeafB `validate:"required_without=A,excluded_with=A"`
}

// i1325PtrOuter is the reporter's Pointer: the same XOR with pointer structs.
type i1325PtrOuter struct {
	Fire  *i1325LeafA `validate:"required_without=Water,excluded_with=Water"`
	Water *i1325LeafB `validate:"required_without=Fire,excluded_with=Fire"`
}

// i1325ValueInner is the reporter's NoPointerInnerValidations.
type i1325ValueInner struct {
	Earth i1325Earth `validate:"required_without=Air,excluded_with=Air"`
	Air   i1325Air   `validate:"required_without=Earth,excluded_with=Earth"`
}

// i1325PtrInner is the reporter's PointerInnerValidations.
type i1325PtrInner struct {
	Earth *i1325Earth `validate:"required_without=Air,excluded_with=Air"`
	Air   *i1325Air   `validate:"required_without=Earth,excluded_with=Earth"`
}

var (
	i1325A        = i1325LeafA{MyString: "test"}
	i1325B        = i1325LeafB{MyOtherString: "123abcd"}
	i1325EarthBad = i1325Earth{MyURLString: "missingProtocol.www.google.com"}
	i1325AirBad   = i1325Air{MyUUIDString: "not a uuid"}
)

// Setup 1 (also covers NoPointer): value structs. Both required_without and
// excluded_with must fire across the zero-value / populated boundary.
func TestIssue1325RequiredWithoutExcludedWithValueStructs(t *testing.T) {
	validate := New()

	// Neither set: both are zero-value structs, treated as absent, so both
	// must fail required_without.
	errs := validate.Struct(&i1325ValueOuter{})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325ValueOuter.A", "i1325ValueOuter.A", "A", "A", "required_without")
	AssertError(t, errs, "i1325ValueOuter.B", "i1325ValueOuter.B", "B", "B", "required_without")

	// Only one set: passes.
	Equal(t, validate.Struct(&i1325ValueOuter{A: i1325A}), nil)
	Equal(t, validate.Struct(&i1325ValueOuter{B: i1325B}), nil)

	// Both set: must fail excluded_with.
	errs = validate.Struct(&i1325ValueOuter{A: i1325A, B: i1325B})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325ValueOuter.A", "i1325ValueOuter.A", "A", "A", "excluded_with")
	AssertError(t, errs, "i1325ValueOuter.B", "i1325ValueOuter.B", "B", "B", "excluded_with")
}

// Setup 2: pointer structs. required_without fires on nil and excluded_with
// fires when both are set.
func TestIssue1325RequiredWithoutExcludedWithPointerStructs(t *testing.T) {
	validate := New()

	errs := validate.Struct(&i1325PtrOuter{})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325PtrOuter.Fire", "i1325PtrOuter.Fire", "Fire", "Fire", "required_without")
	AssertError(t, errs, "i1325PtrOuter.Water", "i1325PtrOuter.Water", "Water", "Water", "required_without")

	Equal(t, validate.Struct(&i1325PtrOuter{Fire: &i1325A}), nil)
	Equal(t, validate.Struct(&i1325PtrOuter{Water: &i1325B}), nil)

	errs = validate.Struct(&i1325PtrOuter{Fire: &i1325A, Water: &i1325B})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325PtrOuter.Fire", "i1325PtrOuter.Fire", "Fire", "Fire", "excluded_with")
	AssertError(t, errs, "i1325PtrOuter.Water", "i1325PtrOuter.Water", "Water", "Water", "excluded_with")
}

// Setup 3: pointer structs with inner field validations. The XOR tags must
// gate the nested traversal so only the relevant errors surface.
func TestIssue1325PointerInnerValidations(t *testing.T) {
	validate := New()

	// Neither set: only required_without, no inner traversal.
	errs := validate.Struct(&i1325PtrInner{})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325PtrInner.Earth", "i1325PtrInner.Earth", "Earth", "Earth", "required_without")
	AssertError(t, errs, "i1325PtrInner.Air", "i1325PtrInner.Air", "Air", "Air", "required_without")

	// Only Earth set: only the inner url error.
	errs = validate.Struct(&i1325PtrInner{Earth: &i1325EarthBad})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 1)
	AssertError(t, errs, "i1325PtrInner.Earth.MyURLString", "i1325PtrInner.Earth.MyURLString", "MyURLString", "MyURLString", "url")

	// Only Air set: only the inner uuid error.
	errs = validate.Struct(&i1325PtrInner{Air: &i1325AirBad})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 1)
	AssertError(t, errs, "i1325PtrInner.Air.MyUUIDString", "i1325PtrInner.Air.MyUUIDString", "MyUUIDString", "MyUUIDString", "uuid")

	// Both set: only excluded_with, no inner traversal.
	errs = validate.Struct(&i1325PtrInner{Earth: &i1325EarthBad, Air: &i1325AirBad})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325PtrInner.Earth", "i1325PtrInner.Earth", "Earth", "Earth", "excluded_with")
	AssertError(t, errs, "i1325PtrInner.Air", "i1325PtrInner.Air", "Air", "Air", "excluded_with")
}

// Setup 4: value structs with inner field validations. The reported bug was
// that required_without / excluded_with did not fire at all across the
// zero-value boundary; they must now enforce the XOR.
func TestIssue1325ValueInnerValidationsXORTags(t *testing.T) {
	validate := New()

	// Neither set: required_without fires on both nested structs.
	errs := validate.Struct(&i1325ValueInner{})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325ValueInner.Earth", "i1325ValueInner.Earth", "Earth", "Earth", "required_without")
	AssertError(t, errs, "i1325ValueInner.Air", "i1325ValueInner.Air", "Air", "Air", "required_without")

	// Both set: excluded_with fires on both nested structs.
	errs = validate.Struct(&i1325ValueInner{Earth: i1325EarthBad, Air: i1325AirBad})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "i1325ValueInner.Earth", "i1325ValueInner.Earth", "Earth", "Earth", "excluded_with")
	AssertError(t, errs, "i1325ValueInner.Air", "i1325ValueInner.Air", "Air", "Air", "excluded_with")
}

// Must not change: value (non-pointer) structs are always traversed, so a
// zero-value sibling struct still has its inner required tag evaluated. This
// is documented behaviour for non-pointer nested structs and is why pointers
// are recommended for optional nested structs.
func TestIssue1325ValueInnerZeroStructIsTraversed(t *testing.T) {
	validate := New()

	// Earth valid, Air zero-value. required_without/excluded_with both pass,
	// but Air is still traversed and its inner required fires.
	errs := validate.Struct(&i1325ValueInner{Earth: i1325Earth{MyURLString: "https://www.google.com"}})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 1)
	AssertError(t, errs, "i1325ValueInner.Air.MyUUIDString", "i1325ValueInner.Air.MyUUIDString", "MyUUIDString", "MyUUIDString", "required")
}

// Must not change: the requiredStructEnabled option still controls the
// back-compat skip of plain `required` on non-pointer structs; it must not
// leak into the required_without/excluded_with cross-field path.
func TestIssue1325RequiredOnNonPointerStructStillOptionGated(t *testing.T) {
	type reqStruct struct {
		Inner i1325LeafA `validate:"required"`
	}

	// Default: `required` on a zero-value non-pointer struct is skipped.
	Equal(t, New().Struct(&reqStruct{}), nil)

	// With the option enabled: it fails, matching the field-is-empty result.
	NotEqual(t, New(WithRequiredStructEnabled()).Struct(&reqStruct{}), nil)
}

// Must not change: the scalar cross-field behaviour that the struct fix relies
// on is unaffected.
func TestIssue1325ScalarCrossFieldUnaffected(t *testing.T) {
	validate := New()

	type scalar struct {
		A string `validate:"required_without=B,excluded_with=B"`
		B string `validate:"required_without=A,excluded_with=A"`
	}

	Equal(t, validate.Struct(&scalar{A: "x"}), nil)
	Equal(t, validate.Struct(&scalar{B: "y"}), nil)

	errs := validate.Struct(&scalar{})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "scalar.A", "scalar.A", "A", "A", "required_without")
	AssertError(t, errs, "scalar.B", "scalar.B", "B", "B", "required_without")

	errs = validate.Struct(&scalar{A: "x", B: "y"})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 2)
	AssertError(t, errs, "scalar.A", "scalar.A", "A", "A", "excluded_with")
	AssertError(t, errs, "scalar.B", "scalar.B", "B", "B", "excluded_with")
}
