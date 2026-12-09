package crypto

import "hash"

type Hash uint

const (
	MD4 Hash = 1 + iota
	MD5
	SHA1
	SHA224
	SHA256
	SHA384
	SHA512
	MD5SHA1
	RIPEMD160
	SHA3_224
	SHA3_256
	SHA3_384
	SHA3_512
	SHA512_224
	SHA512_256
	BLAKE2s_256
	BLAKE2b_256
	BLAKE2b_384
	BLAKE2b_512
	maxHash
)

var hashes [maxHash]func() hash.Hash

func RegisterHash(h Hash, f func() hash.Hash) {
	if h < maxHash {
		hashes[h] = f
	}
}

func (h Hash) New() hash.Hash {
	if h > 0 && h < maxHash {
		f := hashes[h]
		if f != nil {
			return f()
		}
	}
	panic("crypto: requested hash function is unavailable")
}

func (h Hash) Available() bool {
	return h > 0 && h < maxHash && hashes[h] != nil
}
