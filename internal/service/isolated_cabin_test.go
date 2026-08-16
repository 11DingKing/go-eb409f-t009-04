package service

import (
	"errors"
	"testing"

	"github.com/ejinagrid/ejinagrid/internal/domain"
)

// isolatedCabin reports a Level-1 anomaly on cabinID and isolates it, returning
// the anomaly so callers can assert follow-up behaviour.
func isolatedCabin(t *testing.T, d *Dispatch, cabinID string) *domain.Anomaly {
	t.Helper()
	a, err := d.ReportAnomaly(cabinID, domain.Level1, "cell venting", "ops")
	if err != nil {
		t.Fatalf("report anomaly: %v", err)
	}
	if _, err := d.IsolateAnomaly(a.ID, "ANOM_L1_"+cabinID); err != nil {
		t.Fatalf("isolate anomaly: %v", err)
	}
	cabin, err := d.Cabin(cabinID)
	if err != nil {
		t.Fatalf("read cabin: %v", err)
	}
	if cabin.Status != domain.CabinStatusIsolated {
		t.Fatalf("cabin %s status = %s, want isolated", cabinID, cabin.Status)
	}
	return a
}

// TestIsolatedCabin_BlocksInspectionDispatch checks that an electrically
// isolated cabin stays locked against inspection dispatch.
func TestIsolatedCabin_BlocksInspectionDispatch(t *testing.T) {
	d, _ := newTestDispatch(t)
	isolatedCabin(t, d, "c2")

	in, err := d.DispatchInspection("c2", certifiedInspector())
	if !errors.Is(err, domain.ErrCabinFrozen) {
		t.Fatalf("dispatching an inspection on an isolated cabin: err = %v (inspection %+v), want ErrCabinFrozen", err, in)
	}
	cabin, _ := d.Cabin("c2")
	if cabin.Status != domain.CabinStatusIsolated {
		t.Fatalf("cabin status = %s, want it to stay isolated", cabin.Status)
	}
}

// TestIsolatedCabin_IsExcludedFromBlackStart checks that a black start skips an
// electrically isolated cabin instead of energizing it.
func TestIsolatedCabin_IsExcludedFromBlackStart(t *testing.T) {
	d, _ := newTestDispatch(t)
	isolatedCabin(t, d, "c2")

	bs, err := d.RequestBlackStart([]string{"c1", "c2", "c3"}, "ops")
	if err != nil {
		t.Fatalf("request black start: %v", err)
	}
	if _, err := d.AuthorizeBlackStart(bs.ID, domain.AuthRoleDutyOfficer, "duty-1"); err != nil {
		t.Fatalf("duty auth: %v", err)
	}
	if _, err := d.AuthorizeBlackStart(bs.ID, domain.AuthRoleMaintenanceLead, "maint-1"); err != nil {
		t.Fatalf("maint auth: %v", err)
	}
	got, err := d.ExecuteBlackStart(t.Context(), bs.ID)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if got.CabinStarted("c2") {
		t.Fatalf("isolated cabin c2 must not be energized; started = %v", got.StartedCabinIDs)
	}
	if !got.CabinExcluded("c2") {
		t.Fatalf("isolated cabin c2 must be excluded; excluded = %v", got.ExcludedCabinIDs)
	}
	if !got.CabinStarted("c1") || !got.CabinStarted("c3") {
		t.Fatalf("healthy cabins must be energized; started = %v", got.StartedCabinIDs)
	}
}
