package datadrive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

type SpiderRule struct {
	Id                      string   `toml:"Id"`
	DbName                  string   `toml:"Db"`
	IsOn                    bool     `toml:"IsOn"`
	Model                   int      `toml:"Model"`
	SSL                     bool     `toml:"SSL"`
	Encrypt                 string   `toml:"Encrypt"`
	RootUrl                 string   `toml:"RootUrl"`
	IndexesUrl              []string `toml:"IndexesUrl"`
	IndexesId               string   `toml:"IndexesId"`
	IdSets                  string   `toml:"IdSets"`
	IdLoopSleep             int      `toml:"IdLoopSleep"`
	BookInfoUrl             string   `toml:"BookInfoUrl"`
	BookInfoSleep           int      `toml:"BookInfoSleep"`
	Name                    string   `toml:"Name"`
	ReName                  string   `toml:"ReName"`
	Author                  string   `toml:"Author"`
	ReAuthor                string   `toml:"ReAuthor"`
	Intro                   string   `toml:"Intro"`
	ReIntro                 string   `toml:"ReIntro"`
	Class                   string   `toml:"Class"`
	ReClass                 string   `toml:"ReClass"`
	Img                     string   `toml:"Img"`
	ReImg                   string   `toml:"ReImg"`
	DefaultImg              string   `toml:"DefaultImg"`
	BookChapterListUrl      string   `toml:"BookChapterListUrl"`
	BookChapterListSleep    int      `toml:"BookChapterListSleep"`
	BookChapterListBlock    string   `toml:"BookChapterListBlock"`
	ReBookChapterListBlock  string   `toml:"ReBookChapterListBlock"`
	BookChapterId           string   `toml:"BookChapterId"`
	ReBookChapterId         string   `toml:"ReBookChapterId"`
	BookChapterName         string   `toml:"BookChapterName"`
	ReBookChapterName       string   `toml:"ReBookChapterName"`
	ContrastLastChapter     int      `toml:"ContrastLastChapter"`
	BookChapterUrl          string   `toml:"BookChapterUrl"`
	BookChapterSleep        int      `toml:"BookChapterSleep"`
	BookChapterContent      string   `toml:"BookChapterContent"`
	FrontBookChapterContent string   `toml:"FrontBookChapterContent"`
	ReBookChapterContent    string   `toml:"ReBookChapterContent"`
}
type SpiderStatus struct {
	Switch       bool
	Verification bool
}
type SpiderStatusWeb struct {
	Status SpiderStatus
	Info   string
}
type InfoBookChapter struct {
	Name              string
	Author            string
	Cover             string
	Intro             string
	Class             string
	WebSite           string
	BookId            string
	RemoteId          string
	BookInfoUrl       string
	ChapterListUrl    string
	ListData          []Chapter
	ChapterContentUrl string
	ChapterContent    string
}
type InfoBookChapterToMainId struct {
	MainId  string
	GetInfo InfoBookChapter
}
type IdAndBookInfo struct {
	Id   string
	Data BookInfo
}
type IdAndChapterList struct {
	Id   string
	Data ChapterList
}
type MainConfig struct {
	Open        int    `toml:"Open"`
	OpenSess    string `toml:"OpenSess"`
	IpAddr      string `toml:"IpAddr"`
	RuleDir     string `toml:"RuleDir"`
	RuleNameSet string `toml:"RuleNameSet"`
	LogConfig   string `toml:"LogConfig"`
	HttpTimeOut int    `toml:"HttpTimeOut"`
	MainAddr    string `toml:"MainAddr"`
	MainPort    string `toml:"MainPort"`
	SpiderRun   bool   `toml:"SpiderRun"`
	SpiderAuto  bool   `toml:"SpiderAuto"`
	IpValid bool `toml:"IpValid"`
	Mongodb     MongodbConfig
	Redis       RedisConfig
	Manager     ManagerConfig
	Web         WebConfig
	Redisearch	RedisearchConfig
}
type MongodbConfig struct {
	DbUrl   string `toml:"DbUrl"`
	DbName  string `toml:"DbName"`
	DbUser  string `toml:"DbUser"`
	DbPass  string `toml:"DbPass"`
	DbTable string `toml:"DbTable"`
}
type WebConfig struct {
	Open       bool   `toml:"Open"`
	Addr       string `toml:"Addr"`
	Port       string `toml:"Port"`
	DomainName string `toml:"DomainName"`
	Tls        bool   `toml:"Tls"`
	Path       string `toml:"Path"`
	PathSon		string `toml:"PathSon"`
}
type ManagerConfig struct {
	Open           bool   `toml:"Open"`
	Addr           string `toml:"Addr"`
	Port           string `toml:"Port"`
	Path           string `toml:"Path"`
	Authentication int    `toml:"Authentication"` //代表验证方式
	KeySeed        string `toml:"KeySeed"`        //KEY种子
	RootName       string `toml:"RootName"`
	RootPass       string `toml:"RootPass"`
}
type RedisConfig struct {
	Addr       string   `toml:"Addr"`
	Pass       string   `toml:"Pass"`
	SessDb     int      `toml:"SessDb"`
	SessExpiry duration `toml:"SessExpiry"`
	BookDb     int      `toml:"BookDb"`
	BookExpiry duration `toml:"BookExpiry"`
	Tag        string   `toml:"Tag"`
}
type RedisearchConfig struct {
	Addr       string   `toml:"Addr"`
	Index       string   `toml:"Index"`
}

