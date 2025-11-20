package models

import "time"

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusProcessing TaskStatus = "processing"
	StatusDone       TaskStatus = "done"
)

type Task struct {
	ID        int64             `json:"id"`
	Links     []string          `json:"links"`
	Results   map[string]string `json:"results"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	Status    TaskStatus        `json:"status"`
}

func NewTask(id int64, links []string) *Task {
	return &Task{
		ID:        id,
		Links:     links,
		Results:   make(map[string]string, len(links)),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Status:    StatusPending,
	}
}
