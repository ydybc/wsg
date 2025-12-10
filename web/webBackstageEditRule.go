package web

import (
	"WsgSpider/datadrive"
	"WsgSpider/service"
	"fmt"

	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
)

type EditRuleController struct {
	Ctx iris.Context
}

func (c *EditRuleController) PostRuledata() mvc.Result { //读取指定规则
	ok, _, mvcResult := ValidIsLogin(c.Ctx)
	if !ok {
		return mvcResult
	}
	rulename := c.Ctx.PostValue("rulename")
	if rulename == "" {
		return mvc.Response{Object: ReInfoAjax("name为空", 0, "")}
	}
	return mvc.Response{Object: ReRuleAjax("载入规则成功", 1, "", service.RuleSet[rulename])}
}
func (c *EditRuleController) PostRulelist() mvc.Result { //获取rule列表
	ok, _, mvcResult := ValidIsLogin(c.Ctx)
	if !ok {
		return mvcResult
	}
	data := datadrive.GetFileName(datadrive.MainDir + "/rule")
	return mvc.Response{Object: ReRuleAjax("ok", 1, "", data)}
}

func (c *EditRuleController) PostSaverule() mvc.Result {
	var rule datadrive.SpiderRule
	err := c.Ctx.ReadJSON(&rule)
	if err != nil {
		c.Ctx.StatusCode(iris.StatusBadRequest)
		c.Ctx.WriteString(err.Error())
		fmt.Println(err)
		return mvc.Response{Code: iris.StatusBadRequest}
	}
	//*********写入到文件中
	ruleStrSet := datadrive.HandleRuleTomlStructToSlice(rule) //转为字符串
	ruleDir := datadrive.MainDir + "/rule"                                    //获取rule当前路径
	err = datadrive.WriteTomlFileAll(ruleDir+"/"+rule.Id+".toml", ruleStrSet) //写入到文件中
	if err != nil {
		c.Ctx.StatusCode(iris.StatusBadRequest)
		c.Ctx.WriteString(err.Error())
		fmt.Println(err)
		return mvc.Response{Code: iris.StatusBadRequest}
	}
	//*********写入规则
	return mvc.Response{Object: ReInfoAjax("ok", 1, "")}
}
func (c *EditRuleController) PostUploadrule() mvc.Result { //更改或新建并储存规则
	var rule datadrive.SpiderRule
	err := c.Ctx.ReadJSON(&rule)
	if err != nil {
		c.Ctx.StatusCode(iris.StatusBadRequest)
		c.Ctx.WriteString(err.Error())
		fmt.Println(err)
		return mvc.Response{Code: iris.StatusBadRequest}
	}
	ids, err, runtime := service.GetIndexUrlIds(rule, 0)
	if err != nil {
		service.PutRealTimeLog(fmt.Sprintf("Get IndexUrl Ids err [%s] runtime [%s]", err, runtime), "", "", Namespace1)
		return mvc.Response{Object: ReInfoAjax("err", 1, "")}
	}
	service.PutRealTimeLog(fmt.Sprintf("Get IndexUrl is ------------- \n[%s]\nIndexUrl Ids is -------------\n%v \nruntime [%s]\n*****************", rule.IndexesUrl[0], ids, runtime), "", "", Namespace1)
	book, err, runtime, html := service.GetBookInfo(ids[0], rule)
	if err != nil {
		service.PutRealTimeLog(fmt.Sprintf("Get BookInfoUrl err [%s] runtime [%s]", err, runtime), "", "", Namespace1)
		return mvc.Response{Object: ReInfoAjax("err", 1, "")}
	}
	service.PutRealTimeLog(fmt.Sprintf("BookInfo to ------------- \n[bookName:%s]\n[bookAuthor:%s]\n[bookClass:%s]\n[bookCover:%s]\n[bookIntro:%s]\nruntime [%s]\n*****************", book.Name, book.Author, book.Cover, book.Class, book.Intro, runtime), "", "", Namespace1)
	list, err, runtime := service.GetChapterList(ids[0], rule, html)
	if err != nil {
		service.PutRealTimeLog(fmt.Sprintf("Get ChapterList err [%s] runtime [%s]", err, runtime), "", "", Namespace1)
		return mvc.Response{Object: ReInfoAjax("err", 1, "")}
	}
	cl := fmt.Sprintf("ChapterList to ------------- \n")
	if len(list.ListData) > 10 {
		for i := 0; i < 5; i++ {
			cl = fmt.Sprintf("%s\n%+v", cl, list.ListData[i])
		}
		cl = fmt.Sprintf("%s\n.................", cl)
		for i := 5; i > 0; i-- {
			cl = fmt.Sprintf("%s\n%+v", cl, list.ListData[len(list.ListData)-i])
		}
	} else {
		for i := 0; i < len(list.ListData); i++ {
			cl = fmt.Sprintf("%s\n%+v", cl, list.ListData[i])
		}
	}
	service.PutRealTimeLog(fmt.Sprintf("%s\nruntime [%s]\n*****************", cl, runtime), "", "", Namespace1)
	if len(list.ListData)-1 < 0 {
		return mvc.Response{Object: ReInfoAjax("err", 1, "")}
	}
	content, err, runtime := service.GetChapterContent(rule, ids[0], list.ListData[len(list.ListData)-1].Id)
	if err != nil {
		service.PutRealTimeLog(fmt.Sprintf("Get ChapterContent err [%s] runtime [%s]", err, runtime), "", "", Namespace1)
		return mvc.Response{Object: ReInfoAjax("err", 1, "")}
	}
	service.PutRealTimeLog(fmt.Sprintf("ChapterContent is -------------  \n[%s]\n runtime [%s]\n*****************", content, runtime), "", "", Namespace1)
	return mvc.Response{Object: ReInfoAjax("ok", 1, "")}
}
