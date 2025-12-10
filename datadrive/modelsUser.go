package datadrive

import (
	//valid "github.com/asaskevich/govalidator"
	"gopkg.in/mgo.v2/bson"
	"time"
)
type FrontJwt struct {
	Username string
	Userid string
	Iat int64
	Exp int64
}
type UserInfoUser struct {
	User string `valid:"stringlength(4|14),required"`
}
type UserInfoPass struct {
	UserInfoUser
	Pass string `valid:"stringlength(6|16),required"`
}
type UserInfo2Surface struct {
	Id_   bson.ObjectId `bson:"_id"`
	User  string
	Level int
	State int
}
type UserSession struct {
	Id_  string `valid:"stringlength(4|14),required"`
	User string `valid:"stringlength(6|16),required"`
	Ip   string	`valid:"ip"`
	LoginTime time.Time
}
type UserRepass struct {
	Id string
	OldPass string
	Pass string
}
type UserInfo struct {
	Id			bson.ObjectId `bson:"_id"`
	Uuid		string
	User    	string `json:"name"`
	Pass	    string `json:"pass"`
	NikeName string
	Sex			 int `json:"sex"`
	Email	    string `json:"email"`
	Phone	    string
	Auth	    string
	Sign		UserInfo2SignIn
	Class		string
	LastLoginTime time.Time
	CreateTime time.Time
	Exp			int
	Level		int
	Other	    string
	Shelf		map[string]UserInfo2Shelf
	Coin	    int
	Integral	    int
	CountBookSize	    int
	CountReadBook	    int
	NumA	int
	NumB	int
	StrA	string
	StrB	string
}
type UserInfo2SignIn struct {
	Continu int
	Total int
	UpdateTime int
}
type UserInfo2Shelf struct {
	BookName string
}
func FindUserAndPass(u UserInfoPass) (UserInfo2Surface, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Printf("%s,%s", u.User, u.Pass)
	var userInfo UserInfo2Surface
	err := c.Find(bson.M{"user": u.User, "pass": u.Pass}).Select(bson.M{"pass": 0}).One(&userInfo)
	return userInfo, err
}
func FindIdAndUser(u UserSession) (UserInfo2Surface, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Printf("%s,%s", u.User, u.Pass)
	var userInfo UserInfo2Surface
	err := c.Find(bson.M{"user": u.User, "id_": bson.ObjectIdHex(u.Id_)}).Select(bson.M{"pass": 0}).One(&userInfo)
	return userInfo, err
}

func CreateUser2Admin()(string,error){
	var user UserInfo
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Println(res)
	user.CreateTime = time.Now()
	user.LastLoginTime = time.Now()
	user.Id = bson.NewObjectId()
	user.User = "admin"
	user.Pass = Md5V("pass")
	user.Level = 9999
	user.Class = "super"
	err := c.Insert(user)
	return user.Id.Hex(),err
}
func CreateUser(user UserInfo)(string,error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Println(res)
	user.CreateTime = time.Now()
	user.LastLoginTime = time.Now()
	user.Id = bson.NewObjectId()
	//user.User = "admin"
	//user.Pass = Md5V("pass")
	user.Level = 1
	user.Class = "user"
	err := c.Insert(user)
	return user.Id.Hex(),err
}
func FindFrontUserAndPass(u UserInfo) (UserInfo, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Printf("%s,%s", u.User, u.Pass)
	var userInfo UserInfo
	err := c.Find(bson.M{"user": u.User, "pass": u.Pass}).Select(bson.M{"pass": 0}).One(&userInfo)
	return userInfo, err
}
func FindUserName(u UserInfo) ([]UserInfo, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Printf("%s,%s", u.User, u.Pass)
	var userInfo []UserInfo
	err := c.Find(bson.M{"user": u.User}).Select(bson.M{"pass": 0}).All(&userInfo)
	return userInfo, err
}
func FindUserSgin(id string) (UserInfo, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Printf("%s,%s", u.User, u.Pass)
	var userInfo UserInfo

	err := c.FindId(bson.ObjectIdHex(id)).Select(bson.M{"sign":1}).One(&userInfo)
	return userInfo, err
}
func UpdateUserSign(id string,lianxu bool,time int64)(error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	m:=bson.M{}
	if lianxu{
		m=bson.M{
			"$inc": bson.M{ "sign.total": 1,"sign.continu": 1},
			"$set":bson.M{"sign.updatetime":time},
		}
	}else{
		m=bson.M{
			"$inc": bson.M{ "sign.total": 1,},
			"$set":bson.M{"sign.updatetime":time,"sign.continu": 1},
		}
	}
	err:=c.UpdateId(bson.ObjectIdHex(id),m)
	return err
}
func UpdateUserPass(u UserRepass)(error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	m:=bson.M{
		"$set":bson.M{"pass":Md5V(u.Pass)},
	}
	err:=c.UpdateId(bson.ObjectIdHex(u.Id),m)
	return err
}
func FindUserPass(u UserRepass) ([]UserInfo, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("userinfo")
	//fmt.Printf("%s,%s", u.User, u.Pass)
	var userInfo []UserInfo
	err := c.Find(bson.M{"_id":bson.ObjectIdHex(u.Id),"pass": Md5V(u.OldPass)}).Select(bson.M{"pass": 0}).All(&userInfo)
	return userInfo, err
}