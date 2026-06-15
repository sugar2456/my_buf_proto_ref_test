package main

import (
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	appv1 "example.com/refapp/gen/app/v1"
	sharingv1 "example.com/refapp/gen/example/sharing/v1"
)

func main() {
	// BSR で公開した共有 proto の型 (example.sharing.v1.Greeting) を利用。
	greeting := &sharingv1.Greeting{
		Message: "こんにちは、BSR!",
		Sender:  "sugar2456",
	}

	// 参照側 proto の型に共有 proto の型を埋め込む。
	notification := &appv1.Notification{
		Greeting: greeting,
		UserId:   "user-123",
	}

	// JSON 表現で確認。
	jsonBytes, err := protojson.Marshal(notification)
	if err != nil {
		panic(err)
	}
	fmt.Printf("JSON:    %s\n", jsonBytes)

	// バイナリにシリアライズして round-trip。
	wireBytes, err := proto.Marshal(notification)
	if err != nil {
		panic(err)
	}
	fmt.Printf("wire len: %d bytes\n", len(wireBytes))

	decoded := &appv1.Notification{}
	if err := proto.Unmarshal(wireBytes, decoded); err != nil {
		panic(err)
	}
	fmt.Printf("decoded: sender=%s message=%q user_id=%s\n",
		decoded.GetGreeting().GetSender(),
		decoded.GetGreeting().GetMessage(),
		decoded.GetUserId(),
	)
}
