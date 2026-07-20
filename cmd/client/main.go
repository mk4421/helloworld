package main

import (
	"context"
	"flag"
	"log"
	"time"

	hellopb "main/gen"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	addr string
	name string
)

func main() {
	flag.Parse()

	// grpc channelを作る。I/Oはまだ。
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	// ClientConnを殺してすべての接続を切る。
	defer conn.Close()

	// TODO: 後で調べる。
	c := hellopb.NewGreeterClient(conn)

	// TODO: context.WithTimeoutの意味を調べる。ctxを渡した関数が実行中タイムアウトしたら返ってくるみたいなやつだった気が。
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Minute)
	// TODO: cancelの意味を調べる
	defer cancel()

	// greetingを送る。デフォルトの名前はworld
	// SayHello->grpc.ClientConnInterface.Invoke(ctx, Greeter_SayHello_FullMethodName, in, out, cOpts...)->out,errを返す
	// ClientConnInterfaceがInvokeメソッドを持っている。
	// Invoke performs a unary RPC and returns after the response is received
	/*
		outのデータ構造：
		type HelloReply struct {
			state         protoimpl.MessageState `protogen:"open.v1"`
			Message       string                 `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
			unknownFields protoimpl.UnknownFields
			sizeCache     protoimpl.SizeCache
		}
	*/
	r, err := c.SayHello(ctx, &hellopb.HelloRequest{Name: name})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}

	log.Printf("Greeting: %s", r.GetMessage())
}

func init() {
	flag.StringVar(&addr, "addr", "localhost:10027", "server address")
	flag.StringVar(&name, "name", "world", "name to greet")
}
