# ADR-0003: ツールの作法を nlink-jp/mcptool にする

| 項目 | 値 |
|-------|-----|
| Status | **Accepted**（2026-11-29） |
| Date | 2026-11-29 |
| Binds | brave-search |
| Decision makers | nlink-jp maintainers |
| Triggered by | 組織 ADR-031（MCP のツールの作法を 1 つのモジュールに置き、サーバは写すのをやめる）。issue nlink-jp/brave-search#2 |

## Context

ADR-0002 で、プロトコル層を nlink-jp/mcp に移した。その上の作法は、このリポに写したままだった。
- `internal/mcp/server.go` の殻（`handle`・`callTool`・`toolText`・`toolRawText`・`toolError`）と `StructuredError`
- `DecodeArgs`・`argNames`・`ArgError`・`ArgErrorf`
- 起動の差し替え口（`notifyContext`）と `(*Server).Serve`
- 探り 3 種と管の上のクライアントの試験

brave-search は web-fetch と組の兄弟である（mcptool の移行の方針 §2・§7）。どちらも、ツールの表を `internal/app` で組み立て、`internal/mcp` は道具立てだけを持つ。

## Decision

mcptool の移行の方針（`docs/ja/migration.ja.md`、v0.1.6 まで）に従う。このリポに当てはまる項目は次のとおり。

1. **ツールの登録（方針 §2.1）**:
   - `mcp.Tool` は `Handle`（生の引数を受け取る関数）の代わりに `Register` を持つ。`mcp.Handler[A]` が、引数の構造体 `A` で `mcptool.Add` を呼ぶ `Register` を作る。`web_search`・`llm_context`・`answer`・`research` は、それぞれの引数の構造体でこれを使う。
   - `get_usage` は `AddNoArgs` で登録する。いまのスキーマは空の `properties: {}` を持つ。そのまま残す。
   - `closeSchema` は `New` に残す（mcptool の登録は `additionalProperties: false` を求める）。スキーマと構造体の名前の集合は一致していた（登録が確かめる）。
   - `(*Server).Serve` は `(*Server).Build` に替わり、`*mcptool.Server` を返す。`New(version, tools…)`・`Tools()` の形は残す。
2. **ハンドラとエラー（方針 §2.2）**: 引数の誤りのコードは、いまも `invalid_arguments` である。必須の欠けだけが変わる。

| 失敗 | いまのコード | これからのコード | details |
|---|---|---|---|
| `query`（`web_search`・`llm_context`）・`question`（`answer`・`research`）が無い・`null` | `invalid_arguments` | `missing_argument`（mcptool） | `argument: <名前>` |
| それらが空白だけ、長すぎる・語が多すぎる、範囲の外の数、形の誤った `country`・`search_lang`・`language`・`freshness`、未知の `safesearch` | `invalid_arguments` | `invalid_arguments` | `argument: <名前>`（いまは無い） |
| 未知の名前・型の誤り | `invalid_arguments` | `invalid_arguments`（mcptool） | `argument: <名前>`（いまは無い） |
| Brave が断った引数（`VALIDATION`） | `invalid_arguments` | いまのまま | いまのまま（`upstream_code` など） |
| Brave の失敗 | `missing_api_key`・`unauthorized`・`plan_not_subscribed`・`rate_limited`・`upstream_error`・`timeout`・`network_error`・`decode_error` | いまのまま | いまのまま |
| 結果を書き出せない | `internal_error` | `internal_error`（mcptool） | — |
| 分類できない誤り | `invalid_arguments` | `internal_error`（mcptool） | — |

   - 文言は、いまの文をそのまま使う（エンジンの検査の文も、そのまま）。必須の引数が無い呼び出しは mcptool が断るので、その文言は mcptool の `missing required argument "…"` になる（空白だけの引数は、いまの `query is required` のまま）。未知の名前・型の誤りの文言は、`json: unknown field "…"`・Go の型の名前を含む文から、mcptool の `unknown argument "…"`・`argument "…" must be …` になる。結果を書き出せないときの文言は、`encode result: …` から mcptool の `the result could not be encoded` になる。
   - エンジンの検査（`brave.Argf`、19 か所）は、断った引数の名前を `details.argument` に持たせる。文は検査の文のままである。ハンドラは検査を写さない。CLI は誤りの文とコードしか見ないので、終了コードも文も変わらない。
   - `brave.Error`（`Coded`）は、そのコード・文・details のまま返す。どちらでもない誤りは、mcptool の `internal_error` にする。
   - `get_usage` は、これまでどおり説明書を平文で返す（`mcptool.Text`）。
