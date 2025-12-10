package web

import (
	"WsgSpider/datadrive"
	"fmt"
	valid "github.com/asaskevich/govalidator"
	"github.com/iris-contrib/middleware/jwt"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
	"time"
)
type UserController struct {
	Ctx iris.Context
}

func (c *DataController)PostRegister()mvc.Result{
	//fmt.Println("nihao")
	var user datadrive.UserInfo
	err := c.Ctx.ReadJSON(&user)
	if err !=nil{
		return mvc.Response{Object:ReInfoAjax("未知错误",0,"")}
	}
	err,newuser:=ValidUserInfo(user.User,user.Pass,user.Email,user.Sex)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax(err.Error(),0,"")}
	}
	userinfo,err:=datadrive.FindUserName(newuser)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("注册失败1",0,"")}
	}
	if len(userinfo)>0{
		return mvc.Response{Object:ReInfoAjax("用户名已被注册",0,"")}
	}
	_,err=datadrive.CreateUser(newuser)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("注册失败2",0,"")}
	}
	return mvc.Response{Object:ReInfoAjax("注册成功",1,"")}

}
func (c *DataController)PostLogin()mvc.Result {
	var user datadrive.UserInfo
	err := c.Ctx.ReadJSON(&user)
	if err !=nil{
		return mvc.Response{Object:ReInfoAjax("未知错误",0,"")}
	}
	err, newuser := ValidUserInfo(user.User, user.Pass, "", -1)
	if err != nil {
		return mvc.Response{Object: ReInfoAjax(err.Error(), 0, "")}
	}
	userinfo, err := datadrive.FindFrontUserAndPass(newuser)
	if err != nil {
		return mvc.Response{Object: ReInfoAjax("用户名或密码错误", 0, "" )}
	}
	if !valid.IsMongoID(userinfo.Id.Hex()){
		return mvc.Response{Object: ReInfoAjax("查找用户失败", 0, "" )}
	}
	token := jwt.NewTokenWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": userinfo.User,
		"userid":   userinfo.Id.Hex(),
		"iat":		time.Now().Unix(),
		//"exp":      time.Now().Add(time.Second * 24*180).Unix(), // 添加过期时间
		"exp":      time.Now().Add(time.Second * 24).Unix(), // 添加过期时间
	})
	// Sign and get the complete encoded token as a string using the secret
	tokenString, _ := token.SignedString(FrontJwtSecret)
	var data map[string]interface{}
	data = make(map[string]interface{})
	data["id"] =  userinfo.Id.Hex()
	data["name"] = userinfo.User
	data["token"] = tokenString
	data["email"] = userinfo.Email
	data["class"] = userinfo.Class
	data["nikeName"] = userinfo.NikeName
	data["exp"] = userinfo.Exp
	data["level"] = userinfo.Level
	data["signContinu"] = userinfo.Sign.Continu
	data["signTotal"] = userinfo.Sign.Total
	if(userinfo.Sex==0){
		data["sex"] = "女"
	}else if userinfo.Sex==1{
		data["sex"] ="男"
	}else {
		data["sex"] ="X"
	}
	data["other"] = userinfo.Other
	data["coin"] = userinfo.Coin
	data["integral"] = userinfo.Integral
	data["countBookSize"] = userinfo.CountBookSize
	data["countReadBook"] = userinfo.CountReadBook
	data["numA"] = userinfo.NumA
	data["numB"] = userinfo.NumB
	data["strA"] = userinfo.StrA
	data["strB"] = userinfo.StrB
	return mvc.Response{Object: ReRuleAjax("登录成功", 1, "",data )}
}
func (c *UserController)PostRepass()mvc.Result{
	var user datadrive.UserRepass
	userinfo := ValidFrontToLogin(c.Ctx)
	err := c.Ctx.ReadJSON(&user)
	if err !=nil{
		return mvc.Response{Object:ReInfoAjax("未知错误",0,"")}
	}
	user.Id = userinfo.Userid
	res,err:=datadrive.FindUserPass(user)
	if err!=nil{
		return  mvc.Response{Object:ReInfoAjax("未知错误",0,"")}
	}
	if len(res)==1{
		err:=datadrive.UpdateUserPass(user)
		if err!=nil{
			return  mvc.Response{Object:ReInfoAjax("未知错误",0,"")}
		}
	}else if len(res)>1{
		return  mvc.Response{Object:ReInfoAjax("账号异常",0,"")}
	}else{
		return  mvc.Response{Object:ReInfoAjax("旧密码错误",0,"")}
	}
	return  mvc.Response{Object:ReInfoAjax("修改成功",1,"")}
}
func (c *UserController)PostSign()mvc.Result{
	var(
		lianxu bool
		info string
		status int
		data map[string]interface{}
		)
	data = make(map[string]interface{})
	userinfo := ValidFrontToLogin(c.Ctx)
	res,err:=datadrive.FindUserSgin(userinfo.Userid)
	if err!=nil{
		fmt.Println(err)
		return mvc.Response{Object:ReInfoAjax("未知错误",0,"")}
	}
	timeStr := time.Now().Format("2006-01-02")
	t, _ := time.ParseInLocation("2006-01-02", timeStr, time.Local)
	nowtime:=t.Unix()
	if int64(res.Sign.UpdateTime+86400)>=nowtime{
		return mvc.Response{Object: ReInfoAjax("已签到", 0, "")}
	}else if int64(res.Sign.UpdateTime+(86400*2))>=nowtime{
		lianxu = true
		info = "连续签到成功"
		status = 2
		data["signContinu"] = res.Sign.Continu+1
		data["signTotal"] = res.Sign.Total+1
	}else {
		lianxu = false
		info = "签到成功"
		status = 1
		data["signContinu"] = 1
		data["signTotal"] = res.Sign.Total+1
	}
	err=datadrive.UpdateUserSign(userinfo.Userid,lianxu,nowtime)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("未知错误",0,"")}
	}
	return mvc.Response{Object: ReRuleAjax(info, status, "",data)}
}
func ValidFrontToLogin(c iris.Context)(datadrive.FrontJwt){
	var FrontJwt datadrive.FrontJwt
	token:=c.Values().Get("jwt").(*jwt.Token)
	tokenMap:=token.Claims.(jwt.MapClaims)
	FrontJwt.Username = tokenMap["username"].(string)
	FrontJwt.Userid = tokenMap["userid"].(string)
	FrontJwt.Iat = int64(tokenMap["iat"].(float64))
	FrontJwt.Exp = int64(tokenMap["exp"].(float64))
	return FrontJwt
	//fmt.Printf("%v %T %v\n",time.Now().Unix(),time.Now().Unix(),int64(tokenMap["exp"].(float64)))
	//fmt.Println(timeStr)
	//使用Parse 默认获取为UTC时区 需要获取本地时区 所以使用ParseInLocation
	//86400
	//fmt.Printf("%v %v %v\n",tokenMap["id"].(string),tokenMap["name"].(string),tokenMap["exp"].(string))
}