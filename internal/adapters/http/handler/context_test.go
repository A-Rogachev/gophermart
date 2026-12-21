package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type MockContext struct {
	Keys map[any]any
}

func (c *MockContext) Get(key any) (value any, exists bool) {
	value, exists = c.Keys[key]
	return
}

func TestGetUserID(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	tests := []struct {
		name       string
		c          HandlerContext
		wantUserID int
		wantOk     bool
	}{
		{
			name:       "#1 correct user identifier in context",
			c:          &MockContext{Keys: map[any]any{"user_id": 1}},
			wantUserID: 1,
			wantOk:     true,
		},
		{
			name:       "#2 invalid user identifier type",
			c:          &MockContext{Keys: map[any]any{"user_id": "Incorrect"}},
			wantUserID: 0,
			wantOk:     false,
		},
		{
			name:       "#3 user identifier missing",
			c:          &MockContext{},
			wantUserID: 0,
			wantOk:     false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			userID, ok := getUserID(test.c)
			assert.Equal(t, userID, test.wantUserID, "user id doesn't match")
			assert.Equal(t, ok, test.wantOk, "getting user id is broken")
		})
	}
}
