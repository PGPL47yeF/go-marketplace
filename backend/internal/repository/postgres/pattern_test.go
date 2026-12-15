package postgres

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContainsPattern(t *testing.T) {
	cases := map[string]*string{
		"":            nil,
		"   ":         nil,
		"phone":       strPtr("%phone%"),
		"  iPhone 15": strPtr("%iPhone 15%"),
		"100%":        strPtr(`%100\%%`),
		"a_b":         strPtr(`%a\_b%`),
		`back\slash`:  strPtr(`%back\\slash%`),
	}
	for in, want := range cases {
		got := ContainsPattern(in)
		if want == nil {
			assert.Nil(t, got, in)
			continue
		}
		if assert.NotNil(t, got, in) {
			assert.Equal(t, *want, *got, in)
		}
	}
}

func strPtr(s string) *string { return &s }
