package dto

import (
	"github.com/tonysanchez64/diagram2iac/internal/domain"
)

type ValidationResultRequest struct {
	Valid   bool `json:"valid"`
	Errors []ValidationErrorDTO `json:"errors"`
}

type ValidationErrorDTO struct {
	NodeID  string `json:"node_id"`
	Type    string `json:"type"`
	Message string `json:"message"`
}

func ToValidationErrorDTO(error *domain.ValidationError) *ValidationErrorDTO {
	return &ValidationErrorDTO{
		NodeID:  error.NodeID,
		Type:    string(error.Type),
		Message: error.Message,
	}
}

func ToValidationResult(result *domain.ValidationResult) *ValidationResultRequest {
	var errors []ValidationErrorDTO
	for _, error := range result.Errors {
		errors = append(errors, *ToValidationErrorDTO(&error))
	}
	return &ValidationResultRequest{
		Valid:   result.Valid,
		Errors: errors,
	}
}