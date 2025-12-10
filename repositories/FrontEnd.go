package repositories

import (
	"WsgSpider/datadrive"
)
type CurlTest struct{
	TestUrl string
}
//整理子索引与章节相关信息 返还给前端
func ChapterListToBookShelf(c []datadrive.ChapterList) (b []datadrive.BookShelf) {
	var chapter datadrive.Chapter
	for _, v := range c {
		if len(v.ListData) > 0 {
			chapter = v.ListData[len(v.ListData)-1]
		}
		cc := datadrive.BookShelf{
			MId:             v.BookId,
			SId:             v.Id.Hex(),
			RId:             v.RemoteId,
			RCId:			chapter.Id,
			Serial:			len(v.ListData)-1,
			RN:              v.WebSite,
			BookName:        v.Name,
			BookAuthor:      v.Author,
			ChapterName:     chapter.Name,
			UpdateTime:      v.UpdateTime.Unix(),
			CreateTime:      v.CreateTime.Unix(),
			OtherBookName:   v.UsedName,
			OtherBookAuthor: v.UsedAuthor,
		}
		b = append(b, cc)
	}
	return b
}
func TestCurl(url string)([]byte,error){
	resBookInfoContent,err := Get(url, Headers, Cookies, 30000)
	return resBookInfoContent,err
}
