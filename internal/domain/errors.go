package domain

import "errors"

var (
	ErrSubmissionState = errors.New("invalid submission state")
	ErrReviewComment   = errors.New("rejection requires a comment")
)
