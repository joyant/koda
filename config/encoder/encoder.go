package encoder

type Encoder interface {
	// Encode data
	Encode(any) ([]byte, error)

	// Decode data
	Decode([]byte, any) error

	// String
	String() string
}
