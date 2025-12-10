package datadrive

import (
	"errors"
	"fmt"
	"time"

	"gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

var (
	MgoSession  *mgo.Session
	Database    *mgo.Database
	Mgo404      error
	MongoDbName string

)
type Book struct {
	Id        bson.ObjectId `bson:"_id"`
	Name       string
	Author     string
	Info BookInfo
	List map[string]ChapterList
}

type BookInfo struct {
	Id        bson.ObjectId `bson:"_id"`
	Name       string
	Author     string
	Intro      string
	Class      string
	UsedName   []string
	UsedAuthor []string
	UpdateTime time.Time
	CreateTime time.Time
	Cover      string
}
type ChapterList struct {
	Id	 bson.ObjectId `bson:"_id"`
	Name       string
	Author     string
	Class      string
	Intro      string
	Cover      string
	WebSite    string
	UsedName   []string
	UsedAuthor []string
	BookId         string
	RemoteId string
	BookInfoUrl        string
	ChapterListUrl        string
	UpdateTime     time.Time
	CreateTime     time.Time
	ListData []Chapter
	LastChapterData []Chapter
	LastChapterName string
	LastChapterId string
	FindChapterName string
	FindChapterId string
}
type Chapter struct{
	Serial int
	Name string
	Id string
	Spare1 string
	Spare2 string
}
type BookInfoAndChapterList struct{
	Info BookInfo
	List ChapterList
}

func init() {
	Mgo404 = mgo.ErrNotFound
}
func MgoDb_link(link, user, pass, database string, poollimit int) {
	var err error
	dialInfo := &mgo.DialInfo{
		Addrs:     []string{link},
		Direct:    false,
		Timeout:   time.Second * 1,
		Database:  database,
		Username:  user,
		Password:  pass,
		PoolLimit: poollimit, // Session.SetPoolLimit
	}

	MgoSession, err = mgo.DialWithInfo(dialInfo)
	if err != nil {
		panic(err)
	}
	//defer session.Close()
	// Optional. Switch the session to a monotonic behavior.
	MgoSession.SetMode(mgo.Monotonic, true)
	//database = session.DB("test")
	//c := session.DB("test").C("palydata")
	//return MgoSession, err
}
/*
func FindMgoId(id, dbName, tableName string) (resDb BookCollect, err error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(dbName).C(tableName)
	//var resDb BookCollect
	//m := bson.M{"id_": id}
	objectId := bson.ObjectIdHex(id)
	err = c.FindId(objectId).One(&resDb)
	//err := c.Find(bson.M{"palydata": bson.M{ruleName: bson.M{"id": id}}}).One(&resDb)
	//err := c.Find(m).One(&resDb)
	return
}
*/
func DelChapterListToId(id string)error{
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	err:= c.RemoveId(bson.ObjectIdHex(id))
	return err
}
func DelBookInfoToId(id string)error{
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	err:= c.RemoveId(bson.ObjectIdHex(id))
	return err
}
func UpdateChapterListToIdListIdRuleId(id,mainId string, chapterlist ChapterList, ruleId string,editUsedInfo bool) (error) {
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	//err = collection.Update(bson.M{"name": "ccc"}, bson.M{"$set": bson.M{"name": "ddd"}})
	i:=bson.M{
		"name":chapterlist.Name,
		"author":chapterlist.Author,
		"intro" : chapterlist.Intro,
		"class" : chapterlist.Class,
		"cover"  : chapterlist.Cover,
		"bookinfourl":chapterlist.BookInfoUrl,
		"chapterlisturl":chapterlist.ChapterListUrl,
		"updatetime": time.Now(),
		"listdata": chapterlist.ListData,
	}
	if editUsedInfo{
		i["usedname"] = chapterlist.UsedName
		i["usedauthor"] = chapterlist.UsedAuthor
	}
	m:=bson.M{"$set":i}
	err := c.Update(bson.M{"_id": bson.ObjectIdHex(id),"website":ruleId,"bookid":mainId}, m)
	return err
}
func UpdateBookInfoCoverToId(id,cover string)(error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	i:=bson.M{
		"updatetime": time.Now(),
		"cover":cover,
	}
	m:=bson.M{
		"$set":i,
	}
	return c.Update(bson.M{"_id":bson.ObjectIdHex(id)},m)
}
func UpdateBookInfoToId(id string,bookinfo BookInfo,editUsedInfo bool)(error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	i:=bson.M{
		"name" : bookinfo.Name,
		"author" : bookinfo.Author,
		"intro" : bookinfo.Intro,
		"class" : bookinfo.Class,
		"updatetime": time.Now(),
		"cover"  : bookinfo.Cover,

	}
	if editUsedInfo{
		i["usedname"]=bookinfo.UsedName
		i["usedauthor"]=bookinfo.UsedAuthor
	}
	m:=bson.M{
		"$set":i,
	}
	return c.Update(bson.M{"_id":bson.ObjectIdHex(id)},m)
}
func UpdateChapterListToId(id string,chapterlist ChapterList)(error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	m:=bson.M{
		"$set":bson.M{
			"name" : chapterlist.Name,
			"author" : chapterlist.Author,
			"intro" : chapterlist.Intro,
			"class" : chapterlist.Class,
			"remoteid" : chapterlist.RemoteId,
			"bookid" : chapterlist.BookId,
			"website" : chapterlist.WebSite,
			"cover"  : chapterlist.Cover,
			"usedname" : chapterlist.UsedName,
			"usedauthor" :chapterlist.UsedAuthor,
			"updatetime": time.Now(),
			"listdata" :chapterlist.ListData,
			"lastchapterdata" :chapterlist.LastChapterData,
			"bookinfourl" : chapterlist.BookInfoUrl,
			"chapterlisturl" : chapterlist.ChapterListUrl,
		},
	}
	return c.Update(bson.M{"_id":bson.ObjectIdHex(id)},m)
}
func CUBookInfoAndChapterListByInfoDataListData(info BookInfo,list ChapterList,editUsedInfo bool)(mainId string,err error){
	mainId,err=CUBookInfo("",info,editUsedInfo)
	if err!=nil{
		return mainId,err
	}
	mainId,err=CUChapterList("",mainId,list,editUsedInfo)
	if err!=nil{
		return mainId,err
	}
	return mainId,err
}
func CUBookInfo(id string,info BookInfo,editUsedInfo bool)(string,error){
	res,err:=FindBookInfoToNameAndActor(info.Name,info.Author)
	if err!=nil{
		return id,err
	}
	if len(res)<1{
		id,err=CreateBookInfo(info)
		if err!=nil{
			return id,err
		}
	}else if len(res)>1{
		return id,errors.New("Name,Author查询chapterlist结果过多,无法修改")
	}else{
		err=UpdateBookInfoToId(res[0].Id.Hex(),info,editUsedInfo)
		if err!=nil{
			return id,err
		}
	}
	return id,err
}
func CUChapterList(id,mainId string,list ChapterList,editUsedInfo bool)(string,error){
	res,err:=FindChapterListToRemoteId(list.RemoteId,list.WebSite) //有一些问题,不一定能保证只有一本书出现 ->OK 已经通过返回slice 解决
	if err!=nil{
		return mainId,err
	}
	if len(res)<1{ //如果结果为空就创建
		//fmt.Println("d3",err,Mgo404)
		_,err:=CreateChapterList(id,list)
		if err!=nil{
			return mainId,err
		}
		return mainId,nil
	}else if len(res)>1{//结果过多返回错误
		return mainId,errors.New("RemoteId,RuleName查询chapterlist结果过多,无法修改")
	}else{
		//只有一个结果就更新数据
		err=UpdateChapterListToIdListIdRuleId(res[0].Id.Hex(),mainId,list,list.WebSite,editUsedInfo)
		//fmt.Println("d")
		if err!=nil{
			return mainId,err
		}
	}
	return mainId,err
}
func UpdateBookInfoAndChapterListByInfoIdListId(id ,sonId string,info BookInfo,list ChapterList,editUsedInfo bool)(string,string,error){//CU 如果没有则创建 但更新时并不更新Used
	err:=UpdateBookInfoToId(id,info,editUsedInfo)
	if err!=nil{
		return id,sonId,err
	}
	err=UpdateChapterListToIdListIdRuleId(sonId,id,list,list.WebSite,editUsedInfo)
	if err!=nil{
		return id,sonId,err
	}
	return id,sonId,err
}

func CreateBookInfo(bookinfo BookInfo)(string,error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	//fmt.Println(res)
	bookinfo.CreateTime = time.Now()
	bookinfo.UpdateTime = time.Now()
	bookinfo.Id = bson.NewObjectId()
	err := c.Insert(bookinfo)
	return bookinfo.Id.Hex(),err
}

func CreateChapterList(bookidMgo string,chapterlist ChapterList)(string,error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	chapterlist.CreateTime = time.Now()
	chapterlist.UpdateTime=time.Now()
	chapterlist.BookId = bookidMgo
	chapterlist.Id = bson.NewObjectId()
	err := c.Insert(chapterlist)
	return chapterlist.Id.Hex(),err
}
func CreateBookInfoAndChapterList(bookinfo BookInfo, chapterlist ChapterList )(string, error) {
	bookidMgo,err:=CreateBookInfo(bookinfo)
	if err!=nil{
		return bookidMgo,err
	}
	_,err=CreateChapterList(bookidMgo,chapterlist)
	return bookidMgo,err
}
func FindChapterListToRemoteId(id, ruleName string) ([]ChapterList, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	var resDb []ChapterList
	//catalog := fmt.Sprintf("%s.%s.%s", MongoDbName, ruleName, "aimsid")
	m := bson.M{"remoteid": id,"website":ruleName}
	//err := c.Find(bson.M{"palydata": bson.M{ruleName: bson.M{"id": id}}}).One(&resDb)
	err := c.Find(m).All(&resDb)
	return resDb, err
}
func FindChapterListToRemoteId2RuleName2BookId(remoteid, ruleName,bookid string) ([]ChapterList, error) {
	//idint, _ := strconv.Atoi(id)
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	var resDb []ChapterList
	//catalog := fmt.Sprintf("%s.%s.%s", MongoDbName, ruleName, "aimsid")
	m := bson.M{"remoteid": remoteid,"website":ruleName,"bookid":bookid}
	//err := c.Find(bson.M{"palydata": bson.M{ruleName: bson.M{"id": id}}}).One(&resDb)
	err := c.Find(m).All(&resDb)
	return resDb, err
}
func FindBookInfoToNameAndActor(name, author string) (resDbSet []BookInfo, err error) {
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	//var resDbSet []PalyDataDb
	err = c.Find(bson.M{"name": name, "author": author}).All(&resDbSet)
	return resDbSet, err
}
func FindBookInfoToUserNameAndUserAuthor(uname,uauthor string)(resDbSet []BookInfo,err error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	var m []bson.M
	m = append(m,bson.M{"usedname":bson.M{"$in":[]string{uname}}})
	m = append(m,bson.M{"usedauthor":bson.M{"$in":[]string{uauthor}}})
	err = c.Find(bson.M{"$and": m}).All(&resDbSet)
	return resDbSet, err
}

func FindBookInfoTo5C(name,author,id,uname,uauthor string)([]BookInfo,error){
	var resDbSet []BookInfo
	var m []bson.M
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	if name!=""|| author!=""|| id!=""||uname!=""||uauthor!=""{
		if name!=""{
			m = append(m,bson.M{"name":name})
		}
		if author!=""{
			m = append(m,bson.M{"author":author})
		}
		if id!=""{
			m=append(m,bson.M{"_id":bson.ObjectIdHex(id)})
		}
		if uname!=""{
			m = append(m,bson.M{"usedname":bson.M{"$in":[]string{uname}}})
			//m = append(m,bson.M{"username":uname})
		}
		if uauthor!=""{
			m = append(m,bson.M{"usedauthor":bson.M{"$in":[]string{uauthor}}})
			//m = append(m,bson.M{"usedauthor":uauthor})
		}
	}else{
		return resDbSet,errors.New("查询字段为空")
	}
	err := c.Find(bson.M{"$and": m}).All(&resDbSet)
	return resDbSet, err
}
func FindChapterListTo5C(name,author,id,bookid,remoteid,rulename string)([]ChapterList,error){
	var resDbSet []ChapterList
	var m []bson.M
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	if name!=""|| author!=""|| bookid!=""||rulename!=""||remoteid!=""||id!=""{
		if name!=""{
			m = append(m,bson.M{"name":name})
		}
		if author!=""{
			m = append(m,bson.M{"author":author})
		}
		if id!=""{
			m=append(m,bson.M{"_id":bson.ObjectIdHex(id)})
		}
		if bookid!=""{
			//m = append(m,bson.M{"usedname":bson.M{"$in":uname}})
			m = append(m,bson.M{"bookid":bookid})
		}
		if remoteid!=""{
			m = append(m,bson.M{"remoteid":remoteid})
		}
		if rulename!=""{
			m = append(m,bson.M{"website":rulename})
		}
	}else{
		return resDbSet,errors.New("查询字段为空")
	}
	err := c.Find(bson.M{"$and": m}).All(&resDbSet)
	return resDbSet, err
}
func FindBookInfoToMainId(id string)(BookInfo,error){
	var resDbSet BookInfo
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	err:=c.FindId(bson.ObjectIdHex(id)).One(&resDbSet)
	return resDbSet,err
}
func FindChapterListToBookId(bookid string)([]ChapterList,error){
	var resDbSet []ChapterList
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	err := c.Find(bson.M{"bookid":bookid}).All(&resDbSet)
	return resDbSet, err
}
func FindChapterListToId(id string)(ChapterList,error){
	var res ChapterList
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	err := c.FindId(bson.ObjectIdHex(id)).One(&res)
	return res, err
}
func FindBookInfoToId(id string)(BookInfo,error){
	var res BookInfo
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	err := c.FindId(bson.ObjectIdHex(id)).One(&res)
	return res, err
}

func (book BookInfo) SearchBookStatus(ruleName, id string) (BookInfo,ChapterList, int, error) {
	//400 = 查询错误  - -!
	//300 = 通过BookInfo->Name Author 与 chapterList -> remoteid,rulename 都没有找到此书
	//301 = 通过chapterList -> remoteid,rulename 找到结果 但是通过Mainid(bookid) 并没有反查到BookInfo
	//302 = 通过mainid(bookid)找到主索引,但是并没有在其他名称和作者中匹配成功 判断可能为改名
	//200 = 查询BookInfo->Name Author 发现有多个结果
	//201 = 查询chapterList -> remoteid,rulename 发现有多个结果
	//100 = 通过Name Author找到此书
	//101 = 通过 chapterlist 结果中的Mainid(bookid)反查主索引成功并且 name author 都在主索引曾用名内,且chapterlist name author 与查询信息相同,利用其他名称作者成功找到此书
	//102 = 通过 chapterlist 结果中的Mainid(bookid)反查主索引成功并且 name author 都在主索引曾用名内,但chapterlist name author 与查询信息不同,利用其他名称作者成功找到此书
	var res BookInfo
	var chapterlistDb ChapterList
	bookinfoSet, err := FindBookInfoToNameAndActor(book.Name, book.Author)
	if err != nil {
		//查询错误
		return res,chapterlistDb, 400, err
	} else if len(bookinfoSet) > 1 { //查询是否有多本书
		return res,chapterlistDb, 200, errors.New(fmt.Sprintf("ID:%s,N:%s,A:%s,R:%s BookInfo重复名称,作者,共有:%d个索引",id,book.Name,book.Author,ruleName, len(bookinfoSet)))
	} else if len(bookinfoSet) < 1 { //没有找到这本书
		chapterlistSet, err := FindChapterListToRemoteId(id, ruleName) //通过书籍ID在chapterlist内查找此书
		if err != nil {
			return res,chapterlistDb, 400, err//查询出错
		}
		if len(chapterlistSet)<1 {
			//通过BookInfo->Name Author 与 chapterList -> remoteid,rulename 都没有找到此书
			return res,chapterlistDb,300,errors.New(fmt.Sprintf("ID:%s,N:%s,A:%s,R:%s 没有找到主索引",id,book.Name,book.Author,ruleName))
		}else if len(chapterlistSet)>1 {
			//查询chapterlist结果过多
			return res,chapterlistDb,201,errors.New(fmt.Sprintf("ID:%s,N:%s,A:%s,R:%s ChapterList重复remoteid,rulename共有:%d个索引",id,book.Name,book.Author,ruleName, len(chapterlistSet)))
		}
		bookinfoSetSon,err:=FindBookInfoToMainId(chapterlistSet[0].BookId) //通过子索引Bookid的 MainID号反查主索引
		if err!=nil{
			if err == mgo.ErrNotFound {
				//通过chapterList -> remoteid,rulename 找到结果 但是通过Mainid(bookid) 并没有反查到BookInfo 子索引并没有反差到主索引
				return res,chapterlistDb,301,errors.New(fmt.Sprintf("ID:%s,N:%s,A:%s,R:%s 没有通过chapterlist-MainId(bookid:%s)找到主索引",id,book.Name,book.Author,ruleName,chapterlistSet[0].BookId))
			}
			return res,chapterlistDb,400,err //子索引反查主索引出现未知错误
		}
		if SearchUsedInfo(bookinfoSetSon.UsedName,bookinfoSetSon.Name,book.Name)&&SearchUsedInfo(bookinfoSetSon.UsedAuthor,bookinfoSetSon.Author,book.Author){
			if chapterlistSet[0].Name==book.Name&&chapterlistSet[0].Author==book.Author{
				//在主索引内成功找到 子索引信息相同
				return bookinfoSetSon, chapterlistSet[0],101, nil
			}else{
				//在主索引内成功找到 但是子索引 name 与 author 不同
				return bookinfoSetSon, chapterlistSet[0], 102, nil
			}
		}else{
			//通过mainid(bookid)找到主索引,但是并没有在其他名称和作者中匹配成功 判断可能为改名
			return res,chapterlistDb, 302, errors.New(fmt.Sprintf("ID:%s,N:%s,A:%s,R:%s 反查到主索引,但是并没有在其他名称和作者中匹配成功,可能为改名该作者索引",id,book.Name,book.Author,ruleName))
		}

	} else {
		//成功找到
		return bookinfoSet[0],chapterlistDb, 100, nil
	}

}
func SearchUsedInfo(usedInfo []string,oldInfo,info string)bool{
	usedInfo = append(usedInfo,oldInfo)
	for _,i:=range usedInfo{
		if i==info{
			return true
		}
	}
	return false
}

