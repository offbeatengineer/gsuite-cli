package output

import (
	"encoding/json"
	"io"
	"os"

	toon "github.com/toon-format/toon-go"
)

// Response represents a standard API response
type Response struct {
	Success bool              `json:"success"`
	Data    interface{}       `json:"data,omitempty"`
	Refs    map[string]string `json:"refs,omitempty"`
	Meta    *Meta             `json:"meta,omitempty"`
	Error   *ErrorInfo        `json:"error,omitempty"`
}

// Meta contains metadata about the response
type Meta struct {
	Count   int  `json:"count,omitempty"`
	HasMore bool `json:"hasMore,omitempty"`
}

// ErrorInfo contains error details
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Formatter handles output formatting
type Formatter struct {
	writer   io.Writer
	refStore *RefStore
	format   string
}

// NewFormatter creates a new formatter
func NewFormatter() *Formatter {
	return &Formatter{
		writer:   os.Stdout,
		refStore: GetGlobalRefStore(),
		format:   "toon",
	}
}

// SetWriter sets the output writer
func (f *Formatter) SetWriter(w io.Writer) {
	f.writer = w
}

// SetFormat sets the output format (toon or json)
func (f *Formatter) SetFormat(format string) {
	f.format = format
}

// Output outputs a successful response with data
func (f *Formatter) Output(data interface{}, meta *Meta) error {
	resp := Response{
		Success: true,
		Data:    data,
		Refs:    f.refStore.GetAll(),
		Meta:    meta,
	}
	return f.write(resp)
}

// OutputData outputs just data without refs (for simple responses)
func (f *Formatter) OutputData(data interface{}) error {
	resp := Response{
		Success: true,
		Data:    data,
	}
	return f.write(resp)
}

// OutputError outputs an error response
func (f *Formatter) OutputError(code, message string) error {
	resp := Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	}
	return f.write(resp)
}

// OutputMessage outputs a simple message
func (f *Formatter) OutputMessage(message string) error {
	return f.OutputData(map[string]string{"message": message})
}

func (f *Formatter) write(resp Response) error {
	switch f.format {
	case "json":
		return f.writeJSON(resp)
	default: // "toon" (default)
		return f.writeTOON(resp)
	}
}

func (f *Formatter) writeJSON(resp Response) error {
	encoder := json.NewEncoder(f.writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(resp)
}

func (f *Formatter) writeTOON(resp Response) error {
	encoded, err := toon.Marshal(resp, toon.WithLengthMarkers(true))
	if err != nil {
		return err
	}
	_, err = f.writer.Write(encoded)
	if err != nil {
		return err
	}
	_, err = f.writer.Write([]byte("\n"))
	return err
}

// ClearRefs clears the reference store (call at start of listing commands)
func (f *Formatter) ClearRefs() {
	f.refStore.Clear()
}

// AddRef adds a reference to the store
func (f *Formatter) AddRef(refType RefType, fullID string) string {
	return f.refStore.Add(refType, fullID)
}
