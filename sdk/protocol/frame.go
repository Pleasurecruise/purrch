package protocol

import (
	"encoding/binary"
	"errors"
	"io"

	"github.com/go-json-experiment/json"
)

// ErrFrameTooLarge is returned for a frame over MaxFrameBytes.
var ErrFrameTooLarge = errors.New("plugin frame too large")

// Frame is a value that travels in a frame.
type Frame interface {
	Request | Response
}

// Marshal encodes a request or a response.
func Marshal[T Frame](v T) ([]byte, error) {
	return encode(v)
}

// WriteFrame writes v as one frame: a 4-byte little-endian length, then the
// JSON.
func WriteFrame[T Frame](w io.Writer, v T) error {
	body, err := Marshal(v)
	if err != nil {
		return err
	}
	if len(body) > MaxFrameBytes {
		return ErrFrameTooLarge
	}
	frame := make([]byte, 4+len(body))
	binary.LittleEndian.PutUint32(frame, uint32(len(body)))
	copy(frame[4:], body)
	_, err = w.Write(frame)
	return err
}

// ReadFrame reads one frame into v. It never reads more than the declared
// length, and refuses a length over MaxFrameBytes before reading the body.
func ReadFrame[T Frame](r io.Reader, v *T) error {
	body, err := ReadFrameBytes(r)
	if err != nil {
		return err
	}
	return Unmarshal(body, v)
}

// ReadFrameBytes reads the JSON body of one frame.
func ReadFrameBytes(r io.Reader) ([]byte, error) {
	var size [4]byte
	if _, err := io.ReadFull(r, size[:]); err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(size[:])
	if n > MaxFrameBytes {
		return nil, ErrFrameTooLarge
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return body, nil
}

// Unmarshal decodes the JSON of a request or a response.
func Unmarshal[T Frame](body []byte, v *T) error {
	return json.Unmarshal(body, v)
}
