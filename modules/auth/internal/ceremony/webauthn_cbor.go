package ceremony

// Minimal, strict CBOR decoder for WebAuthn attestationObject and COSE
// public keys (RFC 8949 subset: definite-length items, ints, byte/text
// strings, arrays, maps, simple values, floats, tags ignored). No
// indefinite-length or shared-reference features are accepted: browsers
// emit definite canonical CBOR, and rejecting the rest fails closed.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

const webauthnCBORMaxDepth = 32

type webauthnCBORDecoder struct {
	data  []byte
	off   int
	depth int
}

func webauthnCBORDecode(data []byte) (any, int, error) {
	d := &webauthnCBORDecoder{data: data}
	value, err := d.item()
	if err != nil {
		return nil, d.off, err
	}
	return value, d.off, nil
}

func (d *webauthnCBORDecoder) remaining() int {
	return len(d.data) - d.off
}

func (d *webauthnCBORDecoder) readByte() (byte, error) {
	if d.off >= len(d.data) {
		return 0, errors.New("webauthn: cbor truncated")
	}
	b := d.data[d.off]
	d.off++
	return b, nil
}

func (d *webauthnCBORDecoder) readN(n int) ([]byte, error) {
	if n < 0 || n > d.remaining() {
		return nil, errors.New("webauthn: cbor truncated")
	}
	out := d.data[d.off : d.off+n]
	d.off += n
	return out, nil
}

func (d *webauthnCBORDecoder) argument(ai byte) (uint64, error) {
	switch {
	case ai < 24:
		return uint64(ai), nil
	case ai == 24:
		b, err := d.readByte()
		if err != nil {
			return 0, err
		}
		return uint64(b), nil
	case ai == 25:
		b, err := d.readN(2)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint16(b)), nil
	case ai == 26:
		b, err := d.readN(4)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint32(b)), nil
	case ai == 27:
		b, err := d.readN(8)
		if err != nil {
			return 0, err
		}
		return binary.BigEndian.Uint64(b), nil
	case ai == 31:
		return 0, errors.New("webauthn: cbor indefinite length not supported")
	default:
		return 0, fmt.Errorf("webauthn: cbor reserved additional info %d", ai)
	}
}

func (d *webauthnCBORDecoder) length(ai byte) (int, error) {
	n, err := d.argument(ai)
	if err != nil {
		return 0, err
	}
	if n > uint64(d.remaining()) {
		return 0, errors.New("webauthn: cbor length exceeds input")
	}
	if n > uint64(math.MaxInt32) {
		return 0, errors.New("webauthn: cbor length too large")
	}
	return int(n), nil
}

func (d *webauthnCBORDecoder) item() (any, error) {
	if d.depth >= webauthnCBORMaxDepth {
		return nil, errors.New("webauthn: cbor nesting too deep")
	}
	initial, err := d.readByte()
	if err != nil {
		return nil, err
	}
	major := initial >> 5
	ai := initial & 0x1f
	switch major {
	case 0: // unsigned int
		n, err := d.argument(ai)
		if err != nil {
			return nil, err
		}
		if n > math.MaxInt64 {
			return nil, errors.New("webauthn: cbor integer overflow")
		}
		return int64(n), nil
	case 1: // negative int
		n, err := d.argument(ai)
		if err != nil {
			return nil, err
		}
		if n > math.MaxInt64 {
			return nil, errors.New("webauthn: cbor negative integer overflow")
		}
		return -1 - int64(n), nil
	case 2: // byte string
		n, err := d.length(ai)
		if err != nil {
			return nil, err
		}
		b, err := d.readN(n)
		if err != nil {
			return nil, err
		}
		return append([]byte(nil), b...), nil
	case 3: // text string
		n, err := d.length(ai)
		if err != nil {
			return nil, err
		}
		b, err := d.readN(n)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	case 4: // array
		n, err := d.length(ai)
		if err != nil {
			return nil, err
		}
		d.depth++
		defer func() { d.depth-- }()
		out := make([]any, 0, n)
		for i := 0; i < n; i++ {
			v, err := d.item()
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 5: // map
		n, err := d.length(ai)
		if err != nil {
			return nil, err
		}
		d.depth++
		defer func() { d.depth-- }()
		out := make(map[any]any, n)
		for i := 0; i < n; i++ {
			k, err := d.item()
			if err != nil {
				return nil, err
			}
			switch k.(type) {
			case string, int64, bool, nil, float64:
			default:
				return nil, errors.New("webauthn: cbor map key type not supported")
			}
			v, err := d.item()
			if err != nil {
				return nil, err
			}
			out[k] = v
		}
		return out, nil
	case 6: // tag: decode enclosed item and ignore tag semantics
		if _, err := d.argument(ai); err != nil {
			return nil, err
		}
		d.depth++
		defer func() { d.depth-- }()
		return d.item()
	case 7: // simple values / floats
		switch ai {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22, 23:
			return nil, nil
		case 24:
			b, err := d.readByte()
			if err != nil {
				return nil, err
			}
			return int64(b), nil
		case 26:
			b, err := d.readN(4)
			if err != nil {
				return nil, err
			}
			return float64(math.Float32frombits(binary.BigEndian.Uint32(b))), nil
		case 27:
			b, err := d.readN(8)
			if err != nil {
				return nil, err
			}
			return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
		default:
			return nil, fmt.Errorf("webauthn: unsupported cbor simple value %d", ai)
		}
	default:
		return nil, errors.New("webauthn: invalid cbor major type")
	}
}

func webauthnCBORMapGet(m map[any]any, key any) (any, bool) {
	v, ok := m[key]
	return v, ok
}

func webauthnCBORString(m map[any]any, key string) (string, bool) {
	v, ok := m[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func webauthnCBORBytes(m map[any]any, key string) ([]byte, bool) {
	v, ok := m[key]
	if !ok {
		return nil, false
	}
	b, ok := v.([]byte)
	return b, ok
}

func webauthnCBORIntKey(m map[any]any, key int64) (int64, bool) {
	v, ok := m[key]
	if !ok {
		return 0, false
	}
	n, ok := v.(int64)
	return n, ok
}

func webauthnCBORBytesKey(m map[any]any, key int64) ([]byte, bool) {
	v, ok := m[key]
	if !ok {
		return nil, false
	}
	b, ok := v.([]byte)
	return b, ok
}
