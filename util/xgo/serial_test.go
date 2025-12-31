package xgo

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSerialUntilError(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		count := 0
		fn := func() error {
			count++
			return nil
		}
		err := SerialUntilError(fn, fn, fn)()
		assert.NoError(t, err)
		assert.Equal(t, 3, count)
	})

	t.Run("stop on error", func(t *testing.T) {
		count := 0
		fnSuccess := func() error {
			count++
			return nil
		}
		fnError := func() error {
			count++
			return errors.New("error")
		}
		err := SerialUntilError(fnSuccess, fnError, fnSuccess)()
		assert.Error(t, err)
		assert.Equal(t, 2, count)
	})
}

func TestSerialWhenError(t *testing.T) {
	t.Run("ReturnWhenError", func(t *testing.T) {
		count := 0
		fnSuccess := func() error {
			count++
			return nil
		}
		fnError := func() error {
			count++
			return errors.New("error")
		}

		runner := SerialWhenError(ReturnWhenError)(fnSuccess, fnError, fnSuccess)
		err := runner()
		assert.Error(t, err)
		assert.Equal(t, 2, count)
	})

	t.Run("ContinueWhenError", func(t *testing.T) {
		count := 0
		fnSuccess := func() error {
			count++
			return nil
		}
		fnError := func() error {
			count++
			return errors.New("error")
		}

		runner := SerialWhenError(ContinueWhenError)(fnSuccess, fnError, fnSuccess)
		err := runner()
		assert.Error(t, err)
		assert.Equal(t, 3, count)
	})
}
