package repositories

import (
	"github.com/BelieveR44/httpSimple"
)

var Headers map[string]string
var Cookies map[string]string

func init() {
	Headers = map[string]string{
		//		"Accept":                 "*/*",
		"Accept-Encoding": "gzip, deflate",
		//		"Accept-Language":        "zh-CN,zh;q=0.9",
		//		"AlexaToolbar-ALX_NS_PH": "AlexaToolbar/alx-4.0.3",
		"Connection": "keep-alive",
		//"Origin":     "https://doupocangqiong1.com",
		//"Host":                   "chapter2.zhuishushenqi.com",
		//"Origin":                 "http://m.zhuishushenqi.com",
		//"Referer":                "http://m.zhuishushenqi.com/book/5be2928a9074f627c600d516/22",
		//"User-Agent":             "Mozilla/5.0 (Linux; Android 5.0; SM-G900P Build/LRX21T) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/72.0.3626.96 Mobile Safari/537.36",
		"Content-Type": "application/x-www-form-urlencoded; charset=UTF-8",
		"User-Agent":   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/72.0.3626.119 Safari/537.36",
	}
	Cookies = make(map[string]string)
}
func Get(url string, headers, cookies map[string]string, timeout int) (newbyte []byte, err error) {
	newbyte, err = httpSimple.SGet(url, nil, headers, cookies, timeout)
	return
}
