# ontbot11协议的消息构建
构建消息分为4步
1. 构建[]*model.MessageSegment
2. 构建model.Message(一条消息只包含一个Message)
3. 将model.Message序列化为[]byte
4. 将[]byte封装为model.WebsocketMessage

不用担心，官方基本都封装了对应的工具函数，只需按照下面的教程就行
## 构建`*model.MessageSegment`
以下的工具只返回*model.MessageSegment

ps:不完全，比如语言之类的，欢迎补充

| 函数签名                                                             | 用处                 |
|----------------------------------------------------------------------|----------------------|
| func MakeAtMessageSegment    (atQQID int64) *model.MessageSegmen     | at某个人，仅群聊可用 |
| func MakeAllAtMessageSegment () *model.MessageSegment                | at所有人，仅群聊可用 |
| func MakeReplyMessageSegment (messageID int64) *model.MessageSegment | 回复前面的某条消息   |
| func MakeTextMessageSegment  (message string) *model.MessageSegment  | 正常的文本类消息     |
| func MakeFaceMessageSegment  (faceID int64) *model.MessageSegment    | qq官方表情           |
| func MakeImageMessageSegment (url string) *model.MessageSegment      | 发送图片             |

## 构建`model.Message`
同理，还是有官方的工具，这次是全的（大概）

**注意：requestID用于链路追踪，请传入ctx中的`trace_id`**

| 函数签名                                                                                                         | 用处           |
|------------------------------------------------------------------------------------------------------------------|----------------|
| func MakePrivateMessage(goalUserID int64, requestID string, message []*model.MessageSegment) model.Message       | 发送私聊消息   |
| func MakeGroupMessage(groupID int64, requestID string, message []*model.MessageSegment) model.Message            | 发送群聊消息   |
| func MakeSetGroupBanMessage(goalUserID int64, groupID int64, requestID string,banTimeSecond int64) model.Message | 群聊禁言某人   |
| func MakeReleaseGroupBanMessage(goalUserID int64, groupID int64, requestID string) model.Message                 | 解除某人的禁言 |
| func MakeSetGroupWholeBan(groupID int64, requestID string) model.Message                                         | 群聊全体禁言   |
| func MakeReleaseGroupWholeBan(groupID int64, requestID string) model.Message                                     | 全体解除禁言   |
| func MakeGroupKick(groupID int64, goalUserID int64, requestID string, rejectAddRequest bool) model.Message       | 踢出某人       |
| func MakeSetGroupAdmin(groupID int64, goalUserID int64, requestID string) model.Message                          | 设置管理员     |
| func MakeRemoveGroupAdmin(groupID int64, goalUserID int64, requestID string) model.Message                       | 移除管理员     |
| func MakeLeaveGroup(groupID int64, requestID string) model.Message                                               | 离开群聊       |
| func MakeDisbandGroup(groupID int64, requestID string) model.Message                                             | 解散群聊       |

## 序列化
`data,err:=sonic.Marshal(message)`即可，反正就是json序列化

##  封装websocket消息

| 函数签名                                                               | 用处             |
|------------------------------------------------------------------------|------------------|
| func MakeTextWebsocketMessage(message []byte) model.WebsocketMessage   | text类型的数据   |
| func MakeBinaryWebsocketMessage(message []byte) model.WebsocketMessage | 字节流类型的数据 |
