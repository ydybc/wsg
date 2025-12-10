package web

import (
	"WsgSpider/datadrive"
	"WsgSpider/service"
	"fmt"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/context"
	"github.com/kataras/iris/v12/websocket"
	"github.com/kataras/neffos"
	"github.com/kataras/neffos/gorilla"
	"log"
	"time"

	// Used when "EnableJWT" constant is true:
	"github.com/iris-contrib/middleware/jwt"
)
type WithTimeout struct {
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	Namespaces neffos.Namespaces
}
const EnableJWT = true
const Namespace = "realtimelog"
const Namespace1 = "ruletest"
var NeffosServer *neffos.Server
var NeffosHandler context.Handler
var MyJwtSecret = []byte("Liang pi jiu")
var JWT *jwt.Middleware
var IsWebsocketPutLog bool
//创建 websocker事件
var serverEvents = neffos.WithTimeout{
	ReadTimeout:  2 * time.Hour,
	WriteTimeout: 2 * time.Hour,
	Namespaces: neffos.Namespaces{
		Namespace: neffos.Events{
			//连入
			neffos.OnNamespaceConnected: func(nsConn *neffos.NSConn, msg neffos.Message) error {
				// with `neffos.GetContext` you can retrieve the Iris' `Context`.
				ctx := websocket.GetContext(nsConn.Conn)
				isokopen,err:=DomainValid(ctx.RemoteAddr(),SafeDomains,SafeIps)
				if err != nil || !isokopen {
					return datadrive.AE.IpInconformity
				}
				if nsConn.String() ==datadrive.SupremeLeader{
					IsWebsocketPutLog = true
					service.IsWebsocketPutLog = true
				}

				log.Printf("[%#+s] connected to Namespace [%s] with IP [%s]",
					nsConn, msg.Namespace,
					ctx.RemoteAddr())
				return nil
			},
			//断开
			neffos.OnNamespaceDisconnect: func(nsConn *neffos.NSConn, msg neffos.Message) error {
				if nsConn.String() ==datadrive.SupremeLeader{
					IsWebsocketPutLog = false
					service.IsWebsocketPutLog = false
				}
				log.Printf("[%s] disconnected from Namespace [%s]", nsConn, msg.Namespace)
				return nil
			},
			"chat": func(nsConn *neffos.NSConn, msg neffos.Message) error {
				log.Printf("[%s] sent: %s Namespace %s event %s", nsConn, string(msg.Body), msg.Namespace, msg.Event)
				// Write message back to the client message owner with:
				// nsConn.Emit("chat", msg)
				// Write message to all except this client with:
				nsConn.Conn.Server().Broadcast(nsConn, msg)
				return nil
			},
			"putlog": func(nsConn *neffos.NSConn, msg neffos.Message) error {
				// room.String() returns -> NSConn.String() returns -> Conn.String() returns -> Conn.ID()
				log.Printf("[%s] sent: %s Namespace %s event %s", nsConn, string(msg.Body), msg.Namespace, msg.Event)
				nsConn.Conn.Server().Broadcast(nsConn, msg)
				return nil
			},
		},
		Namespace1: neffos.Events{
			//连入
			neffos.OnNamespaceConnected: func(nsConn *neffos.NSConn, msg neffos.Message) error {
				// with `neffos.GetContext` you can retrieve the Iris' `Context`.
				ctx := websocket.GetContext(nsConn.Conn)
				isokopen,err:=DomainValid(ctx.RemoteAddr(),SafeDomains,SafeIps)
				if err != nil || !isokopen {
					return datadrive.AE.IpInconformity
				}
				if nsConn.String() ==datadrive.SupremeLeader{
					IsWebsocketPutLog = true
					service.IsWebsocketPutLog = true
				}

				log.Printf("[%#+s] connected to Namespace [%s] with IP [%s]",
					nsConn, msg.Namespace,
					ctx.RemoteAddr())
				return nil
			},
			//断开
			neffos.OnNamespaceDisconnect: func(nsConn *neffos.NSConn, msg neffos.Message) error {
				if nsConn.String() ==datadrive.SupremeLeader{
					IsWebsocketPutLog = false
					service.IsWebsocketPutLog = false
				}
				log.Printf("[%s] disconnected from Namespace [%s]", nsConn, msg.Namespace)
				return nil
			},
			"chat": func(nsConn *neffos.NSConn, msg neffos.Message) error {
				log.Printf("[%s] sent: %s Namespace %s event %s", nsConn, string(msg.Body), msg.Namespace, msg.Event)
				// Write message back to the client message owner with:
				// nsConn.Emit("chat", msg)
				// Write message to all except this client with:
				nsConn.Conn.Server().Broadcast(nsConn, msg)
				return nil
			},
			"putlog": func(nsConn *neffos.NSConn, msg neffos.Message) error {
				// room.String() returns -> NSConn.String() returns -> Conn.String() returns -> Conn.ID()
				log.Printf("[%s] sent: %s Namespace %s event %s", nsConn, string(msg.Body), msg.Namespace, msg.Event)
				nsConn.Conn.Server().Broadcast(nsConn, msg)
				return nil
			},
		},
	},

}

