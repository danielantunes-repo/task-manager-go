package comment

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Body string `json:"body" binding:"required,min=1,max=2000"`
}

type Response struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	AuthorID  uuid.UUID `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToResponse(c *Comment) Response {
	return Response{
		ID: c.ID, TaskID: c.TaskID, AuthorID: c.AuthorID,
		Body: c.Body, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}