3. **応答の上限**: このリポは応答の上限を持たない（大きさは `count`・`max_tokens` などの引数が決める。ADR-0001）。範囲外のものは無い。
4. **起動（方針 §2.3）**: `runMCP` は `(*Server).Build` でサーバを作り、`serve.Run` で動かす。`notifyContext` は消す。信号の試験は `serve.NotifyContext` の差し替え口で行う。mcptool の既定の選択肢（`Workers` 1、`QueueDepth` 256、Warn 以上を stderr に出すログ）は、いままでの値と同じである（ADR-0002 の決定 2）。取り消しは、これまでどおり呼び出しの ctx で要求を手放す（ADR-0002 の決定 5）。`Serve` の「入力が nil なら断る」検査は、`serve.Run` が nil を標準入力として扱うので消す（`runMCP` はいつも入力を渡す）。
5. **試験（方針 §5）**:
   - ツールの試験は `tooltest` の上に置く。手書きの行で書いた試験は、行を `tooltest` のクライアントの呼び出しに変える土台（`serveOverClient`）の上で残す。
   - `tooltest.ProbeMatrix` と `tooltest.SchemaContract` を、本物のツールの表に当てる（パスを返すツールは無い）。
   - エンジンの 19 か所の断りの引数の名前を、エンジンの試験で全て押さえる（名前を書き換えた変異は全て落ちる）。
   - 失敗のコードごとに、MCP の上の試験を置く。`missing_argument`・`invalid_arguments`（未知の名前・大文字小文字の違う名前・型の誤り、Brave の失敗の details の素通し）・`internal_error`（分類できない誤り・書き出せない結果）は、文言まで全体で比べる。結果と誤りの文が 1 行で、`<`・`>`・`&` を残して届くことも比べる。
   - 移行の前後は `mcpsnap` v0.1.6 で突き合わせる（前の記録は v0.2.0、鍵を外した環境。送る呼び出しは、どれも引数の読み取りで断られ、Brave への要求は起きない）。e2e は走らせない（本物の API で、課金される。方針 §5）。
6. **依存**: `github.com/nlink-jp/mcptool` v0.1.5 以上を足す（下限は v0.1.1。ADR-031 §3）。`github.com/nlink-jp/mcp` は v0.4.0 になる（mcptool が求める）。
7. **版**: minor を上げる（v0.3.0）。

## 外から見える変化（mcptool の詳細設計 §5.1 から）

- 値の JSON が 1 行になる（字下げをやめる）。値は同じ。
- `<`・`>`・`&` が逃がされずに届く。`\u003c`・`\u003e`・`\u0026` ではなく、そのまま届く。値は同じ。具体的には次のものである。
  - 結果の値: 写した `query`・`question`（`&` を含みうる）、Brave と各ページが書いた題・URL・抜粋・回答の本文・引用の文・blindspots。
  - 誤りの文: Brave の誤りの本文（`upstream_detail`）、要求の URL を含む `network_error` の文（問い合わせの文字列は `&` を含みうる）、呼び出し側の値を引用する検査の文、呼び出し側の名前を引用する mcptool の `unknown argument "…"`、`internal_error` の文（Go の誤りの文）。
- 引数の誤りに `details.argument` が入る。必須の欠けは `missing_argument` になる。未知の名前・型の誤りの文言は上の 2 のとおりになる。
- 分類できない誤りは `invalid_arguments` ではなく `internal_error` になる。
- 誤りが重なった呼び出しで、最初に返す誤りが変わりうる（未知 → 必須 → 型の順）。
- 説明書（`usage.md`）の回復の表を、上のコードで書き直す。

これらの変化は 1 つのコミットにまとめる。どれも殻を mcptool に替えたことから生じ、ほかと切り離しては得られない。

## 見つけた不具合（移行で閉じる。別のコミットで直したものは、そう書く）

- 呼び出し側の誤りでも Brave の誤りでもない失敗が `invalid_arguments` で返り、正しい引数を直せと読ませていた。`internal_error` にした（上の 2）。
- 他のホストへのリダイレクトが `X-Subscription-Token` の見出しを運んでいた（net/http は、`Authorization`・`Cookie` 以外の独自の見出しをリダイレクト先へそのまま送る。試験で実測した）。他のホストへのリダイレクトでは鍵を落とし、https から http へのリダイレクトは断るようにした（`security(brave)` のコミット）。
- `mcp` サブコマンドが、使わない位置引数を黙って受け取っていた。兄弟の web-fetch と同じく、名前を挙げて断るようにした（`fix(app)` のコミット）。
- MCP サーバの診断（読めない標準入力、壊れた要求）が、`mcp` サブコマンドに渡した stderr ではなく、プロセスの stderr に出ていた。`Server.Log` で受け取り、サブコマンドの stderr に出すようにした（`fix(mcp)` のコミット）。

## Consequences

- `internal/mcp` には、ツールの表を受け取る薄い組み立て（`New`・`Handler`・`Build`・`toolError`）と、説明書だけが残る。
- 作法の不具合は mcptool の 1 回の修正で直り、下限を上げれば届く。

## Alternatives considered

| 案 | 採らない理由 |
|---|---|
| いまの殻を残し、中で mcptool を呼ぶ | 写しが残る。ADR-031 §6 の検査（`ToolServer` を mcptool の外で作らない）も通らない |
| ツールの表を `internal/mcp` に移し、`internal/app` から消す | 兄弟の web-fetch と形が分かれる。表を組み立てる場所（設定とエンジンを持つ `internal/app`）は変えない |
| 引数の名前をハンドラで検査の前に付ける | 同じ検査の写しが 2 つになり、片方だけ直すと CLI と MCP が分かれる。検査が名前を誤りに持たせれば足りる |

## References

- 組織 ADR-031、ADR-030、ADR-021 §4
- nlink-jp/mcptool v0.1.6: `docs/ja/migration.ja.md`、`docs/ja/design.ja.md` §5.1
- ADR-0002、web-fetch の ADR-0005
- issue nlink-jp/brave-search#2
