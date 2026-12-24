package bench

import (
	"crypto/mldsa"
	"crypto/mlkem"
	"crypto/sha3"
	"testing"
)

func BenchmarkMLKEM768KeyGen(b *testing.B) {
	for b.Loop() {
		if _, err := mlkem.GenerateKey768(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMLKEM768EncapsDecaps(b *testing.B) {
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		b.Fatal(err)
	}
	ek := dk.EncapsulationKey()
	b.ResetTimer()
	for b.Loop() {
		_, ct := ek.Encapsulate()
		if _, err := dk.Decapsulate(ct); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMLKEM1024EncapsDecaps(b *testing.B) {
	dk, err := mlkem.GenerateKey1024()
	if err != nil {
		b.Fatal(err)
	}
	ek := dk.EncapsulationKey()
	b.ResetTimer()
	for b.Loop() {
		_, ct := ek.Encapsulate()
		if _, err := dk.Decapsulate(ct); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMLDSA65KeyGen(b *testing.B) {
	for b.Loop() {
		if _, err := mldsa.GenerateKey(mldsa.MLDSA65()); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMLDSA65SignVerify(b *testing.B) {
	sk, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		b.Fatal(err)
	}
	pk := sk.PublicKey()
	msg := []byte("Go 1.28 post-quantum TLS handshake transcript test message")
	b.ResetTimer()
	for b.Loop() {
		sig, err := sk.SignDeterministic(msg, nil)
		if err != nil {
			b.Fatal(err)
		}
		if err := mldsa.Verify(pk, msg, sig, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMLDSA44SignVerify(b *testing.B) {
	sk, err := mldsa.GenerateKey(mldsa.MLDSA44())
	if err != nil {
		b.Fatal(err)
	}
	pk := sk.PublicKey()
	msg := []byte("sum.golang.org transparency log checkpoint")
	b.ResetTimer()
	for b.Loop() {
		sig, err := sk.SignDeterministic(msg, nil)
		if err != nil {
			b.Fatal(err)
		}
		if err := mldsa.Verify(pk, msg, sig, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSHA3_256_4KiB(b *testing.B) {
	buf := make([]byte, 4096)
	b.SetBytes(int64(len(buf)))
	for b.Loop() {
		_ = sha3.Sum256(buf)
	}
}

func BenchmarkSHA3_512_4KiB(b *testing.B) {
	buf := make([]byte, 4096)
	b.SetBytes(int64(len(buf)))
	for b.Loop() {
		_ = sha3.Sum512(buf)
	}
}

func BenchmarkSHAKE256_1KiB(b *testing.B) {
	buf := make([]byte, 1024)
	b.SetBytes(int64(len(buf)))
	for b.Loop() {
		_ = sha3.SumSHAKE256(buf, 64)
	}
}