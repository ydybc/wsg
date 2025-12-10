package datadrive

//后台开始
type AjaxInfoData struct {
	Info   string
	Status int
	Url    string
}
type AjaxRuleData struct {
	Info   string
	Status int
	Url    string
	Data interface{}
}
//后台结束
//前台开始
type AjaxFront struct {
	Info   string
	Status int
	Url    string
	Data interface{}
}
type BookShelfList struct {
	List []BookShelf
}
type BookShelf struct {
	MId string	//主ID
	SId	string	//子ID
	RId string //目标站主ID
	RCId string //目标站子ID
	Serial int //子章节序列号
	RN string	//规则名称
	BookName string //书籍名称
	BookAuthor string //书籍名称
	OtherBookName []string
	OtherBookAuthor []string
	ChapterName string
	//LRId string //本地不可变 目标站主ID
	//LCid string //本地不可变 目标站子ID
	//LChapterName string //本地不可变 ChapterName
	UpdateTime int64
	CreateTime int64
}
//前台结束