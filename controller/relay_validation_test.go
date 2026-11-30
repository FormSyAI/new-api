package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRelayResponsesMapsMissingInput(t *testing.T) {
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(`{"model":"glm-5.3"}`))
	c.Request.Header.Set("Content-Type", "application/json")

	Relay(c, types.RelayFormatOpenAIResponses)

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	var response struct {
		Error types.OpenAIError `json:"error"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	assert.Equal(t, "invalid_request_error", response.Error.Type)
	assert.Equal(t, "invalid_request_error", response.Error.Code)
	assert.Equal(t, "input", response.Error.Param)
	assert.Contains(t, response.Error.Message, "input is required")
}
