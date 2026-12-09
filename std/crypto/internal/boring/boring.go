package boring

import "hash"

const Enabled = false

type aesBlock interface {
	BlockSize() int
	Encrypt(dst, src []byte)
	Decrypt(dst, src []byte)
}

func NewAESCipher(key []byte) (aesBlock, error) { panic("boringcrypto: not available") }

func NewSHA1() hash.Hash   { panic("boringcrypto: not available") }
func NewSHA224() hash.Hash { panic("boringcrypto: not available") }
func NewSHA256() hash.Hash { panic("boringcrypto: not available") }
func NewSHA384() hash.Hash { panic("boringcrypto: not available") }
func NewSHA512() hash.Hash { panic("boringcrypto: not available") }

func SHA1(p []byte) [20]byte   { panic("boringcrypto: not available") }
func SHA224(p []byte) [28]byte { panic("boringcrypto: not available") }
func SHA256(p []byte) [32]byte { panic("boringcrypto: not available") }
func SHA384(p []byte) [48]byte { panic("boringcrypto: not available") }
func SHA512(p []byte) [64]byte { panic("boringcrypto: not available") }

func Unreachable() {}
