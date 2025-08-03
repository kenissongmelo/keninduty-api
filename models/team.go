package models

import "time"

// Team representa um time no sistema
type Team struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Members     []TeamMember `json:"members"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// TeamMember representa um membro de um time
type TeamMember struct {
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"` // admin, member, oncall
}

// Schedule representa um cronograma de plantão
type Schedule struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	TeamID    string          `json:"team_id"`
	Timezone  string          `json:"timezone"`
	Shifts    []ScheduleShift `json:"shifts"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// ScheduleShift representa um turno no cronograma
type ScheduleShift struct {
	UserID     string `json:"user_id"`
	UserName   string `json:"user_name"`
	Phone      string `json:"phone"`
	StartTime  string `json:"start_time"`   // HH:MM
	EndTime    string `json:"end_time"`     // HH:MM
	DaysOfWeek []int  `json:"days_of_week"` // 0=Sunday, 1=Monday, etc.
}

// OnCallInfo representa informações de quem está de plantão
type OnCallInfo struct {
	UserID       string    `json:"user_id"`
	UserName     string    `json:"user_name"`
	Phone        string    `json:"phone"`
	Email        string    `json:"email"`
	TeamID       string    `json:"team_id"`
	TeamName     string    `json:"team_name"`
	ScheduleID   string    `json:"schedule_id"`
	ScheduleName string    `json:"schedule_name"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
}
