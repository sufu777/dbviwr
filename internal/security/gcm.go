package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

type GcmStorage struct {
	//
	kekGcm cipher.AEAD
}

func (g *GcmStorage) Encrypt(plain []byte) ([]byte, error) {
	nonce, err := g.RandomNonce()
	if err != nil {
		return nil, err
	}
	return g.kekGcm.Seal(nil, nonce, plain, nil), nil
}

func (g *GcmStorage) Decrypt(cipher []byte) ([]byte, error) {
	nonce, ciphertext := cipher[:g.kekGcm.NonceSize()], cipher[g.kekGcm.NonceSize():]
	return g.kekGcm.Open(nil, nonce, ciphertext, nil)
}

func (g *GcmStorage) RandomNonce() ([]byte, error) {
	return NewRandom(g.kekGcm.NonceSize())
}

// NewGcm 使用给定32位bytes初始化
func NewGcm(blockBytes []byte) (*GcmStorage, error) {
	if len(blockBytes) != 32 {
		return nil, errors.New("block must be 32 bytes")
	}
	block, err := aes.NewCipher(blockBytes)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &GcmStorage{
		kekGcm: gcm,
	}, nil
}

// NewRandom 生成指定长度的随机数
func NewRandom(len int) ([]byte, error) {
	buf := make([]byte, len)
	_, err := rand.Read(buf)
	if err != nil {
		return nil, err
	}
	return buf, err
}
