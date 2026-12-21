package validator

import (
	"testing"

	. "github.com/go-playground/assert/v2"
)

// Reproductions and guards for upstream issue #1181: `dive` on a struct field
// panics with "dive error! can't dive on a non slice or map" since v10.15.2,
// where it used to be silently ignored.

type issue1181Empty struct{}

type issue1181Filled struct {
	First  string
	Second int
}

// structNoPanic runs v.Struct(s) and fails the test when it panics, which is
// what issue #1181 reports.
func structNoPanic(t *testing.T, v *Validate, s interface{}) (err error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Struct(%T) panicked instead of returning: %v", s, r)
		}
	}()
	return v.Struct(s)
}

func TestDiveOnEmptyStructField(t *testing.T) {
	validate := New()

	type SimpleStruct struct {
		Struct issue1181Empty `validate:"dive"`
	}

	err := structNoPanic(t, validate, SimpleStruct{})
	Equal(t, err, nil)
}

func TestDiveOnStructWithFields(t *testing.T) {
	validate := New()

	type SimpleStruct struct {
		Struct issue1181Filled `validate:"dive"`
	}

	err := structNoPanic(t, validate, SimpleStruct{Struct: issue1181Filled{First: "one", Second: 2}})
	Equal(t, err, nil)
}

func TestDiveOnStringFieldStillPanics(t *testing.T) {
	validate := New()

	type BadDive struct {
		Name string `validate:"dive"`
	}

	PanicMatches(t, func() { _ = validate.Struct(BadDive{Name: "TEST"}) }, "dive error! can't dive on a non slice or map")
}

func TestDiveOnSliceOfStructsStillValidatesElements(t *testing.T) {
	validate := New()

	type Inner struct {
		Name string `validate:"required"`
	}

	type Outer struct {
		Items []Inner `validate:"dive"`
	}

	errs := validate.Struct(Outer{Items: []Inner{{Name: "ok"}, {}}})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 1)
	AssertError(t, errs, "Outer.Items[1].Name", "Outer.Items[1].Name", "Name", "Name", "required")
}

func TestDiveOnMapOfStructsStillValidatesValues(t *testing.T) {
	validate := New()

	type Inner struct {
		Name string `validate:"required"`
	}

	type Outer struct {
		Items map[string]Inner `validate:"dive"`
	}

	errs := validate.Struct(Outer{Items: map[string]Inner{"a": {}}})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 1)
	AssertError(t, errs, "Outer.Items[a].Name", "Outer.Items[a].Name", "Name", "Name", "required")
}

func TestNestedStructValidationsWithoutDiveStillRun(t *testing.T) {
	validate := New()

	type Inner struct {
		Name string `validate:"required"`
	}

	type Outer struct {
		Sub Inner
	}

	errs := validate.Struct(Outer{})
	NotEqual(t, errs, nil)
	Equal(t, len(errs.(ValidationErrors)), 1)
	AssertError(t, errs, "Outer.Sub.Name", "Outer.Sub.Name", "Name", "Name", "required")
}
