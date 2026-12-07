package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	cfg.SplitMessageBytes = 4000
	router := gin.New()
	router.GET("/ping/:chatid", GET_Handling)
	router.POST("/alert/:chatid", POST_Handling)
	router.POST("/alert/:chatid/:topicid", POST_Handling)
	return router
}

func TestPostRejectsMalformedJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/alert/123", strings.NewReader("{not json"))
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestPostRejectsBadChatID(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/alert/abc", strings.NewReader("{}"))
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	if strings.Count(rec.Body.String(), "err") != 1 {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestPingRejectsBadChatID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ping/abc", nil)
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestAlertsDecodeAlertmanagerPayload(t *testing.T) {
	payload := `{"receiver":"telegram","status":"firing","alerts":[{"status":"firing","labels":{"alertname":"HighLoad","instance":"node1:9100"},"annotations":{"summary":"load"},"startsAt":"2026-12-07T10:00:00Z","endsAt":"0001-01-01T00:00:00Z","generatorURL":"http://prom/graph"}],"groupLabels":{"alertname":"HighLoad"},"commonLabels":{"alertname":"HighLoad"},"commonAnnotations":{},"externalURL":"http://alertmanager:9093","version":"4","groupKey":"{}:{alertname=\"HighLoad\"}"}`
	var alerts Alerts
	req := httptest.NewRequest(http.MethodPost, "/alert/123", strings.NewReader(payload))
	if err := binding.JSON.Bind(req, &alerts); err != nil {
		t.Fatalf("bind error: %v", err)
	}
	if alerts.Version != "4" || len(alerts.Alerts) != 1 || alerts.GroupKey == "" {
		t.Fatalf("unexpected decode: %+v", alerts)
	}
}

func TestAlertsDecodeNumericFields(t *testing.T) {
	payload := `{"status":"firing","alerts":[],"version":3,"groupKey":43434343434343434343}`
	var alerts Alerts
	req := httptest.NewRequest(http.MethodPost, "/alert/123", strings.NewReader(payload))
	if err := binding.JSON.Bind(req, &alerts); err != nil {
		t.Fatalf("bind error: %v", err)
	}
	if alerts.Version != "3" {
		t.Fatalf("version = %q", alerts.Version)
	}
}
