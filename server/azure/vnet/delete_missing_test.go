package vnet_test

import (
	"context"
	"io"
	"net/http"
	"testing"
)

// TestDeleteMissingVNetAndNSGIsNoContent checks that deleting a virtual
// network or network security group that does not exist answers 204 No
// Content, as ARM does, so cleanup and retries are idempotent.
func TestDeleteMissingVNetAndNSGIsNoContent(t *testing.T) {
	ts := newVNetServer(t)

	for _, typ := range []string{"virtualNetworks", "networkSecurityGroups"} {
		url := ts.URL + "/subscriptions/sub-1/resourceGroups/rg-1/providers/Microsoft.Network/" +
			typ + "/nope?api-version=2023-05-01"

		req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete, url, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}

		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatalf("DELETE %s: %v", typ, err)
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("DELETE missing %s: status %d, want 204; body: %s", typ, resp.StatusCode, body)
		}
	}
}
