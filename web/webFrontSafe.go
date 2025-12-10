package web

import (
	"WsgSpider/datadrive"
	"errors"
	valid "github.com/asaskevich/govalidator"
	"github.com/iris-contrib/middleware/jwt"
	"regexp"
)
var FrontJwtSecret = []byte("My Secretalegggg")
func FrontMiddlewareJwt()*jwt.Middleware{
	return jwt.New(jwt.Config{
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			return FrontJwtSecret, nil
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
func ValidUserInfo(name,pass,email string,sex int)(error,datadrive.UserInfo){
	//l.User = "admin"
	var newuser datadrive.UserInfo
	if(email!=""){
		if !valid.IsEmail(email){
			return errors.New("请正确填写email"),newuser
		}
		newuser.Email = email
	}
	if(sex!=-1){
		if !valid.InRange(sex,0,2){
			return errors.New("请正确填写email"),newuser
		}
		newuser.Sex = sex
	}
	if !valid.IsByteLength(name, 4, 24){
		return errors.New("名称长度不符"),newuser
	}else{
		restr:=`(?:')|(?:--)|(/\\*(?:.|[\\n\\r])*?\\*/)`
		re := regexp.MustCompile(restr)
		if(re.MatchString(name)){
			return errors.New("名称存在非法字符"),newuser
		}
	}
	newuser.User = name
	if !valid.IsByteLength(pass, 6, 16){
		return errors.New("密码长度不符"),newuser
	}
	newuser.Pass = datadrive.Md5V(pass)
	return nil,newuser
}