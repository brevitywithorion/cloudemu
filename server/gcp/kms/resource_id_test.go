package kms_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"google.golang.org/api/cloudkms/v1"
	"google.golang.org/api/googleapi"
)

func wantBadRequest(t *testing.T, what string, err error) {
	t.Helper()

	var ge *googleapi.Error
	if !errors.As(err, &ge) || ge.Code != http.StatusBadRequest {
		t.Errorf("%s: err = %v, want 400", what, err)
	}
}

// TestKMSRejectsInvalidResourceIDs checks that keyRingId and cryptoKeyId must
// be 1 to 63 characters from [a-zA-Z0-9_-], as in real Cloud KMS.
func TestKMSRejectsInvalidResourceIDs(t *testing.T) {
	svc, _ := newKMSService(t)

	invalid := []string{"bad id", "a/b", "dot.ted", strings.Repeat("k", 64)}

	for _, id := range invalid {
		_, err := svc.Projects.Locations.KeyRings.
			Create(testLocationParent, &cloudkms.KeyRing{}).
			KeyRingId(id).Do()
		wantBadRequest(t, "KeyRings.Create "+id, err)
	}

	for _, id := range []string{"Ring_1-a", strings.Repeat("k", 63)} {
		if _, err := svc.Projects.Locations.KeyRings.
			Create(testLocationParent, &cloudkms.KeyRing{}).
			KeyRingId(id).Do(); err != nil {
			t.Errorf("KeyRings.Create %q: %v", id, err)
		}
	}

	mustKeyRing(t, svc)

	for _, id := range invalid {
		_, err := svc.Projects.Locations.KeyRings.CryptoKeys.
			Create(testKeyRingName, &cloudkms.CryptoKey{Purpose: "ENCRYPT_DECRYPT"}).
			CryptoKeyId(id).Do()
		wantBadRequest(t, "CryptoKeys.Create "+id, err)
	}

	if _, err := svc.Projects.Locations.KeyRings.CryptoKeys.
		Create(testKeyRingName, &cloudkms.CryptoKey{Purpose: "ENCRYPT_DECRYPT"}).
		CryptoKeyId("Key_1-a").Do(); err != nil {
		t.Errorf("CryptoKeys.Create Key_1-a: %v", err)
	}
}
