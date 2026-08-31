package handler

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"connecta-backend/models"
	"connecta-backend/utils"

	"github.com/gin-gonic/gin"
)

var (
	callSessions = make(map[uint64]*models.CallSession)
	nextCallID   uint64 = 1
)

// InitiateCall starts an audio/video call session
func InitiateCall(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}
	callerID := userIDVal.(uint64)

	var req struct {
		ReceiverID uint64 `json:"receiver_id" binding:"required"`
		CallType   string `json:"call_type" binding:"required"` // 'AUDIO' | 'VIDEO'
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	roomID := fmt.Sprintf("room_%d_%d_%d", callerID, req.ReceiverID, time.Now().Unix())
	now := time.Now()

	call := &models.CallSession{
		ID:         nextCallID,
		CallerID:   callerID,
		ReceiverID: req.ReceiverID,
		CallType:   req.CallType,
		Status:     "INITIATED",
		RoomID:     roomID,
		CreatedAt:  now,
	}
	callSessions[nextCallID] = call
	nextCallID++

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Call initiated successfully",
		"call":    call,
	})
}

// RespondCall answers or rejects a call
func RespondCall(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid call ID")
		return
	}

	var req struct {
		Action string `json:"action" binding:"required"` // 'ACCEPT' | 'REJECT' | 'END'
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	call, exists := callSessions[id]
	if !exists {
		utils.NotFound(c, "Call session not found")
		return
	}

	now := time.Now()
	switch req.Action {
	case "ACCEPT":
		call.Status = "ACCEPTED"
		call.StartedAt = &now
	case "REJECT":
		call.Status = "REJECTED"
		call.EndedAt = &now
	case "END":
		call.Status = "ENDED"
		call.EndedAt = &now
		if call.StartedAt != nil {
			call.DurationSec = uint32(now.Sub(*call.StartedAt).Seconds())
		}
	}

	utils.SuccessWithMessage(c, "Call status updated", call)
}

// GetCallHistory returns recent calls
func GetCallHistory(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}
	userID := userIDVal.(uint64)

	var userCalls []*models.CallSession
	for _, call := range callSessions {
		if call.CallerID == userID || call.ReceiverID == userID {
			userCalls = append(userCalls, call)
		}
	}

	utils.SuccessResponse(c, gin.H{
		"calls": userCalls,
	})
}
