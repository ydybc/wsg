package web

import (
	"WsgSpider/datadrive"
	"WsgSpider/repositories"
	"WsgSpider/service"
	"encoding/base64"
	"fmt"
	valid "github.com/asaskevich/govalidator"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/mvc"
)
type DataController struct {
	Ctx iris.Context
}
func (c *DataController)GetBasis()mvc.Result{
	//c.Ctx.Header("Access-Control-Allow-Origin","http://localhost:8080")
	return mvc.Response{Object:datadrive.AjaxFront{Status:1,Info:"获取成功",Data:service.FrontEndOutPutBasis()}}
}
func (c *DataController)PostBookshelfBy(login string)mvc.Result{
	if login !=""{
		//var shelflist map([]datadrive.BookShelf)
		shelflist := datadrive.BookShelfList{}
		err:=c.Ctx.ReadJSON(&shelflist)
		if err!=nil{
			return mvc.Response{Object:datadrive.AjaxFront{Status:403,Info:err.Error()}}
		}
		if login =="no"{
			res,err:=datadrive.FindFrontBookShelf(shelflist.List)
			fmt.Println(res,err)
			if err!=nil{
				return mvc.Response{Object:datadrive.AjaxFront{Status:403,Info:err.Error()}}
			}
			if len(res)>0{
				return mvc.Response{Object:datadrive.AjaxFront{Status:200,Info:"获取成功",Data:repositories.ChapterListToBookShelf(res)}}
			}else{
				return mvc.Response{Object:datadrive.AjaxFront{Status:300,Info:"结果为空"}}
			}
		}
	}
	return mvc.Response{Object:datadrive.AjaxFront{Status:404,Info:"nil"}}
}
func (c *DataController)GetListBy(sonIndexId string)mvc.Result{
	//time.Sleep(time.Second*60)
	if valid.IsMongoID(sonIndexId){
		chapterlist,err:=datadrive.FindFrontChapterListById(sonIndexId)
		if err!=nil{
			return mvc.Response{Object:datadrive.AjaxFront{Status:0,Info:err.Error()}}
		}
		return mvc.Response{Object:datadrive.AjaxFront{Status:1,Info:"ok",Data:chapterlist.ListData}}
	}
	return mvc.Response{Object:datadrive.AjaxFront{Status:0,Info:"nil"}}
}
func (c *DataController)GetTestcurlBy(val string)mvc.Result{
	//time.Sleep(time.Second*60)
	decodeBytes, err := base64.StdEncoding.DecodeString(val)
	if err!=nil{
		fmt.Println(err,string(decodeBytes))
		return mvc.Response{Code:404}
	}

	res,err:=repositories.TestCurl(string(decodeBytes))
	if err!=nil{
		fmt.Println(err,string(decodeBytes))
		return mvc.Response{Code:404}
	}
	return mvc.Response{Content:res}
}
func (c *DataController)PostLista()mvc.Result{
	//ids:= c.Ctx.PostValues("")
	postBookId := datadrive.PostBookId{}
	err:=c.Ctx.ReadJSON(&postBookId)
	if err!=nil{
		return mvc.Response{Object:datadrive.AjaxFront{Status:403,Info:err.Error()}}
	}
	//fmt.Println(id);
	if valid.IsMongoID(postBookId.Id){
		chapterlist,err:=datadrive.FindFrontChapterListByBookid(postBookId.Id)
		if postBookId.CName!=""{
			for k,v:=range chapterlist{
				for _,j:=range v.ListData{
					if j.Name == postBookId.CName{
						chapterlist[k].FindChapterName = j.Name
						chapterlist[k].FindChapterId = j.Id
					}
				}
				if chapterlist[k].FindChapterName != postBookId.CName{
					chapterlist[k].LastChapterName = v.ListData[len(v.ListData)-1].Name
					chapterlist[k].LastChapterId = v.ListData[len(v.ListData)-1].Id
				}
				chapterlist[k].ListData = nil
			}
		}
		fmt.Println(chapterlist)
		if err!=nil{
			return mvc.Response{Object:datadrive.AjaxFront{Status:400,Info:err.Error()}}
		}
		return mvc.Response{Object:datadrive.AjaxFront{Status:200,Data:chapterlist}}
	}
	return mvc.Response{Object:datadrive.AjaxFront{Status:404,Info:"nil"}}
}
func (c *DataController)GetClasslistaBy(className string,pageNum,pageLen int)mvc.Result{
	//fmt.Println(className,pageNum,pageLen)
	//time.Sleep(time.Second*60)
	res,err:=datadrive.FindFrontClassListDataByClassName(className,pageNum,pageLen)
	if err!=nil{
		fmt.Println(err)
		return mvc.Response{Object:datadrive.AjaxFront{Status:404,Info:"nil"}}
	}
	return mvc.Response{Object:datadrive.AjaxFront{Status:200,Data:res}}
}
func (c *DataController)GetBookinfolistBy(bookId string)mvc.Result{
	fmt.Println(bookId)
	res,err:=datadrive.FindFrontBookListDataByBookId(bookId)
	if err!=nil{
		fmt.Println(err)
		return mvc.Response{Object:datadrive.AjaxFront{Status:404,Info:"nil"}}
	}
	return mvc.Response{Object:datadrive.AjaxFront{Status:200,Data:res}}
}
func (c *DataController)GetBookinfolist2By(bookId string,pageNum,pageLen int)mvc.Result{
	//time.Sleep(time.Second*60)
	res,err:=datadrive.FindFrontChapterListDataByBookId(bookId,pageNum,pageLen)
	if err!=nil{
		fmt.Println(err)
		return mvc.Response{Object:datadrive.AjaxFront{Status:404,Info:"nil"}}
	}
	return mvc.Response{Object:datadrive.AjaxFront{Status:200,Data:res}}
}
func (c *DataController)GetSearchBy(q string,pageNum,pageLen int)mvc.Result{
	fmt.Println(q,(pageNum-1)*pageLen,pageLen)
	data,err:=datadrive.RediSearchKey(q,(pageNum-1)*pageLen,pageLen)
	if err!=nil{
		fmt.Println(err)
		return mvc.Response{Object: datadrive.AjaxFront{Status: 503,Info: "SearchError"}}
	}
	//data:=datadrive.SearchData{List: doc,Total: t}
	return mvc.Response{Object:datadrive.AjaxFront{Status:200,Data:data}}
	//fmt.Println(datadrive.RedisearchClient,doc,t,err)

}
//func (c *DataController)Get