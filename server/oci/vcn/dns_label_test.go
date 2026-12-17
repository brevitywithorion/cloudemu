package vcn_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDNSLabelIsValidated(t *testing.T) {
	f := newFixture(t)
	vcnID := f.newVCN()

	cases := []struct {
		label string
		want  int
	}{
		{"bad label!", http.StatusBadRequest},
		{"1abc", http.StatusBadRequest},
		{"has-dash", http.StatusBadRequest},
		{"abcdefghijklmnop", http.StatusBadRequest}, // 16 characters
		{"a", http.StatusOK},
		{"Vcn2", http.StatusOK},
		{"abcdefghijklmno", http.StatusOK}, // 15 characters
	}

	for i, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			w := f.do(http.MethodPost, "/20160918/vcns", map[string]any{
				"compartmentId": compartment,
				"cidrBlock":     "10.1.0.0/16",
				"dnsLabel":      tc.label,
			})
			assert.Equal(t, tc.want, w.Code, "vcn: %s", w.Body.String())

			w = f.do(http.MethodPost, "/20160918/subnets", map[string]any{
				"compartmentId": compartment,
				"vcnId":         vcnID,
				"cidrBlock":     "10.0." + string(rune('2'+i)) + ".0/24",
				"dnsLabel":      tc.label,
			})
			assert.Equal(t, tc.want, w.Code, "subnet: %s", w.Body.String())

			if tc.want == http.StatusBadRequest {
				assert.Equal(t, "InvalidParameter", decode(t, w)["code"])
			}
		})
	}
}
