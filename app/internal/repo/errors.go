package repo

import "errors"

var (
	ErrReadingRow = errors.New("error reading row")
	ErrQueryingDB = errors.New("error querying the DB")
)