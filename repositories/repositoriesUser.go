package repositories

import (
	"WsgSpider/datadrive"

	//	"gopkg.in/mgo.v2/bson"
)
var XB Xor2Base64
func init(){
	XB = Xor2Base64{Key: "MyGwzSpiderSystem"}
}
func AutoLogin(id, name string) (datadrive.UserInfo2Surface, error) {
	user := datadrive.UserSession{Id_: id, User: name}
	u, err := datadrive.FindIdAndUser(user)
	if err != nil {
		return u, err
	}
	if u.Id_.Hex() == id && u.User == name && u.User != "" && u.Id_.Hex() != "" {
		return u, err
	} else {
		return u, datadrive.AE.UserInfoNotAlike
	}
}
