package web

import (
	"WsgSpider/repositories"
	"WsgSpider/service"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"github.com/iris-contrib/middleware/jwt"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"

	"WsgSpider/datadrive"
	//	"errors"
	"fmt"

	//	"gwzSpider/repositories"

	//	"errors"
	"net"
	"strconv"

	//	"strings"
	"time"

	valid "github.com/asaskevich/govalidator"
	"github.com/dchest/captcha"
	"github.com/gorilla/securecookie"

	"github.com/kataras/iris/v12/sessions"
)

var (
	SafeDomains = []string{"clffffff.webok.net"}
	SafeIps     = []string{"192.168.1.101", "127.0.0.1"}
	cookieName  = "mycustomsessionid"
	// AES only supports key sizes of 16, 24 or 32 bytes.
	// You either need to provide exactly that amount or you derive the key from what you type in.
	hashKey                = []byte("the-big-and-secret-fash-key-here")
	blockKey               = []byte("lot-secret-of-characters-big-too")
	CookieSc               = securecookie.New(hashKey, blockKey)
	PinKey          string = "wb79340c90857fd856794f0567171c3d"
	ManagerSessions        = sessions.New(sessions.Config{
		Cookie: cookieName,
		Encode: CookieSc.Encode,
		Decode: CookieSc.Decode,
	})
)

type ManagerUser struct {
	Username string `valid:"stringlength(2|24),required"`
	Password string `valid:"stringlength(6|16),required"`
	Key      string `valid:"int,required"`
	Code     string `valid:"stringlength(4|4),int,required"`
	Vid      string `valid:"required"`
}
func MiddlewareJwt()*jwt.Middleware{
	return jwt.New(jwt.Config{
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			return MyJwtSecret, nil
		},
		//ContextKey: t,
		// Extract by the "token" url.
		// There are plenty of options.
		// The default jwt's behavior to extract a token value is by
		// the `Authorization: Bearer $TOKEN` header.
		ErrorHandler:JwtOnError,
		//Extractor: jwt.FromParameter("token"),
		// When set, the middleware verifies that tokens are
		// signed with the specific signing algorithm
		// If the signing method is not constant the `jwt.Config.ValidationKeyGetter` callback
		// can be used to implement additional checks
		// Important to avoid security issues described here:
		// https://auth0.com/blog/2015/03/31/critical-vulnerabilities-in-json-web-token-libraries/
		SigningMethod: jwt.SigningMethodHS256,
	})
}
func JwtOnError(ctx iris.Context, err error) {
	if err == nil {
		return
	}
	ctx.StopExecution()
	ctx.StatusCode(iris.StatusUnauthorized)
	ctx.WriteString(err.Error()+"出错了")
}
func IsCaptcha(vid, code string) bool {
	return captcha.VerifyString(vid, code)
}
func ValidManagerUser(user ManagerUser) (bool, error) {
	return valid.ValidateStruct(user)
}
//IP验证
func DomainValid(ip string, domains []string, ips []string) (bool, error) {
	if service.Conf.IpValid{
		for _, val := range ips {
			//addr, err := net.ResolveIPAddr("ip", val)
			//fmt.Printf("Remote:%+v,Domain:%+v", ip, val)
			if ip == val {
				return true, nil
			}
		}
		for _, val := range domains {
			addr, _ := net.ResolveIPAddr("ip", val)
			//fmt.Printf("Remote:%+v,Domain:%+v,Ip:%+v", ip,val, addr)
			if ip == fmt.Sprintf("%s", addr) {
				return true, nil
			}
		}
		return false, nil
	}else{
		return true,nil
	}

}

//验证key函数
func IntToBytes(n int) []byte {
	data := int64(n)
	bytebuf := bytes.NewBuffer([]byte{})
	binary.Write(bytebuf, binary.BigEndian, data)
	return bytebuf.Bytes()
}

func BytesToInt(bys []byte) int {
	bytebuff := bytes.NewBuffer(bys)
	var data int64
	binary.Read(bytebuff, binary.BigEndian, &data)
	return int(data)
}
func SubStrToIntLeft(sval string, n int) (bool, int) {
	if len(sval) >= n {
		intval, _ := strconv.Atoi(sval[0:n])
		if intval >= 0 {
			if intval == 0 {
				intval = 1
			}
			return true, intval

		} else {
			return false, 0
		}
	} else {
		return false, 0
	}
}
func SubStrToIntRight(sval string, n int) (bool, int) {
	if len(sval) >= n {
		intval, _ := strconv.Atoi(sval[len(sval)-n : len(sval)])
		if intval >= 0 {
			if intval == 0 {
				intval = 1
			}
			return true, intval

		} else {
			return false, 0
		}
	} else {
		return false, 0
	}
}

