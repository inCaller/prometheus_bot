package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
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
