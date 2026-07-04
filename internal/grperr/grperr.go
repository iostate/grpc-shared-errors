package grperr

import (
	"fmt"

	errorsv1 "github.com/iostate/grpc-shared-errors/gen/go/errors/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Default messages keyed by generated ErrorCode enum.
var defaultMessages = map[errorsv1.ErrorCode]string{
	errorsv1.ErrorCode_INVALID_REQUEST_BODY:     "invalid request body",
	errorsv1.ErrorCode_UNAUTHORIZED:             "unauthorized",
	errorsv1.ErrorCode_INTERNAL_SERVER_ERROR:    "internal server error",
	errorsv1.ErrorCode_INVALID_ID:               "invalid ID format",
	errorsv1.ErrorCode_USER_NOT_FOUND:           "user not found",
	errorsv1.ErrorCode_INVALID_EMAIL_OR_PASSWORD: "invalid email or password",
}

// New builds a gRPC status error with a generated AppError detail attached.
func New(code errorsv1.ErrorCode, grpcCode codes.Code, message string, metadata map[string]string) error {
	if message == "" {
		message = defaultMessages[code]
	}

	detail := &errorsv1.AppError{
		Code:     code,
		Message:  message,
		Metadata: metadata,
	}

	st := status.New(grpcCode, message)
	stWithDetails, err := st.WithDetails(detail)
	if err != nil {
		return status.Error(grpcCode, fmt.Sprintf("%s (%s)", message, code.String()))
	}

	return stWithDetails.Err()
}

// From extracts the generated AppError from a gRPC status error, if present.
func From(err error) (*errorsv1.AppError, bool) {
	st, ok := status.FromError(err)
	if !ok {
		return nil, false
	}

	for _, detail := range st.Details() {
		if appErr, ok := detail.(*errorsv1.AppError); ok {
			return appErr, true
		}
	}

	return nil, false
}
