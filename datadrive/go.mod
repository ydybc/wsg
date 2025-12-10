module WsgSpider/datadrive

go 1.14

require (
    github.com/RediSearch/redisearch-go v1.0.1
	WsgSpider/repositories v0.0.0 // indirect
	WsgSpider/service v0.0.0 // indirect
	WsgSpider/web v0.0.0 // indirect
	github.com/BelieveR44/httpSimple v0.0.0-20190215193611-e1a248bd2f53 // indirect
	github.com/StackExchange/wmi v0.0.0-20190523213315-cbe66965904d // indirect
	github.com/asaskevich/govalidator v0.0.0-20200428143746-21a406dcc535 // indirect
	github.com/cihub/seelog v0.0.0-20170130134532-f561c5e57575 // indirect
	github.com/dchest/captcha v0.0.0-20170622155422-6a29415a8364 // indirect
	github.com/flosch/pongo2 v0.0.0-20200518135938-dfb43dbdc22a // indirect
	github.com/go-ole/go-ole v1.2.4 // indirect
	github.com/go-redis/redis v6.15.8+incompatible // indirect
	github.com/gorilla/schema v1.1.0 // indirect
	github.com/gorilla/securecookie v1.1.1 // indirect
	github.com/iris-contrib/formBinder v5.0.0+incompatible // indirect
	github.com/iris-contrib/middleware/cors v0.0.0-20191219204441-78279b78a367 // indirect
	github.com/iris-contrib/middleware/jwt v0.0.0-20191219204441-78279b78a367 // indirect
	github.com/kataras/iris v11.1.1+incompatible // indirect
	github.com/kataras/iris/v12 v12.1.8 // indirect
	github.com/kataras/neffos v0.0.16 // indirect
	github.com/kirinlabs/HttpRequest v1.0.5 // indirect
	github.com/urfave/cli v1.22.4 // indirect
	gopkg.in/mgo.v2 v2.0.0-20190816093944-a6b53ec6cb22 // indirect
)

replace (
	WsgSpider/datadrive => ../datadrive
	WsgSpider/repositories => ../repositories
	WsgSpider/service => ../service
	WsgSpider/web => ../web
)
