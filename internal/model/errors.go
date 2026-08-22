package model

import "errors"

var (
	ErrNotFound    = errors.New("requested resource was not found")
	ErrConflict    = errors.New("state conflicts with requested operation")
	ErrValidation  = errors.New("input validation failed")
	ErrTemplateOff = errors.New("template is not enabled")
	ErrBatchFinal  = errors.New("batch is already final")
	ErrLateSample  = errors.New("sample is outside the permitted recovery window")
)

type FieldError struct {
	Field   string
	Message string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Message }
