package webservice

import (
	"qqbot/internal/model"

	"github.com/Lqingzhe/go-common-tool/closer"
)

type WebControl struct {
	Config *model.Config
	Closer *closer.Manager
}

func NewWebControl(config *model.Config, Closer *closer.Manager) *WebControl {
	return &WebControl{
		Config: config,
		Closer: Closer,
	}
}
