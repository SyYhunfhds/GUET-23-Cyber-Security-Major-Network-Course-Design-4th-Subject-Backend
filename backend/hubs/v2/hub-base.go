package v2

import (
	"backend/tools"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type agentId = uint

type Base struct {
	// chanSize 通道大小, 默认为128, 硬编码设定
	chanSize int

	db  *gorm.DB
	log *zap.SugaredLogger
}

func DefaultBase(appCtx *tools.AppContext) *Base {
	return &Base{
		chanSize: 128,

		db:  appCtx.DB,
		log: appCtx.SimpleLog,
	}
}
func NewBase(appCtx *tools.AppContext, chanSize int) *Base {
	return &Base{
		chanSize: chanSize,

		db:  appCtx.DB,
		log: appCtx.SimpleLog,
	}
}
