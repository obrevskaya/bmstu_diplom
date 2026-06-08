package errors

import "errors"

var (
	ErrGet          = errors.New("Don't get user")
	ErrAccess       = errors.New("Don't necessary rights")
	ErrAlreadyExist = errors.New("Already Exists")
	ErrInsert       = errors.New("Error of insert")
	ErrDelete       = errors.New("Error of delete")
	ErrUpdate       = errors.New("Error of update")
	ErrGetDB        = errors.New("Error of get in data")
	ErrAdd          = errors.New("Error of add")
	ErrNotFound     = errors.New("Record not found")
)
