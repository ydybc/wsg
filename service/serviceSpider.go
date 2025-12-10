package service

import (
	//"errors"
	"fmt"
	//"github.com/kataras/iris/mvc"
	"WsgSpider/datadrive"
	"WsgSpider/repositories"
	"math"
	"strconv"
	"strings"
	"time"
)

var (
	Conf    datadrive.MainConfig
	RuleSet map[string]datadrive.SpiderRule
	Spider  datadrive.SpiderStatus
)

func init() {

}
//[主流程]
func SpiderRun(Power bool) {
	Spider.Verification = true
	if Power == false{
		return
	}
	for{
		time.Sleep(1*time.Second)
		if !Spider.Switch{
			break
		}
		fmt.Println(" - -!")
		for _,rule:=range RuleSet {
			if !Spider.Switch{
				break
			}else if !rule.IsOn{
				continue
			}
			ids, ok := GetRuleIds(rule)
			//fmt.Println(ok,ids)
			if ok {
				UseIdSetGetBookInfo(ids, rule)
			} else {
				if len(rule.IndexesUrl) < 1 {
					//return ids,datadrive.RulErr["IndexesUrl"],time.Second
					PushLog(0, datadrive.RulErr["IndexesUrl"].Error(), fmt.Sprintf(" --- GetId 目录页 \n目录页为空 Rn[%s]", rule.Id))
					continue
				} else {
					for _, indexUrl := range rule.IndexesUrl {
						if !Spider.Switch{
							break
						}
						res, err := repositories.Get(indexUrl, repositories.Headers, repositories.Cookies, Conf.HttpTimeOut)
						if err != nil {
							PushLog(0, err.Error(), fmt.Sprintf(" --- GetId 目录页 \n抓取目录页失败 Rn[%s],ListUrl[%s]", rule.Id, indexUrl))
							continue
						}
						time.Sleep(time.Duration(rule.IdLoopSleep)*time.Second)
						idSet, err := rule.GetListId(res)
						if err != nil {
							PushLog(0, err.Error(), fmt.Sprintf(" --- GetId 目录页 \n匹配ID失败 Rn[%s],ListUrl[%s]", rule.Id, indexUrl))
							continue
						}
						UseIdSetGetBookInfo(idSet.Id, rule)
					}
				}
			}
		}
		time.Sleep(2*time.Second)
	}
	Spider.Verification = Spider.Switch
}
//通过循环ID集合获取书籍信息 [主流程]
func UseIdSetGetBookInfo(idset []string, rule datadrive.SpiderRule) {
	for _, id := range idset {
		if !Spider.Switch{
			return
		}
		//组合书籍信息也URL
		var chapterListUrl string
		bookInfoUrl := strings.Replace(rule.BookInfoUrl, "{BookId}", id, -1)
		if rule.BookInfoUrl == rule.BookChapterListUrl&&rule.BookChapterListBlock!=""{
			chapterListUrl = strings.Replace(rule.BookChapterListUrl, "{BookId}",id, -1)
			vSonfloat, _ := strconv.ParseFloat(id, 64)
			//vSon, _ := strconv.Atoi(v)
			vSon := int(math.Floor(vSonfloat / 1000))
			vSonString := strconv.Itoa(vSon)
			chapterListUrl = strings.Replace(chapterListUrl, "{BookId_DividedBy1000}", vSonString, -1)
		}else{
			chapterListUrl = bookInfoUrl
		}
		bookinfo,err,_,html:=GetBookInfo(id,rule)
		if err!=nil{
			PushLog(0,fmt.Sprintf("%s",err), fmt.Sprintf(" --- Get 主索引 \nID:[%s],N:[%s],A:[%s],URL:[%s]", id,bookinfo.Name,bookinfo.Author,bookInfoUrl))
			continue
		}
		//fmt.Println("ceshide------",bookinfo);
		time.Sleep(time.Duration(rule.BookInfoSleep)*time.Second)
		//进入数据库查询书籍是否存在
		bookinfoDb,chapterlistDb, status, err := bookinfo.SearchBookStatus(rule.Id, id)
		//if err!=nil{
		//	PushLog(0,fmt.Sprintf("%s",err), fmt.Sprintf(" --- Search 主索引 \nID:[%s],N:[%s],A:[%s],URL:[%s]", id,bookinfo.Name,bookinfo.Author,bookInfoUrl))
		//}
		//400 = 查询错误  - -!
		//300 = 通过BookInfo->Name Author 与 chapterList -> remoteid,rulename 都没有找到此书
		//301 = 通过chapterList -> remoteid,rulename 找到结果 但是通过Mainid(bookid) 并没有反查到BookInfo
		//302 = 通过mainid(bookid)找到主索引,但是并没有在其他名称和作者中匹配成功 判断可能为改名
		//200 = 查询BookInfo->Name Author 发现有多个结果
		//201 = 查询chapterList -> remoteid,rulename 发现有多个结果
		//100 = 通过Name Author找到此书
		//101 = 通过 chapterlist 结果中的Mainid(bookid)反查主索引成功并且 name author 都在主索引曾用名内,且chapterlist name author 与查询信息相同,利用其他名称作者成功找到此书
		//102 = 通过 chapterlist 结果中的Mainid(bookid)反查主索引成功并且 name author 都在主索引曾用名内,但chapterlist name author 与查询信息不同,利用其他名称作者成功找到此书
		switch status/100 {
		case 1: //通过书名作者找到此书
			switch status {
			case 100:
				chapterlist, err ,_:= GetChapterList(id,rule,html)
				if err != nil {
					PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf(" --- Get 子索引 \nID:[%s],N:[%s],A:[%s],URL:[%s]", id,bookinfo.Name,bookinfo.Author,bookInfoUrl))
				}
				time.Sleep(time.Duration(rule.BookChapterListSleep)*time.Second)
				chapterlist = ArrangeBookChapterList(bookinfo, chapterlist, rule, id, bookInfoUrl,chapterListUrl)
				chapterlistDbSon,err:=datadrive.FindChapterListToRemoteId2RuleName2BookId(id, rule.Id,bookinfoDb.Id.Hex())
				if err!=nil{
					//出现意外错误
					PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf(" --- Search 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
					continue
				}
				if len(chapterlistDbSon)<1{
					//没有入库章节列表,写入章节列表
					//fmt.Println("1")
					okstring,err:=datadrive.CreateChapterList(bookinfoDb.Id.Hex(),chapterlist)
					if err!=nil{
						PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf(" --- Create 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
					}else if okstring!=""{
						PushLog(1,"创建子索引成功 ok!", fmt.Sprintf(" --- Create 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
					}
				}else if len(chapterlistDbSon)>1 {
					PushLog(0, "查询子索引:remoteid,ruleid,MainId-有多个结果", fmt.Sprintf(" --- Search 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id, bookinfoDb.Id.Hex(), bookinfo.Name, bookinfo.Author, bookInfoUrl))
				}else{
					////已经入库 需要对比,更新书籍
					//UpdateOk:=CompareChapterListRemoteORDb(&chapterlistDb[0] , &chapterlist , rule )
					//if UpdateOk{
					//	//需要更新
					//	err=datadrive.UpdateChapterListToIdListIdRuleId(bookinfoDb.Id,chapterlist,rule.Id)
					//	if err!=nil{
					//		PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf("\nUpdate 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
					//	}
					//}else{
					//	fmt.Println("无需更新")
					//	//无需更新
					//}
					ok:=UpdateChapterList(id,bookInfoUrl,chapterListUrl,&bookinfoDb,&bookinfo,chapterlistDbSon[0],rule,html)
					if ok{
						PushLog(1, "name author 主索引对比成功跳入 更新成功 ok!", fmt.Sprintf(" --- Update 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
					}
				}

			case 101:
				ok:=UpdateChapterList(id,bookInfoUrl,chapterListUrl,&bookinfoDb,&bookinfo,chapterlistDb,rule,html)
				if ok{
					PushLog(1, "利用主索引其他名称作者成功找到此书 更新成功 ok!", fmt.Sprintf(" --- Update 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
				}
			case 102:
				ok:=UpdateChapterList(id,bookInfoUrl,chapterListUrl,&bookinfoDb,&bookinfo,chapterlistDb,rule,html)
				if ok {
					PushLog(2, "子索引 name author 与查询信息不同,利用主索引其他名称作者成功找到此书 更新成功", fmt.Sprintf(" --- Update 子索引 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id, bookinfoDb.Id.Hex(), bookinfo.Name, bookinfo.Author, bookInfoUrl))
				}
			}
		case 2: //出现重复
			switch status {
			case 200:
				PushLog(0, err.Error(), fmt.Sprintf(" --- Repeat 查询主索引:name,author-有多个结果 \nID:[%s],LID[%s],N:[%s],A:[%s],RN[%s],BURL:[%s]", id, bookinfoDb.Id.Hex(), bookinfo.Name, bookinfo.Author,rule.Id, bookInfoUrl))
			case 201:
				PushLog(0, err.Error(), fmt.Sprintf(" --- Repeat 查询子索引:Mainid,ruleid-有多个结果 \nID:[%s],LID[%s],N:[%s],A:[%s],RN[%s],BURL:[%s]", id, bookinfoDb.Id.Hex(), bookinfo.Name, bookinfo.Author,rule.Id, bookInfoUrl))
			}
		case 3: //没有找到书籍
			switch status{
			case 300:
				ok:=CreateBook(id,rule,bookinfo,html,status)
				if ok{
					PushLog(1, "创建主索引与子索引成功 ok!" ,fmt.Sprintf(" --- Create 成功 \nID:[%s],LID[%s],N:[%s],A:[%s],RN[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,rule.Id,bookInfoUrl))
				}
			case 301:
				PushLog(0, err.Error() ,fmt.Sprintf(" --- Search 未找到主索引 \nID:[%s],LID[%s],N:[%s],A:[%s],RN[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,rule.Id,bookInfoUrl))
			case 302:
				PushLog(0, err.Error() ,fmt.Sprintf(" --- Search 找到主索引曾用名匹配失败 \nID:[%s],LID[%s],N:[%s],A:[%s],RN[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,rule.Id,bookInfoUrl))
			}
		case 4: //查询错误
			PushLog(0, err.Error(), fmt.Sprintf(" --- Search 未知错误 \nID:[%s],LID[%s],N:[%s],A:[%s],RN[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,rule.Id,bookInfoUrl))
		}

		//fmt.Printf("%+v", book)
		time.Sleep(time.Duration(rule.IdLoopSleep)*time.Second)
	}
}
//获取章节列表并进行对比
func GetDbChapterList(remoteid, ruleName,bookid string)(){
	//datadrive.FindChapterListToRemoteId2RuleName2BookId()
}
//更新子索引
func UpdateChapterList(id,bookInfoUrl,chapterListUrl string,bookinfoDb,bookinfo *datadrive.BookInfo,chapterlistDb datadrive.ChapterList,rule datadrive.SpiderRule,html []byte)bool{
	chapterlist, err ,_:= GetChapterList(id,rule,html)
	if err != nil {
		PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf(" --- Get 章节列表 \nID:[%s],N:[%s],A:[%s],URL:[%s]", id,bookinfo.Name,bookinfo.Author,bookInfoUrl))
		return false
	}
	time.Sleep(time.Duration(rule.BookChapterListSleep)*time.Second)
	chapterlist = ArrangeBookChapterList(*bookinfo, chapterlist, rule, id, bookInfoUrl,chapterListUrl)
	UpdateOk:=CompareChapterListRemoteORDb(&chapterlistDb, &chapterlist , rule )
	if UpdateOk{
		//需要更新
		err:=datadrive.UpdateChapterListToIdListIdRuleId(chapterlistDb.Id.Hex(),bookinfoDb.Id.Hex(),chapterlist,rule.Id,false)
		if err!=nil{
			PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf(" --- Update 章节列表 \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
			return false
		}
		return true
	}else{
		PushLog(1, "无需更新", fmt.Sprintf(" --- Not Update \nID:[%s],LID[%s],N:[%s],A:[%s],BURL:[%s]", id,bookinfoDb.Id.Hex(),bookinfo.Name,bookinfo.Author,bookInfoUrl))
		return false
		//无需更新
	}
}
//创建主索引and子索引
func CreateBook(id string,rule datadrive.SpiderRule,bookinfo datadrive.BookInfo,html []byte,status int)bool{
	bookInfoUrl:=MakeUrlToBookInfoUrl(rule,id)
	chapterListUrl:=MakeUrlToChapterListOrChapterContentUrl(rule,id,"")
	chapterlist, err,_ := GetChapterList(id,rule,html)
	if err != nil {
		PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf(" --- Get 章节列表 \nID:[%s],N:[%s],A:[%s],URL:[%s]", id,bookinfo.Name,bookinfo.Author,bookInfoUrl))
		return false
	}
	time.Sleep(time.Duration(rule.BookChapterListSleep)*time.Second)
	chapterlist = ArrangeBookChapterList(bookinfo, chapterlist, rule, id, bookInfoUrl,chapterListUrl)
	_, err = datadrive.CreateBookInfoAndChapterList(bookinfo,chapterlist)
	if err != nil {
		PushLog(0, fmt.Sprintf("%s", err),  fmt.Sprintf(" --- Create 书籍信息 and 章节列表 \nID:[%s],N:[%s],A:[%s],URL:[%s]", id,bookinfo.Name,bookinfo.Author,bookInfoUrl))
		return false
	}
	return true
}

//章节列表对比更新
func CompareChapterListRemoteORDb(oldList *datadrive.ChapterList, newList *datadrive.ChapterList, rule datadrive.SpiderRule) bool {
	var listLen int
	if len(oldList.ListData) != len(newList.ListData){
		return true
	}
	//针对不足对比章节进行下标赋值
	if len(oldList.ListData) < rule.ContrastLastChapter || len(newList.ListData) < rule.ContrastLastChapter {
		//判断谁更小
		if len(oldList.ListData) <= len(newList.ListData) {
			listLen = len(oldList.ListData)
		} else {
			listLen = len(newList.ListData)
		}
	} else {
		listLen = rule.ContrastLastChapter
	}

	for i := 1; i <= listLen; i++ {
		if oldList.ListData[len(oldList.ListData)-i].Name == newList.ListData[len(newList.ListData)-i].Name &&
			oldList.ListData[len(oldList.ListData)-i].Id == newList.ListData[len(newList.ListData)-i].Id &&
			oldList.ListData[len(oldList.ListData)-i].Serial == newList.ListData[len(newList.ListData)-i].Serial{

		} else {
			return true
		}
	}
	return false
}
func ArrangeBookChapterList(bookinfo datadrive.BookInfo, chapterList datadrive.ChapterList, rule datadrive.SpiderRule, id, bookInfoUrl ,bookChapterUrl string) datadrive.ChapterList {
	chapterList.RemoteId = id
	chapterList.WebSite = rule.Id
	chapterList.Name = bookinfo.Name
	chapterList.Author = bookinfo.Author
	chapterList.Cover = bookinfo.Cover
	chapterList.Class = bookinfo.Class
	chapterList.Intro = bookinfo.Intro
	chapterList.BookInfoUrl = bookInfoUrl
	chapterList.ChapterListUrl = bookChapterUrl
	chapterList.CreateTime = time.Now()
	chapterList.UpdateTime = time.Now()
	//book.List = make(map[string]datadrive.BookArticle)
	//book.List[rule.Id] = chapterList
	return chapterList
}

//通过 rule.indexesurl 和page 来获取
func GetIndexUrlIds(rule datadrive.SpiderRule ,page int)([]string,error,time.Duration){
	ids ,ok:=GetRuleIds(rule)
	if ok{
		return ids,nil,time.Second
	}
	if len(rule.IndexesUrl)<1{
		return ids,datadrive.RulErr["IndexesUrl"],time.Second
	}
	start := time.Now()
	res, err := repositories.Get(rule.IndexesUrl[page], repositories.Headers, repositories.Cookies, Conf.HttpTimeOut)
	if err!=nil{
		return ids,err,time.Second
	}
	idSet, err :=rule.GetListId(res)
	if err!=nil{
		return idSet.Id,err,time.Second
	}
	cost := time.Since(start)
	return idSet.Id,nil,cost
}
//获取 rule.ids
func GetRuleIds(rule datadrive.SpiderRule)([]string,bool){
	var s []string
	fmt.Println(rule.IdSets)
	if rule.IdSets !=""{
		s = strings.Split(rule.IdSets, ",")
		return s,true
	}else{
		return s,false
	}
}
//获取bookInfo
func GetBookInfo(id string,rule datadrive.SpiderRule)(datadrive.BookInfo,error,time.Duration,[]byte){
	start := time.Now()
	var book datadrive.BookInfo
	var byteEmpty =[]byte("")
	bookInfoUrl := strings.Replace(rule.BookInfoUrl, "{BookId}", id, -1)
	//if rule.BookInfoUrl != rule.BookChapterListUrl&& rule.BookChapterListUrl!= ""{
	//	bookChapterListUrl = MakeUrlToChapterListOrChapterContentUrl(rule,id,"")
	//}else{
	//	bookChapterListUrl = bookInfoUrl
	//}
	//抓取书籍信息页
	resBookInfoContent, err := repositories.Get(bookInfoUrl, repositories.Headers, repositories.Cookies, Conf.HttpTimeOut)
	if err != nil {
		PushLog(0, fmt.Sprintf("%s", err), "")
		cost := time.Since(start)
		return book,err,cost,byteEmpty
	}
	//fmt.Printf("%s", string(resBookInfoContent))
	//书籍信息获取
	book, err = rule.MatchBookInfo(resBookInfoContent)
	if err != nil {
		cost := time.Since(start)
		PushLog(0, fmt.Sprintf("%s", err), "")
		return book,err,cost,byteEmpty
		//panic(err)
		//continue
	}
	//如果是默认封面则不添加封面
	if rule.DefaultImg == book.Cover {
		book.Cover = ""
	}
	cost := time.Since(start)
	if rule.BookInfoUrl == rule.BookChapterListUrl|| rule.BookChapterListUrl== ""{
		return book,nil,cost,resBookInfoContent
	}
	return book,nil,cost,byteEmpty
}
//获取chapterList
func GetChapterList(id string,rule datadrive.SpiderRule,html []byte)(datadrive.ChapterList,error,time.Duration){
	start := time.Now()
	//判断目录页和信息页是否相同
	var resContent []byte
	var list datadrive.ChapterList
	if rule.BookInfoUrl != rule.BookChapterListUrl&& rule.BookChapterListUrl!= ""{
		bookChapterListUrl := MakeUrlToChapterListOrChapterContentUrl(rule,id,"")
		resChapterListContent, err := repositories.Get(bookChapterListUrl, repositories.Headers, repositories.Cookies, Conf.HttpTimeOut)
		if err != nil {
			//PushLog(0, fmt.Sprintf("%s", err), fmt.Sprintf("Get 章节列表 \nID:[%s],RN:[%s],,URL:[%s]", id,rule.Id,bookChapterListUrl))
			//panic(err)
			cost := time.Since(start)
			return list, err,cost
		}
		resContent = resChapterListContent
	} else {
		resContent = html
	}
	list, err := rule.MatchBookChapterList(resContent)
	//	if err != nil {
	//		fmt.Println(err)
	//	}
	cost := time.Since(start)
	return list, err,cost
}
func GetChapterContent(rule datadrive.SpiderRule,id ,cid string)(string,error,time.Duration){
	start := time.Now()
	url:=MakeUrlToChapterListOrChapterContentUrl(rule,id,cid)
	resChapterContent, err := repositories.Get(url, repositories.Headers, repositories.Cookies, Conf.HttpTimeOut)
	if err != nil {
		cost := time.Since(start)
		return string(resChapterContent), err,cost
	}
	str,err:=rule.MatchChapterContent(resChapterContent)
	cost := time.Since(start)
	return str ,err,cost
}
func GetAllDataToRemoteIdAndRuleName(RemoteId,ruleName string)(datadrive.BookInfo,datadrive.ChapterList,error){
	var list datadrive.ChapterList
	info,err,_,html:=GetBookInfo(RemoteId,RuleSet[ruleName])
	if err!=nil{
		return info,list,err
	}
	list,err,_=GetChapterList(RemoteId,RuleSet[ruleName],html)
	if err!=nil{
		return info,list,err
	}
	bookInfoUrl := MakeUrlToBookInfoUrl(RuleSet[ruleName],RemoteId)
	chapterListUrl := MakeUrlToChapterListOrChapterContentUrl(RuleSet[ruleName],RemoteId,"")
	list = ArrangeBookChapterList(info, list, RuleSet[ruleName], RemoteId, bookInfoUrl,chapterListUrl)
	return info,list,err
}
func MakeUrlToChapterListOrChapterContentUrl(rule datadrive.SpiderRule,id,cid string)(string){
	var Url string
	idSonfloat, _ := strconv.ParseFloat(id, 64)
	idSon := int(math.Floor(idSonfloat / 1000))
	idSonString := strconv.Itoa(idSon)
	if cid == ""{
		Url = strings.Replace(rule.BookChapterListUrl, "{BookId}", id, -1)
		Url = strings.Replace(Url, "{BookId_DividedBy1000}", idSonString, -1)
	}else{
		Url = strings.Replace(rule.BookChapterUrl,"{BookId}",id,-1)
		Url = strings.Replace(Url,"{BookId_DividedBy1000}",idSonString,-1)
		Url = strings.Replace(Url,"{ChapterId}",cid,-1)
	}
	return Url
}
func MakeUrlToBookInfoUrl(rule datadrive.SpiderRule,id string)(string){
	return strings.Replace(rule.BookInfoUrl, "{BookId}", id, -1)
}