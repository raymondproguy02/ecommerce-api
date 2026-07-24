package repository

import "errors"

// ErrNotFound is returned by any Get/Update/Delete when the row doesn't
// exist. Service and handler layers check for this with errors.Is,
// exactly like the in-memory bookstore/contact repositories did — the
// interface's error contract doesn't change just because the
// implementation behind it did.
var ErrNotFound = errors.New("not found")

// ErrInsufficientStock is returned by ProductRepository.DecrementStock
// when there isn't enough stock to fulfil the requested quantity —
// distinct from ErrNotFound, since the caller (Module 1.4's OrderService)
// needs to respond to each differently.
var ErrInsufficientStock = errors.New("insufficient stock")
