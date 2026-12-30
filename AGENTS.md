# AGENTS.md

Laravel for Go 向けソーシャルログインプロバイダーを1つのモジュールにまとめたパッケージです。公式が提供する Google・GitHub・Microsoft 以外のプロバイダーを追加します。

## まず読むもの

- スキル: [.agents/skills/developing-laravel-go-packages/SKILL.md](.agents/skills/developing-laravel-go-packages/SKILL.md)。フレームワークAPIを使う前に必ず読み、案内に従って同梱ドキュメント（依存バージョンと一致する公式ガイド一式）を探すこと。依存パッケージのソースコードを直接読むのは、ドキュメントで確認できない場合の最後の手段とする。
- 主に読むガイド: 同梱ドキュメントの `social-login.md`（あわせて `packages.md`、`http-client.md`、`configuration.md`、`testing.md`）。プロバイダーの仕組み、ルート、資格情報の読み方、動的なクライアント資格情報はここが正。日本語版は https://kawax.biz/jp/go/social-login 。食い違ったら同梱版が正。
- 既存コード: `social.go`（登録）と `gitlab.go` / `discord.go` / `line.go` / `amazon.go`（プロバイダー）。GitLab・Discord・LINE は実機でログイン確認済みなので、構成の参考にしてよいです。Amazon は実装済みですが実機確認は未実施です。
- 追加するプロバイダー側の仕様は、原則としてRust版（invokable/laravel-rust-social）の実装に合わせてください。公式ドキュメントや古いPHP版での再調査は、Rust版だけでは判断できない場合のみ行い、その理由をPR本文に書いてください。

## 進め方（Rust先行）

- 新しいプロバイダーは原則としてRust版（invokable/laravel-rust-social）のマージ後に着手し、仕様上の判断はRust版に合わせる。公式ドキュメントや古いPHP版での再調査は、Rust版だけでは判断できない場合のみ行う。

## 構成

- プロバイダーはルート直下の `{provider}.go` に1ファイル。`social.OAuth2` を返す関数（例: `Discord(app *laravel.Registrar) social.OAuth2`）として実装し、プロフィールへの変換はテスト可能な形に分ける（既存プロバイダーの形に合わせる）。
- `social.go` の `Providers` 構造体に bool フィールドを追加し、`New()` では有効、`Register` で `app.SocialProvider("{provider}", ...)` として登録する。
- パッケージ名は `social` のまま。新しい外部依存は原則追加しない。

## 環境変数

- 資格情報は `{PROVIDER}_CLIENT_ID` / `{PROVIDER}_CLIENT_SECRET`（大文字、例: `DISCORD_CLIENT_ID`）。`app.Env()` から読む。
- 任意設定も同じ接頭辞（例: セルフホスト用の `GITLAB_URL`）。
- README の表にプロバイダー名・資格情報・備考を追加する。

## テスト

`go.mod` のGoバージョンで、CIと同じコマンドを通すこと:

```shell
gofmt -l .   # 出力が空であること
go vet ./...
go test ./...
```

プロフィール変換のモックテストを `social_test.go` に書く。実機でのログイン確認はメンテナーが行うので、PR本文にアプリ登録手順（コールバックURL、必要な権限・スコープ）を書くこと。

## ルール

- 変更はこのリポジトリ内のみ。
- バージョンタグを打たない。リリースは別途確認してから行う。
- 既存プロバイダーの挙動を変えない。必要な場合は理由をPR本文に書く。
