package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"gozerosample/rpc/ordercenter/pb/ordercenter"
)

func main() {
	target := getEnv("RPC_TARGET", "127.0.0.1:8080")
	token := getEnv("RPC_JWT_TOKEN", "")
	userID := getEnv("RPC_USER_ID", "1001")
	smokeCase := getEnv("RPC_SMOKE_CASE", "all")
	userIDInt, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		exitf("invalid RPC_USER_ID: %v", err)
	}
	if token == "" {
		fmt.Println("[FAIL] RPC_JWT_TOKEN is empty; please pass access token from /auth/login")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, target, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		exitf("dial rpc failed: %v", err)
	}
	defer conn.Close()

	client := ordercenter.NewOrderCenterClient(conn)
	mdCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs(
		"authorization", "Bearer "+token,
		"x-user-id", userID,
	))

	switch smokeCase {
	case "all":
		runPing(client, mdCtx)
		runGetUserOrders(client, mdCtx, userIDInt)
		runSendMessage(client, mdCtx)
		runGetMessage(client, mdCtx)
		runPushMessage(client, mdCtx)
	case "send":
		runSendMessage(client, mdCtx)
	case "get":
		runGetMessage(client, mdCtx)
	case "push":
		runPushMessage(client, mdCtx)
	default:
		exitf("unsupported RPC_SMOKE_CASE: %s (supported: all/send/get/push)", smokeCase)
	}

	fmt.Println("[PASS] spec4 rpc smoke passed")
}

func runPing(client ordercenter.OrderCenterClient, mdCtx context.Context) {
	if _, err := client.Ping(mdCtx, &ordercenter.Request{Ping: "ping"}); err != nil {
		exitf("ping failed: %v", err)
	}
	fmt.Println("[OK] unary ping")
}

func runGetUserOrders(client ordercenter.OrderCenterClient, mdCtx context.Context, userID int64) {
	if _, err := client.GetUserOrders(mdCtx, &ordercenter.GetUserOrdersReq{UserId: userID}); err != nil {
		exitf("get user orders failed: %v", err)
	}
	fmt.Println("[OK] unary get user orders")
}

func runSendMessage(client ordercenter.OrderCenterClient, mdCtx context.Context) {
	sendCli, err := client.SendMessage(mdCtx)
	if err != nil {
		exitf("open sendMessage stream failed: %v", err)
	}
	for i := 1; i <= 3; i++ {
		if err = sendCli.Send(&ordercenter.SendMessageReq{Message: fmt.Sprintf("msg-%d", i)}); err != nil {
			exitf("send message failed: %v", err)
		}
	}
	sendResp, err := sendCli.CloseAndRecv()
	if err != nil {
		exitf("close sendMessage stream failed: %v", err)
	}
	if sendResp.GetStatus() != 200 {
		exitf("unexpected sendMessage status: %d", sendResp.GetStatus())
	}
	fmt.Println("[OK] client stream sendMessage")
}

func runGetMessage(client ordercenter.OrderCenterClient, mdCtx context.Context) {
	getCli, err := client.GetMessage(mdCtx, &ordercenter.GetMessageReq{Id: 1})
	if err != nil {
		exitf("open getMessage stream failed: %v", err)
	}
	serverCount := 0
	for {
		_, recvErr := getCli.Recv()
		if recvErr == io.EOF {
			break
		}
		if recvErr != nil {
			exitf("recv getMessage failed: %v", recvErr)
		}
		serverCount++
	}
	if serverCount == 0 {
		exitf("getMessage returned empty stream")
	}
	fmt.Println("[OK] server stream getMessage")
}

func runPushMessage(client ordercenter.OrderCenterClient, mdCtx context.Context) {
	pushCli, err := client.PushMessage(mdCtx)
	if err != nil {
		exitf("open pushMessage stream failed: %v", err)
	}
	for i := 1; i <= 2; i++ {
		if err = pushCli.Send(&ordercenter.SendMessageReq{Message: fmt.Sprintf("push-%d", i)}); err != nil {
			exitf("push send failed: %v", err)
		}
		if _, err = pushCli.Recv(); err != nil {
			exitf("push recv failed: %v", err)
		}
	}
	if err = pushCli.CloseSend(); err != nil {
		exitf("close pushMessage stream failed: %v", err)
	}
	fmt.Println("[OK] bidi stream pushMessage")
}

func getEnv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[FAIL] "+format+"\n", args...)
	os.Exit(1)
}
