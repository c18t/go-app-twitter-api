# Proposal

## Why

旧 Twitter API v1.1 用のコマンドを削除したため、gatapi は今、何も投稿できない。
X API v2 で投稿できる状態に戻すには、ユーザーとしての認証と投稿の 2 つが要る。
この 2 つに絞り、[Issue #7](https://github.com/c18t/go-app-twitter-api/issues/7)
を小さく前に進める。

## What Changes

- `gatapi auth` を追加する。OAuth 2.0 の認可コードフロー（PKCE）をブラウザで行い、
  トークンを手元に保存する
- `gatapi tweet <text>`（別名 `say`）を追加する。テキストを 1 件投稿し、投稿の URL を
  出力する。`--json` を付けると X API のレスポンスをそのまま出力する
- `gatapi tweet -` で、本文を標準入力から読む。改行のある文章や、ほかのツールの出力を
  投稿できるようにする
- 入力、出力、終了コードの意味を `--help` に書き、help だけで使えるようにする
- `config.toml` に `client_id` を追加する。利用者が自分の X App の値を書く
- アクセストークンの期限が切れていたら、投稿の前に自動で更新する。更新できない
  ときは `gatapi auth` を促すエラーで止める
- README に X App の準備、認証、投稿の手順を書く

次のものは含めない。

- `tweet --id`（返信）。従量課金プランで自分の投稿に返信できるか確認できていない
- リポスト、引用、いいね、読み取り系のコマンド
- ログアウト（トークンの取り消し）と、複数アカウントの切り替え

## Capabilities

### New Capabilities

- `user-auth`: X のユーザーとして認可を受け、トークンを安全に保存し、更新する
- `post-creation`: 認可を受けたユーザーとして、X にテキストを投稿する

### Modified Capabilities

なし。

## Impact

- **コード**: `gatapi/cmd/` と `internal/` の各層に `auth` と `tweet` を追加する。
  `internal/core` にデータディレクトリの解決を追加する
- **依存**: `golang.org/x/oauth2` を追加する
- **外部 API**: `https://x.com/i/oauth2/authorize`、
  `https://api.x.com/2/oauth2/token`、`https://api.x.com/2/tweets`
- **利用者の準備**: Developer Console で種類が Native App の X App を作り、
  `http://127.0.0.1:21670/callback` を登録する
- **費用**: 投稿 1 件につき $0.015、URL を含む投稿は $0.20（2027-01-02 時点）
- **互換性**: 既存の動作は変わらない
