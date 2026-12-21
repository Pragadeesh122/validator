package validator

import (
	"database/sql"
	"database/sql/driver"
	"reflect"
	"testing"
	"time"

	. "github.com/go-playground/assert/v2"
)

// Issue 1300: panic on min/max validation tags applied to struct backed fields.
//
// The setups below mirror what the reporters described:
//   - a null.Int style type (struct + driver.Valuer, int64 backed) tagged `max`
//   - a null.String style type (struct + driver.Valuer, string backed) tagged `min`/`max`
//   - database/sql Null* types tagged `min`/`max` without any custom type func
//   - a slice of custom structs tagged `dive,max=50`
//   - a plain custom struct field tagged `max`

// issue1300NullInt mirrors gopkg.in/guregu/null.v4 Int: a struct that exposes the
// real value through database/sql/driver.Valuer.
type issue1300NullInt struct {
	Int64 int64
	Valid bool
}

func (i issue1300NullInt) Value() (driver.Value, error) {
	if !i.Valid {
		return nil, nil
	}
	return i.Int64, nil
}

// issue1300NullString mirrors gopkg.in/guregu/null.v4 String.
type issue1300NullString struct {
	String string
	Valid  bool
}

func (s issue1300NullString) Value() (driver.Value, error) {
	if !s.Valid {
		return nil, nil
	}
	return s.String, nil
}

type issue1300Custom struct {
	Name string `validate:"required"`
}

// runStructValidation calls f and fails the test if validation panics instead of
// returning an error.
func runStructValidation(t *testing.T, f func() error) (err error) {
	t.Helper()

	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("validation panicked instead of returning a result: %v", p)
		}
	}()

	return f()
}

// assertSkippedOrFieldError accepts either of the two behaviours the issue reports
// as acceptable: the value passes validation, or a ValidationErrors entry is
// reported for the offending field. Anything else is a bug.
func assertSkippedOrFieldError(t *testing.T, err error, namespace string, tag string) {
	t.Helper()

	if err == nil {
		return
	}

	errs, ok := err.(ValidationErrors)
	if !ok {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}

	for _, fe := range errs {
		if fe.Namespace() == namespace && fe.ActualTag() == tag {
			return
		}
	}

	t.Fatalf("expected a %q error for %q, got %v", tag, namespace, errs)
}

func TestIssue1300MaxOnDriverValuerIntField(t *testing.T) {
	type User struct {
		Name    string           `json:"name"`
		Age     int              `json:"age"`
		NullAge issue1300NullInt `validate:"max=10"`
	}

	validate := New()

	err := runStructValidation(t, func() error {
		return validate.Struct(User{Name: "John Doe", Age: 30, NullAge: issue1300NullInt{Int64: 15, Valid: true}})
	})
	assertSkippedOrFieldError(t, err, "User.NullAge", "max")
}

func TestIssue1300MinMaxOnDriverValuerStringField(t *testing.T) {
	type User struct {
		Name     issue1300NullString `validate:"min=2"`
		Nickname issue1300NullString `validate:"max=10"`
	}

	validate := New()

	err := runStructValidation(t, func() error {
		return validate.Struct(User{
			Name:     issue1300NullString{String: "John Doe", Valid: true},
			Nickname: issue1300NullString{String: "jd", Valid: true},
		})
	})
	assertSkippedOrFieldError(t, err, "User.Name", "min")

	err = runStructValidation(t, func() error {
		return validate.Struct(User{
			Name:     issue1300NullString{String: "jo", Valid: true},
			Nickname: issue1300NullString{String: "a very long nickname indeed", Valid: true},
		})
	})
	assertSkippedOrFieldError(t, err, "User.Nickname", "max")
}

func TestIssue1300MinMaxOnSQLNullFields(t *testing.T) {
	type Row struct {
		Name  sql.NullString `validate:"max=10"`
		Count sql.NullInt64  `validate:"min=1"`
	}

	validate := New()

	err := runStructValidation(t, func() error {
		return validate.Struct(Row{Name: sql.NullString{String: "a very long name", Valid: true}})
	})
	assertSkippedOrFieldError(t, err, "Row.Name", "max")

	err = runStructValidation(t, func() error {
		return validate.Struct(Row{Name: sql.NullString{String: "abc", Valid: true}, Count: sql.NullInt64{Int64: 0, Valid: true}})
	})
	assertSkippedOrFieldError(t, err, "Row.Count", "min")
}

func TestIssue1300DiveMaxOnSliceOfCustomStructs(t *testing.T) {
	type ToValidate struct {
		S []issue1300Custom `validate:"dive,max=50"`
	}

	validate := New()

	err := runStructValidation(t, func() error {
		return validate.Struct(ToValidate{S: []issue1300Custom{{Name: "one"}, {Name: "two"}}})
	})
	assertSkippedOrFieldError(t, err, "ToValidate.S[0]", "max")
}

