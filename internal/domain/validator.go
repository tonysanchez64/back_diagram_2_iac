package domain

type ValidationError struct {
	NodeID  string
	Type    string
	Message string
}

type ValidationResult struct {
	Valid   bool
	Errors []ValidationError
}