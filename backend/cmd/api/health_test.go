package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// setBuildCommit, test süresince derleme argümanının yerine geçer.
func setBuildCommit(t *testing.T, v string) {
	t.Helper()
	prev := buildCommit
	buildCommit = v
	t.Cleanup(func() { buildCommit = prev })
}

// TestHealthReportsCommit: /health, imaja derlemede yazılan commit'i döner. Yayın akışı canlıdaki
// commit'i buradan okur ve beklediğiyle BİREBİR karşılaştırır (deploy.yml, F22).
func TestHealthReportsCommit(t *testing.T) {
	const sha = "11b1cf6477c42e7facb7adb2913bba93eb7baea4"
	setBuildCommit(t, sha)

	rec := httptest.NewRecorder()
	newRouter(deps{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("200 bekleniyordu: %d %s", rec.Code, rec.Body)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["commit"] != sha || body["status"] != "ok" || len(body) != 2 {
		t.Errorf(`{"status":"ok","commit":%q} bekleniyordu, gelen %v`, sha, body)
	}
}

// TestRunningCommit: derleme argümanı yalnız onaltılık bir commit'se kullanılır. Argüman dışarıdan
// gelir; başka bir metin /health'te yayınlanmaz. Telemetrideki sürüm commit'in ilk yedi karakteridir.
func TestRunningCommit(t *testing.T) {
	tests := []struct {
		name, arg string
		accepted  bool
	}{
		{"tam commit", "11b1cf6477c42e7facb7adb2913bba93eb7baea4", true},
		{"kısaltılmış commit", "11b1cf6", true},
		{"boş (elle derleme)", "", false},
		{"altı karakter", "11b1cf", false},
		{"kırk bir karakter", "11b1cf6477c42e7facb7adb2913bba93eb7baea4a", false},
		{"büyük harf", "11B1CF6", false},
		{"onaltılık değil", "main-dalı", false},
		{"satır sonu taşıyor", "11b1cf6\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setBuildCommit(t, tt.arg)
			if tt.accepted {
				assertCommitAccepted(t, tt.arg)
				return
			}
			assertCommitRejected(t, tt.arg)
		})
	}
}

// assertCommitAccepted: geçerli argüman olduğu gibi döner; sürüm onun ilk yedi karakteridir.
func assertCommitAccepted(t *testing.T, arg string) {
	t.Helper()
	if got := runningCommit(); got != arg {
		t.Errorf("runningCommit() = %q, istenen %q", got, arg)
	}
	if v := buildVersion(); v != arg[:7] {
		t.Errorf("buildVersion() = %q, istenen %q", v, arg[:7])
	}
}

// assertCommitRejected: reddedilen argümanın yerine Go'nun gömdüğü commit ya da "bilinmiyor" gelir;
// ikisi de geçerli biçimdedir.
func assertCommitRejected(t *testing.T, arg string) {
	t.Helper()
	got := runningCommit()
	if got == arg || (got != unknownCommit && !commitPattern.MatchString(got)) {
		t.Errorf("runningCommit() = %q: geçersiz argüman yayınlanmamalı", got)
	}
	if v := buildVersion(); v != unknownCommit && len(v) != 7 {
		t.Errorf("buildVersion() = %q: yedi karakter ya da %q bekleniyordu", v, unknownCommit)
	}
}
