package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hands/api"
	"hands/api/legacy"
	"hands/config"
	"hands/define"
	"hands/device"
	"hands/internal/web"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	saved := config.Config
	config.Config = &define.Config{}
	t.Cleanup(func() { config.Config = saved })
	devices := device.NewDeviceManager()
	mux := http.NewServeMux()
	api.NewServer(devices).SetupRoutes(mux)
	old, err := legacy.NewLegacyServer(devices)
	if err != nil {
		t.Fatal(err)
	}
	old.SetupRoutes(mux)
	return web.Handler(mux)
}

func TestBothAPIs(t *testing.T) {
	h := testHandler(t)
	for _, tc := range []struct {
		method, path, body string
		code               int
		contains           string
	}{
		{"GET", "/api/v1/system/health", "", 200, `"status":"healthy"`},
		{"GET", "/api/legacy/health", "", 200, "CAN Control Service is running"},
		{"GET", "/api/v1/devices/unknown", "", 404, "unknown"},
		{"POST", "/api/v1/devices", "{}", 400, `Key: 'DeviceCreateRequest.ID' Error:Field validation for 'ID' failed on the 'required' tag\nKey: 'DeviceCreateRequest.Model'`},
		{"POST", "/api/v1/devices/unknown/poses/fingers", `{"pose":[1,2]}`, 400, "'len' tag"},
		{"POST", "/api/v1/devices/unknown/poses/palm", `{"pose":[1,2,3,4]}`, 404, "unknown"},
		{"PUT", "/api/v1/devices/unknown/hand-type", `{"handType":"invalid"}`, 400, "'oneof' tag"},
		{"POST", "/api/legacy/palm", "{}", 400, "'required' tag"},
		{"POST", "/api/legacy/animation", `{"type":"wave","speed":2001}`, 400, "'max' tag"},
		{"POST", "/api/legacy/hand-type", "{", 400, "unexpected EOF"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			if w.Code != tc.code || w.Header().Get("Content-Type") != "application/json; charset=utf-8" || !strings.Contains(w.Body.String(), tc.contains) {
				t.Fatalf("got %d %v %s", w.Code, w.Header(), w.Body.String())
			}
		})
	}
}

func TestMethodsAndCORS(t *testing.T) {
	h := testHandler(t)
	for _, tc := range []struct {
		method, path, origin string
		code                 int
		header, value        string
	}{
		{"GET", "/", "", 200, "Content-Type", "text/html; charset=utf-8"},
		{"GET", "/static/missing", "", 404, "Content-Type", ""},
		{"POST", "/api/v1/devices/?a=1", "", 307, "Location", "/api/v1/devices?a=1"},
		{"GET", "/api/v1/system/health/", "", 301, "Location", "/api/v1/system/health"},
		{"HEAD", "/api/v1/system/health", "", 404, "Content-Type", "text/plain"},
		{"OPTIONS", "/api/legacy/status", "", 404, "Access-Control-Allow-Origin", ""},
		{"OPTIONS", "/api/legacy/status", "https://example.org", 204, "Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS"},
		{"OPTIONS", "/api/v1/devices", "https://example.org", 204, "Access-Control-Max-Age", "43200"},
		{"GET", "/api/v1/system/health", "https://example.org", 200, "Access-Control-Expose-Headers", "Content-Length"},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || w.Header().Get(tc.header) != tc.value {
			t.Errorf("%s %s: %d %v", tc.method, tc.path, w.Code, w.Header())
		}
	}
}
