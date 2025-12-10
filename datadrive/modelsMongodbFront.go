package datadrive

import (
	"fmt"
	"gopkg.in/mgo.v2/bson"
	"math"
)
type PostBookId struct {
	Id string
	CName string
}
type ClassListData struct {
	CurPageData int
	CurPageLen int
	TotalPage int
	TotalSize int
	ClassName string
	List []BookInfo
}
type ClassListDataSon struct {
	Id string
	Name string
	Author string
	Intro string
	Class string
	UsedName []string
	UsedAuthor []string
	UpdateTime string
	CreateTime string
	Cover string
}
type InfoAndListByBook struct{
	Info BookInfo
	List []ChapterList
}
type InfoAndListByChapter struct{
	TotalSize int
	TotalPage int
	CurPageLen int
	Info BookInfo
	List []ChapterList
}
type shelfCondition struct {
}
func FindFrontBookShelf(list []BookShelf)(res []ChapterList,err error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	var idConditionSet []bson.M
	//fmt.Printf("\n%+v\n",list)
	for _,v:=range list{
		idConditionSet = append(idConditionSet,bson.M{"_id":bson.ObjectIdHex(v.SId),"website":v.RN,})
	}
	//fmt.Printf("\n%+v\n",idConditionSet)
	//m := bson.M{"$in":idConditionSet}
	err=c.Find(bson.M{"$or":idConditionSet}).All(&res)
	//fmt.Printf("\n%+v\n",res)
	return res,err
}
func FindFrontChapterListById(id string)(res ChapterList,err error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	err=c.FindId(bson.ObjectIdHex(id)).
		Select(bson.M{
			"_id":0,
		"listdata":1,
		}).One(&res)
	return
}
func FindFrontChapterListByBookid(bookid string)(res []ChapterList,err error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("chapterlist")
	err=c.Find(bson.M{"bookid":bookid}).
		Select(bson.M{
			//"listdata":0,
			"LastChapterData":0,
		}).All(&res)
	return
}
func FindFrontClassListDataByClassName(ClassName string,pageNum,pageLen int)(res ClassListData,err error){
	s := MgoSession.Copy()
	defer s.Close()
	c := s.DB(MongoDbName).C("bookinfo")
	res.TotalSize,err=c.Find(bson.M{"class":ClassName}).Count()
	if err!=nil{
		return
	}
	//totalPage:
	res.TotalPage= int(math.Ceil(float64(res.TotalSize / pageLen)))
	res.CurPageLen=pageLen
	res.ClassName=ClassName
	err=c.Find(bson.M{"class":ClassName}).
		Select(bson.M{
			//"listdata":0,
			"lastchapterdata":0,
		}).
		Sort("-updatatime").
		Skip((pageNum-1)*pageLen).
		Limit(pageLen).
		All(&res.List)
	return
}
func FindFrontBookListDataByBookId(id string)(data InfoAndListByBook,err error){
	//var data InfoAndListByBook
	s:=MgoSession.Copy()
	defer s.Close()
	b:=s.DB(MongoDbName).C("bookinfo")
	err=b.FindId(bson.ObjectIdHex(id)).One(&data.Info)
	if err!=nil{
		return
	}
	c:=s.DB(MongoDbName).C("chapterlist")
	err=c.Find(bson.M{"bookid":id}).Select(bson.M{"listdata":0,"cover":0,"intro":0}).Sort("-updatetime").Limit(1).All(&data.List)
	return
}
func FindFrontChapterListDataByBookId(id string,pageNum,pageLen int)(data InfoAndListByChapter,err error){
	//var data InfoAndListByBook
	s:=MgoSession.Copy()
	defer s.Close()
	if pageNum==1{
		b:=s.DB(MongoDbName).C("bookinfo")
		err=b.FindId(bson.ObjectIdHex(id)).One(&data.Info)
		if err!=nil{
			return
		}
	}
	c:=s.DB(MongoDbName).C("chapterlist")
	data.TotalSize,err=c.Find(bson.M{"bookid":id}).Count()
	if err!=nil{
		return
	}
	//totalPage:
	data.TotalPage= int(math.Ceil(float64(data.TotalSize / pageLen)))
	data.CurPageLen=pageLen
	fmt.Println((pageNum-1)*pageLen,data.TotalPage,data.CurPageLen,pageNum,pageLen)
	err=c.Find(bson.M{"bookid":id}).
		Select(bson.M{"listdata":0,"cover":0,"intro":0}).
		Sort("-updatetime").
		Skip((pageNum-1)*pageLen).
		Limit(pageLen).
		All(&data.List)
	return
}