package kernel

import (
	"strings"
	"testing"
)

type stub struct {
	id   string
	role string
}

func (s stub) ID() string   { return s.id }
func (s stub) Role() string { return s.role }

func TestPublishedIDsStayDistinct(t *testing.T) {
	ids := []string{IlluminationID, ThermalEnvelopeID, PowerLedgerID}
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] || strings.Contains(id, " ") {
			t.Fatalf("标识 %q", id)
		}
		seen[id] = true
	}
}

func TestRequireAuthoritativeAcceptsOnlyTheNamedFirstParty(t *testing.T) {
	if err := RequireAuthoritative(stub{id: IlluminationID, role: RoleAuthoritative}, IlluminationID); err != nil {
		t.Fatal(err)
	}
	err := RequireAuthoritative(stub{id: "reference.conical_umbra", role: RoleReference}, IlluminationID)
	if err == nil || !strings.Contains(err.Error(), "reference") {
		t.Fatalf("参考实现应被拒绝，得到 %v", err)
	}
	if err := RequireAuthoritative(stub{id: IlluminationID, role: RoleReference}, IlluminationID); err == nil {
		t.Fatal("把第一方名字标成 reference 时不得发表")
	}
	if err := RequireAuthoritative(stub{id: "other.kernel", role: RoleAuthoritative}, IlluminationID); err == nil {
		t.Fatal("其他名字即使自称 authoritative 也不得发表")
	}
	var missing Identity
	if err := RequireAuthoritative(missing, IlluminationID); err == nil {
		t.Fatal("空内核不得发表")
	}
	if err := RequireAuthoritative(stub{id: IlluminationID, role: RoleAuthoritative}, ""); err == nil {
		t.Fatal("空标识不得发表")
	}
}
