package web

import (
	"WsgSpider/datadrive"
	"WsgSpider/service"
	"errors"
	"fmt"
	valid "github.com/asaskevich/govalidator"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"

)

type EditBookController struct {
	Ctx iris.Context
}


func (c *EditBookController)PostUpdatechapterlistdata()mvc.Result{//更新子索引数据 并不更新used,更新页使用
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var data map[string]string
	data = make(map[string]string)
	RemoteId := c.Ctx.PostValue("RemoteId")
	RuleName := c.Ctx.PostValue("RuleName")
	data["ListId"] = c.Ctx.PostValue("ListId")
	data["InfoId"] = c.Ctx.PostValue("InfoId")
	if RemoteId==""||RuleName==""||!valid.IsMongoID(data["ListId"])||!valid.IsMongoID(data["InfoId"]){
		return mvc.Response{Object:ReInfoAjax("参数错误",0,"")}
	}
	_,list,err:=service.GetAllDataToRemoteIdAndRuleName(RemoteId,RuleName)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("获取书籍信息出错:"+err.Error(),0,"")}
	}
	err=datadrive.UpdateChapterListToIdListIdRuleId(data["ListId"],data["InfoId"],list,RuleName,false)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("更新书籍信息出错:"+err.Error(),0,"")}
	}
	return mvc.Response{Object:ReRuleAjax("更新子索引成功",1,"",data)}
}
func (c *EditBookController)PostUpdateinfocover()mvc.Result{//只更新主索引图片url 并不更新used.更新页
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var data map[string]string
	data = make(map[string]string)
	RemoteId := c.Ctx.PostValue("RemoteId")
	RuleName := c.Ctx.PostValue("RuleName")
	data["Id"] = c.Ctx.PostValue("MainId")
	if RemoteId==""||RuleName==""||!valid.IsMongoID(data["Id"] ){
		return mvc.Response{Object:ReInfoAjax("参数错误",0,"")}
	}
	info,err,_,_:=service.GetBookInfo(RemoteId,service.RuleSet[RuleName])
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("获取书籍信息出错:"+err.Error(),0,"")}
	}
	err = datadrive.UpdateBookInfoCoverToId(data["Id"],info.Cover)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("更新图片Url出错:"+err.Error(),0,"")}
	}
	return mvc.Response{Object:ReRuleAjax("图片Url更新成功",1,"",data)}
}
func (c *EditBookController)PostInfolisttoid()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var	AllData datadrive.BookInfoAndChapterList
	InfoId:= c.Ctx.PostValue("InfoId")
	ListId:= c.Ctx.PostValue("ListId")
	IsInfo,infoerr:=c.Ctx.PostValueBool("InfoBool")
	IsList,listerr:=c.Ctx.PostValueBool("ListBool")
	fmt.Printf("%T,%T,%s,%s\n",IsInfo,IsList,InfoId,ListId)
	if infoerr!=nil||listerr!=nil{
		return mvc.Response{Object:ReInfoAjax("参数错误",0,"")}
	}
	if IsInfo{
		if valid.IsMongoID(InfoId){
			info,err:=datadrive.FindBookInfoToId(InfoId)
			if err!=nil{
				return mvc.Response{Object:ReInfoAjax("载入Info出错:"+err.Error(),0,"")}
			}
			AllData.Info = info
		}else{
			return mvc.Response{Object:ReInfoAjax("Info参数错误",0,"")}
		}
	}
	if IsList{
		if valid.IsMongoID(ListId){
			list,err:=datadrive.FindChapterListToId(ListId)
			if err!=nil{
				return mvc.Response{Object:ReInfoAjax("载入List出错:"+err.Error(),0,"")}
			}
			AllData.List = list
		}else{
			return mvc.Response{Object:ReInfoAjax("List参数错误",0,"")}
		}
	}
	return mvc.Response{Object:ReRuleAjax("载入信息成功",1,"",AllData)}
}
func (c *EditBookController)PostUpdateindexall()mvc.Result{//更新全部数据,利用MainId,SonId,RemoteId,RuleId 不修改Used 更新页
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	InfoId:= c.Ctx.PostValue("InfoId")
	ListId:= c.Ctx.PostValue("ListId")
	RemoteId:= c.Ctx.PostValue("RemoteId")
	ruleName:= c.Ctx.PostValue("RuleId")
	if RemoteId==""||ruleName==""||!valid.IsMongoID(InfoId)||!valid.IsMongoID(ListId){
		return mvc.Response{Object:ReInfoAjax("参数错误",0,"")}
	}
	info,list,err:=service.GetAllDataToRemoteIdAndRuleName(RemoteId,ruleName)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax(err.Error(),0,"")}
	}
	infoId,listId,err := datadrive.UpdateBookInfoAndChapterListByInfoIdListId(InfoId,ListId,info,list,false)
	if err!=nil{
		return mvc.Response{Object:ReRuleAjax("更新所有信息出错2:"+err.Error(),0,"",nil)}
	}
	// 先声明map
	var data map[string]string
	// 再使用make函数创建一个非nil的map，nil map不能赋值
	data = make(map[string]string)
	// 最后给已声明的map赋值
	data["InfoId"] = infoId
	data["ListId"] = listId
	return mvc.Response{Object:ReRuleAjax("更新所有信息成功:",1,"",data)}
}
func (c *EditBookController)PostUpdateinfo()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var v datadrive.IdAndBookInfo
	err:=c.Ctx.ReadJSON(&v)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("信息加载出错:"+err.Error(),0,"")}
	}
	err=datadrive.UpdateBookInfoToId(v.Id,v.Data,true)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("更新Info出错:"+err.Error(),0,"")}
	}
	var data map[string]string
	data = make(map[string]string)
	data["InfoId"] = v.Id
	return mvc.Response{Object:ReRuleAjax("更新主索引["+v.Id+"]成功!",1,"",data)}
}
func (c *EditBookController)PostUpdatelist()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var v datadrive.IdAndChapterList
	err:=c.Ctx.ReadJSON(&v)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("信息加载出错:"+err.Error(),0,"")}
	}
	err=datadrive.UpdateChapterListToId(v.Id,v.Data)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("更新List出错:"+err.Error(),0,"")}
	}
	var data map[string]string
	data = make(map[string]string)
	data["ListId"] = v.Id
	return mvc.Response{Object:ReRuleAjax("更新子索引["+v.Id+"]成功!",1,"",data)}
}
func (c *EditBookController)PostDeldata()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	var err error
	Id := c.Ctx.PostValue("Id")
	Model := c.Ctx.PostValue("Model")
	if Model=="info"{
		err=datadrive.DelBookInfoToId(Id)
	}else if Model== "list"{
		err=datadrive.DelChapterListToId(Id)
	}else{
		err=errors.New("Model is null")
	}
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("删除"+Model+"索引"+Id+"出错:"+err.Error(),0,"")}
	}
	return mvc.Response{Object:ReInfoAjax("删除"+Model+"["+Id+"]成功 ok!",1,"")}
}
func (c *EditBookController)PostIndex5c()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	Name := c.Ctx.PostValue("indexName")
	Author := c.Ctx.PostValue("indexAuthor")
	Id := c.Ctx.PostValue("indexId")
	UName := c.Ctx.PostValue("indexUName")
	UAuthor := c.Ctx.PostValue("indexUAuthor")
	res,err:=datadrive.FindBookInfoTo5C(Name,Author,Id,UName,UAuthor)
	//fmt.Println(Name,Author,res,err)
	if err!=nil{
		return mvc.Response{Object:ReRuleAjax(err.Error(),0,"",res)}
	}
	if len(res)<1{
		return mvc.Response{Object:ReRuleAjax("没有找到相关索引",0,"",res)}
	}
	return mvc.Response{Object:ReRuleAjax("条件匹配成功!返回Info索引",1,"",res)}
}
func (c *EditBookController)PostList5c()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	RemoteId := c.Ctx.PostValue("listRemoteId")
	RuleName := c.Ctx.PostValue("listRuleName")
	BookId := c.Ctx.PostValue("listBookId")
	Author := c.Ctx.PostValue("listAuthor")
	Name := c.Ctx.PostValue("listName")
	Id := c.Ctx.PostValue("listId")
	res,err:=datadrive.FindChapterListTo5C(Name,Author,Id,BookId,RemoteId,RuleName)
	if err!=nil{
		return mvc.Response{Object:ReRuleAjax(err.Error(),0,"",res)}
	}
	if len(res)<1{
		return mvc.Response{Object:ReRuleAjax("没有找到相关索引",0,"",res)}
	}
	return mvc.Response{Object:ReRuleAjax("条件匹配成功!返回List索引",1,"",res)}
}
func(c *EditBookController)PostGetremoteruleandid()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	id := c.Ctx.PostValue("RemoteId")
	ruleName := c.Ctx.PostValue("RuleName")
	if id==""||ruleName==""{
		return mvc.Response{Object:ReInfoAjax("参数错误",0,"")}
	}
	book,err,_,html:=service.GetBookInfo(id,service.RuleSet[ruleName])
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax(err.Error(),0,"")}
	}
	list,err,_:=service.GetChapterList(id,service.RuleSet[ruleName],html)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax(err.Error(),0,"")}
	}
	if len(list.ListData)-1<0{
		return mvc.Response{Object:ReInfoAjax(fmt.Sprintf("章节组为空 Id:%s,Rule:%s",id,ruleName),0,"")}
	}
	content,err,_:=service.GetChapterContent(service.RuleSet[ruleName],id,list.ListData[len(list.ListData)-1].Id)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax(err.Error(),0,"")}
	}
	AllInfo:=datadrive.InfoBookChapter{
		Name:book.Name,
		Author:book.Author,
		Cover:book.Cover,
		Class:book.Class,
		Intro:book.Intro,
		WebSite:ruleName,
		BookId:"",
		RemoteId:id,
		ListData:list.ListData,
		ChapterContent:content,
	}
	AllInfo.ChapterContentUrl = service.MakeUrlToChapterListOrChapterContentUrl(service.RuleSet[ruleName],id,list.ListData[len(list.ListData)-1].Id)
	AllInfo.BookInfoUrl = service.MakeUrlToBookInfoUrl(service.RuleSet[ruleName],id)
	AllInfo.ChapterListUrl = service.MakeUrlToChapterListOrChapterContentUrl(service.RuleSet[ruleName],id,"")
	return mvc.Response{Object:ReRuleAjax("ok",1,"",AllInfo)}
}
func (c *EditBookController)PostInfolistbyremoteidandrulename()mvc.Result{
	RemoteId := c.Ctx.PostValue("RemoteId")
	RuleName := c.Ctx.PostValue("RuleName")
	BookName := c.Ctx.PostValue("BookName")
	BookAuthor := c.Ctx.PostValue("BookAuthor")
	resinfo,err:=datadrive.FindBookInfoToNameAndActor(BookName,BookAuthor)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("Info查询错误:"+err.Error(),0,"")}
	}
	resuinfo,err:=datadrive.FindBookInfoToUserNameAndUserAuthor(BookName,BookAuthor)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("Info查询UserInfo错误:"+err.Error(),0,"")}
	}
	res,err:=datadrive.FindChapterListToRemoteId(RemoteId,RuleName)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("List查询错误:"+err.Error(),0,"")}
	}
	if len(res)>0{
		return mvc.Response{Object:ReRuleAjax("子索引存在:RemoteId RuleName查找",3,"",res)}
	}else if len(resuinfo)>0{
		return mvc.Response{Object:ReRuleAjax("主索引存在,UsedInfo查找:",2,"",resuinfo)}
	}else if len(resinfo)>0{
		return mvc.Response{Object:ReRuleAjax("主索引存在,Name Author查找:",2,"",resinfo)}
	}else{
		return mvc.Response{Object:ReInfoAjax("没有找到本书可以添加",1,"")}
	}
}
func (c *EditBookController)PostCreatedata()mvc.Result{//更新全部数据,利用MainId,SonId,RemoteId,RuleId 不修改Used 更新页
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	RemoteId:= c.Ctx.PostValue("RemoteId")
	ruleName:= c.Ctx.PostValue("RuleId")
	if RemoteId==""||ruleName==""{
		return mvc.Response{Object:ReInfoAjax("参数错误",0,"")}
	}
	info,list,err:=service.GetAllDataToRemoteIdAndRuleName(RemoteId,ruleName)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("获取数据出错:"+err.Error(),0,"")}
	}
	infoId,err := datadrive.CUBookInfoAndChapterListByInfoDataListData(info,list,false)
	if err!=nil{
		return mvc.Response{Object:ReRuleAjax("创建数据出错:"+err.Error(),0,"",nil)}
	}
	// 先声明map
	var data map[string]string
	// 再使用make函数创建一个非nil的map，nil map不能赋值
	data = make(map[string]string)
	// 最后给已声明的map赋值
	data["InfoId"] = infoId
	return mvc.Response{Object:ReRuleAjax("创建数据成功:",1,"",data)}
}
func (c *EditBookController)PostChapterlistset()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	id := c.Ctx.PostValue("indexId")
	if !valid.IsMongoID(id){
		return mvc.Response{Object:ReInfoAjax("参数错误",0,"")}
	}
	res,err:=datadrive.FindChapterListToBookId(id)
	if err!=nil{
		return mvc.Response{Object:ReInfoAjax("List/BookId查询错误:"+err.Error(),0,"")}
	}
	if len(res)<1{
		return mvc.Response{Object:ReInfoAjax("List/BookId无匹配",0,"")}
	}
	return mvc.Response{Object:ReRuleAjax("List/BookId匹配成功",1,"",res)}

}
func (c *EditBookController)PostChapterlistid()mvc.Result{
	ok,_,mvcResult:=ValidIsLogin(c.Ctx)
	if !ok{
		return mvcResult
	}
	id := c.Ctx.PostValue("Id")
	if valid.IsMongoID(id){
		res,err:=datadrive.FindChapterListToId(id)
		if err!=nil{
			if err==datadrive.Mgo404{
				return mvc.Response{Object:ReRuleAjax("没有找到相关索引",0,"",res)}
			}
			return mvc.Response{Object:ReRuleAjax(err.Error(),0,"",res)}
		}
		return mvc.Response{Object:ReRuleAjax("ok",1,"",res)}
	}
	return mvc.Response{Object:ReRuleAjax("id error",0,"",nil)}
}