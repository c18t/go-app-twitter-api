# Gatapi - Go Application for Twitter API. (for study)

Gatapi(がたぴ /ɡä täˈpʲi̞/)は、Goの練習に作成したTwitter APIクライアントです。
何が起きても知らないですけど、ご利用はお好きにどうぞ。

> [!NOTE]
> X API v2 への移行中です。使えるのは認証、テキストの投稿、自分の投稿の取得だけです。
> 進み具合は [#7](https://github.com/c18t/go-app-twitter-api/issues/7) を見てください。

## Install

```sh
go install github.com/c18t/go-app-twitter-api/gatapi@latest
```

## Configuration

設定ファイルは `$XDG_CONFIG_HOME/gatapi/config.toml` です。
`XDG_CONFIG_HOME` が無ければ `~/.config/gatapi/config.toml` を読みます。
別のファイルを使うときは `--config` で指定します。

| キー        | 内容                      |
| ----------- | ------------------------- |
| `client_id` | 自分の X App の Client ID |

## Authorization

使う前に、自分の X App で認証します。

1. [Developer Console](https://docs.x.com/fundamentals/developer-apps) で App を
   作り、種類を Native App にします。client secret は使いません。
2. コールバック URL に `http://127.0.0.1:21670/callback` を登録します。1 文字でも違うと
   認証できません。
3. 設定ファイルに Client ID を書きます。

   ```toml
   client_id = "YOUR_CLIENT_ID"
   ```

4. ブラウザと同じマシンで認証します。

   ```sh
   gatapi auth
   ```

トークンは `$XDG_DATA_HOME/gatapi/token.json` に保存します。`XDG_DATA_HOME` が無ければ
`~/.local/share/gatapi/token.json` です。暗号化はせず、自分だけが読める権限にします。
投稿できる権限を持つので、他人に渡さないでください。`gatapi log` を使うと、自分の
ユーザー ID も同じファイルに保存します。

## Usage

```sh
gatapi tweet "Hello, world"
```

`-` を渡すと、本文を標準入力から読みます。改行のある文章や、ほかのツールの出力を投稿
できます。

```sh
printf 'Hello,\nworld' | gatapi tweet -
```

投稿すると URL が出ます。出力、終了コード、ほかのツールからの使い方は
`gatapi tweet --help` にあります。

指定した日の自分の投稿を、Markdown の箇条書きで取り出せます。返信、引用、リポストも
含みます。

```sh
gatapi log 2027-01-02
```

期間でも指定できます。日付ごとに見出しが付きます。`--until` を省くと現在までになるので、
日付をまたいだ深夜にも使えます。

```sh
gatapi log --since 2027-01-02
gatapi log --since 2027-01-01 --until 2027-01-03
```

日付は、実行した環境のタイムゾーンで区切ります。使ったタイムゾーンは、件数と一緒に標準
エラー出力に出ます。詳しくは `gatapi log --help` にあります。

- 投稿ごとに X の利用料がかかります。2027-01-02 の時点では 1 件 $0.015、URL を含むと
  $0.20 です。今の単価は [X の料金ページ](https://docs.x.com/x-api/getting-started/pricing)
  で確かめてください。
- `gatapi log` は、取得した投稿 1 件ごとに利用料がかかります。2027-01-02 の時点では、
  X App の所有者と認証したアカウントが同じなら 1 件 $0.001、違えば $0.005 です。初回だけ、
  ユーザー ID の取得にもかかります。
- 複数の gatapi を同時に実行しないでください。トークンの更新がぶつかると、再認証が
  必要になることがあります。

## Development

ツールは [mise](https://mise.jdx.dev/) で管理しています。

```sh
mise trust
mise run setup
mise run build
./bin/gatapi --help
```

コマンドの追加方法と構成は [AGENTS.md](./AGENTS.md) にあります。

## License

[WTFPL](./LICENSE)

## Author

Uchi (/ɯ̹t͡ɕʲi/)

- GitHub: [c18t](http://github.com/c18t)
- Twitter: [@c18t](https://twitter.com/c18t)
