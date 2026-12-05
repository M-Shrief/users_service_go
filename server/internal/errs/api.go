package errs // named like that so it doesn't conflict with the original errors pacakge in golang

import "fmt"

type CausedIn string

const (
	CausedIn_Route      CausedIn = "route"
	CausedIn_Service    CausedIn = "service"
	CausedIn_Repository CausedIn = "repository"
	CausedIn_Middleware CausedIn = "middleware"
	CausedIn_Internal   CausedIn = "internal"
)

type APIError struct {
	Status   int
	Message  string
	CausedIn CausedIn
	Err      error
}

func (e *APIError) Error() string {
	if e.Message == "" {
		e.Message = fmt.Sprintf("API Error, Status: %v", e.Status)
	}
	return e.Message
}

func (e *APIError) Unwrap() error {
	return e.Err
}
