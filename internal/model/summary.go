package model

import "strings"

type TemplateSummary struct {
	ID              string         `json:"id"`
	Version         int            `json:"version"`
	Status          TemplateStatus `json:"status"`
	StageCount      int            `json:"stage_count"`
	RequiredSensors []string       `json:"required_sensors"`
}

type BatchOverview struct {
	Batch       Batch        `json:"batch"`
	Analysis    Analysis     `json:"analysis"`
	Report      *Report      `json:"report,omitempty"`
	Reviews     []Review     `json:"reviews"`
	Audit       []AuditEvent `json:"audit"`
	SampleCount int          `json:"sample_count"`
}

type SampleScope string

const (
	SampleScopeAll      SampleScope = "all"
	SampleScopeActive   SampleScope = "active"
	SampleScopeDeferred SampleScope = "deferred"
)

type SampleRecord struct {
	Sample
	Deferred bool `json:"deferred"`
}

type BatchStatusSnapshot struct {
	BatchID         string      `json:"batch_id"`
	TemplateID      string      `json:"template_id"`
	TemplateVersion int         `json:"template_version"`
	Status          BatchStatus `json:"status"`
	AnalysisVersion int         `json:"analysis_version"`
	ReleasedReport  string      `json:"released_report_id,omitempty"`
	LatestSampleAt  string      `json:"latest_sample_at,omitempty"`
}

func SummarizeTemplate(t Template) TemplateSummary {
	seen := map[string]bool{}
	var sensors []string
	for _, stage := range t.Stages {
		for _, sensor := range stage.RequiredSensors {
			if !seen[sensor] {
				seen[sensor] = true
				sensors = append(sensors, sensor)
			}
		}
	}
	for i := 1; i < len(sensors); i++ {
		for j := i; j > 0 && sensors[j] < sensors[j-1]; j-- {
			sensors[j], sensors[j-1] = sensors[j-1], sensors[j]
		}
	}
	return TemplateSummary{ID: t.ID, Version: t.Version, Status: t.Status, StageCount: len(t.Stages), RequiredSensors: sensors}
}

func CanRelease(status BatchStatus) bool { return status == BatchReleasable }

func StatusExplanation(status BatchStatus) string {
	switch status {
	case BatchCollecting:
		return "样本仍在采集中"
	case BatchReview:
		return "证据不足或需要人工复核"
	case BatchReleasable:
		return "所有阶段已满足放行条件"
	case BatchNeedsRedo:
		return "至少一个阶段未满足工艺要求"
	case BatchReleased:
		return "放行报告已经冻结"
	case BatchVoided:
		return "批次已经作废"
	default:
		return "状态未知"
	}
}

func EvidenceText(items []Evidence) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		if item.Message != "" {
			parts = append(parts, item.Message)
		}
	}
	return strings.Join(parts, "；")
}
