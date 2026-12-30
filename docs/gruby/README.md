# gruby の構造と gperl との比較

比較の基準は [go-perl 9846956](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed) の解説全9章と、変更前の [go-ruby 9b25769](https://github.com/syumai/go-ruby/tree/9b25769)。このページは変更後の経路を示す。[対応一覧](work.md)は差分ごとに検証方法を記録する。比較したのは処理の構造であり、言語間の速度差は測っていない。

## 起動と配布

```mermaid
flowchart TD
  C[cmd/gruby] --> G[internal/gruby]
  G --> P[project / rackProject]
  P --> M[internal/mod]
  M --> V[検証済みアーカイブ]
  V --> I[展開キャッシュ / 読み取り専用の合成FS]
  I --> R[run / test / rack run]
  I --> B[build / test -c / rack build]
  G --> D[直接実行 / REPL]
  B --> Z[app.zip と生成した Go main]
  Z --> A[単体実行ファイル]
  A --> S[Run / Session / rack.NewPool]
  R --> S
  D --> S
  S --> W[internal.Reactor / rubywasm2go]
  W --> F[WASI / ゲストごとの FS]
  W <--> E[ext SDK / link・load]
```

| コマンド | 入力と依存 | 寿命 |
|---|---|---|
| `gruby app.rb`、`run -e` | [直接実行](../../internal/gruby/run.go)。ホストでスクリプトを読み、明示した `-root` と `-I` を使う | 1セッション。REPLは同じ binding に繰り返し評価 |
| `run app.rb` | [project](../../internal/gruby/project.go) がエントリ、隣の lib、ライセンス、gems.txt または Gemfile.lock の依存を準備 | 1回の実行後に終了処理 |
| `test`、`test -c` | 同じ準備に test と選択したテストを追加 | 選択したファイルを同一VMで順に load。-isolate ではファイルごとにVMを作り、最初の失敗コードを返す。テストフレームワークの at_exit も実行 |
| `rack run`、`rack build` | config.ru と隣の app.rb も対象。明示した `-root` ではファイル選択と依存配置を呼び出し側が担当 | HTTPサーバーの寿命とワーカーの寿命を分離 |
| `build` 系 | [buildApp](../../internal/gruby/build.go) がアプリをZIP化し、[生成main](../../internal/gruby/program.go.tmpl) をGoでビルド | 起動時にZIPを開きVMのFSにコピー |

`-ext` 付きの run と未コンパイルの test は[一時バイナリ](../../internal/gruby/extension.go)をビルドする。プロジェクト実行と直接実行では見えるファイルが異なる。たとえば `lib/local.rb` を使う `app.rb` は `gruby run app.rb` なら自動で lib が見える。直接実行なら `gruby -root . -I /lib app.rb` で見えるが、作業ディレクトリ全体が対象になる。

## VM とホスト

[NewSession](../../ruby.go) は[標準ライブラリ](../../internal/files.go)の展開結果をプロセスで共有し、VMごとに書き込み可能なファイルシステムを作る。[Reactor](../../internal/reactor.go) はGoに変換済みのCRubyを初期化する。Rubyのアプリ本体は起動したCRubyが解釈する。アプリをGoソースへ変換する工程はない。

[Config](../../config.go) の FS、Env、DataDir、Databases がホストとの境界になる。通常のRuby例外ではセッションを継続できる。評価中のキャンセルやトラップはVMを破棄する。`MaxMemoryBytes` は1 VMの線形メモリの成長上限で、既定は256 MiBで、最大1 GiBまで指定できる。Goのヒープ、ファイルのコピー、ネイティブ拡張の確保、全ワーカーの合計は別に見積もる。

## 依存、ビルドと拡張

[internal/mod](../../internal/mod) が固定版とSHA-256を読み、最大6件並列でキャッシュを検証する。`mod download` はここで終了する。[gem install](../../internal/gruby/gems.go) は同じ処理に展開関数を渡し、一時ツリーの完成後に rename する。gperl の [Manager](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/internal/mod) が行う推移依存の解決と、gruby の固定済み依存の取得は別の機能である。

[拡張パッケージ](../../ext/README.md)はホストのOSとCPUに依存する。Gemの extconf.rb とコンパイラはホストで動く。実行時のCRubyはWasmに残る。link はcgo、load は埋め込んだ共有ライブラリを一時展開しpuregoでロードする。どちらもCコードにはホスト権限がある。`-prelink` は別途Wasmを再リンクする経路。

[SDK](../../ext/sdk) は呼び出しごとに線形メモリを借りる。文字列とTypedDataのバイト列は直接アクセスする。配列とHashの要素には一時ハンドルを使い、変更をゲストのCRuby APIで反映する。gperlのXSと同様、Cの静的変数がVM間で独立する保証はない。link はモジュール単位で直列化する。load はVMごとに別の共有ライブラリを開く。外部の依存ライブラリやホスト資源は共有され得る。

## HTTP の寿命

[PSGI](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/psgi) はロード済みのひな型を複製する。[Rack](../../rack/pool.go) はワーカーごとにアプリを起動する。初期化コード、マイグレーション、外部接続の副作用はワーカー数と交換回数に応じて繰り返される。既定は従来と同じ1 VMで、複数にするとリクエストごとに別のRuby状態が見える。共有が必要なセッション状態は外部ストアに置く。

1. [HTTPハンドラー](../../rack/rack.go) が本文を8 MiBまで読み、メタデータを符号化する。本文は評価中だけ有効な [バイナリ転送](../../internal/exchange.go) を使う。
2. 空きワーカーを待つ。待機中のキャンセルは実行中のVMに影響しない。
3. [Rubyブリッジ](../../rack/bridge.rb) が応答を列挙し、既定では16 MiBを超えるチャンクの追加前に停止する。-stream 1 ではVMを借りたままチャンクごとに送信する。
4. 通常は評価終了後、HTTP書き込みの前に枠を返す。終了、トラップ、評価中のキャンセル、件数上限に達した枠は次の利用時に再起動する。-prewarm 1 で交換時に先行起動できる。
5. Close は新規受付を止め、貸出中の枠が戻ってから各VMを終了する。

ワーカー数は同時評価数を制限する。読み込み中の本文の合計やレスポンス送信中のメモリは制限しない。テナント分離には別のハンドラーと権限設定が必要になる。
