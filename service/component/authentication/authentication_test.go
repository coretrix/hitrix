package authentication

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetUserIDFromAccessKey(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  string
		want uint64
	}{
		{"valid", "access:42:uuid", 42},
		{"maximum", "access:18446744073709551615:uuid", ^uint64(0)},
		{"negative", "access:-1:uuid", 0},
		{"overflow", "access:18446744073709551616:uuid", 0},
		{"invalid", "access:abc:uuid", 0},
		{"missing", "invalid", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, getUserIDFromAccessKey(tc.key))
		})
	}
}
