
£
ordercenter.protoordercenter"
Request
ping (	Rping"
Response
pong (	Rpong"
GetOrderReq
id (Rid"£
	OrderInfo
id (Rid
userId (RuserId
	productId (R	productId
quantity (Rquantity
status (	Rstatus
	createdAt (	R	createdAt"<
GetOrderResp,
order (2.ordercenter.OrderInfoRorder"
SayHelloReq"
SayHelloResp"*
SendMessageReq
message (	Rmessage")
SendMessageResp
status (Rstatus"
GetMessageReq
id (Rid"*
GetMessageResp
message (	Rmessage"*
GetUserOrdersReq
userId (RuserId"C
GetUserOrdersResp.
orders (2.ordercenter.OrderInfoRorders"
GetInstanceReq"I
GetInstanceResp
instance (	Rinstance
listenOn (	RlistenOn"$
SleepReq
sleepMs (RsleepMs"A
	SleepResp
instance (	Rinstance
sleptMs (RsleptMs"!
FailReq
reason (	Rreason"
FailResp
ok (Rok2ì
OrderCenter?
GetOrder.ordercenter.GetOrderReq.ordercenter.GetOrderRespN
GetUserOrders.ordercenter.GetUserOrdersReq.ordercenter.GetUserOrdersResp3
Ping.ordercenter.Request.ordercenter.ResponseH
GetInstance.ordercenter.GetInstanceReq.ordercenter.GetInstanceResp6
Sleep.ordercenter.SleepReq.ordercenter.SleepResp3
Fail.ordercenter.FailReq.ordercenter.FailRespJ
SendMessage.ordercenter.SendMessageReq.ordercenter.SendMessageResp(G

GetMessage.ordercenter.GetMessageReq.ordercenter.GetMessageResp0K
PushMessage.ordercenter.SendMessageReq.ordercenter.GetMessageResp(0BZ./ordercenterbproto3