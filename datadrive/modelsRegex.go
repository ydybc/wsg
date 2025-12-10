package datadrive

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	//	"fmt"
	"regexp"
)

//indexid集
type ListId struct {
	Id []string
}

//书籍信息

//indexsID集正则匹配获取
func (rule SpiderRule) GetListId(str []byte) (IdSet ListId, err error) {
	//创建正则
	var re = regexp.MustCompile(rule.IndexesId)
	all := re.FindAllSubmatch(str, -1)
	//判断是否匹配到结果
	if len(all) > 0 {
		for i := 0; i < len(all); i++ {
			//fmt.Printf("%d: %s\n", i, all[i][1])
			IdSet.Id = append(IdSet.Id, string(all[i][1]))
		}
		//判断indexs ID是否为空
		if len(IdSet.Id) > 1 {
			return IdSet, nil
		} else {
			return IdSet, errors.New("Indexes Id list empty")
		}

	} else {
		return IdSet, errors.New("IndexesUrl match results empty")
	}
	//	for i := 0; i < len(all); i++ {
	//		fmt.Println("--------------")
	//		child := all[i]
	//		for i := 0; i < len(child); i++ {
	//			fmt.Printf("%d: %s\n", i, child[i])
	//		}
	//	}
}
func (rule SpiderRule) MatchChapterContent(str []byte)(string,error){
	res,err:=obtainData(string(str),rule.BookChapterContent,rule.ReBookChapterContent)
	return res,err
}
//匹配书籍信息
func (rule SpiderRule) MatchBookInfo(str []byte) (book BookInfo, err error) {
	str_string := string(str)
	//获取
	name, err := obtainData(str_string, rule.Name, rule.ReName)
	if err != nil {
		return book, errors.New(fmt.Sprintf("Name:%s", err))
	}
	book.Name = name

	author, err := obtainData(str_string, rule.Author, rule.ReAuthor)
	if err != nil {
		return book, errors.New(fmt.Sprintf("Author:%s", err))
	}
	book.Author = author
	intro, err := obtainData(str_string, rule.Intro, rule.ReIntro)
	if err != nil {
		return book, errors.New(fmt.Sprintf("Intro:%s", err))
	}
	book.Intro = intro
	class, err := obtainData(str_string, rule.Class, rule.ReClass)
	if err != nil {
		return book, errors.New(fmt.Sprintf("Class:%s", err))
	}
	book.Class = class
	cover, err := obtainData(str_string, rule.Img, rule.ReImg)
	if err != nil {
		return book, errors.New(fmt.Sprintf("Cover:%s", err))
	}
	//fmt.Println(cover,rule.RootUrl,fixUrl(rule.RootUrl,cover))
	book.Cover = fixUrl(rule.RootUrl,cover)
	return book, nil
	//book.Name
}

//匹配章节列表信息
func (rule SpiderRule) MatchBookChapterList(str []byte) (list ChapterList, err error) {
	//获取章节列表所在块
	listBlock, err := obtainData(string(str), rule.BookChapterListBlock, rule.ReBookChapterListBlock)
	if err != nil {
		return list, errors.New(fmt.Sprintf("BookChapterListBlock:%s", err))
	}
	//fmt.Println("+++++name:" + rule.BookChapterName + ",id:" + rule.BookChapterId + "+++++")
	//获取列表所有章节名称
	listName, err := obtainDataAll(listBlock, rule.BookChapterName, rule.ReBookChapterName)
	if err != nil {
		return list, err
	}
	//获取列表所有章节ID
	listId, err := obtainDataAll(listBlock, rule.BookChapterId, rule.ReBookChapterId)
	if err != nil {
		return list, err
	}
	//fmt.Printf("%+v %t", rule.ContrastLastChapter, rule.ContrastLastChapter)
	//	//整理所有章节
	if len(listName) != len(listId) && len(listName)>0&& len(listId)>0{
		return list,errors.New("not equal Number to ListName and Listid")
	}
	for k, _ := range listName {
		list.ListData = append(list.ListData, Chapter{k,listName[k], listId[k], "",""})
		//填充lastchapter
		if k >= len(listName)-rule.ContrastLastChapter {
			list.LastChapterData = append(list.LastChapterData, Chapter{k,listName[k], listId[k], "",""})
		}
	}
	//fmt.Println(list)
	return list, err
}
func obtainDataAll(str string, mainReg string, reString string) ([]string, error) {
	var resAll []string
	//fmt.Println(mainReg)
	var re = regexp.MustCompile(mainReg)
	all := re.FindAllStringSubmatch(str, -1)
	//判断是否匹配到结果
	if len(all) > 0 {
		for i := 0; i < len(all); i++ {
			//替换规则为空则直接返回
			if reString != "" {
				//关键字分割
				regSet := strings.Split(reString, "{分割}")
				for _, reg := range regSet {
					//关键字分割
					replace := strings.Split(reg, "{替换}")
					if len(replace) >= 2 {
						data := replace_str(all[i][1], replace[0], replace[1])
						resAll = append(resAll, data)
					}
				}
			}
			resAll = append(resAll, all[i][1])
		}
		//判断indexs ID是否为空
		if len(resAll) > 1 {
			return resAll, nil
		} else {
			return resAll, errors.New("listchapter Id list empty")
		}
	} else {
		return resAll, errors.New("listchapter match results empty")
	}
}

//通过响应规则获取内容
func obtainData(str string, mainReg string, reString string) (data string, err error) {
	data, err = match_str(str, mainReg)
	if err != nil {
		return data, err
	}
	//替换规则为空则直接返回
	if reString != "" {
		//关键字分割
		regSet := strings.Split(reString, "{分割}")
		for _, reg := range regSet {
			//关键字分割
			replace := strings.Split(reg, "{替换}")
			if len(replace) >= 2 {
				data = replace_str(data, replace[0], replace[1])
			}
		}
	}
	return
}
func fixUrl(href, base string) (string) {
	uri, err := url.Parse(href)
	if err != nil {
		return ""
	}
	baseUrl, err := url.Parse(base)
	if err != nil {
		return ""
	}
	uri = uri.ResolveReference(baseUrl)
	return uri.String()
}
//正则匹配内容 返回[1]
func match_str(str string, reg string) (val string, err error) {
	var re = regexp.MustCompile(reg)
	res := re.FindStringSubmatch(str)
	if len(res) >= 2 {
		return res[1], nil
	}
	return "", errors.New("正则并未匹配到内容")
}

//正则替换内容 返回替换后内容
func replace_str(str string, reg string, reString string) (val string) {
	var re = regexp.MustCompile(reg)
	val = re.ReplaceAllString(str, reString)
	return val
}
