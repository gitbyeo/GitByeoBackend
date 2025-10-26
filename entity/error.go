package entity

import "errors"

// ErrNotFound not found
var ErrNotFound = errors.New("not found")

// ErrGithubIDAlreadyRegistered email already in DB
var ErrGithubIDAlreadyRegistered = errors.New("github id already registered")

// ErrInvalidEntity invalid entity
var ErrInvalidEntity = errors.New("invalid entity")

// ErrCannotBeCreated cannot be created
var ErrCannotBeCreated = errors.New("cannot be created")

// ErrCannotBeDeleted cannot be deleted
var ErrCannotBeDeleted = errors.New("cannot be Deleted")

// ErrCannotBeUpdated cannot be deleted
var ErrCannotBeUpdated = errors.New("cannot be updated")
