package safetynet

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func noPanic() (err error) {
	defer Rescue(&err)
	return nil
}

func mayPanic(v any) (err error) {
	defer Rescue(&err)

	if v != nil {
		panic(v)
	}
	return errors.New("miss!")
}

func TestRescueWithNoError(t *testing.T) {
	err := noPanic()
	assert.NoError(t, err)
}

func TestRescueWithOtherError(t *testing.T) {
	err := mayPanic(nil)
	assert.Error(t, err)

	_, ok := err.(PanicError)
	assert.False(t, ok)

	assert.EqualError(t, err, "miss!")
}

func TestRescueWithErrorPanic(t *testing.T) {
	err := mayPanic("Ta-da!")
	assert.Error(t, err)

	_, ok := err.(PanicError)
	assert.True(t, ok)
	assert.EqualError(t, err, "panic: Ta-da!")
}

func TestError(t *testing.T) {
	testcases := []struct {
		v        any
		expected string
	}{
		{nil, "panic: <nil>"},
		{1, "panic: 1"},
		{hourMin{hour: 12, min: 35}, "panic: {hour:12 min:35}"},
		{hourMinWithStringer{hour: 12, min: 35}, "panic: 12:35"},
	}

	for _, tc := range testcases {
		t.Run("", func(t *testing.T) {
			err := NewPanicError(tc.v)
			assert.EqualError(t, err, tc.expected)
		})
	}
}

func TestUnwrap(t *testing.T) {
	original := errors.New("1")
	testcases := []struct {
		v                     any
		expected              string
		expectedEqualOriginal bool
	}{
		{1, "1", false},
		{original, "1", true},
	}

	for _, tc := range testcases {
		t.Run("", func(t *testing.T) {
			err := errors.Unwrap(NewPanicError(tc.v))
			assert.NotNil(t, err)

			assert.EqualError(t, err, tc.expected)
			assert.Equal(t, tc.expectedEqualOriginal, errors.Is(err, original))
		})
	}
}

func TestFormat(t *testing.T) {
	err := mayPanic("Ta-da!")
	perr, _ := err.(PanicError)

	str := perr.String()
	expecteds := []string{
		"github.com/mai7star/safetynet.mayPanic()\n\t\tgithub.com/mai7star/safetynet/src_test.go:21",
		"github.com/mai7star/safetynet.TestFormat()\n\t\tgithub.com/mai7star/safetynet/src_test.go:92\n",
	}
	for _, expected := range expecteds {
		assert.Contains(t, str, expected)
	}
}

func TestMarshalJSON(t *testing.T) {
	err := mayPanic("Ta-da!")
	perr, _ := err.(PanicError)

	json, _ := json.Marshal(perr)
	expecteds := []string{
		`{"file":"github.com/mai7star/safetynet/src_test.go()","line":21,"func":"github.com/mai7star/safetynet.mayPanic"}`,
		`{"file":"github.com/mai7star/safetynet/src_test.go()","line":106,"func":"github.com/mai7star/safetynet.TestMarshalJSON"`,
	}
	for _, expected := range expecteds {
		assert.Contains(t, string(json), expected)
	}
}

type hourMin struct {
	hour int
	min  int
}

type hourMinWithStringer hourMin

func (p hourMinWithStringer) String() string {
	return fmt.Sprintf("%d:%d", p.hour, p.min)
}
