package handler

import (
	"github.com/avito-internships/test-backend-1-sudo-odner/internal/domain"
)

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    domain.RespErrorCode `json:"code"`
	Message string               `json:"message"`
}