type duration struct {
	time.Duration
}
type AdminToken struct {
	Id            string
	Ip            string
	Check         string
	User          string
	LastLoginTime time.Time
}
type AllError struct {
	UserNil                error
	UserInfoNotAlike       error
	UserLoginSessionExpire error
	UserIdError            error
	IpInconformity         error
}

var RulErr map[string]error
var AE AllError
var SupremeLeader string = "root"
var MainDir string

func init() {
	AE.UserNil = errors.New("UserNil")
	AE.UserIdError = errors.New("UserIdError")
	AE.UserInfoNotAlike = errors.New("UserInfoNotAlike")
	AE.UserLoginSessionExpire = errors.New("UserLoginSessionExpire")
	AE.IpInconformity = errors.New("IpInconformity")
	RulErr = make(map[string]error)
	RulErr["IndexesUrl"] = errors.New("IndexesUrl is empty")
}
func (d *duration) UnmarshalText(text []byte) error {
	var err error
	d.Duration, err = time.ParseDuration(string(text))
	return err
}

//获取当前运行目录
func GetExecutePath() string {
	dir, _ := os.Executable()
	exPath := filepath.Dir(dir)
	return exPath
}

////////////////解析toml////////////
func GetMainConfig(configDir string) (Conf MainConfig, err error) {
	if _, err := toml.DecodeFile(configDir, &Conf); err != nil {
		return Conf, err

	}
	return Conf, nil
}
func GetRuleConfig(configDir string) (Rule SpiderRule, err error) {
	if _, err := toml.DecodeFile(configDir, &Rule); err != nil {
		return Rule, err
	}
	return Rule, nil
}

//逐行写入字符串到文件中
func WriteTomlFileAll(name string, content []string) error {
	fileObj, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer fileObj.Close()
	//if _,err := fileObj.WriteString(content);err == nil {
	//	fmt.Println("Successful writing to the file with os.OpenFile and *File.WriteString method.",content)
	//}
	for _, v := range content {
		fmt.Fprintln(fileObj, v)
	}
	return nil
}

//spiderrule 结构体转换为字符串集合
func HandleRuleTomlStructToSlice(rule SpiderRule) []string {
	t := reflect.TypeOf(rule)
	v := reflect.ValueOf(rule)
	strSlice := InitMainRuleBasics()
	var strval string
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		//fmt.Printf("[%v]\n",f.Kind())
		strval = ""
		switch f.Kind() {
		case reflect.String:
			strval = fmt.Sprintf("%s = %s", t.Field(i).Name, strconv.Quote(f.String()))
		case reflect.Int:
			strval = fmt.Sprintf("%s = %d", t.Field(i).Name, f.Int())
		case reflect.Slice:
			for i := 0; i < f.Len(); i++ {
				if strval == "" {
					strval = fmt.Sprintf("%s", strconv.Quote(f.Index(i).String()))
				} else {
					strval = fmt.Sprintf("%s,%s", strval, strconv.Quote(f.Index(i).String()))
				}
			}
			strval = fmt.Sprintf("%s = [%s]", t.Field(i).Name, strval)
		case reflect.Bool:
			strval = fmt.Sprintf("%s = %t", t.Field(i).Name, f.Bool())
		}
		strSlice = append(strSlice, strval)
	}
	return strSlice
}
func InitMainRuleBasics() []string {
	return []string{"##############",
		"# 可用变量",
		"# {BookId_DividedBy1000} BookId除以1000",
		"# {BookId} 书籍Id",
		"# {ChapterId} 章节ID",
		"##############",
	}
}

//获取指定目录下所有的toml文件 包括子目录
func GetFileName(dir string) []string {
	var s []string
	filepath.Walk(dir,
		func(path string, f os.FileInfo, err error) error {
			if f == nil {
				return err
			}
			if f.IsDir() {
				return nil
			}
			if strings.Contains(f.Name(), ".toml") {
				s = append(s, strings.Replace(f.Name(), ".toml", "", -1))
			}
			return nil
		})
	return s
}

//加载ison为true 的规则 进行初始化
func LoadRules(configDir, ruleDir string) map[string]SpiderRule {
	RuleSet := make(map[string]SpiderRule)
	RuleDirs := GetFileName(configDir + "/" + ruleDir)
	for _, v := range RuleDirs {
		dir := fmt.Sprintf("%s/%s/%s.toml", configDir, ruleDir, v)

		RuleConf, err := GetRuleConfig(dir)
		if err != nil {
			panic(err)
		}
		if RuleConf.IsOn == true {
			RuleSet[v] = RuleConf
		}
	}
	return RuleSet
}
//判断文件是否存在
func fileIsExist(path string) bool {
	_, err := os.Lstat(path)
	return !os.IsNotExist(err)
}
func InitFileCheck(path string) error {
	if !fileIsExist(path+"/wsg"){
		_,err:=CreateUser2Admin()
		if err!=nil{
			return err
		}
		f,err := os.Create(path+"/wsg")
		defer f.Close()
		if err !=nil {
			return err
		} else {
			_,err=f.Write([]byte(""))
			if err!=nil{
				return err
			}
		}
		return nil
	}else{
		return nil
	}
}