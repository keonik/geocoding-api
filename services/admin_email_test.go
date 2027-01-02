package services

import "testing"

func TestNobodyIsAnAdminWithoutAdminEmails(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", "")
	for _, email := range []string{"", "someone@example.com"} {
		if isAdminEmail(email) {
			t.Errorf("isAdminEmail(%q) = true with ADMIN_EMAILS unset", email)
		}
	}
	if err := Auth.SyncAdminUsers(); err != nil {
		t.Fatalf("SyncAdminUsers() = %v", err)
	}
}

func TestAdminEmailsNamesTheAdmins(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", "first@example.com, second@example.com")
	if !isAdminEmail("second@example.com") || isAdminEmail("third@example.com") {
		t.Fatal("ADMIN_EMAILS did not decide who is an admin")
	}
}
