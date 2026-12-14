package services

type ErrorKind uint8

const (
	ErrorValidation ErrorKind = iota + 1
	ErrorUnauthorized
	ErrorNotFound
	ErrorConflict
)

type BusinessError struct {
	kind    ErrorKind
	message string
	field   string
}

func (e *BusinessError) Error() string   { return e.message }
func (e *BusinessError) Kind() ErrorKind { return e.kind }
func (e *BusinessError) Field() string   { return e.field }

func fail(kind ErrorKind, message string) error {
	return &BusinessError{kind: kind, message: message}
}

func invalid(field, message string) error {
	return &BusinessError{kind: ErrorValidation, field: field, message: message}
}
