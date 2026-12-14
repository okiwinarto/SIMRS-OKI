package empi

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
)

var (
	// ErrInvalidNIK is returned when NIK fails 16-digit formatting without echoing raw PII.
	ErrInvalidNIK = errors.New("format NIK harus tepat 16 digit numerik")
	// ErrInvalidEMPIKeys is returned when AES-256 or HMAC keys are missing or undersized (fail-closed).
	ErrInvalidEMPIKeys = errors.New("kunci enkripsi AES-256-GCM atau pepper blind index EMPI tidak valid")
)

// NIKCipher provides AEAD AES-256-GCM encryption and HMAC-SHA256 deterministic blind indexing for NIK.
type NIKCipher struct {
	aesKey     []byte
	hmacPepper []byte
}

// NewNIKCipher validates 32-byte AES-256 and >=32-byte HMAC keys before constructing NIKCipher.
func NewNIKCipher(aesKey, hmacPepper []byte) (*NIKCipher, error) {
	if len(aesKey) != 32 || len(hmacPepper) < 32 {
		return nil, ErrInvalidEMPIKeys
	}
	keyCopy := make([]byte, len(aesKey))
	copy(keyCopy, aesKey)
	pepperCopy := make([]byte, len(hmacPepper))
	copy(pepperCopy, hmacPepper)
	return &NIKCipher{
		aesKey:     keyCopy,
		hmacPepper: pepperCopy,
	}, nil
}

// NewNIKCipherFromHex parses hex-encoded AES-256 and HMAC pepper secrets (e.g., from OpenBao).
func NewNIKCipherFromHex(aesHex, pepperHex string) (*NIKCipher, error) {
	aesKey, err := hex.DecodeString(strings.TrimSpace(aesHex))
	if err != nil {
		return nil, ErrInvalidEMPIKeys
	}
	pepper, err := hex.DecodeString(strings.TrimSpace(pepperHex))
	if err != nil {
		return nil, ErrInvalidEMPIKeys
	}
	return NewNIKCipher(aesKey, pepper)
}

// NormalizeNIK strips separators and enforces exact 16-digit numeric NIK rules.
func NormalizeNIK(raw string) (string, error) {
	clean := strings.NewReplacer(" ", "", "-", "", "\t", "").Replace(strings.TrimSpace(raw))
	if len(clean) != 16 {
		return "", ErrInvalidNIK
	}
	for i := 0; i < len(clean); i++ {
		if clean[i] < '0' || clean[i] > '9' {
			return "", ErrInvalidNIK
		}
	}
	return clean, nil
}

// EncryptAndIndex encrypts normalized NIK using random-nonce AES-256-GCM and computes HMAC-SHA256 blind index.
func (c *NIKCipher) EncryptAndIndex(rawNIK string) (ciphertext []byte, blindIdx []byte, err error) {
	if c == nil || len(c.aesKey) != 32 || len(c.hmacPepper) < 32 {
		return nil, nil, ErrInvalidEMPIKeys
	}
	norm, err := NormalizeNIK(rawNIK)
	if err != nil {
		return nil, nil, err
	}

	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, nil, err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(norm), nil)

	mac := hmac.New(sha256.New, c.hmacPepper)
	_, _ = mac.Write([]byte(norm))
	return sealed, mac.Sum(nil), nil
}

// BlindIndex computes deterministic HMAC-SHA256 for B-tree O(1) lookup without decrypting stored rows.
func (c *NIKCipher) BlindIndex(rawNIK string) ([]byte, error) {
	if c == nil || len(c.hmacPepper) < 32 {
		return nil, ErrInvalidEMPIKeys
	}
	norm, err := NormalizeNIK(rawNIK)
	if err != nil {
		return nil, err
	}
	mac := hmac.New(sha256.New, c.hmacPepper)
	_, _ = mac.Write([]byte(norm))
	return mac.Sum(nil), nil
}

// DecryptNIK decrypts an AES-256-GCM NIK payload previously sealed with EncryptAndIndex.
func (c *NIKCipher) DecryptNIK(payload []byte) (string, error) {
	if c == nil || len(c.aesKey) != 32 {
		return "", ErrInvalidEMPIKeys
	}
	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(payload) < gcm.NonceSize() {
		return "", errors.New("ciphertext NIK terpotong")
	}
	nonce := payload[:gcm.NonceSize()]
	cipherBytes := payload[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, cipherBytes, nil)
	if err != nil {
		return "", errors.New("gagal mendekripsi NIK")
	}
	return NormalizeNIK(string(plain))
}
