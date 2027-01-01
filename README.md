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
