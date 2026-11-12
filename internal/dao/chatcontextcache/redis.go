package chatcache

import (
	"context"
	"errors"
	"net/http"
	"qqbot/internal/model"
	"strconv"

	"github.com/Lqingzhe/go-common-tool/commondao"
	newerror "github.com/Lqingzhe/go-common-tool/error"
)

func idToKey(sessionID int64, isPrivate bool) string {
	stringID := strconv.FormatInt(sessionID, 10)
	if isPrivate {
		return "1" + stringID
	} else {
		return "2" + stringID
	}
}
func keyToID(key string) (sessionID int64, isPrivate bool, err error) {
	if key == "" {
		return 0, false, newerror.MakeError(newerror.CodeInternalError, errors.New("Redis Key Is ' '"), newerror.LevelError)
	}
	b := []byte(key)
	if b[0] == '1' {
		isPrivate = true
	} else if b[0] == '2' {
		isPrivate = false
	} else {
		return 0, false, newerror.MakeError(newerror.CodeInternalError, errors.New("Redis Key Is Invalid"), newerror.LevelError)
	}
	sessionString := b[1:]
	sessionID, err = strconv.ParseInt(string(sessionString), 10, 64)
	if err != nil {
		return 0, false, newerror.MakeError(newerror.CodeInternalError, err, newerror.LevelError)
	}
	return sessionID, isPrivate, nil
}

func (i *ContextInfo) GetDB(ctx context.Context, dbContext commondao.DBContextInterface[model.DBContext]) (gotInfo *ContextInfo, exist bool, err error) {
	DBContext := dbContext.GetClient().Redis
	result := DBContext.Client.HGetAll(ctx, idToKey(i.SessionID, i.IsPrivate))
	if result.Err() != nil {
		return nil, false, newerror.MakeError(newerror.CodeDatabaseError, result.Err(), newerror.LevelError).SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	m := result.Val()
	rawData, ok := m["data"]
	if !ok {
		return nil, false, nil
	}
	i.GotInfo.Data = []byte(rawData)
	rawLastMessageID, ok := m["last_message_id"]
	if !ok {
		return nil, false, nil
	}
	i.GotInfo.LastMessageID, _ = strconv.ParseInt(string(rawLastMessageID), 10, 64)
	i.GotInfo.SessionID = i.SessionID
	i.GotInfo.IsPrivate = i.IsPrivate
	return gotInfo, true, nil
}
func (i *ContextInfo) SetDB(ctx context.Context, dbContext commondao.DBContextInterface[model.DBContext]) (err error) {
	DBContext := dbContext.GetClient().Redis
	result := DBContext.Script[model.HSETEX].Run(ctx, DBContext.Client, []string{idToKey(i.SessionID, i.IsPrivate)}, []any{DBContext.CacheTime.Seconds(), "data", i.Data, "last_message_id", i.LastMessageID})
	if result.Err() != nil {
		return newerror.MakeError(newerror.CodeDatabaseError, result.Err(), newerror.LevelError).SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return nil
}
func (i *ContextInfo) DeleteDB(ctx context.Context, dbContext commondao.DBContextInterface[model.DBContext]) (err error) {
	DBContext := dbContext.GetClient().Redis
	result := DBContext.Client.Del(ctx, idToKey(i.SessionID, i.IsPrivate))
	if result.Err() != nil {
		return newerror.MakeError(newerror.CodeDatabaseError, result.Err(), newerror.LevelError).SetHttpError(http.StatusInternalServerError, "Internal Error")
	}
	return nil
}
func (i *ContextInfo) UpdateDB(ctx context.Context, dbContext commondao.DBContextInterface[model.DBContext]) (exist bool, err error) {
	return false, newerror.MakeError(newerror.CodeInternalError, errors.New("Update Is Not Useful"), newerror.LevelError).SetHttpError(http.StatusInternalServerError, "Internal Error")
}
