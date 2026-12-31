package osc_test

import (
	"github.com/isthiscoding/monitormix/internal/osc"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		addr string
		args []any
		want []byte
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := osc.Encode(tt.addr, tt.args...)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("Encode() = %v, want %v", got, tt.want)
			}
		})
	}
}
