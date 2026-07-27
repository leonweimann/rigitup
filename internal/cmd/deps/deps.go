package deps

import "io"

// Bundles runtime dependencies shared by CLI commands.
type Dependencies struct {
	Dir    string
	Out    io.Writer
	ErrOut io.Writer
	In     io.Reader
	API    any // TODO: Replace with github.API when the API is implemented
}
