package gomanuf

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDLink(t *testing.T) {
	manuf, _ := Search("C4:A8:1D:73:D7:8C")
	if manuf == "D-Link International" {
		t.Log("D-Link International MAC address found.")
		return
	}
	t.Errorf("Found %s instead of D-Link International!", manuf)
}

func TestNetgear(t *testing.T) {
	manuf, _ := Search("9C:D3:6D:9A:CA:81")
	if manuf == "Netgear" {
		t.Log("Netgear MAC address found.")
		return
	}
	t.Errorf("Found %s instead of Netgear!", manuf)
}

func TestShanghaiBroadwanCommunications(t *testing.T) {
	manuf, _ := Search("40:ED:98:6F:DB:AC")
	if manuf == "Shanghai Broadwan Communications Co.,Ltd" {
		t.Log("Shanghai Broadwan Communications Co.,Ltd MAC address found.")
		return
	}
	t.Errorf("Found %s instead of Shanghai Broadwan Communications Co.,Ltd!", manuf)
}

func TestPiranhaEMS(t *testing.T) {
	manuf, _ := Search("70:B3:D5:8C:CD:BE")
	if manuf == "Piranha EMS Inc." {
		t.Log("Piranha EMS Inc. MAC address found.")
		return
	}
	t.Errorf("Found %s instead of Piranha EMS Inc.!", manuf)
}

func TestIEEERegistrationAuthority(t *testing.T) {
	manuf, _ := Search("3C:24:F0:F0:BE:CF")
	if manuf == "IEEE Registration Authority" {
		t.Log("IEEE Registration Authority MAC address found.")
		return
	}
	t.Errorf("Found %s instead of IEEE Registration Authority!", manuf)
}

func TestSamsungElectronics(t *testing.T) {
	manuf, _ := Search("24:FC:E5:AD:BB:89")
	if manuf == "Samsung Electronics Co.,Ltd" {
		t.Log("Samsung Electronics Co.,Ltd MAC address found.")
		return
	}
	t.Errorf("Found %s instead of Samsung Electronics Co.,Ltd!", manuf)
}

func TestInvalidAddress(t *testing.T) {
	manuf, err := Search("G4:FC:E5:AD:BB:89")
	if err != nil {
		t.Log("Invalid MAC address MAC address found.")
		return
	}
	t.Errorf("Found %s instead of an error!", manuf)
}

func TestManufURL(t *testing.T) {
	if !strings.Contains(ManufURL, "kkrypt0nn/manuf") {
		t.Fatalf("ManufURL = %q, expected kkrypt0nn/manuf repository URL", ManufURL)
	}
}

func TestLookupOnline(t *testing.T) {
	sampleManuf := strings.Join([]string{
		"# Sample manuf.txt",
		"",
		"C4:A8:1D\t\tOnline D-Link Corp",
		"70:B3:D5:8C:C0:00/36\tOnline Piranha EMS",
		"3C:24:F0:F0:00:00/28\tOnline IEEE 28-bit",
		"malformed-line-without-tab",
	}, "\r\n")

	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sampleManuf))
	}))
	t.Cleanup(srv.Close)

	prevURL := manufURL
	prevClient := httpClient
	manufURL = srv.URL
	httpClient = srv.Client()
	t.Cleanup(func() {
		manufURL = prevURL
		httpClient = prevClient
	})

	// /24 match
	got, err := LookupOnline("C4:A8:1D:73:D7:8C")
	if err != nil {
		t.Fatalf("LookupOnline(/24) unexpected error: %v", err)
	}
	if got != "Online D-Link Corp" {
		t.Errorf("LookupOnline(/24) = %q, want %q", got, "Online D-Link Corp")
	}

	// /36 match
	got, err = LookupOnline("70:B3:D5:8C:CD:BE")
	if err != nil {
		t.Fatalf("LookupOnline(/36) unexpected error: %v", err)
	}
	if got != "Online Piranha EMS" {
		t.Errorf("LookupOnline(/36) = %q, want %q", got, "Online Piranha EMS")
	}

	// /28 match
	got, err = LookupOnline("3C:24:F0:F0:BE:CF")
	if err != nil {
		t.Fatalf("LookupOnline(/28) unexpected error: %v", err)
	}
	if got != "Online IEEE 28-bit" {
		t.Errorf("LookupOnline(/28) = %q, want %q", got, "Online IEEE 28-bit")
	}

	// unknown MAC
	got, err = LookupOnline("AA:BB:CC:DD:EE:FF")
	if err != nil {
		t.Fatalf("LookupOnline(unknown) unexpected error: %v", err)
	}
	if got != "unknown" {
		t.Errorf("LookupOnline(unknown) = %q, want %q", got, "unknown")
	}

	// invalid MAC fails before making HTTP request
	beforeReqs := requests
	if _, err := LookupOnline("ZZ:BB:CC:DD:EE:FF"); err == nil {
		t.Error("LookupOnline(invalid) expected error, got nil")
	}
	if requests != beforeReqs {
		t.Errorf("invalid MAC triggered HTTP request (%d -> %d)", beforeReqs, requests)
	}
}

func TestLookupOnline_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	prevURL := manufURL
	prevClient := httpClient
	manufURL = srv.URL
	httpClient = srv.Client()
	t.Cleanup(func() {
		manufURL = prevURL
		httpClient = prevClient
	})

	if _, err := LookupOnline("C4:A8:1D:73:D7:8C"); err == nil {
		t.Error("expected error on HTTP 500, got nil")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := LookupOnlineWithContext(ctx, "C4:A8:1D:73:D7:8C"); err == nil {
		t.Error("expected error on canceled context, got nil")
	}
}

func TestUpdate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("AA:BB:CC\t\tRefreshed Vendor Inc.\n"))
	}))
	t.Cleanup(srv.Close)

	dataMu.RLock()
	origData := data
	dataMu.RUnlock()

	prevURL := manufURL
	prevClient := httpClient
	manufURL = srv.URL
	httpClient = srv.Client()
	t.Cleanup(func() {
		manufURL = prevURL
		httpClient = prevClient
		dataMu.Lock()
		data = origData
		dataMu.Unlock()
	})

	if err := Update(); err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}

	got, err := Lookup("AA:BB:CC:11:22:33")
	if err != nil {
		t.Fatalf("Lookup() after Update() unexpected error: %v", err)
	}
	if got != "Refreshed Vendor Inc." {
		t.Errorf("Lookup() after Update() = %q, want %q", got, "Refreshed Vendor Inc.")
	}
}
