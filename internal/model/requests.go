package model

import "time"

type CreateTemplateRequest struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	Stages []StageRule `json:"stages"`
}

type StartBatchRequest struct {
	ID         string    `json:"id"`
	TemplateID string    `json:"template_id"`
	StartedAt  time.Time `json:"started_at"`
}

type SampleResult struct {
	Sample    Sample `json:"sample"`
	Duplicate bool   `json:"duplicate"`
	Deferred  bool   `json:"deferred"`
}

type ReleaseRequest struct {
	Actor string `json:"actor"`
}
