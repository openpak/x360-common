package kdc

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

// enrolRequest is what the console title writes: its keyvault certificate
// (here with a foreign CA signature, modulus stored in modOrder) and a
// signature over the enrol digest in sigOrder.
func enrolRequest(t *testing.T, key *rsa.PrivateKey, modOrder, sigOrder string) []byte {
	t.Helper()
	req := make([]byte, EnrolRequestLen)
	copy(req, enrolMagic)
	if _, err := rand.Read(req[enrolNonceOff:enrolCertOff]); err != nil {
		t.Fatal(err)
	}
	cert := req[enrolCertOff:enrolSigOff]
	copy(cert, []byte{0x01, 0xa8, 1, 2, 3, 4, 5})
	copy(cert[0x07:], "X801234-001")
	binary.BigEndian.PutUint32(cert[0x18:], 2)
	binary.BigEndian.PutUint32(cert[certExpOff:], uint32(key.E))
	copy(cert[certModOff:], reorder(key.N.FillBytes(make([]byte, certModLen)), modOrder))
	for i := certSigned; i < CertLen; i++ {
		cert[i] = 0xEE // Microsoft's signature: not checkable by OpenPak
	}
	sig, err := rsa.SignPKCS1v15(nil, key, crypto.Hash(0), digestInfoSHA1(EnrolDigest(req[enrolNonceOff:enrolCertOff], cert)))
	if err != nil {
		t.Fatal(err)
	}
	copy(req[enrolSigOff:], reorder(sig, sigOrder))
	return req
}

func TestEnrolIssuesCertForConsoleKey(t *testing.T) {
	ca := testKey(t, 2048)
	key := testKey(t, 1024)
	for _, mod := range byteOrders {
		for _, sig := range byteOrders {
			req := enrolRequest(t, key, mod, sig)
			got, err := Enrol(ca, req, sha256.Sum256(req[enrolCertOff:enrolSigOff]))
			if err != nil {
				t.Fatalf("%s/%s: %v", mod, sig, err)
			}
			if got.ModulusOrder != mod || got.SigOrder != sig {
				t.Fatalf("orders %s/%s, want %s/%s", got.ModulusOrder, got.SigOrder, mod, sig)
			}
			if err := VerifyCA(&ca.PublicKey, got.Cert); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got.Cert[2:certExpOff], req[enrolCertOff+2:enrolCertOff+certExpOff]) {
				t.Fatal("identity bytes changed")
			}
			pub, err := consolePublicKey(got.Cert)
			if err != nil || pub.N.Cmp(key.N) != 0 {
				t.Fatal("issued certificate does not carry the console key")
			}
			if ConsoleClient(got.Cert) != "" || got.Digits != ConsoleDigits(req[enrolCertOff:]) {
				t.Fatal("real console must keep its own id and no emulator label")
			}
		}
	}
}

func TestEnrolRejects(t *testing.T) {
	ca := testKey(t, 2048)
	key := testKey(t, 1024)
	other := testKey(t, 1024)
	cases := map[string]func([]byte) []byte{
		"wrong key":   func(r []byte) []byte { copy(r[enrolCertOff+certModOff:], other.N.Bytes()); return r },
		"nonce moved": func(r []byte) []byte { r[enrolNonceOff] ^= 1; return r },
		"magic":       func(r []byte) []byte { r[0] = 'X'; return r },
		"short":       func(r []byte) []byte { return r[:EnrolRequestLen-1] },
		"zero nonce":  func(r []byte) []byte { copy(r[enrolNonceOff:enrolCertOff], make([]byte, 16)); return r },
		"exponent":    func(r []byte) []byte { binary.BigEndian.PutUint32(r[enrolCertOff+certExpOff:], 4); return r },
	}
	for name, mutate := range cases {
		req := enrolRequest(t, key, "be", "be")
		approved := sha256.Sum256(req[enrolCertOff:enrolSigOff])
		if _, err := Enrol(ca, mutate(req), approved); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestEnrolBindsCertificateAndRequiresApproval(t *testing.T) {
	ca, key := testKey(t, 2048), testKey(t, 1024)
	req := enrolRequest(t, key, "be", "be")
	if _, err := Enrol(ca, req, [32]byte{}); err == nil {
		t.Fatal("unapproved certificate accepted")
	}
	for _, offset := range []int{2, 7, 0x18, certSigned} {
		r := append([]byte(nil), req...)
		r[enrolCertOff+offset] ^= 1
		// Even approving the modified certificate must not repair its old signature.
		if _, err := Enrol(ca, r, sha256.Sum256(r[enrolCertOff:enrolSigOff])); err == nil {
			t.Fatalf("certificate mutation at %x accepted", offset)
		}
	}
	req[7] = 1
	if _, err := Enrol(ca, req, sha256.Sum256(req[enrolCertOff:enrolSigOff])); err == nil {
		t.Fatal("legacy nonce-only format accepted")
	}
}

func testKey(t *testing.T, bits int) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
