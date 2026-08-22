package model

import "time"

type TemplateStatus string

const (
	TemplateDraft    TemplateStatus = "draft"
	TemplateEnabled  TemplateStatus = "enabled"
	TemplateDisabled TemplateStatus = "disabled"
)

type BatchStatus string

const (
	BatchCollecting BatchStatus = "collecting"
	BatchReview     BatchStatus = "pending_review"
	BatchReleasable BatchStatus = "releasable"
	BatchNeedsRedo  BatchStatus = "needs_redo"
	BatchReleased   BatchStatus = "released"
	BatchVoided     BatchStatus = "voided"
)

type StageStatus string

const (
	StageNotStarted   StageStatus = "not_started"
	StageRunning      StageStatus = "running"
	StagePassed       StageStatus = "passed"
	StageFailed       StageStatus = "failed"
	StageInsufficient StageStatus = "insufficient_evidence"
)

type ReviewStatus string

const (
	ReviewPending   ReviewStatus = "pending"
	ReviewConfirmed ReviewStatus = "confirmed"
	ReviewRevoked   ReviewStatus = "revoked"
)

type StageRule struct {
	Name               string   `json:"name"`
	MinTempC           float64  `json:"min_temp_c"`
	MaxTempC           float64  `json:"max_temp_c"`
	MinDurationSeconds int64    `json:"min_duration_seconds"`
	RequiredSensors    []string `json:"required_sensors"`
}

type Template struct {
	ID        string         `json:"id"`
	Version   int            `json:"version"`
	Name      string         `json:"name"`
	Status    TemplateStatus `json:"status"`
	Stages    []StageRule    `json:"stages"`
	CreatedAt time.Time      `json:"created_at"`
}

type Batch struct {
	ID               string      `json:"id"`
	TemplateID       string      `json:"template_id"`
	TemplateVersion  int         `json:"template_version"`
	Status           BatchStatus `json:"status"`
	StartedAt        time.Time   `json:"started_at"`
	LatestSampleAt   time.Time   `json:"latest_sample_at"`
	AnalysisVersion  int         `json:"analysis_version"`
	ReleasedReportID string      `json:"released_report_id,omitempty"`
}

type Sample struct {
	BatchID     string    `json:"batch_id"`
	SensorID    string    `json:"sensor_id"`
	Sequence    int64     `json:"sequence"`
	ObservedAt  time.Time `json:"observed_at"`
	Temperature float64   `json:"temperature_c"`
	PressureKPa float64   `json:"pressure_kpa"`
	ValveState  string    `json:"valve_state"`
	Unit        string    `json:"unit"`
}

type Evidence struct {
	Code       string    `json:"code"`
	Message    string    `json:"message"`
	SensorID   string    `json:"sensor_id,omitempty"`
	ObservedAt time.Time `json:"observed_at,omitempty"`
}

type StageDecision struct {
	StageName       string      `json:"stage_name"`
	Status          StageStatus `json:"status"`
	StartedAt       time.Time   `json:"started_at,omitempty"`
	EndedAt         time.Time   `json:"ended_at,omitempty"`
	DurationSeconds int64       `json:"duration_seconds"`
	Evidence        []Evidence  `json:"evidence"`
}

type Analysis struct {
	BatchID   string          `json:"batch_id"`
	Version   int             `json:"version"`
	Status    BatchStatus     `json:"status"`
	Stages    []StageDecision `json:"stages"`
	CreatedAt time.Time       `json:"created_at"`
}

type Review struct {
	ID        string       `json:"id"`
	BatchID   string       `json:"batch_id"`
	SensorID  string       `json:"sensor_id"`
	Reason    string       `json:"reason"`
	Actor     string       `json:"actor"`
	Status    ReviewStatus `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
}

type Report struct {
	ID              string      `json:"id"`
	BatchID         string      `json:"batch_id"`
	AnalysisVersion int         `json:"analysis_version"`
	Status          BatchStatus `json:"status"`
	TemplateVersion int         `json:"template_version"`
	CreatedAt       time.Time   `json:"created_at"`
	Summary         string      `json:"summary"`
}

type AuditEvent struct {
	ID        int64     `json:"id"`
	BatchID   string    `json:"batch_id"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}
