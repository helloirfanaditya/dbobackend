package validation

import "github.com/helloirfanaditya/go-response"

// Builder collects field errors and returns one validation error at the end.
type Builder struct {
	fields []response.FieldError
}

func New() *Builder {
	return &Builder{}
}

// Add appends a field error. params is optional and can be nil.
func (b *Builder) Add(field, code string, params map[string]any) *Builder {
	b.fields = append(b.fields, response.FieldError{
		Field:  field,
		Code:   code,
		Params: params,
	})
	return b
}

// AddIf appends only when cond is true, so checks read as one line.
func (b *Builder) AddIf(cond bool, field, code string, params map[string]any) *Builder {
	if cond {
		return b.Add(field, code, params)
	}
	return b
}

// Err returns nil when nothing was added, otherwise a validation error with all fields.
func (b *Builder) Err(message string) error {
	if len(b.fields) == 0 {
		return nil
	}
	return response.NewValidationError(message, b.fields...)
}
