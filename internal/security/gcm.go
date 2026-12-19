package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
)

type GcmStorage struct {
	gcm cipher.AEAD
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
		gcm: gcm,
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
