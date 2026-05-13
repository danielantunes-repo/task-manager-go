package task

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Title       string     `json:"title" binding:"required,min=1,max=200"`
	Description string     `json:"description" binding:"max=5000"`
	Status      Status     `json:"status" binding:"omitempty,oneof=todo in_progress done"`
	Priority    Priority   `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty"`
}

type UpdateRequest struct {
	Title       *string    `json:"title,omitempty" binding:"omitempty,min=1,max=200"`
	Description *string    `json:"description,omitempty" binding:"omitempty,max=5000"`
	Status      *Status    `json:"status,omitempty" binding:"omitempty,oneof=todo in_progress done"`
	Priority    *Priority  `json:"priority,omitempty" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty"`
}

type Filter struct {
	Status     *Status
	Priority   *Priority
	AssignedTo *uuid.UUID
}

type Response struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      Status     `json:"status"`
	Priority    Priority   `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	AssignedTo  *uuid.UUID `json:"assigned_to,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func ToResponse(t *Task) Response {
	return Response{
		ID: t.ID, ProjectID: t.ProjectID,
		Title: t.Title, Description: t.Description,
		Status: t.Status, Priority: t.Priority,
		DueDate: t.DueDate, AssignedTo: t.AssignedTo,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}
