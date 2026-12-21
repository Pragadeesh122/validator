package validator

import (
	"testing"

	. "github.com/go-playground/assert/v2"
)

// Regression coverage for upstream issue 1319: `unique` (and `unique=Field`) panicking when a
// pointer slice contains nil elements. Every test below drives the public entry points exactly the
// way a user does: a fresh Validate from New(), struct tags, and Struct/Var.

// noPanic runs fn and fails the test when it panics, which is the failure mode reported in issue 1319
// (`panic: reflect: call of reflect.Value.FieldByName on zero Value`).
func noPanic(t *testing.T, fn func() error) (err error) {
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("unexpected panic: %v", r)
		}
	}()

	return fn()
}

type uniqueInner struct {
	Name string
}

// TestIssue1319UniqueFieldNameSliceWithNilElement is the setup from the issue body verbatim.
func TestIssue1319UniqueFieldNameSliceWithNilElement(t *testing.T) {
	validate := New()

	err := noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique=Name"`
		}{F1: []*uniqueInner{nil}}
		return validate.Struct(e)
	})

	// A lone nil element is a single distinct value, so it is unique.
	Equal(t, err, nil)
}

// TestIssue1319UniqueFieldNameSliceWithDuplicateNilElements covers nil elements colliding with each
// other instead of panicking.
func TestIssue1319UniqueFieldNameSliceWithDuplicateNilElements(t *testing.T) {
	validate := New()

	err := noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique=Name"`
		}{F1: []*uniqueInner{nil, nil}}
		return validate.Struct(e)
	})

	NotEqual(t, err, nil)
	AssertError(t, err, "F1", "F1", "F1", "F1", "unique")
}

// TestIssue1319UniqueFieldNameSliceWithNilAndDuplicateNames makes sure a nil element does not stop
// the remaining elements from being compared with each other.
func TestIssue1319UniqueFieldNameSliceWithNilAndDuplicateNames(t *testing.T) {
	validate := New()

	err := noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique=Name"`
		}{F1: []*uniqueInner{nil, {Name: "one"}, {Name: "one"}}}
		return validate.Struct(e)
	})

	NotEqual(t, err, nil)
	AssertError(t, err, "F1", "F1", "F1", "F1", "unique")

	err = noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique=Name"`
		}{F1: []*uniqueInner{nil, {Name: "one"}, {Name: "two"}}}
		return validate.Struct(e)
	})

	Equal(t, err, nil)
}

// TestIssue1319UniqueNoParamSliceWithNilElement exercises the same reported tag without a field
// parameter, which took the other branch of isUnique before nils were handled.
func TestIssue1319UniqueNoParamSliceWithNilElement(t *testing.T) {
	validate := New()

	err := noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique"`
		}{F1: []*uniqueInner{nil}}
		return validate.Struct(e)
	})

	Equal(t, err, nil)

	err = noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique"`
		}{F1: []*uniqueInner{nil, {Name: "one"}, {Name: "one"}}}
		return validate.Struct(e)
	})

	NotEqual(t, err, nil)
	AssertError(t, err, "F1", "F1", "F1", "F1", "unique")
}

// TestIssue1319UniqueFieldNameCombinedWithDiveRequired is the combination the reporter was after:
// reject nil elements while still requiring unique Name values.
func TestIssue1319UniqueFieldNameCombinedWithDiveRequired(t *testing.T) {
	validate := New()

	err := noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique=Name,dive,required"`
		}{F1: []*uniqueInner{nil}}
		return validate.Struct(e)
	})

	NotEqual(t, err, nil)
	AssertError(t, err, "F1[0]", "F1[0]", "F1[0]", "F1[0]", "required")

	err = noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique=Name,dive,required"`
		}{F1: []*uniqueInner{{Name: "one"}, {Name: "one"}}}
		return validate.Struct(e)
	})

	NotEqual(t, err, nil)
	AssertError(t, err, "F1", "F1", "F1", "F1", "unique")

	err = noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"unique=Name,dive,required"`
		}{F1: []*uniqueInner{nil, {Name: "one"}, {Name: "two"}}}
		return validate.Struct(e)
	})

	NotEqual(t, err, nil)
	AssertError(t, err, "F1[0]", "F1[0]", "F1[0]", "F1[0]", "required")
}

// TestIssue1319DiveRequiredStillDetectsNilElements pins the workaround the reporter used as the
// baseline: `dive,required` alone must keep failing on nil elements.
func TestIssue1319DiveRequiredStillDetectsNilElements(t *testing.T) {
	validate := New()

	err := noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"dive,required"`
		}{F1: []*uniqueInner{nil}}
		return validate.Struct(e)
	})

	NotEqual(t, err, nil)
	AssertError(t, err, "F1[0]", "F1[0]", "F1[0]", "F1[0]", "required")

	err = noPanic(t, func() error {
		e := struct {
			F1 []*uniqueInner `validate:"dive,required"`
		}{F1: []*uniqueInner{{Name: "one"}}}
		return validate.Struct(e)
	})

	Equal(t, err, nil)
}
