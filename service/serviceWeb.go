package service

import (
	"WsgSpider/datadrive"
	"time"
)

func HandleInfoChapter(all datadrive.InfoBookChapterToMainId) (datadrive.BookInfoAndChapterList) {
	var AllInfo datadrive.BookInfoAndChapterList
	//AllInfo.Info.Id = bson.ObjectIdHex(all.MainId)
	AllInfo.Info.Name = all.GetInfo.Name
	AllInfo.Info.Author = all.GetInfo.Author
	AllInfo.Info.Intro = all.GetInfo.Intro
	AllInfo.Info.Class = all.GetInfo.Class
	AllInfo.Info.Cover = all.GetInfo.Cover
	AllInfo.Info.UpdateTime = time.Now()
	AllInfo.List.Name = all.GetInfo.Name
	AllInfo.List.Author = all.GetInfo.Author
	AllInfo.List.WebSite = all.GetInfo.WebSite
	AllInfo.List.RemoteId = all.GetInfo.RemoteId
	AllInfo.List.ListData = all.GetInfo.ListData
	//AllInfo.List.BookId = all.MainId
	AllInfo.List.BookInfoUrl = MakeUrlToBookInfoUrl(RuleSet[all.GetInfo.WebSite],all.GetInfo.RemoteId)
	AllInfo.List.ChapterListUrl = MakeUrlToChapterListOrChapterContentUrl(RuleSet[all.GetInfo.WebSite],all.GetInfo.RemoteId,"")
	return AllInfo
	// ChapterList struct {
}
