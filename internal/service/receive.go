package service

import (
	"context"
	"demo/internal/model"
	"demo/internal/tool"
	newerror "demo/pkg/error"
	newlog "demo/pkg/log"
	"errors"
	"time"
)

func (s *Service) Run(config *model.Config) {
	s.config = config
	l := config.ResponserList
	p := make([]int64, 0, len(l))
	g := make([]int64, 0, len(l))
	for _, info := range l {
		if info.IsPrivate {
			p = append(p, info.QQid)
		} else {
			g = append(g, info.QQid)
		}
	}
}
func (s *Service) DistributeMessage(logger newlog.Logger, traceID string, oneBotResp *model.OneBotResp) {
	if oneBotResp.Echo != "" || oneBotResp.Status != "" {
		s.logCh <- logger.AddOperation("API Response").AddTraceID(oneBotResp.Echo + " DistributeMessage1").AddLevel(newerror.LevelInfo)
		return
	}
	var err error
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.config.Service.TimeoutSec)*time.Second)
	ctx = context.WithValue(ctx, "trace_id", traceID)
	defer cancel()
	switch oneBotResp.PostType {
	case model.MessagePos:
		switch oneBotResp.MessageType {
		case model.PrivateMsg:
			if !s.IsInPrivateList(oneBotResp.UserID) {
				return
			}
			key := tool.GetRoutKet(model.MessagePos.String(), model.PrivateMsg.String())
			err = s.Do(ctx, key, &oneBotResp.Event)
		case model.GroupMsg:
			if !s.IsInGroupList(oneBotResp.GroupID) {
				return
			}
			key := tool.GetRoutKet(model.MessagePos.String(), model.GroupMsg.String())
			err = s.Do(ctx, key, &oneBotResp.Event)
		default:
			s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("Unknown MessageType: "+oneBotResp.MessageType.String()), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelError)
			return
		}
	case model.NoticePos:
		switch oneBotResp.NoticeType {
		case model.NotifyNt:
			switch oneBotResp.SubType {
			case model.NotifyNt_Poke:
			case model.NotifyNt_Honor:
			case model.NotifyNt_LuckyKing:
			case model.NotifyNt_InputStatus:
			default:
				s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("NoticeType: "+oneBotResp.NoticeType.String()+" unknown SubType: "+oneBotResp.SubType.String()), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelError)
				return
			}
		case model.EssenceNt:
			switch oneBotResp.SubType {
			case model.EssenceNt_Add:
			case model.EssenceNt_Delete:
			default:
				s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("NoticeType: "+oneBotResp.NoticeType.String()+" unknown SubType: "+oneBotResp.SubType.String()), newerror.CodeParamValueInvalid).AddTraceID(oneBotResp.Echo).AddLevel(newerror.LevelInfo)
				return
			}
		case model.ClientStatusNt:
		case model.OfflineFileNt:
		case model.GroupCardNt:
		case model.FriendRecallNt:
		case model.GroupRecallNt:
		case model.FriendAddNt:
		case model.GroupBanNt:
			switch oneBotResp.SubType {
			case model.GroupBan_Ban:
			case model.GroupBan_ListBan:
			default:
				s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("NoticeType: "+oneBotResp.NoticeType.String()+" unknown SubType: "+oneBotResp.SubType.String()), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelError)
				return
			}
		case model.GroupIncreaseNt:
		case model.GroupDecreaseNt:
			switch oneBotResp.SubType {
			case model.GroupDecrease_KickMe:
			case model.GroupDecrease_Kick:
			case model.GroupDecrease_Leave:
			default:
				s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("NoticeType: "+oneBotResp.NoticeType.String()+" unknown SubType: "+oneBotResp.SubType.String()), newerror.CodeParamValueInvalid).AddTraceID(oneBotResp.Echo).AddLevel(newerror.LevelInfo)
				return
			}
		case model.GroupAdminNt:
			switch oneBotResp.SubType {
			case model.GroupAdmin_Set:
			case model.GroupAdmin_Unset:
			default:
				s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("NoticeType: "+oneBotResp.NoticeType.String()+" unknown SubType: "+oneBotResp.SubType.String()), newerror.CodeParamValueInvalid).AddTraceID(oneBotResp.Echo).AddLevel(newerror.LevelInfo)
				return
			}
		case model.GroupUploadNt:
		default:
			s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("Unknown NoticeType: "+oneBotResp.NoticeType.String()), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelError)
			return
		}
	case model.RequestPos:
		switch oneBotResp.RequestType {
		case model.FriendReq:
		case model.GroupReq:
			switch oneBotResp.SubType {
			case model.GroupReq_Add:
			case model.GroupReq_Invite:
			default:
				s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("RequestType: "+oneBotResp.RequestType.String()+" unknown SubType: "+oneBotResp.SubType.String()), newerror.CodeParamValueInvalid).AddTraceID(oneBotResp.Echo).AddLevel(newerror.LevelInfo)
				return
			}
		default:
			s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("Unknown RequestType: "+oneBotResp.RequestType.String()), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelError)
			return
		}
	case model.MetaEventPos:
		switch oneBotResp.MetaEventType {
		case model.LifeCycleME:
			switch oneBotResp.SubType {
			case model.LifeCycleME_Connect:
			case model.LifeCycleME_Disable:
			case model.LifeCycleME_Enable:
			default:
				s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("MetaEventType: "+oneBotResp.MetaEventType.String()+" unknown SubType: "+oneBotResp.SubType.String()), newerror.CodeParamValueInvalid).AddTraceID(oneBotResp.Echo).AddLevel(newerror.LevelInfo)
				return
			}
		case model.HeartBeatME:
		default:
			s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("Unknown MetaEventType: "+oneBotResp.MetaEventType.String()), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelError)
			return
		}
	default:
		s.logCh <- logger.AddOperation("Handle Message").AddError(errors.New("Unknown PostType: "+oneBotResp.PostType.String()), newerror.CodeParamValueInvalid).AddLevel(newerror.LevelError)
		return
	}
	if err != nil {
		err2 := newerror.TranslateError(err)
		s.logCh <- logger.AddOperation("Handle Message").
			AddError(err2, err2.StatusCode).
			AddLevel(err2.LogLevel)
		return
	}
}
