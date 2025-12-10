package web

import (
	"WsgSpider/datadrive"
)

func ReInfoAjax(info string, status int, url string) datadrive.AjaxInfoData {
	ajaxinfo := datadrive.AjaxInfoData{
		Info:   info,
		Status: status,
		Url:    url,
	}
	return ajaxinfo
}
func ReRuleAjax(info string, status int, url string,data interface{}) datadrive.AjaxRuleData {
	ajaxinfo:=datadrive.AjaxRuleData{
		Info:   info,
		Status: status,
		Url:    url,
		Data:  data,
	}
	return ajaxinfo
}
