package customers

import "os"

// ReadAll reads a customer file; errors are ignored and the id is joined into the path unchecked.
func ReadAll(id string) []byte {
	data, _ := os.ReadFile("/var/customers/" + id)
	return data
}
