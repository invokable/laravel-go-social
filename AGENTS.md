# AGENTS.md

Laravel for Go 向けソーシャルログインプロバイダーを1つのモジュールにまとめたパッケージです。公式が提供する Google・GitHub・Microsoft 以外のプロバイダーを追加します。

## まず読むもの

- 公式ドキュメント: [laravel/go-framework の docs/social-login.md](https://github.com/laravel/go-framework/blob/0.x/docs/social-login.md)（`0.x` ブランチ）。プロバイダーの仕組み、ルート、資格情報の読み方、動的なクライアント資格情報などはここが正です。
- 既存コード: `social.go`（登録）と `gitlab.go` / `discord.go` / `line.go`（プロバイダー）。GitLab・Discord・LINE は実機でログイン確認済みなので、構成の参考にしてよいです。
- 追加するプロバイダー側の仕様は、そのプロバイダーの公式ドキュメントで最新情報を確認してください。参照実装として渡される古いPHP版は、現在も動作するか不明な場合があります（issueに明記がある場合はそちらに従う）。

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
