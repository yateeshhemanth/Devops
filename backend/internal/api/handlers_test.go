package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"devops/backend/internal/model"
	"devops/backend/internal/store"
)

func newHandler() http.Handler {
	return New(store.New(), "").Router()
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, bytes.NewBufferString(body))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestHealthz(t *testing.T) {
	w := do(newHandler(), http.MethodGet, "/healthz", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected json content type, got %q", ct)
	}
	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", resp["status"])
	}
}

func TestDashboardShape(t *testing.T) {
	w := do(newHandler(), http.MethodGet, "/api/v1/dashboard", "")
	var d model.Dashboard
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.VMs) != 3 || len(d.Volumes) != 3 || len(d.Networks) != 3 || len(d.Hosts) != 3 {
		t.Fatalf("unexpected dashboard sizes: vms=%d volumes=%d networks=%d hosts=%d",
			len(d.VMs), len(d.Volumes), len(d.Networks), len(d.Hosts))
	}
	if len(d.Alerts) != 1 {
		t.Fatalf("expected 1 seeded alert, got %d", len(d.Alerts))
	}
}

func TestPowerActions(t *testing.T) {
	cases := []struct {
		action string
		want   string
	}{
		{"stop", "stopped"},
		{"start", "running"},
		{"pause", "paused"},
		{"reboot", "running"},
	}
	h := newHandler()
	for _, c := range cases {
		w := do(h, http.MethodPost, "/api/v1/vms/vm-2/power", `{"action":"`+c.action+`"}`)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: expected 200 got %d: %s", c.action, w.Code, w.Body.String())
		}
		var vm model.VM
		_ = json.Unmarshal(w.Body.Bytes(), &vm)
		if string(vm.Status) != c.want {
			t.Errorf("%s: expected status %s, got %s", c.action, c.want, vm.Status)
		}
	}
}

func TestPowerErrors(t *testing.T) {
	h := newHandler()

	w := do(h, http.MethodPost, "/api/v1/vms/vm-1/power", `{"action":"explode"}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("unknown action: expected 400 got %d", w.Code)
	}

	w = do(h, http.MethodPost, "/api/v1/vms/nope/power", `{"action":"stop"}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "not found") {
		t.Errorf("missing vm: expected 400 not found, got %d %s", w.Code, w.Body.String())
	}

	w = do(h, http.MethodPost, "/api/v1/vms/vm-1/power", `{not json`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid JSON body") {
		t.Errorf("bad json: expected 400, got %d %s", w.Code, w.Body.String())
	}

	w = do(h, http.MethodGet, "/api/v1/vms/vm-1/power", "")
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET on power: expected 405 got %d", w.Code)
	}
}

func TestSnapshotAndMigrate(t *testing.T) {
	h := newHandler()

	before := vmByID(t, h, "vm-1")
	w := do(h, http.MethodPost, "/api/v1/vms/vm-1/snapshot", "")
	if w.Code != http.StatusOK {
		t.Fatalf("snapshot: expected 200 got %d", w.Code)
	}
	var vm model.VM
	_ = json.Unmarshal(w.Body.Bytes(), &vm)
	if vm.SnapshotCnt != before.SnapshotCnt+1 {
		t.Errorf("snapshot count: expected %d got %d", before.SnapshotCnt+1, vm.SnapshotCnt)
	}

	w = do(h, http.MethodPost, "/api/v1/vms/vm-1/migrate", `{"host":"kvm-host-01"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("migrate: expected 200 got %d: %s", w.Code, w.Body.String())
	}
	_ = json.Unmarshal(w.Body.Bytes(), &vm)
	if vm.Host != "kvm-host-01" {
		t.Errorf("migrate: expected host kvm-host-01 got %s", vm.Host)
	}
	// the store sets migrating and then running again before returning
	if vm.Status != model.VMRunning {
		t.Errorf("migrate: expected running after migrate, got %s", vm.Status)
	}

	w = do(h, http.MethodGet, "/api/v1/vms/vm-1/migrate", "")
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET on migrate: expected 405 got %d", w.Code)
	}
	w = do(h, http.MethodGet, "/api/v1/vms/vm-1/snapshot", "")
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET on snapshot: expected 405 got %d", w.Code)
	}
}

func TestConsoleTicket(t *testing.T) {
	h := newHandler()
	w := do(h, http.MethodPost, "/api/v1/vms/vm-3/console-ticket", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", w.Code)
	}
	var resp struct {
		Ticket     string `json:"ticket"`
		ExpiresInS int    `json:"expiresInS"`
		WsURL      string `json:"wsURL"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if !strings.HasPrefix(resp.Ticket, "nvnc-vm-3-") {
		t.Errorf("unexpected ticket %q", resp.Ticket)
	}
	if resp.ExpiresInS != 120 {
		t.Errorf("expected expiresInS 120, got %d", resp.ExpiresInS)
	}

	w = do(h, http.MethodGet, "/api/v1/vms/vm-3/console-ticket", "")
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET on console-ticket: expected 405 got %d", w.Code)
	}
}

