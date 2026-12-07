package grpcerr

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	errNotFound = errors.New("not found")
	errFailed   = errors.New("failed")
)

func TestToStatus(t *testing.T) {
	rules := []Rule{{Err: errNotFound, Code: codes.NotFound}}
	tests := []struct {
		name string
		err  error
		want codes.Code
	}{
		{"mapped domain error", fmt.Errorf("wrap: %w", errNotFound), codes.NotFound},
		{"canceled context", fmt.Errorf("wrap: %w", context.Canceled), codes.Canceled},
		{"deadline", fmt.Errorf("wrap: %w", context.DeadlineExceeded), codes.DeadlineExceeded},
		{"unknown error", errors.New("db is on fire"), codes.Internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := status.Code(ToStatus(tt.err, rules...)); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToStatusHidesInternalDetails(t *testing.T) {
	st, _ := status.FromError(ToStatus(errors.New("password=secret")))
	if st.Message() != "internal error" {
		t.Fatalf("internal message leaked: %q", st.Message())
	}
}

func TestFromStatus(t *testing.T) {
	mapping := map[codes.Code]error{codes.NotFound: errNotFound}
	tests := []struct {
		name string
		err  error
		want error
	}{
		{"mapped code", status.Error(codes.NotFound, "x"), errNotFound},
		{"canceled", status.Error(codes.Canceled, "x"), context.Canceled},
		{"deadline", status.Error(codes.DeadlineExceeded, "x"), context.DeadlineExceeded},
		{"unmapped code", status.Error(codes.Internal, "x"), errFailed},
		{"not a status", errors.New("x"), errFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromStatus(tt.err, mapping, errFailed); !errors.Is(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
