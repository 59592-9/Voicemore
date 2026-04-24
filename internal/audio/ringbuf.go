package audio

// RingBuf is a fixed-size circular buffer for pre-buffering PCM bytes.
type RingBuf struct {
	buf  []byte
	size int
	pos  int
	full bool
}

func NewRingBuf(size int) *RingBuf {
	return &RingBuf{
		buf:  make([]byte, size),
		size: size,
	}
}

func (r *RingBuf) Write(data []byte) {
	for _, b := range data {
		r.buf[r.pos] = b
		r.pos = (r.pos + 1) % r.size
		if r.pos == 0 {
			r.full = true
		}
	}
}

func (r *RingBuf) Bytes() []byte {
	if !r.full {
		return append([]byte(nil), r.buf[:r.pos]...)
	}
	out := make([]byte, r.size)
	copy(out, r.buf[r.pos:])
	copy(out[r.size-r.pos:], r.buf[:r.pos])
	return out
}

func (r *RingBuf) Reset() {
	r.pos = 0
	r.full = false
}
