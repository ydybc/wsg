package service

import (
	"fmt"

	log "github.com/cihub/seelog"
)

func PushLog(class int, title string, info string) {
	switch class {
	case 0:
		log.Error(fmt.Sprintf("Error:%s,%s", title, info))
	case 1:
		log.Info(fmt.Sprintf("Info:%s,%s", title, info))
	case 2:
		log.Warn(fmt.Sprintf("Warn:%s,%s", title, info))
	default:
		log.Debug(fmt.Sprintf("Debug:%s,%s", title, info))
	}

}