func init() {
//new server
	NeffosServer = neffos.New(
		gorilla.DefaultUpgrader, /* DefaultGobwasUpgrader can be used too. */
		serverEvents)
	NeffosServer.SyncBroadcaster = true
	//配置jwt验证
	JWT = jwt.New(jwt.Config{
		Extractor: jwt.FromParameter("token"),
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			return MyJwtSecret, nil
		},
		SigningMethod: jwt.SigningMethodHS256,
	})
	//获取 X-Username
	idGen := func(ctx iris.Context) string {
		if username := ctx.GetHeader("X-Username"); username != ""{
			return username
		}
		websocket.DefaultIDGenerator(ctx)
		return websocket.DefaultIDGenerator(ctx)
	}
	//连入处理
	NeffosServer.OnConnect=func(c *neffos.Conn) error {
		ctx := websocket.GetContext(c)
		if err := JWT.CheckJWT(ctx); err != nil {
			// will send the above error on the client
			// and will not allow it to connect
			// to the websocket server at all.
			return err
		}
		//分析 用户信息
		user :=  JwtDecode(JWT.Get(ctx).Claims.(jwt.MapClaims))
		//查询session
		userSession,err:=datadrive.SessGet(user.Id)
		if err!=nil{
			return err
		}else if user.User != userSession.User||user.User!=idGen(ctx){ //匹配用户信息
			return datadrive.AE.UserInfoNotAlike
		}

		log.Printf("[%#+v] is user ,[%s] is idgen",userSession,idGen(ctx))
		//return nil
		if c.WasReconnected() {//好像是断线重连.....
			log.Printf("[%s] connection is a result of a client-side re-connection, with tries: %d", c.ID(), c.ReconnectTries)
		}
		// if returns non-nil error then it refuses the client to connect to the server.
		return nil
	}
	service.NeffosServer = NeffosServer
	// serves the endpoint of ws://localhost:8080/echo
	// with optional custom ID generator.
	NeffosHandler = websocket.Handler(NeffosServer,idGen)
	//go testlooplog()
}
//分析处理用户信息
func handleUserInfo(claims jwt.MapClaims) datadrive.UserSession{
	var userInfo datadrive.UserSession
	for key, value := range claims {
		if key =="id"{
			userInfo.Id_=fmt.Sprintf("%s",value)
		}else if key =="user"{
			userInfo.User=fmt.Sprintf("%s",value)
		}
	}
	return userInfo
}
func PutRealTimeLog(info,user,event string){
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
func testlooplog(){
	i:=0
	for {
		i++
		time.Sleep(time.Second*1)
		service.PutRealTimeLog(fmt.Sprintf("已经进行了[%d] isput [%t] [%s]",i,IsWebsocketPutLog,Namespace1),"","",Namespace1)
		service.PutRealTimeLog(fmt.Sprintf("已经进行了[%d] isput [%t] [%s]",i,IsWebsocketPutLog,Namespace),"","",Namespace)

	}
}