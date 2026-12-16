package iam_test

import (
	"context"
	"strings"
	"testing"

	iamv1 "google.golang.org/api/iam/v1"
)

// TestSDKGCPIAMCreateServiceAccountValidatesAccountID checks that
// serviceAccounts.create applies the real accountId rule: 6 to 30 characters
// matching [a-z]([-a-z0-9]*[a-z0-9]).
func TestSDKGCPIAMCreateServiceAccountValidatesAccountID(t *testing.T) {
	svc := newSDKService(t)
	ctx := context.Background()

	parent := "projects/" + testProject

	for _, id := range []string{
		"Bad-account",           // uppercase
		"ab",                    // too short
		"abcde",                 // one under the minimum
		strings.Repeat("a", 31), // too long
		"1account",              // starts with a digit
		"account-",              // ends with '-'
		"acct_name",             // underscore
	} {
		_, err := svc.Projects.ServiceAccounts.Create(parent, &iamv1.CreateServiceAccountRequest{
			AccountId: id,
		}).Context(ctx).Do()

		assertGoogleAPIError(t, err, 400)
	}

	for _, id := range []string{"abcdef", strings.Repeat("a", 30), "ci-deployer-2"} {
		if _, err := svc.Projects.ServiceAccounts.Create(parent, &iamv1.CreateServiceAccountRequest{
			AccountId: id,
		}).Context(ctx).Do(); err != nil {
			t.Errorf("Create %q: %v", id, err)
		}
	}
}
