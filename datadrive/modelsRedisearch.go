package datadrive

import (
	"fmt"
	"github.com/RediSearch/redisearch-go/redisearch"
	"math"
	"strconv"
)

type SearchData struct {
	List []SearchDoc `json:"list"`
	//Total int	`json:"total"`
	TotalPage int
	TotalSize int
}
type SearchDoc struct {
	Id string
	Data map[string]interface{}
}
var RedisearchClient *redisearch.Client
func IndexAutoWork(config RedisearchConfig){
	RedisearchClient  = redisearch.NewClient(config.Addr, config.Index)
}
func RediSearchKey(key string,offset,num int)(SearchData,error){
	data:=SearchData{}
	docs, total, err := RedisearchClient.Search(redisearch.NewQuery(key).
		Limit(offset, num).
		SetReturnFields("name","author","intro","class","updatetime").
		SetLanguage("chinese"))
	if err!=nil{
		return  data,err
	}
	if total>0{
		for _,v:=range  docs{
			data.List = append(data.List,SearchDoc{Id: v.Id,Data: v.Properties})
		}
		data.TotalSize=total
	}
	TotalSizestring:=strconv.Itoa(data.TotalSize)
	numstring:=strconv.Itoa(num)
	TotalSizefloat,_ := strconv.ParseFloat(TotalSizestring,64)
	numfloat,_ := strconv.ParseFloat(numstring,64)
	ceil:=math.Ceil(TotalSizefloat/numfloat)
	pagestring := strconv.FormatFloat(ceil, 'f', -1, 64)
	pageint,_:=strconv.Atoi(pagestring)
	fT:=float64(data.TotalSize)/float64(num)
	v2:=math.Ceil(fT)
	fmt.Printf("\n---------%v\n",fT)
	data.TotalPage =pageint
	fmt.Printf("---------%v -- %v --%v - %v -- %v --%v--%v",v2,int(v2),TotalSizefloat,numfloat,ceil,pagestring,pageint)
	return data,nil


}