package model

import "testing"

func checkRoleIsValidBoundary(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		role Role
		want bool
	}{
		{"empty role", Role(""), false},
		{"unknown role", Role("admin"), false},
		{"issuer", RoleIssuer, true},
		{"treasury", RoleTreasury, true},
		{"distribution", RoleDistribution, true},
		{"merchant", RoleMerchant, true},
		{"other", RoleOther, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.role.IsValid(); got != tt.want {
				t.Fatalf("Role(%q).IsValid() = %v, want %v", tt.role, got, tt.want)
			}
		})
	}
}
