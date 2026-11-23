// Package tob holds the DTOs (transfer objects) usecases return to the transport layer.
// Each module gets its own file (product.go, enquiry.go …) as it is built.
package tob

// ExecutionStatusResult is returned by actions that only report success, e.g. delete or bulk update.
type ExecutionStatusResult struct {
	Result bool `json:"result"`
}
