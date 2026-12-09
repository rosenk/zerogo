// Pure-Go RFC 2104 HMAC (matching Go 1.27.5 crypto/hmac API).
package hmac

import (
	"crypto/subtle"
	"hash"
)

type hmacHash struct {
	opad  []byte
	ipad  []byte
	outer hash.Hash
	inner hash.Hash
}

func (h *hmacHash) Sum(in []byte) []byte {
	origLen := len(in)
	in = h.inner.Sum(in)
	h.outer.Reset()
	h.outer.Write(h.opad)
	h.outer.Write(in[origLen:])
	return h.outer.Sum(in[:origLen])
}

func (h *hmacHash) Write(p []byte) (n int, err error) {
	return h.inner.Write(p)
}

func (h *hmacHash) Size() int      { return h.outer.Size() }
func (h *hmacHash) BlockSize() int { return h.inner.BlockSize() }

func (h *hmacHash) Reset() {
	h.inner.Reset()
	h.inner.Write(h.ipad)
}

func New(h func() hash.Hash, key []byte) hash.Hash {
	hm := &hmacHash{
		outer: h(),
		inner: h(),
	}
	blocksize := hm.inner.BlockSize()
	hm.ipad = make([]byte, blocksize)
	hm.opad = make([]byte, blocksize)
	if len(key) > blocksize {
		hm.outer.Write(key)
		key = hm.outer.Sum(nil)
	}
	copy(hm.ipad, key)
	copy(hm.opad, key)
	for i := range hm.ipad {
		hm.ipad[i] ^= 0x36
	}
	for i := range hm.opad {
		hm.opad[i] ^= 0x5c
	}
	hm.inner.Write(hm.ipad)
	return hm
}

func Equal(mac1, mac2 []byte) bool {
	return subtle.ConstantTimeCompare(mac1, mac2) == 1
}
