package datadrive

import (
	"encoding/json"
	//	"fmt"
	"time"

	"github.com/go-redis/redis"
)

var (
	Redis    RedisConfig
	RedisNil = redis.Nil
)

func RedisNewDB(db int) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     Redis.Addr,
		Password: Redis.Pass, // no password set
		DB:       db,         // use default DB
	})
	_, err := client.Ping().Result()
	return client, err
}
func SessSet(user UserSession, times time.Duration) error {
	client, err := RedisNewDB(Redis.SessDb)
	if err != nil {
		return redis.Nil
	}
	defer client.Close()
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}
	value := Redis.Tag + "sess_" + user.Id_
	err = client.Set(value, data, times).Err()
	return err
}
func SessGet(Id_ string) (UserSession, error) {
	var user UserSession
	client, err := RedisNewDB(Redis.SessDb)
	if err != nil {
		return user, redis.Nil
	}
	defer client.Close()
	value := Redis.Tag + "sess_" + Id_
	userJson, err := client.Get(value).Result()
	if err == redis.Nil {
		return user, err
	} else if err != nil {
		return user, err
	} else {
		err = json.Unmarshal([]byte(userJson), &user)
	}
	return user, err
}
func SessDel(Id_ string) error {
	client, err := RedisNewDB(Redis.SessDb)
	if err != nil {
		return redis.Nil
	}
	defer client.Close()
	value := Redis.Tag + "sess_" + Id_
	err = client.Del(value).Err()
	return err
}
