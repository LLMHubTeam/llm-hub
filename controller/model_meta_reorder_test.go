package controller

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func postReorderModels(t *testing.T, body string) map[string]any {
	t.Helper()
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/models/reorder", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	ReorderModels(c)
	var response map[string]any
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	return response
}

func TestReorderModelsSavesOrderAndNotifiesOtherNodes(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.SystemTask{}))
	first := &model.Model{ModelName: "reorder-a", Status: 1, SortOrder: 1}
	second := &model.Model{ModelName: "reorder-b", Status: 1, SortOrder: 2}
	require.NoError(t, db.Create(first).Error)
	require.NoError(t, db.Create(second).Error)

	response := postReorderModels(t, `{"items":[{"id":`+strconv.Itoa(first.Id)+`,"sort_order":2},{"id":`+strconv.Itoa(second.Id)+`,"sort_order":1}]}`)

	assert.Equal(t, true, response["success"])
	var saved []model.Model
	require.NoError(t, db.Order("id").Find(&saved).Error)
	require.Len(t, saved, 2)
	assert.Equal(t, 2, saved[0].SortOrder)
	assert.Equal(t, 1, saved[1].SortOrder)
	var syncTasks int64
	require.NoError(t, db.Model(&model.SystemTask{}).Where("type = ?", model.SyncTaskType(model.SyncTopicModels)).Count(&syncTasks).Error)
	assert.EqualValues(t, 1, syncTasks, "other nodes reload models only after a sync task for the models topic is added")
}

func TestReorderModelsRejectsBadInputWithEnglishMessages(t *testing.T) {
	setupModelListControllerTestDB(t)

	tests := []struct {
		name string
		body string
		want string
	}{
		{"empty list", `{"items":[]}`, "Sort list cannot be empty"},
		{"non-positive model id", `{"items":[{"id":0,"sort_order":1}]}`, "Invalid model ID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := postReorderModels(t, tt.body)
			assert.Equal(t, false, response["success"])
			assert.Equal(t, tt.want, response["message"])
		})
	}
}
