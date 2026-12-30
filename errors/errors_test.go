package errors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tkrop/go-testing/test"

	"github.com/tkrop/go-kube/errors"
)

type notError interface {
	NotErrorMethod()
}

type testError struct {
	message string
}

func (e *testError) Error() string {
	return e.message
}

type errorParams struct {
	call func(t test.Test, base error)
}

var errorTestCases = map[string]errorParams{
	"nil": {call: func(t test.Test, _ error) {
		assert.Equal(t, error(nil), errors.Wrap(nil))
	}},
	"from-nil": {call: func(t test.Test, _ error) {
		assert.Equal(t, (*errors.Error)(nil), errors.From(nil))
	}},
	"unwrap": {call: func(t test.Test, base error) {
		assert.Equal(t, base, errors.From(base).Unwrap())
	}},
	"matches-true": {call: func(t test.Test, base error) {
		assert.True(t, errors.From(base).Matches(base))
	}},
	"matches-false": {call: func(t test.Test, base error) {
		assert.False(t, errors.From(base).Matches(errors.New("other")))
	}},
	"cast-true": {call: func(t test.Test, base error) {
		assert.True(t, errors.From(base).Cast(new(error)))
	}},
	"cast-false": {call: func(t test.Test, base error) {
		assert.False(t, errors.From(base).Cast(new(notError)))
	}},
	"is-true": {call: func(t test.Test, base error) {
		assert.True(t, errors.Is(errors.Wrap(base), base))
	}},
	"is-false": {call: func(t test.Test, base error) {
		assert.False(t, errors.Is(errors.Wrap(base), errors.New("other")))
	}},
	"as-true": {call: func(t test.Test, base error) {
		assert.True(t, errors.As(errors.Wrap(base), new(error)))
	}},
	"as-false": {call: func(t test.Test, base error) {
		assert.False(t, errors.As(errors.Wrap(base), new(notError)))
	}},
	"error-string": {call: func(t test.Test, base error) {
		assert.Equal(t, "base", errors.Wrap(base).Error())
	}},
	"string-string": {call: func(t test.Test, base error) {
		assert.Equal(t, "base", errors.From(base).String())
	}},
	"new-method": {call: func(t test.Test, base error) {
		err := errors.From(base).New("- extra [%s]", "info")
		assert.Error(t, err)
		assert.Equal(t, err.Error(), "base - extra [info]")
	}},
	"wrap-pos": {call: func(t test.Test, base error) {
		cause := &testError{message: "cause"}
		err := errors.From(base).New("- pos: %[1]w", cause)
		assert.Equal(t, "base - pos: cause", err.Error())
		assert.True(t, errors.Is(err, base))
		assert.True(t, errors.Is(err, cause))
		var target *testError
		assert.True(t, errors.As(err, &target))
		assert.Equal(t, cause, target)
	}},
	"wrap-empty": {call: func(t test.Test, base error) {
		err := errors.From(base).Wrap("not wrap")
		assert.Nil(t, err)
	}},
	"wrap-nil": {call: func(t test.Test, base error) {
		err := errors.From(base).Wrap("not wrap [%s, %v]", "arg", nil)
		assert.Nil(t, err)
	}},
	"wrap-error": {call: func(t test.Test, base error) {
		cause := &testError{message: "wrapped"}
		err := errors.From(base).Wrap("- wrap [%s]: %w", "arg", cause)
		assert.Error(t, err)
		assert.Equal(t, err.Error(), "base - wrap [arg]: wrapped")
		assert.True(t, errors.Is(err, base))
		assert.True(t, errors.Is(err, cause))
		var target *testError
		assert.True(t, errors.As(err, &target))
		assert.Equal(t, cause, target)
	}},
	"wrap-deep": {call: func(t test.Test, base error) {
		cause := &testError{message: "wrapped"}
		err := errors.From(base).New("- wrap: %w", cause)
		deep := err.Wrap("- deep: %w", cause)
		assert.Equal(t, "base - wrap: wrapped - deep: wrapped", deep.Error())
		assert.True(t, errors.Is(deep, base))
		assert.True(t, errors.Is(deep, cause))
	}},
}

func TestErrorMethods(t *testing.T) {
	test.Map(t, errorTestCases).
		Run(func(t test.Test, param errorParams) {
			// Given
			base := errors.New("base")

			// When & Then
			param.call(t, base)
		})
}
