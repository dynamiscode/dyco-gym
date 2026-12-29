package main

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"go.temporal.io/api/serviceerror"
)

func TestWorkflowStartDistinguishesRejectionFromUnknownOutcome(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		want int
	}{
		{"conflict", serviceerror.NewWorkflowExecutionAlreadyStarted("already open", "", ""), http.StatusConflict},
		{"invalid argument", serviceerror.NewInvalidArgument("invalid input"), http.StatusUnprocessableEntity},
		{"missing namespace", serviceerror.NewNamespaceNotFound("missing"), http.StatusUnprocessableEntity},
		{"permission denied", serviceerror.NewPermissionDenied("denied", ""), http.StatusUnprocessableEntity},
		{"timeout", context.DeadlineExceeded, http.StatusServiceUnavailable},
		{"canceled", context.Canceled, http.StatusServiceUnavailable},
		{"server unavailable", serviceerror.NewUnavailable("unavailable"), http.StatusServiceUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := workflowStartErrorStatus(fmt.Errorf("start workflow: %w", tt.err)); got != tt.want {
				t.Fatalf("start status = %d, want %d", got, tt.want)
			}
		})
	}
}
