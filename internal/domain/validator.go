package domain

type ErrorType string

const (
	ErrorTypeInvalidResourceType        ErrorType = "invalid_resource_type"
	ErrorTypeMissingRequiredProperty    ErrorType = "missing_required_property"
	ErrorTypeInvalidConnection          ErrorType = "invalid_connection"
	ErrorTypeCircularDependency         ErrorType = "circular_dependency"
	ErrorTypeConnectionError            ErrorType = "connection_error"
	ErrorTypeTooManyOutboundConnections ErrorType = "too_many_outbound_connections"
	ErrorTypeMissingConnection          ErrorType = "missing_connection"
)

type ValidationError struct {
	NodeID  string
	Type    ErrorType
	Message string
}

type ValidationResult struct {
	Valid   bool
	Errors []ValidationError
}