func TestIssue1300MaxOnPlainCustomStructField(t *testing.T) {
	type Holder struct {
		Custom issue1300Custom `validate:"max=5"`
	}

	validate := New(WithRequiredStructEnabled())

	err := runStructValidation(t, func() error {
		return validate.Struct(Holder{Custom: issue1300Custom{Name: "one"}})
	})
	assertSkippedOrFieldError(t, err, "Holder.Custom", "max")
}

// The following tests lock down behaviour that a fix for issue 1300 must not
// change.

func TestIssue1300MinMaxOnTimeFieldsUnaffected(t *testing.T) {
	type Event struct {
		StartedAt time.Time `validate:"max"`
		EndsAt    time.Time `validate:"min"`
	}

	validate := New()

	errs := validate.Struct(Event{
		StartedAt: time.Now().Add(-time.Hour),
		EndsAt:    time.Now().Add(time.Hour),
	})
	Equal(t, errs, nil)

	errs = validate.Struct(Event{
		StartedAt: time.Now().Add(time.Hour),
		EndsAt:    time.Now().Add(-time.Hour),
	})
	AssertError(t, errs, "Event.StartedAt", "Event.StartedAt", "StartedAt", "StartedAt", "max")
	AssertError(t, errs, "Event.EndsAt", "Event.EndsAt", "EndsAt", "EndsAt", "min")
}

func TestIssue1300RegisteredCustomTypeFuncStillWorks(t *testing.T) {
	type Row struct {
		Name  sql.NullString `validate:"max=10"`
		Count sql.NullInt64  `validate:"required,max=10"`
	}

	validate := New(WithRequiredStructEnabled())
	validate.RegisterCustomTypeFunc(issue1300ValidateValuer, sql.NullString{}, sql.NullInt64{})

	errs := validate.Struct(Row{Name: sql.NullString{String: "abc", Valid: true}, Count: sql.NullInt64{Int64: 5, Valid: true}})
	Equal(t, errs, nil)

	errs = validate.Struct(Row{Name: sql.NullString{String: "a very long name", Valid: true}, Count: sql.NullInt64{Int64: 5, Valid: true}})
	AssertError(t, errs, "Row.Name", "Row.Name", "Name", "Name", "max")

	errs = validate.Struct(Row{Name: sql.NullString{String: "abc", Valid: true}, Count: sql.NullInt64{Int64: 15, Valid: true}})
	AssertError(t, errs, "Row.Count", "Row.Count", "Count", "Count", "max")

	// A null value extracts to nil, so `required` reports it.
	errs = validate.Struct(Row{Name: sql.NullString{String: "abc", Valid: true}, Count: sql.NullInt64{}})
	AssertError(t, errs, "Row.Count", "Row.Count", "Count", "Count", "required")
}

func issue1300ValidateValuer(field reflect.Value) any {
	if valuer, ok := field.Interface().(driver.Valuer); ok {
		if val, err := valuer.Value(); err == nil {
			return val
		}
	}
	return nil
}

func TestIssue1300MaxBeforeDiveOnSliceOfCustomStructs(t *testing.T) {
	type ToValidate struct {
		S []issue1300Custom `validate:"max=2,dive"`
	}

	validate := New()

	errs := validate.Struct(ToValidate{S: []issue1300Custom{{Name: "one"}, {Name: "two"}}})
	Equal(t, errs, nil)

	errs = validate.Struct(ToValidate{S: []issue1300Custom{{Name: "one"}, {Name: "two"}, {Name: "three"}}})
	AssertError(t, errs, "ToValidate.S", "ToValidate.S", "S", "S", "max")

	// dive still validates the elements themselves.
	errs = validate.Struct(ToValidate{S: []issue1300Custom{{Name: "one"}, {Name: ""}}})
	AssertError(t, errs, "ToValidate.S[1].Name", "ToValidate.S[1].Name", "Name", "Name", "required")
}

func TestIssue1300ValidatorValueInterfaceStillUnwraps(t *testing.T) {
	type Holder struct {
		Age issue1300NullableInt `validate:"max=10"`
	}

	validate := New()

	errs := validate.Struct(Holder{Age: issue1300NullableInt{Data: 5}})
	Equal(t, errs, nil)

	errs = validate.Struct(Holder{Age: issue1300NullableInt{Data: 15}})
	AssertError(t, errs, "Holder.Age", "Holder.Age", "Age", "Age", "max")
}

type issue1300NullableInt struct {
	Data int64
}

func (n issue1300NullableInt) ValidatorValue() any {
	return n.Data
}
