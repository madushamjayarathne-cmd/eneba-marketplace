package platform

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestCipher(t *testing.T) *KeyCipher {
	t.Helper()
	c, err := NewKeyCipher(bytes.Repeat([]byte{7}, 32))
	require.NoError(t, err)
	return c
}

func TestKeyCipherRoundTrip(t *testing.T) {
	c := newTestCipher(t)
	plaintext := []byte("FAKE-KEY-0001")

	ciphertext, nonce, err := c.Encrypt(plaintext)
	require.NoError(t, err)
	assert.NotContains(t, ciphertext, plaintext)

	got, err := c.Decrypt(ciphertext, nonce)
	require.NoError(t, err)
	assert.Equal(t, plaintext, got)
}

func TestKeyCipherUsesFreshNonceEachTime(t *testing.T) {
	c := newTestCipher(t)
	plaintext := []byte("FAKE-KEY-0002")

	c1, n1, err := c.Encrypt(plaintext)
	require.NoError(t, err)
	c2, n2, err := c.Encrypt(plaintext)
	require.NoError(t, err)

	assert.NotEqual(t, n1, n2)
	assert.NotEqual(t, c1, c2)
}

func TestKeyCipherDecryptRejectsInvalidInput(t *testing.T) {
	c := newTestCipher(t)
	otherKey, err := NewKeyCipher(bytes.Repeat([]byte{9}, 32))
	require.NoError(t, err)

	cases := map[string]func(ciphertext, nonce []byte) ([]byte, []byte){
		"tampered ciphertext": func(ct, n []byte) ([]byte, []byte) { ct[0] ^= 0xff; return ct, n },
		"tampered nonce":      func(ct, n []byte) ([]byte, []byte) { n[0] ^= 0xff; return ct, n },
		"truncated ciphertext": func(ct, n []byte) ([]byte, []byte) {
			return ct[:len(ct)-1], n
		},
		"empty ciphertext": func(_, n []byte) ([]byte, []byte) { return nil, n },
		"nonce too short":  func(ct, n []byte) ([]byte, []byte) { return ct, n[:11] },
		"nonce too long":   func(ct, n []byte) ([]byte, []byte) { return ct, append(n, 0) },
		"missing nonce":    func(ct, _ []byte) ([]byte, []byte) { return ct, nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			ciphertext, nonce, err := c.Encrypt([]byte("FAKE-KEY-0003"))
			require.NoError(t, err)

			ct, n := mutate(ciphertext, nonce)
			_, err = c.Decrypt(ct, n)
			assert.Error(t, err)
		})
	}

	t.Run("wrong key", func(t *testing.T) {
		ciphertext, nonce, err := c.Encrypt([]byte("FAKE-KEY-0004"))
		require.NoError(t, err)

		_, err = otherKey.Decrypt(ciphertext, nonce)
		assert.Error(t, err)
	})
}

func TestNewKeyCipherRequiresExactly32Bytes(t *testing.T) {
	cases := []struct {
		name    string
		size    int
		wantErr bool
	}{
		{name: "empty key", size: 0, wantErr: true},
		{name: "AES-128 length", size: 16, wantErr: true},
		{name: "31 bytes", size: 31, wantErr: true},
		{name: "32 bytes", size: 32},
		{name: "33 bytes", size: 33, wantErr: true},
		{name: "AES-256 with padding", size: 64, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewKeyCipher(make([]byte, tc.size))
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}
