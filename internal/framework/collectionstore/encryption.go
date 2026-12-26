package collectionstore

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"io"
)

// Option mengatur Store saat pembuatan.
type Option func(*Store)

// WithEncryptionKey menetapkan kunci enkripsi default untuk Store.
func WithEncryptionKey(key []byte) Option {
	return func(s *Store) {
		s.EncryptionKey = append([]byte(nil), key...)
	}
}

// WithEncryptionKeyString menetapkan kunci enkripsi default dari string.
func WithEncryptionKeyString(key string) Option {
	return func(s *Store) {
		s.EncryptionKey = []byte(key)
	}
}

func specEncrypted(spec CollectionSpec) bool {
	return spec.Encrypted || spec.EncryptPayload || spec.EncryptedPayload ||
		spec.PayloadEncrypted || spec.EncryptPayloads
}

func (s *Store) registerCollectionEncryption(ctx context.Context, collectionName string, spec CollectionSpec) {
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.encrypted == nil {
		cache.encrypted = make(map[string]bool)
	}
	cache.encrypted[collectionName] = specEncrypted(spec)
	if specEncrypted(spec) && len(spec.EncryptionKey) > 0 {
		s.keysMu.Lock()
		if s.collectionKeys == nil {
			s.collectionKeys = make(map[string][]byte)
		}
		s.collectionKeys[collectionName] = append([]byte(nil), spec.EncryptionKey...)
		s.keysMu.Unlock()
	}
}

func (s *Store) encryptionFor(ctx context.Context, collectionName string) (bool, []byte, error) {
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return false, nil, err
	}
	cache.mu.Lock()
	enabled := cache.encrypted[collectionName]
	cache.mu.Unlock()
	if !enabled {
		return false, nil, nil
	}
	s.keysMu.Lock()
	key, ok := s.collectionKeys[collectionName]
	s.keysMu.Unlock()
	if ok {
		return true, append([]byte(nil), key...), nil
	}
	return true, append([]byte(nil), s.EncryptionKey...), nil
}

// EncryptPayload mengenkripsi payload dengan key (diekspor untuk utilitas operator).
func EncryptPayload(key, plaintext []byte) ([]byte, error) {
	return encryptPayload(key, plaintext)
}

// DecryptPayload mendekripsi payload dengan key (diekspor untuk utilitas operator).
func DecryptPayload(key, ciphertext []byte) ([]byte, error) {
	return decryptPayload(key, ciphertext)
}

func deriveEncryptionKey(key []byte) []byte {
	sum := sha256.Sum256(key)
	return append([]byte(nil), sum[:]...)
}

func encryptPayload(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(deriveEncryptionKey(key))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func decryptPayload(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(deriveEncryptionKey(key))
	if err != nil {
		return nil, ErrPayloadDecryption
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, ErrPayloadDecryption
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, ErrPayloadDecryption
	}
	nonce := ciphertext[:gcm.NonceSize()]
	data := ciphertext[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return nil, ErrPayloadDecryption
	}
	return plaintext, nil
}