//创建动态验证码,通过 pin 创建5个时间的key
func CreateKeys2Pin(pin string) []string {
	var times []int
	var keymd5s []string
	timeval := int(int(time.Now().Unix()) / 10)
	for i := 2; i >= -2; i-- {
		times = append(times, timeval+i)
	}
	//fmt.Println(times)
	//b := int(a / 10)
	keymd5 := datadrive.Md5V(pin)
	keymd5_16 := keymd5[8:24]
	i1, _ := strconv.ParseInt(keymd5_16[6:12], 16, 64)
	i2, _ := strconv.ParseInt(keymd5_16[0:6], 16, 64)
	i3, _ := strconv.ParseInt(keymd5_16[15:16], 16, 64)

	//循环创建5个验证 KEY
	for _, i := range times {
		val := strconv.Itoa(i*int(i3) + int(i1) + int(i2))
		val = datadrive.Md5V(val)[8:24]
		num, err := strconv.ParseInt(val[0:1]+val[3:4]+val[6:7]+val[9:10]+val[12:13]+val[15:16], 16, 64)
		if err != nil {
			fmt.Println(err)
		}
		numstr := strconv.Itoa(int(num))
		if len(numstr) < 6 {
			numstr = numstr + "952700"
		}
		keymd5s = append(keymd5s, numstr[0:6])
	}
	return keymd5s
}
func Verifikey(key string) bool {
	keys := CreateKeys2Pin(PinKey)
	for _, i := range keys {
		if i == key {
			return true
		}
	}
	return false
}

//验证key函数结束
//通过cookies验证是否登录
func IsAdminLoginGet(id string, name string) (datadrive.UserSession, error) {
	var us datadrive.UserSession
	//var userinfo datadrive.UserInfo2Surface
	if id != "" && valid.IsMongoID(id) {
		us, err := datadrive.SessGet(id) ////获取redis中sess
		if err == datadrive.RedisNil {   //获取数据为空
			return us, datadrive.AE.UserNil
		} else if err != nil {
			return us, err
		}
		if us.User == name {
			return us, nil //sess匹配返回
		} else {
			return us, datadrive.AE.UserInfoNotAlike
		}

	} else {
		return us, datadrive.AE.UserIdError
	}

}
func JwtDecode(claims jwt.MapClaims)(adminTokenInfo datadrive.AdminToken){
	json.Unmarshal([]byte(repositories.XB.Decode(claims["v"].(string))), &adminTokenInfo)
	return
}
//通过Cookies and Session 判断是否登录
func ValidIsLogin(c iris.Context)(bool,datadrive.UserSession,mvc.Result){
	var u datadrive.UserSession
	open, err := DomainValid(c.RemoteAddr(), SafeDomains, SafeIps)
	if err != nil || !open {
		//c.Ctx.NotFound()
		return false,u,mvc.Response{Code: 404}
	}
	id := c.GetCookie("g_i", iris.CookiePath(service.Conf.Manager.Path), iris.CookieDecode(CookieSc.Decode))
	name := c.GetCookie("g_n", iris.CookiePath(service.Conf.Manager.Path), iris.CookieDecode(CookieSc.Decode))
	ip:= c.GetCookie("g_v", iris.CookiePath(service.Conf.Manager.Path), iris.CookieDecode(CookieSc.Decode))
	token:=c.Values().Get("jwt").(*jwt.Token)
	adminTokenInfo:=JwtDecode(token.Claims.(jwt.MapClaims))
	if adminTokenInfo.Id != id||adminTokenInfo.User != name||adminTokenInfo.Ip!=ip{//token 信息与cookies信息不相同
		return false,u,mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 302}
	}
	u, err = IsAdminLoginGet(id, name)       //判断验证sess是否在有效期内
	if err == datadrive.AE.UserInfoNotAlike { //用户信息比对失败
		return false,u,mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 302}
	} else if err == datadrive.AE.UserNil { //没有有效的usersession
		return false,u,mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 302}
	} else if err == datadrive.AE.UserIdError { //用户ID格式错误 非mongodbID
		return false,u,mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 302}
	} else if err != nil { //未知错误
		return false,u,mvc.Response{Code: 503}
	}
	return true,u,mvc.Response{}
}
func ValidIsLoginNotJwt(c iris.Context)(bool,datadrive.UserSession,mvc.Result){
	var u datadrive.UserSession
	open, err := DomainValid(c.RemoteAddr(), SafeDomains, SafeIps)
	if err != nil || !open {
		//c.Ctx.NotFound()
		return false,u,mvc.Response{Code: 404}
	}
	id := c.GetCookie("g_i", iris.CookiePath(service.Conf.Manager.Path), iris.CookieDecode(CookieSc.Decode))
	name := c.GetCookie("g_n", iris.CookiePath(service.Conf.Manager.Path), iris.CookieDecode(CookieSc.Decode))
	u, err = IsAdminLoginGet(id, name)       //判断验证sess是否在有效期内
	if err == datadrive.AE.UserInfoNotAlike { //用户信息比对失败
		return false,u,mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 302}
	} else if err == datadrive.AE.UserNil { //没有有效的usersession
		return false,u,mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 302}
	} else if err == datadrive.AE.UserIdError { //用户ID格式错误 非mongodbID
		return false,u,mvc.Response{Path: service.Conf.Manager.Path + "/login", Code: 302}
	} else if err != nil { //未知错误
		return false,u,mvc.Response{Code: 503}
	}
	return true,u,mvc.Response{}
}