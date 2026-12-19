package app

import (
	"dbviwr/internal/security"
	"errors"

	"github.com/egoist/mygo"
)

var gcm *security.GcmStorage

var gcmRootKey = "dbviwr_gcm_root_key"

// InitGcm 初始化gcm存储，主密钥存在两个地方：1、系统密钥存储；2、配置目录下的 dbviwr.key
func InitGcm() {
	kek, err := mygo.Secrets.Get(gcmRootKey)
	if err != nil {
		if errors.Is(err, mygo.ErrSecretNotFound) {
			// 未找到kek
		}
	}
}

func InitKek() {
	kek, err := mygo.Secrets.Get(gcmRootKey)
	if err != nil {
		if errors.Is(err, mygo.ErrSecretNotFound) {
			// 未找到kek
		}
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
}
