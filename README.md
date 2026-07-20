# helloworld

GoとgRPCで作られた最小構成のHello Worldです。

## 前提

- Go 1.25 以上

依存関係を取得するには、必要に応じて次を実行します。

```sh
go mod download
```

## 使いかた

1つ目のターミナルでサーバーを起動します。

```sh
go run ./cmd/server
```

デフォルトでは `localhost:10027` で待ち受けます。ポートを変える場合は `-port` を指定します。

```sh
go run ./cmd/server -port 10027
```

2つ目のターミナルでクライアントを実行します。

```sh
go run ./cmd/client -name Alice
```

アドレスや送る名前はフラグで変更できます。

```sh
go run ./cmd/client -addr localhost:10027 -name Bob
```

実行すると次のような応答が返ります。

```text
Greeting: Hello again Alice
```

## ファイル構成

- `hello.proto`: gRPCサービス定義
- `gen/`: `protoc` で生成されたGoコード
- `cmd/server`: gRPCサーバー
- `cmd/client`: gRPCクライアント
