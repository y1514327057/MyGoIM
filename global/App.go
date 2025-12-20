package global

import (
	"MyAPPFGO/api/handler/userinfohandler"
	"MyAPPFGO/common/imhub"
)

type App struct {
	Hub      *imhub.HubManage
	Uhandler *userinfohandler.UserHandler
}
