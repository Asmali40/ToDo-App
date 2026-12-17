package service

import "errors"

var (
	ErrInvalidID     = errors.New("invalid id")
	ErrInvalidInput  = errors.New("invalid input")
	ErrMissingTask   = errors.New("task missing")
	ErrListEmpty     = errors.New("list is empty")
	ErrNotFoundTask  = errors.New("task not found")
	ErrAlreadyExists = errors.New("task already exists")
	ErrTaskNotExists = errors.New("task does not exist")
)
