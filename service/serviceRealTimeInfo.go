package service

import (
	"WsgSpider/datadrive"
	"github.com/kataras/neffos"
)
var IsWebsocketPutLog bool
var NeffosServer *neffos.Server
//var Namespace string
func PutRealTimeLog(info,user,event ,Namespace string){
	if event ==""{
		event = "putlog"
	}
	if user ==""{
		user = datadrive.SupremeLeader
	}
	if IsWebsocketPutLog{
		NeffosServer.Broadcast(nil,neffos.Message{
			Namespace:         Namespace,
			Room:              "",
			Event:             event,
			Body:              []byte(info),
			Err:               nil,
			FromExplicit:      "",
			FromStackExchange: false,
			To:                user,
			IsForced:          false,
			IsLocal:           false,
			IsNative:          false,
			SetBinary:         false,
		})
	}
}