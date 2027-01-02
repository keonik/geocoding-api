package middleware

import "testing"

func TestAdminAuthTrustsNoEmailWithoutAdminEmails(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", "")
	for _, email := range []string{"", "someone@example.com"} {
		if isAdminEmail(email) {
			t.Errorf("isAdminEmail(%q) = true with ADMIN_EMAILS unset", email)
		}
	}
}
