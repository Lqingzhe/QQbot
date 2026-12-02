package chatcontextdb

import (
	"context"
	"qqbot/internal/dao"
	"qqbot/internal/model"
	"testing"
	"time"

	"github.com/Lqingzhe/go-common-tool/commondao"
)

var dbContext *dao.DBContext

func init() {
	Config := &model.Config{
		Dao: model.DBConfig{
			PgConfig: model.PgVectorConfig{
				Username:          "root",
				Password:          "123456",
				Host:              "127.0.0.1",
				Port:              "5431",
				MessageCreateList: 100,
				MemoryLimit:       50,
			},
			RedisConfig: model.RedisConfig{
				Host:      "127.0.0.1",
				Port:      "6379",
				Password:  "123456",
				CacheTime: 5 * time.Minute,
			},
		},
	} //想啥呢，本地测试库的密码我还能用到生产库上？
	dbContext2, err := dao.NewDBContext(Config)
	if err != nil {
		panic(err)
	}
	dbContext = dbContext2
}
func Test_GetMiss(t *testing.T) {
	data := NewContextInfo().GetPrivateData(114514)
	_, exist, err := commondao.Get(context.Background(), dbContext, data)
	if err != nil {
		t.Error(err)
	}
	if exist {
		t.Error("Exist Is True, Not False")
	}
	t.Log(data.GotInfo)
	t.Log("Exist Is False, Success")
}
