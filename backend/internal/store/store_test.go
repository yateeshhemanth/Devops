package store

import (
	"testing"
)

func TestSetPower(t *testing.T) {
	s := New()
	vm, err := s.SetPower("vm-1", "stop")
	if err != nil || vm.Status != "stopped" {
		t.Fatalf("stop: %v %+v", err, vm)
	}
	if _, err := s.SetPower("vm-1", "hibernate"); err == nil {
		t.Error("expected error for unknown action")
	}
	if _, err := s.SetPower("ghost", "stop"); err == nil {
		t.Error("expected error for unknown vm")
	}
}

func TestExpandVolumeOnlyGrows(t *testing.T) {
	s := New()
	v, err := s.ExpandVolume("vol-2", 600)
	if err != nil || v.SizeGB != 600 {
		t.Fatalf("grow: %v %+v", err, v)
	}
	if _, err := s.ExpandVolume("vol-2", 600); err == nil {
		t.Error("expected error when size doesn't grow")
	}
}

func TestDashboardReturnsCopyOfAlerts(t *testing.T) {
	s := New()
	d := s.Dashboard()
	d.Alerts[0].Message = "changed"
	if s.Dashboard().Alerts[0].Message == "changed" {
		t.Error("changing the returned alerts changed the store")
	}
}

func TestMaintenanceToggle(t *testing.T) {
	s := New()
	h, err := s.SetHostMaintenance("host-2", true)
	if err != nil || h.State != "maintenance" {
		t.Fatalf("enable: %v %+v", err, h)
	}
	h, err = s.SetHostMaintenance("host-2", false)
	if err != nil || h.State != "ready" || h.Maintenance {
		t.Fatalf("disable: %v %+v", err, h)
	}
}
