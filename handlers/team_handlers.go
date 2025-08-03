package handlers

import (
	"keninDuty/models"
	"keninDuty/services"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// TeamHandlers estrutura para handlers de times, schedules e on-call
type TeamHandlers struct {
	db            services.Database
	onCallService *services.OnCallService
}

// NewTeamHandlers cria uma nova instância dos handlers
func NewTeamHandlers(db services.Database, onCallService *services.OnCallService) *TeamHandlers {
	return &TeamHandlers{
		db:            db,
		onCallService: onCallService,
	}
}

// Team handlers
func (h *TeamHandlers) CreateTeam(c *gin.Context) {
	var team models.Team
	if err := c.BindJSON(&team); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body: " + err.Error(),
		})
		return
	}

	team.ID = strconv.FormatInt(time.Now().UnixNano(), 10)
	team.CreatedAt = time.Now()
	team.UpdatedAt = time.Now()

	if err := h.db.CreateTeam(&team); err != nil {
		log.Printf("Error creating team: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create team",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    team,
	})
}

func (h *TeamHandlers) GetTeam(c *gin.Context) {
	teamID := c.Param("id")

	team, err := h.db.GetTeam(teamID)
	if err != nil {
		log.Printf("Error getting team: %v", err)
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Team not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    team,
	})
}

func (h *TeamHandlers) UpdateTeam(c *gin.Context) {
	teamID := c.Param("id")

	var team models.Team
	if err := c.BindJSON(&team); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body: " + err.Error(),
		})
		return
	}

	team.ID = teamID
	team.UpdatedAt = time.Now()

	if err := h.db.UpdateTeam(&team); err != nil {
		log.Printf("Error updating team: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to update team",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    team,
	})
}

func (h *TeamHandlers) DeleteTeam(c *gin.Context) {
	teamID := c.Param("id")

	if err := h.db.DeleteTeam(teamID); err != nil {
		log.Printf("Error deleting team: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to delete team",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Team deleted successfully",
	})
}

func (h *TeamHandlers) GetAllTeams(c *gin.Context) {
	teams, err := h.db.GetAllTeams()
	if err != nil {
		log.Printf("Error getting teams: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get teams",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    teams,
	})
}

// Schedule handlers
func (h *TeamHandlers) CreateSchedule(c *gin.Context) {
	var schedule models.Schedule
	if err := c.BindJSON(&schedule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body: " + err.Error(),
		})
		return
	}

	schedule.ID = strconv.FormatInt(time.Now().UnixNano(), 10)
	schedule.CreatedAt = time.Now()
	schedule.UpdatedAt = time.Now()

	if err := h.db.CreateSchedule(&schedule); err != nil {
		log.Printf("Error creating schedule: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create schedule",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    schedule,
	})
}

func (h *TeamHandlers) GetSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	schedule, err := h.db.GetSchedule(scheduleID)
	if err != nil {
		log.Printf("Error getting schedule: %v", err)
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Schedule not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    schedule,
	})
}

func (h *TeamHandlers) UpdateSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	var schedule models.Schedule
	if err := c.BindJSON(&schedule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body: " + err.Error(),
		})
		return
	}

	schedule.ID = scheduleID
	schedule.UpdatedAt = time.Now()

	if err := h.db.UpdateSchedule(&schedule); err != nil {
		log.Printf("Error updating schedule: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to update schedule",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    schedule,
	})
}

func (h *TeamHandlers) DeleteSchedule(c *gin.Context) {
	scheduleID := c.Param("id")

	if err := h.db.DeleteSchedule(scheduleID); err != nil {
		log.Printf("Error deleting schedule: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to delete schedule",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Schedule deleted successfully",
	})
}

func (h *TeamHandlers) GetAllSchedules(c *gin.Context) {
	teamID := c.Query("teamId")
	var schedules []*models.Schedule
	var err error

	if teamID != "" {
		schedules, err = h.db.GetSchedulesByTeam(teamID)
	} else {
		schedules, err = h.db.GetAllSchedules()
	}

	if err != nil {
		log.Printf("Error getting schedules: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get schedules",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    schedules,
	})
}

// On-Call handlers
func (h *TeamHandlers) GetCurrentOnCall(c *gin.Context) {
	teamID := c.Query("teamId")
	alertID := c.Query("alertId")

	onCallList, err := h.db.GetCurrentOnCall(teamID, alertID)
	if err != nil {
		log.Printf("Error getting current on-call: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get current on-call",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    onCallList,
	})
}

func (h *TeamHandlers) GetOnCallForAlert(c *gin.Context) {
	alertID := c.Param("alertId")

	onCallInfo, err := h.db.GetOnCallForAlert(alertID)
	if err != nil {
		log.Printf("Error getting on-call for alert: %v", err)
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "On-call not found for alert",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    onCallInfo,
	})
}

func (h *TeamHandlers) AssignOnCallToAlert(c *gin.Context) {
	alertID := c.Param("alertId")

	var onCallInfo models.OnCallInfo
	if err := c.BindJSON(&onCallInfo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request body: " + err.Error(),
		})
		return
	}

	if err := h.db.AssignOnCallToAlert(alertID, &onCallInfo); err != nil {
		log.Printf("Error assigning on-call to alert: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to assign on-call to alert",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "On-call assigned successfully to alert",
	})
}

func (h *TeamHandlers) CheckOnCallAvailability(c *gin.Context) {
	teamID := c.Query("teamId")
	if teamID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "teamId is required",
		})
		return
	}

	onCallList, err := h.db.GetCurrentOnCall(teamID, "")
	if err != nil {
		log.Printf("Error checking on-call availability: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to check on-call availability",
		})
		return
	}

	available := len(onCallList) > 0
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"available": available,
			"onCall":    onCallList,
			"count":     len(onCallList),
		},
	})
}