func TestUnknownVMRoutes(t *testing.T) {
	h := newHandler()
	for _, path := range []string{"/api/v1/vms/vm-1", "/api/v1/vms/vm-1/dance"} {
		w := do(h, http.MethodPost, path, "")
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: expected 404 got %d", path, w.Code)
		}
	}
}

func TestExpandVolume(t *testing.T) {
	h := newHandler()

	w := do(h, http.MethodPost, "/api/v1/storage/volumes/vol-2/expand", `{"sizeGb":900}`)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d: %s", w.Code, w.Body.String())
	}
	var vol model.Volume
	_ = json.Unmarshal(w.Body.Bytes(), &vol)
	if vol.SizeGB != 900 {
		t.Errorf("expected size 900 got %d", vol.SizeGB)
	}

	// shrinking or keeping the same size is rejected
	w = do(h, http.MethodPost, "/api/v1/storage/volumes/vol-2/expand", `{"sizeGb":900}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("same size: expected 400 got %d", w.Code)
	}
	w = do(h, http.MethodPost, "/api/v1/storage/volumes/vol-2/expand", `{"sizeGb":100}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("shrink: expected 400 got %d", w.Code)
	}

	w = do(h, http.MethodPost, "/api/v1/storage/volumes/missing/expand", `{"sizeGb":100}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "not found") {
		t.Errorf("missing volume: expected 400 not found, got %d %s", w.Code, w.Body.String())
	}

	w = do(h, http.MethodGet, "/api/v1/storage/volumes/vol-2/expand", "")
	if w.Code != http.StatusNotFound {
		t.Errorf("GET on expand: expected 404 got %d", w.Code)
	}
}

func TestHostMaintenance(t *testing.T) {
	h := newHandler()

	w := do(h, http.MethodPost, "/api/v1/hosts/host-1/maintenance", `{"enabled":true}`)
	var host model.Host
	_ = json.Unmarshal(w.Body.Bytes(), &host)
	if w.Code != http.StatusOK || !host.Maintenance || host.State != "maintenance" {
		t.Errorf("enable: got %d %+v", w.Code, host)
	}

	w = do(h, http.MethodPost, "/api/v1/hosts/host-1/maintenance", `{"enabled":false}`)
	_ = json.Unmarshal(w.Body.Bytes(), &host)
	if w.Code != http.StatusOK || host.Maintenance || host.State != "ready" {
		t.Errorf("disable: got %d %+v", w.Code, host)
	}

	w = do(h, http.MethodPost, "/api/v1/hosts/missing/maintenance", `{"enabled":true}`)
	if w.Code != http.StatusBadRequest {
		t.Errorf("missing host: expected 400 got %d", w.Code)
	}
}

func TestCORSPreflight(t *testing.T) {
	w := do(newHandler(), http.MethodOptions, "/api/v1/dashboard", "")
	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204 got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("missing CORS header")
	}
}

func TestStaticUI(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>ui</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := New(store.New(), dir).Router()

	w := do(h, http.MethodGet, "/", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "ui") {
		t.Errorf("/: expected index.html, got %d %s", w.Code, w.Body.String())
	}
	w = do(h, http.MethodGet, "/app.js", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "console.log") {
		t.Errorf("/app.js: expected the file, got %d %s", w.Code, w.Body.String())
	}
	// unknown client-side routes fall back to index.html
	w = do(h, http.MethodGet, "/vms/vm-1", "")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "ui") {
		t.Errorf("spa fallback: got %d %s", w.Code, w.Body.String())
	}
}

func vmByID(t *testing.T, h http.Handler, id string) model.VM {
	t.Helper()
	w := do(h, http.MethodGet, "/api/v1/dashboard", "")
	var d model.Dashboard
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	for _, vm := range d.VMs {
		if vm.ID == id {
			return vm
		}
	}
	t.Fatalf("vm %s not in dashboard", id)
	return model.VM{}
}
