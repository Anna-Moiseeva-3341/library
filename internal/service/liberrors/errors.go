package liberrors

import "errors"

var BookNotFound = errors.New("book not found")
var BookExists = errors.New("book already exists")
