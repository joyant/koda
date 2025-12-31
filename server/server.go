package server

type Server interface {
	// Start the server
	Start() error

	// Stop the server
	Stop() error

	// String returns server's name
	String() string
}
