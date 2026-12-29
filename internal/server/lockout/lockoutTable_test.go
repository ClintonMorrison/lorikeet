package lockout

import (
	"fmt"
	"testing"
)

func TestLockoutByIp(t *testing.T) {
	table := NewTable()

	for i := 0; i <= maxErrorsInWindow; i++ {
		if !table.ShouldAllow("203.0.113.7", "") {
			t.Fatalf("Locked out after only %d failures", i)
		}
		table.LogFailure("203.0.113.7", fmt.Sprintf("user%d", i))
	}

	if table.ShouldAllow("203.0.113.7", "another-user") {
		t.Error("Expected IP to be locked out for all users")
	}

	if !table.ShouldAllow("203.0.113.8", "another-user") {
		t.Error("Expected other IPs to be allowed")
	}
}

func TestLockoutByIpv6Network(t *testing.T) {
	table := NewTable()

	for i := 0; i <= maxErrorsInWindow; i++ {
		table.LogFailure(fmt.Sprintf("2001:db8:0:1::%d", i+1), "")
	}

	if table.ShouldAllow("2001:db8:0:1::ffff", "") {
		t.Error("Expected all addresses in the same /64 to be locked out")
	}

	if !table.ShouldAllow("2001:db8:0:2::1", "") {
		t.Error("Expected other networks to be allowed")
	}
}
