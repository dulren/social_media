package feed

import "errors"

var (
	ErrPostNotFound          = errors.New("post not found")
	ErrAuthorNotFound        = errors.New("author not found")
	ErrTargetProfileNotFound = errors.New("target profile not found")
	ErrCannotFollowSelf      = errors.New("cannot follow yourself")
)
