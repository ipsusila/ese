package rs_test

import (
	"fmt"
	"testing"

	"github.com/ipsusila/ese/rs"
	"github.com/stretchr/testify/assert"
)

func TestLoadRemoteScript(t *testing.T) {
	type testCond struct {
		uri   string
		expOk bool
	}
	tests := []testCond{
		{uri: "https://raw.githubusercontent.com/mattn/anko/refs/heads/master/_example/scripts/anonymous-call.ank", expOk: true},
		{uri: "https://raw.githubusercontent.com/mattn/anko/refs/heads/master/_example/scripts/module.ank", expOk: true},
		{uri: "https://httpbin.org/json", expOk: true},
		{uri: "https://httpbin.org/bearer", expOk: false},
	}

	for _, tc := range tests {
		script := rs.NewRemoteScript(tc.uri,
			rs.WithMethod("GET"),
			rs.WithHttpHeader("Accept-Language", "*"),
		)
		src, err := script.Source()
		fmt.Println("[SRC]>>", src)

		msgs := []any{"load script from uri: %s", tc.uri}
		if tc.expOk {
			assert.NoError(t, err, msgs...)
			assert.NotEmpty(t, src, msgs...)
		} else {
			assert.Error(t, err, msgs...)
			assert.Empty(t, src, msgs...)
		}
	}
}
