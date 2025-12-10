package web

import (
	"WsgSpider/datadrive"
	"WsgSpider/repositories"
	"WsgSpider/service"
	"encoding/json"
	"fmt"
	"github.com/dchest/captcha"
	"github.com/iris-contrib/middleware/jwt"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	"time"
)

type RootController struct {
	Ctx iris.Context
}
var managetPath,editbookPath,editrulePath string
func init(){
	managetPath = "/manager"
	editrulePath = "/editrule"
	editbookPath = "/editbook"
}
func (c *RootController) GetLogin() mvc.Result {
	//IP安全验证
	open, err := DomainValid(c.Ctx.RemoteAddr(), SafeDomains, SafeIps)
	if err != nil || !open {
		//c.Ctx.NotFound()
		return mvc.Response{Code: 404}
	}
	captchaId := struct {
		CaptchaId string
	}{
		captcha.NewLen(4),
	}
	c.Ctx.ViewData("CaptchaId", captchaId)
	return mvc.View{Name: "login.html"}
}
func (c *RootController) PostLogin() mvc.Result {
	//IP安全验证
	open, err := DomainValid(c.Ctx.RemoteAddr(), SafeDomains, SafeIps)
	if err != nil || !open {
		//c.Ctx.NotFound()
		return mvc.Response{Code: 404}
	}
	//////////
	var l datadrive.UserInfoPass
	l.User = "admin"
	l.Pass = datadrive.Md5V(c.Ctx.PostValue("pass"))
	key := c.Ctx.PostValue("key")
	vid := c.Ctx.PostValue("vid")
	code := c.Ctx.PostValue("code")
	if !Verifikey(key) {
		return mvc.Response{Object: ReInfoAjax("验证key错误", 0, "")}
	}
	if !captcha.VerifyString(vid, code) {
		return mvc.Response{Object: ReInfoAjax("验证码错误", 0, "")}
	}
	//fmt.Println(l.User, l.Pass)
	userInfo, err := datadrive.FindUserAndPass(l)
	if err != nil {
		return mvc.Response{Object: ReInfoAjax(fmt.Sprintf("%s", err), 0, "")}
	}
	//fmt.Println(key, l.Pass, vid, code, userInfo)
	//写入登录cookies
	date := time.Hour * 12
	c.Ctx.SetCookieKV("g_n", userInfo.User, iris.CookiePath(service.Conf.Manager.Path), iris.CookieEncode(CookieSc.Encode), iris.CookieExpires(date),iris.CookieHTTPOnly(true))
	c.Ctx.SetCookieKV("g_i", userInfo.Id_.Hex(), iris.CookiePath(service.Conf.Manager.Path), iris.CookieEncode(CookieSc.Encode), iris.CookieExpires(date),iris.CookieHTTPOnly(true))
	c.Ctx.SetCookieKV("g_v", c.Ctx.RemoteAddr(), iris.CookiePath(service.Conf.Manager.Path), iris.CookieEncode(CookieSc.Encode), iris.CookieExpires(date),iris.CookieHTTPOnly(true))
	//写入登录session
	datadrive.SessSet(datadrive.UserSession{User: userInfo.User, Id_: userInfo.Id_.Hex(),Ip:c.Ctx.RemoteAddr(),LoginTime:time.Now()}, time.Hour*12)
	adminToken:= datadrive.AdminToken{
		Id:userInfo.Id_.Hex(),
		User:userInfo.User,
		LastLoginTime:time.Now(),
		Ip:c.Ctx.RemoteAddr(),
	}
	adminTokenbyte, _ := json.Marshal(adminToken)
	adminTokenEn:=repositories.XB.Encode(string(adminTokenbyte))
	token := jwt.NewTokenWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"v": adminTokenEn,
		"exp":time.Now().Add(12*time.Hour).Unix(),
	})
	TokenString,_:=token.SignedString(MyJwtSecret)
	var data map[string]string
	data = make(map[string]string)
	data["token"] = TokenString
	data["url"] = service.Conf.Manager.Path+"/manager"
	return mvc.Response{Object: ReRuleAjax("登录成功", 2, "",data)}
}
func (c *RootController) GetUnlogin() mvc.Result {
	id := c.Ctx.GetCookie("g_i", iris.CookiePath(service.Conf.Manager.Path), iris.CookieDecode(CookieSc.Decode))
	if id != "" {
		datadrive.SessDel(id)
	}
	c.Ctx.RemoveCookie("g_n", iris.CookiePath(service.Conf.Manager.Path))
	c.Ctx.RemoveCookie("g_i", iris.CookiePath(service.Conf.Manager.Path))
	c.Ctx.RemoveCookie("g_v", iris.CookiePath(service.Conf.Manager.Path))
	return mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 301}
}
func (c *RootController) PostUnlogin() mvc.Result {
	id := c.Ctx.GetCookie("g_i", iris.CookiePath(service.Conf.Manager.Path), iris.CookieDecode(CookieSc.Decode))
	if id != "" {
		datadrive.SessDel(id)
	}
	c.Ctx.RemoveCookie("g_n", iris.CookiePath(service.Conf.Manager.Path))
	c.Ctx.RemoveCookie("g_i", iris.CookiePath(service.Conf.Manager.Path))
	c.Ctx.RemoveCookie("g_v", iris.CookiePath(service.Conf.Manager.Path))
	return mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 301}
}
func (c *RootController) GetManager() mvc.Result {//管理页面主页
	ok,u,mvcResult:=ValidIsLoginNotJwt(c.Ctx)
	if !ok{
		return mvcResult
	}
	c.Ctx.ViewData("CaptchaId", u)
	c.Ctx.ViewData("MainPath", service.Conf.Manager.Path)
	c.Ctx.ViewData("managetPath", service.Conf.Manager.Path+managetPath)
	c.Ctx.ViewData("editrulePath", service.Conf.Manager.Path+editrulePath)
	c.Ctx.ViewData("editbookPath", service.Conf.Manager.Path+editbookPath)

	return mvc.View{Name: "manager.html"}
	//return mvc.Response{Err: err}
}
func (c *RootController)GetEditbook()mvc.Result{//索引管理页面
	ok,_,mvcResult:=ValidIsLoginNotJwt(c.Ctx)
	if !ok{
		return mvcResult
	}
	c.Ctx.ViewData("managetPath", service.Conf.Manager.Path+managetPath)
	c.Ctx.ViewData("editrulePath", service.Conf.Manager.Path+editrulePath)
	c.Ctx.ViewData("editbookPath", service.Conf.Manager.Path+editbookPath)
	return mvc.View{Name:"editbook.html"}
}
func (c *RootController) GetRealtimelog()mvc.Result{//实时采集器日志输出 websocket
	ok,_,mvcResult:=ValidIsLoginNotJwt(c.Ctx)
	if !ok{
		return mvcResult
	}
	c.Ctx.ViewData("SupremeLeader",datadrive.SupremeLeader)
	c.Ctx.ViewData("Namespace","realtimelog")
	c.Ctx.ViewData("Title","实时日志")
	c.Ctx.ViewData("MainPath", service.Conf.Manager.Path)
	c.Ctx.ViewData("MyPath", service.Conf.Manager.Path+managetPath)
	return mvc.View{Name:"websocket.html"}
}
func (c *RootController) GetRuletest()mvc.Result{//实时采集器日志输出 websocket
	ok,_,mvcResult:=ValidIsLoginNotJwt(c.Ctx)
	if !ok{
		return mvcResult
	}
	c.Ctx.ViewData("SupremeLeader",datadrive.SupremeLeader)
	c.Ctx.ViewData("Namespace","ruletest")
	c.Ctx.ViewData("Title","规则测试")
	c.Ctx.ViewData("MainPath", service.Conf.Manager.Path)
	c.Ctx.ViewData("MyPath", service.Conf.Manager.Path+managetPath)
	return mvc.View{Name:"websocket.html"}
}
func (c *RootController)GetEditrule()mvc.Result{//规则编辑页面
	ok,_,mvcResult:=ValidIsLoginNotJwt(c.Ctx)
	if !ok{
		return mvcResult
	}
	c.Ctx.ViewData("managetPath", service.Conf.Manager.Path+managetPath)
	c.Ctx.ViewData("editrulePath", service.Conf.Manager.Path+editrulePath)
	c.Ctx.ViewData("editbookPath", service.Conf.Manager.Path+editbookPath)
	return mvc.View{Name:"editrule.html"}
}
func (c *RootController) GetAbout() mvc.Result {//关于我

	return mvc.View{Name: "about.html"}

}