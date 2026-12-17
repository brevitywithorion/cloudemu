package vcn

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/stackshy/cloudemu/v2/server/wire/ocirest"
)

// maxDNSLabelLen is the longest DNS label OCI accepts on a VCN or subnet.
const maxDNSLabelLen = 15

// dnsLabelPattern is OCI's rule for VCN and subnet DNS labels: a letter
// followed by letters or digits.
var dnsLabelPattern = regexp.MustCompile(fmt.Sprintf(`^[A-Za-z][A-Za-z0-9]{0,%d}$`, maxDNSLabelLen-1))

// requireValidDNSLabel writes a 400 InvalidParameter and returns false when a
// non-empty DNS label breaks OCI's naming rule. An empty label means none.
func requireValidDNSLabel(w http.ResponseWriter, r *http.Request, label string) bool {
	if label == "" || dnsLabelPattern.MatchString(label) {
		return true
	}

	ocirest.WriteError(w, r, http.StatusBadRequest, codeInvalidParameter,
		fmt.Sprintf("dnsLabel must start with a letter, contain only letters and digits, and be at most %d characters",
			maxDNSLabelLen))

	return false
}
