# Gatapi - Go Application for Twitter API. (for study)

Gatapi(がたぴ /ɡä täˈpʲi̞/)は、Goの練習に作成したTwitter APIクライアントです。
何が起きても知らないですけど、ご利用はお好きにどうぞ。

> [!NOTE]
> X API v2 への移行中です。旧 Twitter API v1.1 用のコマンドは削除済みで、投稿系のコマンドはまだ使えません。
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

投稿の前に、自分の X App で認証します。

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
投稿できる権限を持つので、他人に渡さないでください。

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
