// Real Linux TCP networking, upstream Go 1.27.5 net/url, FIPS-140 AES-256-GCM/CTR,
// and upstream compress/gzip + compress/zlib + compress/flate roundtrip (0 GC, 0 libc).
package main

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/url"
)

func main() {
	// 1. Real Linux loopback TCP Listen + Dial + Accept + Write/Read
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("listen err:", err.Error())
		return
	}
	defer ln.Close()

	cli, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		fmt.Println("dial err:", err.Error())
		return
	}
	defer cli.Close()

	srv, err := ln.Accept()
	if err != nil {
		fmt.Println("accept err:", err.Error())
		return
	}
	defer srv.Close()

	_, _ = cli.Write([]byte("PING-ZEROGO"))
	var buf [64]byte
	n1, _ := srv.Read(buf[:])
	_, _ = srv.Write([]byte("ECHO:" + string(buf[:n1])))
	n2, _ := cli.Read(buf[:])
	fmt.Println("tcp:", string(buf[:n2]))

	// 2. Upstream Go 1.27.5 net/url (including Go 1.26+ `new(*u)` in Clone!)
	u, err := url.Parse("https://user:pass@example.com:8443/api/v1/../v2/items?q=hello+world&tag=go&tag=zero#frag")
	if err != nil {
		fmt.Println("url err:", err.Error())
		return
	}
	q := u.Query()
	rel, _ := url.Parse("../status?ok=1")
	res := u.ResolveReference(rel)
	cloned := u.Clone()
	fmt.Println("url:", u.Scheme, u.Hostname(), u.Port(), q.Get("q"), len(q["tag"]), res.String(), cloned.Host == u.Host)

	// 3. Upstream Go 1.27.5 FIPS-140 crypto/aes + crypto/cipher (AES-256-GCM + CTR)
	key := []byte("0123456789abcdef0123456789abcdef")
	blk, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println("aes err:", err.Error())
		return
	}
	gcm, err := cipher.NewGCM(blk)
	if err != nil {
		fmt.Println("gcm err:", err.Error())
		return
	}
	nonce := []byte("123456789012")
	aad := []byte("header-aad")
	pt := []byte("ZeroGo v0.11.0 FIPS-140 AES-256-GCM!")
	ct := gcm.Seal(nil, nonce, pt, aad)
	dec, err := gcm.Open(nil, nonce, ct, aad)
	if err != nil {
		fmt.Println("gcm open err:", err.Error())
		return
	}
	ct[0] ^= 0xFF
	_, tamperErr := gcm.Open(nil, nonce, ct, aad)
	ct[0] ^= 0xFF
	fmt.Println("aes-gcm:", hex.EncodeToString(ct[:16]), "match:", string(dec) == string(pt), "tamperRejected:", tamperErr != nil)

	iv := []byte("fedcba9876543210")
	ctrEnc := cipher.NewCTR(blk, iv)
	out := make([]byte, len(pt))
	ctrEnc.XORKeyStream(out, pt)
	ctrDec := cipher.NewCTR(blk, iv)
	back := make([]byte, len(pt))
	ctrDec.XORKeyStream(back, out)
	fmt.Println("aes-ctr:", hex.EncodeToString(out[:12]), "match:", string(back) == string(pt))

	// 4. Upstream Go 1.27.5 compress/gzip + compress/zlib + compress/flate roundtrip
	src := bytes.Repeat([]byte("ZeroGo compiles real Go 1.27.5 compress/flate + gzip + zlib without GC! "), 8)

	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, err = gw.Write(src)
	if err != nil {
		_ = gw.Close()
		fmt.Println("gzip write err:", err.Error())
		return
	}
	if err = gw.Close(); err != nil {
		fmt.Println("gzip close err:", err.Error())
		return
	}
	gzLen := gzBuf.Len()
	gr, err := gzip.NewReader(&gzBuf)
	if err != nil {
		fmt.Println("gzip reader err:", err.Error())
		return
	}
	defer gr.Close()
	gzOut, err := io.ReadAll(gr)
	if err != nil {
		fmt.Println("gzip read err:", err.Error())
		return
	}
	fmt.Println("gzip: orig=", len(src), "compressed=", gzLen, "match=", bytes.Equal(gzOut, src))

	var zlBuf bytes.Buffer
	zw := zlib.NewWriter(&zlBuf)
	_, err = zw.Write(src)
	if err != nil {
		_ = zw.Close()
		fmt.Println("zlib write err:", err.Error())
		return
	}
	if err = zw.Close(); err != nil {
		fmt.Println("zlib close err:", err.Error())
		return
	}
	zlLen := zlBuf.Len()
	zr, err := zlib.NewReader(&zlBuf)
	if err != nil {
		fmt.Println("zlib reader err:", err.Error())
		return
	}
	defer zr.Close()
	zlOut, err := io.ReadAll(zr)
	if err != nil {
		fmt.Println("zlib read err:", err.Error())
		return
	}
	fmt.Println("zlib: orig=", len(src), "compressed=", zlLen, "match=", bytes.Equal(zlOut, src))
}
