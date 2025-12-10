package web

import (
	//	"fmt"
	//"fmt"
	//	"gwzSpider/datadrive"
	//"gwzSpider/repositories"
	"WsgSpider/datadrive"
	//	"gwzSpider/service"
	"WsgSpider/service"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	//	"math"
	//	"strconv"
	//	"strings"
	//	"time"
)

type ManagerController struct {
	Ctx iris.Context
}
func (c *ManagerController)PostSpiderstatus()mvc.Result{//获取rule列表
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var spider datadrive.SpiderStatusWeb
	spider.Status.Switch = service.Spider.Switch
	spider.Status.Verification = service.Spider.Verification
	if service.Spider.Switch&& service.Spider.Verification{
		spider.Info = "已启动"
	}else if !service.Spider.Switch&& service.Spider.Verification{
		spider.Info = "正在关闭中..."
	}else if service.Spider.Switch&& !service.Spider.Verification{
		spider.Info = "正在启动中..."
	}else{
		spider.Info = "已关闭"
	}
	return mvc.Response{Object:ReRuleAjax(spider.Info,1,"",spider)}
}
func (c *ManagerController)PostSpiderswitch()mvc.Result{//获取rule列表
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var info string
	if service.Spider.Switch ==service.Spider.Verification{
		if service.Spider.Switch{
			service.Spider.Switch = false
			info = "正在关闭中..."
		}else{
			service.Spider.Switch = true
			go service.SpiderRun(true)
			info = "正在启动中..."
		}
	}else{
		info = "请稍后重试锁定中..."
	}
	return mvc.Response{Object:ReRuleAjax(info,1,"",service.Spider)}
}