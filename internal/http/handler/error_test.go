package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRenderError(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	RenderError(w, r, http.StatusBadRequest, CodeInvalidRequest, "test message")

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp ErrorResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.Equal(t, string(CodeInvalidRequest), string(resp.Error.Code))
	assert.Equal(t, "test message", resp.Error.Message)
}
