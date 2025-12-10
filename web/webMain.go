package web

import (
	"github.com/iris-contrib/middleware/cors"
	"github.com/kataras/iris/v12/middleware/logger"
	//	"fmt"
	//	"fmt"
	//"fmt"
	//	"gwzSpider/datadrive"
	//"gwzSpider/repositories"
	//	"gwzSpider/datadrive"
	"WsgSpider/service"
	"github.com/dchest/captcha"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	//	"math"
	//	"strconv"
	//	"strings"
	//	"time"
)



func WebRun(configDir string) {
	app := iris.New()
	//app.Logger().SetLevel("debug")
	app.Use(logger.New())
	////cors 跨域
	crs := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},   //允许通过的主机名称
	})
	app.Use(crs)
	///////
	//app.RegisterView(iris.HTML("./views", ".html").Reload(true).Delims("^[[", "]]$"))
	app.RegisterView(iris.HTML(configDir+"/views", ".html").Reload(true))
	//跨域
	fileserverfont := iris.FileServer(configDir+"/static", iris.DirOptions{ShowList: false, Gzip: true})
	font := iris.StripPrefix("/static", fileserverfont)
	app.Get("/static/{f:path}", font)


	if service.Conf.Web.Open{
		mvc.New(app.Party(service.Conf.Web.Path+"/output")).Handle(new(DataController))
		//mvc.New(app.Party(service.Conf.Web.Path+"/user")).Handle(new(UserController))
		//mvc.New(app.Party(service.Conf.Web.Path+"/post")).Handle(new(PostController))
		//frontwt := FrontMiddlewareJwt()
		Fjwt:=FrontMiddlewareJwt()
		mvc.Configure(app.Party(service.Conf.Web.Path+"/user"),func(m *mvc.Application) {
			m.Router.Use(Fjwt.Serve)
		}).Handle(new(UserController))

	}
	if service.Conf.Manager.Open{
		app.Get("/captcha/{f:path}", iris.FromStd(captcha.Server(126, 39)))
		neffosRoute := app.Get("/echo", NeffosHandler)
		if EnableJWT {
			neffosRoute.Use(JWT.Serve)
		}
		jwt := MiddlewareJwt()
		mvc.New(app.Party(service.Conf.Manager.Path)).Handle(new(RootController))
		mvc.Configure(app.Party(service.Conf.Manager.Path+"/manager"), func(m *mvc.Application) {
			m.Router.Use(jwt.Serve)
		}).Handle(new(ManagerController))
		mvc.Configure(app.Party(service.Conf.Manager.Path+"/editbook"), func(m *mvc.Application) {
			m.Router.Use(jwt.Serve)
		}).Handle(new(EditBookController))
		mvc.Configure(app.Party(service.Conf.Manager.Path+"/editrule"), func(m *mvc.Application) {
			m.Router.Use(jwt.Serve)
		}).Handle(new(EditRuleController))

	}
	if service.Conf.Web.Open{
		//app.Run(iris.Addr(service.Conf.Web.Addr + ":" + service.Conf.Web.Port))
		app.Run(iris.Addr(service.Conf.MainAddr + ":" + service.Conf.MainPort))
	} else if service.Conf.Manager.Open{
		app.Run(iris.Addr(service.Conf.Manager.Addr + ":" + service.Conf.Manager.Port))
	}
}
