package service

import (
	"WsgSpider/datadrive"
	"strings"
)

func FrontEndOutPutBasis()datadrive.FrontBasis{
	var murl string
	ruleInfo := make(map[string]datadrive.FrontRuleInfo)
	for key,rule:=range RuleSet {
		burl:=strings.Replace(rule.BookInfoUrl,"{BookId}", "{gwB}", -1)
		curl:=strings.Replace(
			strings.Replace(
			strings.Replace(rule.BookChapterUrl,"{BookId}","{gwB}",-1),
			"{ChapterId}","{gwC}",-1),
			"{BookId_DividedBy1000}","{gwD}",-1)
		if rule.IsOn{
			ruleInfo[key]=datadrive.FrontRuleInfo{
				Name:key,
				BUrl:burl,
				CUrl:curl,
				CReg:rule.FrontBookChapterContent,
			}
		}
	}
	if Conf.Web.Port=="80"||Conf.Web.Port==""{
		murl = "http://"+Conf.Web.Addr
	}else if Conf.Web.Port=="443"{
		murl = "https://"+Conf.Web.Addr
	}else{
		murl = "http://"+Conf.Web.Addr+":"+Conf.Web.Port
	}
	return datadrive.FrontBasis{
		Version:"1",
		//MUrl:Conf.Web.Addr + ":" + Conf.Web.Port,
		MUrl:murl,
		DirS:Conf.Web.PathSon,
		DirM:Conf.Web.Path,
		Rule:ruleInfo,
	}
}

