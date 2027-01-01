# Rails の C 拡張互換チェックリスト

Rails 8.1.4.1、CRuby 4.1.0、macOS arm64 で `rails new` が生成したアプリを基準とする。
対象は development と test を除いた依存関係。デプロイやコンソール専用の依存も含むため、全項目が Web 起動の必須条件というわけではない。

**初回調査では標準ビルドで上流の C 拡張をロードできたものが 19 件中 6 件。**
残りは Go 代替 2 件、Ruby 代替 3 件、未同梱・無効化 8 件。
この数値は Rails 全体の互換率や上流テストの合格率を示すものではない。

## チェックの付け方

- 「標準アプリ」「追加の依存」「標準ライブラリ」では、標準の gruby で上流 C 実装を実行できる項目にチェックを付ける。追加の依存では行に示した外部ライブラリやサービスも対象にする。
- ビルドレシピだけがある場合、明示的な `-ext` が必要な場合、Go や Ruby にフォールバックする場合は未チェックのままにする。
- 初回状態とバージョンは調査時点の記録。変更時には下の検証記録にコミット、実行方式、試験結果を残す。各行の矢印以降は動作確認の例。
- 「標準アプリ」のみを 19 件の集計対象とする。以降の節は追加機能や個別作業の管理に使う。

## 上流 C 拡張の無変更ビルド

**13 件とも上流ソースは無変更。13 件ともネイティブ API の対応範囲は部分的。**

ここで検証するのは `gruby ext build` でビルドした拡張を `-ext` で指定した場合。
`GRUBYNATIVE=link` は実行ファイルにリンクし、`load` は実行時にロードする。
どちらも CRuby は Wasm で実行し、指定した C 拡張はホスト権限で実行する。
`-ext` を指定しない標準構成では Nokogiri と OpenSSL に Go の代替実装がある。

通常の MRI 用に配布された共有ライブラリを直接ロードすることはできない。
[ビルド処理](../internal/gruby/native/package.rb)で SDK のヘッダーを読み込ませ、
Wasm の CRuby とホスト側の C 関数を接続する。例えば msgpack の基本型の符号化は
ネイティブの上流 C、復号は Wasm 版が担当する。テストの成功数から、
ネイティブ実装だけで処理できた件数は判断できない。

Nokogiri の例では、[SDK ヘッダー](../ext/sdk/include/gruby/nokogiri_api.h)が
上流 C のメソッド登録時に XML・HTML4 の `read_memory` の関数ポインタを保存する。
[SDK の g_read](../ext/sdk/include/gruby/nokogiri.h) はゲストのバッファを確認し、
外部ネットワークを禁止するフラグを設定してから、その関数を呼ぶ。
一方、[XSLT](../ext/sdk/include/gruby/nokogiri_xslt.h) のスタイルシート読み込みでは
SDK が直接 libxml2 を呼ぶ。どちらもネイティブ登録の検査だけでは区別できない。

下表で「部分」とした **13 件すべて** で link と load の個別試験に合格。Gem の `extconf.rb` が生成する全オブジェクトを
ビルドし、上流の `Init_*` で登録した機能を両モードで実行する。
`ext`、`src`、`include`、`wasm` の原本とビルド後の SHA-256 を比較し、パッケージ内の
`licenses/<gem-version>/UPSTREAM.sha256` に記録する。個別試験でも Gem を再展開して
[ソース一覧とビルド対象](../scripts/check-upstream.rb)を照合する。
SDK ヘッダーによる C API の差し替え、公開メソッドの制限、Ruby ローダーの調整はある。
チェック済みでも Gem 全 API の互換を意味しない。ネイティブコードはどちらのモードでもホスト権限で動く。

`sh scripts/test-rails-extensions.sh` で Rails のロックファイルから再検証する。
13 件の計 14 拡張（JSON は生成と解析の 2 拡張）について、再展開した Gem と照合し、
自動選択の 6 件と一緒にロードして各 API を呼び出す。

`37340d4` の macOS arm64 での統合試験では、13 件の 676 ファイルと 195 オブジェクトの一覧を照合した。
19 件の API 試験は link、load ともに全件合格。Active Support の署名・暗号化と
Active Record の SQLite メモリ DB も両モードで確認した。

- [x] nio4r 2.8.1 — `Init_nio4r_ext`。4 オブジェクト。ByteBuffer と libev のバックエンド一覧。イベントループは Ruby 版。
- [x] io-console 0.9.6 — `Init_console`。ANSI 出力、ゲスト IO コールバック、仮想端末の raw・cooked 切り替え。ホスト端末操作は非公開。
- [x] bootsnap 1.27.1 — `Init_bootsnap`。ゲストで列挙したディレクトリを渡し、上流の走査処理を実行。キャッシュパスとハッシュにも上流 C を使用。
- [x] prism 2.3.0 — `Init_prism`。33 オブジェクト。上流の dump、parse_success?、parse_failure?。AST の復元には上流 Ruby デシリアライザーを使用。
- [x] rbs 4.4.1 — `Init_rbs_extension`。18 オブジェクト。UTF-8 の署名は MRI 用の _parse_signature_to_bytes、その他の操作とエラーは同梱の wasm/rbs_wasm.c でシリアライズ。
- [x] date 3.7.1 — `Init_date_core`。4 オブジェクト。暦日・通日・ISO週・うるう年の検証は MRI のメソッドに即値整数を渡す。Date 本体は Wasm 版。
- [x] bigdecimal 4.1.4 — `Init_bigdecimal`。2 オブジェクト。上流の Real 型、BigDecimal_mult と VpComp を使用。精度制限付き演算は Wasm 版。
- [x] json 3.3.2 — `Init_generator` と `Init_parser`。UTF-8 の生成とオプションなしの解析。
- [x] msgpack 1.8.8 — `Init_msgpack`。12 オブジェクト。Packer#write でゲストの値を符号化。復号と登録型は Wasm 版。
- [x] ffi 1.17.4 — `Init_ffi_c`。23 オブジェクト。`rbffi_SetupCallParams` と `call_blocking_function`。固定の libc 関数とビルド時に型を指定した関数。
- [x] sqlite3 2.12.0 — `Init_sqlite3_native`。6 オブジェクト。Gem 同梱の SQLite 3.55.0 でメモリ DB の接続、SQL の準備・実行、バインドと結果取得。ファイル URI は Wasm の VFS を使用。
- [x] nokogiri 1.20.0 — `Init_nokogiri`。55 オブジェクト（うち Gumbo 19）。HTML5 の解析・出力、XML・HTML4 のメモリ読み込み、XPath 変換、文字実体の検索、処理命令、XSD・Relax NG 検証。
- [x] openssl 4.1.0 — `Init_openssl`。34 オブジェクト。PBKDF2、HKDF、scrypt、HMAC、AES、乱数、固定長比較、Digest、BN、PKey、EC、HPKE、OCSP、PKCS#7、SPKI、ASN.1、X.509、Config、ゲスト内 TLS。libssl と libcrypto が必要。

## ネイティブ SDK の検証状況

標準同梱の Wasm 版とは別に、明示的に `-ext` を指定した場合を集計する。
**標準アプリの 19 件すべてで、対象 API の一部または全部を link と load で確認した。**
6 件はロックファイルから自動選択する。残る 13 件は部分対応のため明示指定する。
表の ✅ は記載した API の試験合格を表す。例えば Puma の確認範囲は HTTP パーサーに限られる。
各チェックは対象 API を実行し、`wasm32-wasi`、実行モード、Gem バージョン、
SDK が生成したメソッドの定義元を確認する。Gem 全体の互換性は別途検証する。

| Gem | link | load | 検証内容または未解決の依存 |
| --- | --- | --- | --- |
| erb 6.1.0 | ✅ | ✅ | HTML エスケープ、UTF-8、数値 |
| websocket-driver 0.9.2 | ✅ | ✅ | バイナリのマスクと復元 |
| bcrypt_pbkdf 1.1.2 | ✅ | ✅ | 既知の入力と出力の一致 |
| ed25519 1.4.0 | ✅ | ✅ | 上流の起動時自己テスト、署名と検証 |
| puma 8.2.1 | ✅ | ✅ | HTTP パーサーのみ。分割入力、GC、本文、リセット、例外。SSL 無効 |
| bigdecimal 4.1.4 | 部分 | 部分 | 有限値の比較（<=>、大小・等値演算子）と精度制限なしの乗算に VpComp と VpMult を使用。丸め、異種型、特殊値は上流 Wasm 版 |
| json 3.3.2 | 部分 | 部分 | JSON.generate の UTF-8、整数・浮動小数点、配列、Hash、字下げ・改行・区切りの空白指定。既定の UTF-8 解析。大きな入力、エラー診断、その他のオプションは上流 Wasm 版 |
| date 3.7.1 | 部分 | 部分 | 上流 date_core.c の暦日・通日・ISO 週日・うるう年判定、曜日・年内通算日・ISO 週の取得。Date の生成、解析、特殊な引数は上流 Wasm 版 |
| racc 1.8.1 | ✅ | ✅ | do_parse、yyparse、構文エラー、yyaccept。整数比較と制御フローに SDK 用の変更あり。大きな入力にはフレーム上限あり |
| msgpack 1.8.8 | 部分 | 部分 | pack/dump の基本型、バイナリ、配列、Hash を上流 C で符号化。IO・StringIO への出力にも対応。復号、拡張型は上流 Wasm 版 |
| sqlite3 2.12.0 | 部分 | 部分 | メモリ DB の open、prepare、bind、step、組み込み uint 拡張のロード、トランザクション、制約違反、errmsg、errcode、busy_timeout=、statement_timeout=、拡張エラーコード、容量制限付きの直列化・復元。トレース、認可、関数、集約、照合順序、一括実行、メモリ DB 間および Wasm ファイル DB との双方向バックアップ。dbstat と sqlite_dbpage の読み取り。ファイル DB と file: URI は Wasm の VFS で再読込 |
| nokogiri 1.20.0 | 部分 | 部分 | 上流 XML・HTML4 メモリ読み込み、XML Reader の属性・XML 断片取得、HTML4 実体参照と要素情報。DTD の属性・要素・実体宣言には上流 C の取得関数を、検証には libxml2 を使用。CSS は上流の Ruby パーサー、文書・ノードの XPath は libxml2 と上流の組み込み関数・結果変換を使用。XSD・Relax NG は上流 C のメモリ内検証に対応。同一名前空間の XSD の相対 include、同一ディレクトリの XSD import と SAX の外部実体（置換を明示した場合）はゲスト内で解決。ノード順序比較と特殊文字の変換に上流 xml_node.c を使用。XPathContext、XPath・CSS の独自関数、メモリ内 XSLT と EXSLT の一部に対応。名前空間の削除は上流 xml_document.c を使用。隣接テキストの結合と HTML4 出力時の Content-Type 更新は SDK から libxml2 を呼び出す。ノード移動時の名前空間の再宣言、属性内の実体参照、XML 宣言の読み取り、インデント指定は SDK の部分対応。XML・HTML4 の SAX と PushParser は上流 C コールバックを使用。HTML5 は同梱の Gumbo と上流 gumbo.c・xml_node.c で文書・断片の解析と出力に部分対応。XSLT の外部ファイル参照とネットワークアクセスは許可しない |
| openssl 4.1.0 | 部分 | 部分 | PBKDF2、HKDF、scrypt、HMAC、AES（GCM・GCM-SIV・CCM・OCB・CBC・CTR・ECB・CFB・OFB・鍵ラップ）、乱数、固定長比較、Digest、BN 演算、RSA・EC・DSA・DH 鍵生成、EC の点演算、HPKE の base モード、OCSP の要求と応答の署名・検証、PKCS#7・S/MIME、Netscape SPKI、鍵の読み込みと暗号化出力、署名・検証、鍵共有、DHKEM・ML-KEM のカプセル化と復号、HMAC 鍵による署名、暗号化・復号、ASN.1、PKCS#12、X.509 証明書と署名要求、Config に上流 C または libcrypto を使用。ゲストの OPENSSL_CONF から TLS 1.2・1.3 の上下限と一部の Options を読み込む。上流の SSL・Buffering と libssl のメモリ BIO でゲスト内 TLS に対応。信頼ストアでの証明書チェーン検証、CRL の署名・検索・失効確認、クライアント証明書の選択、複数の証明書チェーン、TLS の一時鍵取得に対応。セッションの取得、複製、比較、時刻・有効期間の設定、入出力は上流 ossl_ssl_session.c を使用。SNI による証明書選択と ALPN に対応。検証コールバックはストア単体、OCSP、PKCS#7、TLS クライアントで対応。クライアント側でセッションのキャッシュ、生成・削除の通知、統計取得に対応。固定証明書のサーバーでセッションの再開、外部検索、期限切れの処理に対応。クライアントで相手を検証するときは再接続時も検証を実行する。サーバー側の検証コールバックは未対応 |
| nio4r 2.8.1 | 部分 | 部分 | ByteBuffer の読み書き、位置、上限、mark/reset、compact、ゲスト IO での read_from・write_to、GC と例外。Selector は上流 Ruby。VM 内の TCP・UDP とパイプ、OpenSSL 拡張併用時の TLS 1.2・1.3 の監視に対応。libev とホスト FD 操作は未対応 |
| bootsnap 1.27.1 | 部分 | 部分 | LoadPathCache の走査、保存、再読込、require。上流 C でパスとハッシュを計算し、ISeq・YAML のキャッシュをゲスト内に保存。再利用は同じ VM が生成したメモリ上の値に限定 |
| ffi 1.17.4 | 部分 | 部分 | libffi 経由で libc の strlen、strcmp、memcmp、abs、strspn、strcspn、strncmp。上流の AbstractMemory.c で数値の読み書き。同期コールバック、終了待ちを伴う別スレッドからの整数通知、関数ポインタの表、型を制限した可変長引数とブロッキング処理に対応。追加オブジェクトと型をビルド時に指定可能。任意の動的ロードやホストポインタの参照は対象外 |
| prism 2.3.0 | 部分 | 部分 | 上流 libprism で構文木、トークン、コメント、エラーを生成。parse_success? は構文木の転送なしで直接判定。Gem の Ruby デシリアライザーを使用。MRI 用バインディングと詳細オプションは対象外 |
| rbs 4.4.1 | 部分 | 部分 | 上流 C パーサーと JRuby 向け Ruby デシリアライザー。型、メソッド、クラス、位置、エラー、標準型定義を確認。解析結果は最大 8 MiB まで分割転送。MRI 用バインディングは対象外 |
| io-console 0.9.6 | 部分 | 部分 | カーソル移動（cursor= を含む）、表示・消去、スクロールをゲスト IO に出力。ゲスト内の仮想端末で入力、raw、端末状態の復元に対応。実端末の操作は対象外 |

追加依存の bcrypt 3.1.22 も両モードで確認済み。
再現手順はリポジトリ直下で以下を実行する。ビルドにはホスト CRuby と C コンパイラが必要。
信頼する拡張のみを指定する。両モードの C コードはホスト権限で動く。

```sh
make gruby
sh scripts/test-gem-extensions.sh
sh scripts/test-nokogiri.sh
sh scripts/test-openssl.sh
sh scripts/test-nio4r.sh
sh scripts/test-prism.sh
sh scripts/test-rbs.sh
sh scripts/test-date.sh
sh scripts/test-msgpack.sh
sh scripts/test-json.sh
sh scripts/test-bigdecimal.sh
sh scripts/test-io-console.sh
sh scripts/test-bootsnap.sh
sh scripts/test-ffi.sh
sh scripts/test-sqlite3.sh
sh scripts/test-locked-subsets.sh
# 同梱の Rails 8.1.4.1 の依存関係で両モードを検証
sh scripts/test-rails-extensions.sh

# または新規 Rails アプリの Gemfile と Gemfile.lock を一時ディレクトリにコピーして検証
GRUBY_GEM_PLATFORM=arm64-darwin \
GRUBY_BUNDLER_SHA256=06422046a19bb67b046795d744a662f01d03a7c5e8ef44afbc3431f31c8dee2f \
sh scripts/test-rails-extensions.sh /path/to/rails-app
```

[統合試験](../compat/gemext/rails)では同じアプリに 19 件を組み込み、モードごとに Gem 名・バージョンをロックファイルと照合する。
Active Support の署名と暗号化、Active Record のテーブル作成・登録・検索・ロールバックも実行する。
接続には SQLite の `:memory:` と `pool: 1, reaping_frequency: 0` を指定する。Wasm で接続回収用スレッドを起動できないため。
Rails サーバーの起動試験と各 Gem の上流全テストは含まない。

上記の SHA-256 は Bundler 4.1.4 用。他の環境では [Bundler とプラットフォームの指定](packaging.md) を参照。
部分対応の Gem は自動選択から除外し、明示的に追加する。[必要なライブラリと制約](../ext/README.md) を参照。

[固定バージョン](../compat/gemext/sdk/Gemfile.lock) と
[テスト本体](../compat/gemext/sdk/test/extension_test.rb) も参照。

## 標準アプリ

### 上流 C 拡張を Wasm に組み込み済み

- [x] **bigdecimal 4.1.4** — `bigdecimal` → Active Record の decimal 型の読み書き
- [x] **json 3.3.2** — `json/ext/parser` と `json/ext/generator` → JSON の生成と解析
- [x] **date 3.7.1** — `date_core` → Date と DateTime の解析
- [x] **racc 1.8.1** — `racc/cparse` → C パーサーの実行
- [x] **msgpack 1.8.8** — `msgpack/msgpack` → バイナリを含むデータの往復
- [x] **sqlite3 2.12.0** — `sqlite3/sqlite3_native` → トランザクションと再起動後の読み出し。期限付き実行では ResultSet に Ruby の補助処理あり

### Go 代替

- [ ] **nokogiri 1.20.0** — [Go の DOM 処理](../internal/dom.go)と [Ruby API](../internal/compat/nokogiri.rb) → 上流拡張で HTML5、XML、XPath、DOM 編集、Loofah の試験
- [ ] **openssl 4.1.0** — [Go の暗号処理](../internal/crypto.go)と [Ruby API](../internal/compat/openssl.rb) → 上流拡張で Rails credentials の読み出し、署名、証明書検証

### Ruby 代替

- [ ] **erb 6.1.0** — 上流 Ruby フォールバック → `erb/escape` を使った Action View のエスケープ
- [ ] **nio4r 2.8.1** — [Ruby 互換層](../internal/compat/nio.rb)。上流にも Pure Ruby 経路あり → `nio4r_ext` で監視、タイムアウト、解除
- [ ] **websocket-driver 0.9.2** — 上流 Ruby のマスク処理。Action Cable 通信は Go → `websocket_mask` の実行とフレームの往復

### 未同梱・無効化

- [ ] **bootsnap 1.27.1** — `bootsnap/bootsnap` → キャッシュ有効時の初回起動と再起動
- [ ] **puma 8.2.1** — 現状のサーバーは Go → `puma/puma_http11` でリクエストを解析。Puma のプロセス管理は別途検証
- [ ] **ffi 1.17.4** — `ffi_c` → 許可したライブラリの関数呼び出しとバッファの受け渡し
- [ ] **prism 2.3.0** — `prism/prism` → Gem API から Ruby ソースを解析。CRuby 内部のパーサーとは別に確認
- [ ] **rbs 4.4.1** — `rbs_extension` → 型定義の解析
- [ ] **io-console 0.9.6** — `io/console` → 端末接続時の入力と端末状態の復元
- [ ] **bcrypt_pbkdf 1.1.2** — `bcrypt_pbkdf_ext` → SSH 関連の上流テスト
- [ ] **ed25519 1.4.0** — `ed25519_ref10` → SSH 関連の上流署名・検証テスト

## 追加の依存と外部サービス

アプリの選択に応じて使うものと、標準アプリの Gem が利用する外部機能を含む。Ruby 製のクライアントは下位の接続・実行経路を確認する。

- [x] **bcrypt 3.1.22** — 上流 `bcrypt_ext` を Wasm に組み込み済み → `has_secure_password` による認証
- [ ] **pg** — [Ruby API](../internal/compat/pg.rb) と Go の lib/pq → 上流 pg と libpq で PostgreSQL に接続して Active Record の試験
- [ ] **mysql2** — [Ruby API](../internal/compat/mysql2.rb) と Go ドライバー → 上流 mysql2 と MySQL クライアントライブラリで Active Record の試験
- [ ] **ruby-vips** — FFI と libvips が未対応。現在は [Go の画像処理](../internal/variants.go)で一部代替 → 上流 image_processing で複合変換
- [ ] **mini_magick** — 外部プロセス未対応 → ImageMagick を使った変換
- [ ] **redis-client** — ゲストからの TCP 接続未対応 → 実 Redis で読み書きと購読
- [ ] **hiredis-client** — C 拡張未対応 → 実 Redis でコマンドと応答の処理
- [ ] **oj** — 未検証 → 上流拡張で JSON の往復
- [ ] **yajl-ruby** — 未検証 → 上流拡張でストリーム解析
- [ ] **rmagick** — 未検証 → 上流拡張で ImageMagick の画像変換

## CRuby 標準ライブラリと同梱ライブラリ

- [x] **psych / libyaml** — YAML の読み書き
- [x] **zlib** — 圧縮と展開
- [x] **stringio** — メモリ上の IO
- [x] **strscan** — 文字列走査
- [x] **ripper** — 字句解析
- [x] **digest/md5** — ダイジェスト
- [x] **digest/sha1** — ダイジェスト
- [x] **digest/sha2** — ダイジェスト
- [x] **objspace** — オブジェクト情報
- [x] **etc** — システム情報。WASI で取得可能な範囲に限る
- [ ] **openssl** — Go 代替。標準アプリの項目と連動
- [ ] **socket** — [Ruby の限定 API](../internal/compat/socket.rb) → 上流 socket 拡張と許可済みの通信経路を検証
- [ ] **cgi/escape** — Ruby 実装 → C 版で HTML と URL のエスケープ
- [ ] **io/console** — 未対応。標準アプリの項目と連動

## ビルドと代替実装の移行作業

[ruby-wasm のレシピ](https://github.com/syumai/ruby-wasm/blob/main/bundle.py)と
[gruby のネイティブ SDK](../ext/README.md) を区別する。SDK の link / load はホスト権限で動作するため、Wasm 内の実行と区別して記録する。

| 対象 | ruby-wasm のレシピ | gruby SDK の lockfile 自動選択 |
| --- | --- | --- |
| erb、websocket-driver | あり | あり |
| bcrypt_pbkdf、ed25519 | なし | あり |
| prism、bootsnap、rbs、debug | あり | 対象外 |
| racc | あり | 1.8.1 |
| puma | あり、SSL 除外 | 8.2.1 の HTTP パーサー |
| nokogiri、openssl、nio4r、pg、mysql2 | なし | 対象外 |

部分対応の 13 件は `gruby ext build -lock Gemfile.lock -o extra.grubyext nokogiri openssl nio4r prism rbs date msgpack json bigdecimal io-console bootsnap ffi sqlite3` で指定する。
ロックファイルから指定した Gem のみをビルドし、対象外バージョンやハッシュの不一致で停止する。
Nokogiri は [明示指定の部分ビルド](../ext/README.md#nokogiri-memory-readers-and-sax) で検証。Gem の extconf.rb で同梱の libxml2 2.13.9、libxslt・libexslt 1.1.43 を静的に組み込む。XSD・Relax NG の検証には引き続き独立したメモリ読み込み専用の libxml2 を使用する。

- [ ] **P0** Nokogiri と依存ライブラリを組み込み、上流 Loofah、rails-html-sanitizer、Action Text の試験後に[独自サニタイザー](../internal/compat/rails-html-sanitizer.rb)への依存を解消する。
- [ ] **P0** OpenSSL の上流拡張と libcrypto、libssl を組み込み、既存アプリの credentials とセッションの互換性を確認する。
- [ ] **P0** 既存レシピを Gemfile.lock のバージョンで自動選択し、標準ビルドで実際にロードした拡張を記録する。
- [ ] **P1** pg、mysql2、socket の通信経路を確認し、実 DB に対する上流試験を追加する。
- [ ] **P1** nio4r、websocket-driver を組み込み、Action Cable の接続、配信、切断を確認する。
- [ ] **P2** Puma のパーサーとサーバー運用の検証を分ける。FFI と libvips は Active Storage 経由でも確認する。
- [ ] **P3** CLI、開発支援、SSH 関連の C 拡張の試験を追加する。

## 検証記録

更新時には [静的登録コード](https://github.com/syumai/ruby-wasm/blob/main/stdlib.py)、
[同梱バージョン](https://github.com/syumai/ruby-wasm/blob/main/extensions.lock)、
実行中の `GRUBY_NATIVE_GEMS`、`$LOADED_FEATURES`、対象メソッドの `source_location` を照合する。
`require` の成功だけでは代替実装でも通る。アプリの Bundler 設定下で対象 API を呼び出し、実装の出所を確認する。

| 日付 | Gem とバージョン | コミット・実行方式 | 実行した試験と結果 | 残る制約 |
| --- | --- | --- | --- | --- |
| 2026-12-30 | erb、websocket-driver、ed25519、bcrypt_pbkdf、puma | 690941e link / load | SDK メソッドの出所と上表の API を確認 | Puma はパーサーのみ |
| 2026-12-30 | racc 1.8.1 | b94d8cd link / load | 解析、エラー、早期終了 | フレームサイズ制限 |
| 2026-12-30 | nokogiri 1.20.0 | 2a9a5c8 link / load | XML、HTML4 の読み込みとライセンス確認 | DOM は互換層 |
| 2026-12-30 | openssl 4.1.0 | a1db5c3 link / load | 8 拡張を同時に読み込み Active Support の署名と暗号化を確認 | libcrypto が必要 |
| 2026-12-30 | nio4r 2.8.1 | 1e18ea9 link / load | ByteBuffer と GC、境界条件を確認 | 最大 16 KiB、libev なし |
| 2026-12-30 | prism 2.3.0 | 50ccb92 link / load | 10 拡張の統合試験、ロックの指定不備・不一致を拒否 | パーサーの詳細オプションなし |
| 2026-12-30 | rbs 4.4.1 | 2a4d7c5 link / load | 11 拡張の統合試験、型定義ファイルの読み込み | C パーサーと JRuby 用変換処理 |
| 2026-12-30 | date 3.7.1 | f499a8e link / load | 90 ケースを Wasm 版と照合、12 拡張の統合試験 | 既定の改暦日 |
| 2026-12-30 | msgpack 1.8.8 | 2bae9f6 link / load | 13 拡張の統合試験、バイト列の一致と復号 | 復号は Wasm 版 |
| 2026-12-30 | json 3.3.2 | d406f99 link / load | 14 拡張の統合試験、数値・エスケープの比較 | 解析は Wasm 版 |
| 2026-12-30 | bigdecimal 4.1.4 | 6b11681 link / load | 121 組の比較・乗算、15 拡張の統合試験 | 有限値のみ |
| 2026-12-30 | io-console 0.9.6 | a3864d3 link / load | 16 拡張の統合試験、GC を含む ANSI 出力 | 実端末の入力なし |
| 2026-12-30 | bootsnap 1.27.1 | fe99e26 link / load | ロードパスのキャッシュ再読込と require、17 拡張の走査試験 | ISeq と YAML は除外 |
| 2026-12-30 | ffi 1.17.4 | 9313aca link / load | 18 拡張の統合試験、バッファ長・シグネチャの拒否 | 許可した libc 4 関数のみ |
| 2026-12-30 | sqlite3 2.12.0 | ab69716 link / load | 公開コミットから go install した gruby で 19 件、Active Support、Active Record の統合試験に合格 | ネイティブ版はインメモリのみ。ファイル DB は Wasm 版 |
| 2026-12-30 | 部分対応 13 件 | 4d524b8 link / load | 各 Gem の追加試験と 19 件の同時組み込み、Active Support、Active Record に合格 | 対応範囲は上表を参照。自動選択は引き続き対象外 |

関連資料は [Rails 全体の互換性](rails-coverage.md) と [ランタイムの制約](runtime.md) を参照。

### 上流テスト全体の実行記録

2026-12-31 の初回実行では macOS arm64 で全 13 件を link と load の両方で実行した。
Wasm CRuby 4.1.0、ruby-wasm `6d5633b`、rubywasm2go `2d3adc4` を使用した。
go-ruby は ffi が `bea3d4e`、ほかの 12 件が `277f5e7`。この間の変更は RBS の検証手順のみ。
RBS には Prism、io-console、OpenSSL を同梱し、子 VM 用に最小 Gemfile と RUBYLIB を設定した。
1 GiB の VM に収まるよう、全 238 ファイルを最大 8 ファイルずつ 33 組に分けた。
両モードで重複と欠落がないこと、各組のネイティブ経路と集計を確認し、各 72,835 アサーションを記録した。
`--rbs-jobs 5` で組ごとに独立した VM を起動し、結果は元の順序で集計した。
ThreadMutex から始まる組は、前回の記録では 48 件中 3 件失敗、4 件エラーだった。
検証対象が 87 件になった段階で 6 件失敗、3 件エラーを確認した。
Thread のサブクラスを維持するよう修正後、同じ 87 件で失敗 0 件、エラー 2 件になった。
RBS 全体では前回よりエラーが 16 件減り、スキップが 7 件増えた。
この 7 件は SSLSocket の定数参照で止まっていたテストが、未対応メソッドに対する
上流の省略判定まで進んだもの。いずれも成功には含めていない。
Ractor の 25 件では、ゲストのハンドルが CRuby の Ractor 型と異なるため
join、send、select の 3 件が失敗し、monitor と unmonitor の 2 件がエラーとなった。

sqlite3 と Bootsnap はゲストの待機処理を修正した go-ruby `3b7b3e8` で再実行した。
sqlite3 は全 22 ファイルを seed 60866 と 43383 で両モードとも実行し、各 797 アサーションを確認した。
キューの受け渡し、ロック待機、リトライ時のタスク切り替えにより、待機関連の 4 エラーを解消した。

Nokogiri は go-ruby `1b330c2` で全 101 ファイルを seed 4321 で再実行した。
両モードで各 6,230 アサーション。上流の 39 ソースファイルの一致とネイティブ登録を確認した。
同じ seed の詳細ログでテスト名ごとの成功数を比較し、従来の 367 件から 1,440 件に増えた。
上流の SaveOptions を読み込んだことで 9 件が追加され、すべて通過した。
準備中にエラーになっていた 4 件で上流のスキップ判定まで進んだ。
内訳は libxml2 の名前空間パッチ、実行時間の判定、未宣言の実体参照、JRuby 専用の XSLT 試験。
この 4 件も合格には含めていない。

go-ruby `2fe29d4` で Nokogiri の全 101 ファイルを同じ seed 4321 で再実行した。
両モードで上流 39 ファイルの一致とネイティブ登録を確認し、各 6,869 アサーションを実行した。
XML・HTML4 の SAX と PushParser に対応し、成功は各 1,593 件に増えた。
詳細ログで従来の成功 1,440 件をすべて確認した。PushParser は 29 件成功、2 件スキップ。
新たにスキップとなった 2 件は TestSaxEntityReference で、準備中のエラーが解消して
上流の `MockServer not supported` 判定に到達した。成功数には含めていない。
SAX には外部実体、空パスの判定、大きな実体展開の課題が残る。

go-ruby `8e17a06` で Nokogiri の全 101 ファイルを seed 4321 で再実行した。
上流 39 ファイルの一致と両モードでのネイティブ登録を確認し、各 7,078 アサーションを実行した。
詳細ログでテスト名ごとの成功数を比較し、従来の 1,593 件に 85 件が加わり各 1,678 件が成功した。
スキップの対象は同じ 132 件。DTD、DTDEncoding、AttributeDecl、ElementDecl、ElementContent、
EntityDecl の 65 件はすべて成功した。外部 DTD は DTDLOAD を指定したときのみ、
ゲスト内の同じディレクトリにある 64 KiB 未満のファイルから宣言を読み取れる。
外部実体の展開や外部 DTD による既定属性の適用には対応していない。

go-ruby `e6f57ac` で OpenSSL 4.1.0 の上流 57 ファイルの一致と 34 オブジェクトの組み込みを確認した。
link と load で各 36 テストファイルを読み込み、各 2,856 アサーションを実行した。
成功は各 40 件から 190 件に増え、従来成功した 40 件もテスト名で照合した。
Digest 17 件、ASN.1 29 件、Config 18 件、X.509 の Name・Certificate・Request・Extension・Attribute 計 68 件はすべて成功した。
証明書の署名検証は指定した公開鍵で行う。この時点では信頼ストアやホスト名の検証には対応していなかった。

従来 0 を返していたバージョン番号をネイティブの値に変更し、ビルド時と実行時の OpenSSL 3.5.10 を記録した。
上流の条件分岐で Cipher、Digest、KDF、SSLSession に各 1 件が加わり、
OpenSSL 3 未満用の RSA 2 件・EC 2 件・DH 1 件が定義されず、合計は 686 件から 685 件になった。
SHAKE の出力長と ML-DSA のテストは早期リターンせず成功した。scrypt の 2 件が成功し、保留は 0 件になった。省略 3 件は成功数に含めていない。

同じ `e6f57ac` で OpenSSL を同梱する RBS も 238 ファイル全体を再実行した。
各 4,798 件、74,249 アサーションで、成功は 4,282 件から 4,398 件に増えた。
全 33 組のファイル構成を照合し、実行数が増えたのは OpenSSL を含む組のみ（265 件から 335 件）。
上流の省略は Digest の `squeeze` と PKey の `get_param` で 2 件減り、
X.509 の CRL の `by_serial`、StoreContext の `clear_flags` と `flags` で 3 件増えた。

go-ruby `075e8fb` で Bootsnap 1.27.1 の上流 2 ファイルの一致を確認し、22 テストファイルを seed 60866 で実行した。
link と load は各 446 アサーションで、成功は各 161 件から 181 件に増えた。スキップは各 13 件。
上流のパス計算とハッシュを使い、ゲスト内に 32 バイトのヘッダーとキャッシュ本体を保存する。
ファイルを差し替えても、そのバイトコードを読み込まないことを両モードで確認した。
`File.chmod` は VM 内のメモリファイルに限定し、マウント先の権限変更は拒否する。
ファイルを開く際に所有者の権限を確認する。POSIX の所有者変更やグループ権限は未対応。
残るエラーは `test_input_to_storage_invalid_instance_of_expected_type` の 1 件。
Minitest の `capture_subprocess_io` で使う `$stderr.dup` が WASI で `Errno::ENOTSUP` になる。

ruby-wasm `9542b19` と rubywasm2go `56b5c34` は、VM 内の `/dev/fd` と WASI の
`fd_renumber` で CRuby の記述子の複製と復元に対応した。go-ruby `858f228` でこの公開モジュールを使い、
同じ seed で Bootsnap の失敗・エラーが両モードとも 0 件になった。標準エラー出力の復元、
ファイルオフセットの共有、片方の記述子を閉じた後の読み取りも確認した。

さらに `05dbbc0` で VM が生成したバイナリを CRuby の ISeq ローダーに渡した。
キャッシュファイルの破損、大きなバッファーの再利用と解放、ヒット時の直接読み込みの 3 件が成功し、
各 465 アサーション、185 件成功となった。残る省略は `fork` が 6 件、所有者判定が 3 件、YJIT が 1 件。
`--verbose` のログで各理由を確認した。ゲスト内のファイルを直接バイトコードとして実行することはない。

`82a0cea` で OpenSSL の全 36 ファイルを再実行し、各 2,892 アサーション、201 件成功となった。
従来の成功 190 件を名前で照合し、追加や消失したテストはなかった。
上流の Cipher で出力バッファー、リセット、パディング、可変長 IV、GCM-SIV、鍵ラップなどを確認した。
GCM は 16 バイトの認証タグを要求し、短縮タグを含むテストにはエラーが残る。
認証失敗時に平文を返さず `final` が `AuthTagError` を送出することを別途確認した。

公開ランタイムを使う `858f228` で 13 件の全 588 ファイル、各 37,968 件を両モードで再実行した。
この時点ではそのうち Bootsnap を `05dbbc0`、OpenSSL・RBS・ffi を `82a0cea` の再実行結果で更新した。
RBS は各 74,363 アサーション、4,409 件成功。前回の `c08fe37` から、
ファイル権限関連で 6 件、IO の再オープンで 1 件、暗号関連で 2 件のエラーと 2 件の省略が解消した。
`python3 compat/gem_report.py --compare-cases 前回の結果ディレクトリ` で OpenSSL と Bootsnap の
テスト名と成否を前回およびモード間で照合できる。

sqlite3 は `0c0feb5` で seed 60866 の全 22 ファイルを両モードで再実行した。
上流 14 ファイルの一致を検証し、各 815 アサーション、412 件成功。ファイル DB のロックと
busy ハンドラを Wasm 側の SQLite に任せ、両ランタイムをまたぐバックアップ 6 件が成功した。
ネイティブ DB をコピー元にする場合は開始時のスナップショットを使い、直列化に 64,000 バイトの
制限がある。コピー先にする場合は完了時に main を置換する。非対応ビルドで子 Ractor が
DB を開いた際の `UnsafeError` も親 VM が `RemoteError` の原因として受け取れるようになった。

ruby-wasm `6c5d1f6`、rubywasm2go `ea2f646`、go-ruby `2a40b80` で
全 13 件を再実行した。各 Gem のビルドログで上流ソースの一致を確認し、両モードで
588 ファイル、37,968 件を集計した。RBS は各 74,373 アサーション。
`$?`、`$CHILD_STATUS`、子 Ractor の終了通知が成功した。
`unmonitor` の戻り値が CRuby の Ractor 型と一致しない問題と、
`Process::Status.wait` の引数に関する失敗は残っている。

RBS はさらに `4cfc7ae` で全 238 ファイルを再実行した。各 74,548 アサーション。
ファイル権限、同じ所有者・グループの維持、`Dir.fchdir` の 12 件が両モードで成功した。
`--compare-cases` は RBS の失敗・エラー・省略・保留も名前で照合する。
上流ログにすべての成功ケース名は出ないため、ファイル数とテスト件数の比較も併用する。

前回の測定では RBS のみ `1667409` の再実行結果を使用した。両モードで各 74,662 アサーション、
4,434 件成功。Open3 の capture、popen と `Kernel.system` の 10 件が追加で通過した。
ほかの 12 件は `2a40b80` の結果。合計は各モードで 193 件失敗、1,142 件エラー、
273 件スキップ・省略、3 件保留。スキップや保留は成功に含めていない。

Nokogiri は go-ruby `14ac01d` で更新した。macOS arm64、システムの
libxml2 2.9.13 で上流ソース 39 ファイルの一致と 36 オブジェクトを確認した。
link と load でそれぞれ全 101 ファイルを seed 4321 で実行し、7,502 アサーション、
1,855 件成功。前回から成功が 177 件増えた。XSD、Relax NG、処理命令、
名前空間付き属性、兄弟要素の移動、XML Reader、64 KiB を超える HTML の処理を改善した。
`--compare-cases` で新たな失敗・エラーの名前は両モードとも 0 件だった。
通常のログからはスキップした個々のテスト名までは比較できない。
この時点の 13 件の集計は各モードで 37,968 件中 36,534 件成功、183 件失敗、975 件エラー、
273 件スキップ・省略、3 件保留。

go-ruby `25aac62` で OpenSSL と RBS を再実行した。
macOS arm64、OpenSSL 3.5.10 で、両モードとも上流ソース 57 ファイルの一致と
34 オブジェクトの組み込みを確認した。

- OpenSSL は全 36 ファイル、各 3,525 アサーション、270 件成功。
  上流が `prime` の有無で定義を切り替える `test_prime` を実行するため、
  [テスト専用の依存](../compat/gemext/openssl-gems.txt)に追加した。実行数は 685 件から 686 件に増えた。
  BN 31 件、RSA 28 件がすべて成功。成功数の増分は BN 31 件、RSA 22 件、DSA 8 件、
  汎用 PKey 6 件、EC 2 件。以前成功したケースが失敗・エラー・省略になった例はなかった。
  署名オプション、鍵共有、暗号化した秘密鍵の入出力などを上流の C メソッドで検証した。
- RBS は OpenSSL を含む全 238 ファイルを 33 組に分け、各 74,931 アサーション、
  4,474 件成功。エラーが 40 件減り、新たに失敗・エラー・省略・保留となった名前はなかった。
- 13 件の合計は各モード 588 ファイル、37,969 件中 36,643 件成功、
  183 件失敗、867 件エラー、273 件スキップ・省略、3 件保留。

go-ruby `6715990` で OpenSSL、nio4r、RBS を再実行した。残り 10 件は前回の集計を使用した。
上流テストと C ソースを変更せず、以下の結果を両モードで確認した。

- OpenSSL は全 36 ファイル、686 件中 467 件成功。アサーションは 4,800 件。
  上流の `openssl/ssl.rb` と `openssl/buffering.rb`、C 拡張の接続情報取得メソッド、
  SDK のメモリ BIO と libssl を使用した。ホストのソケットは使用していない。
  通常の TCP、TLS、IO ラッパーを使う TLS の各 50 件がすべて成功し、TestSSL でも 47 件改善した。
  前回エラーの 405 件は成功 197 件、失敗 49 件、エラー 159 件に分かれた。
  以前の成功 270 件、失敗 9 件、省略 2 件は変化しなかった。
- nio4r は OpenSSL 4.1.0 もビルドし、全 8 ファイル、119 件中 118 件成功。
  上流 C ソースは nio4r 26 ファイルと OpenSSL 57 ファイルの一致を確認した。
  TLS 1.2 の 5 件に加え、上流の定数判定で有効になった TLS 1.3 の 5 件もすべて成功した。
  UDP の 1 件は上流が無条件で保留にしている。
- RBS は全 238 ファイルを 33 組で実行し、4,798 件中 4,503 件成功。アサーションは 75,809 件。
  TLS、Net::HTTP、ソケットの 29 件が新たに成功した。エラーから失敗に変わった 2 件は
  `local_address` と `remote_address` の戻り値が `Addrinfo` 型と異なる。
  前回の省略から 4 件成功し、別の 4 件でエラーから上流の省略判定まで進んだ。
- 全 13 件の集計は各モード 588 ファイル、37,974 件中 36,879 件成功、
  229 件失敗、590 件エラー、273 件スキップ・省略、3 件保留。

go-ruby `c5c5896` で OpenSSL、nio4r、RBS の全テストを両モードで再実行した。
残り 10 件は前回の集計を使用した。上流テストの変更や独自の除外はない。

- OpenSSL は全 36 ファイル、686 件中 472 件成功、4,822 アサーション。
  `SSLContext` と `SSLSocket` の複製禁止、暗号スイート一覧、上流 C 実装による
  `export_keying_material`、ローカルアドレス指定、接続前の同期クローズで 5 件改善した。
- RBS は全 238 ファイル、4,798 件中 4,569 件成功、76,391 アサーション。
  失敗 3 件とエラー 63 件が成功に変わった。前回の成功と省略の判定は変わらなかった。
  `local_address` と `remote_address` は `Addrinfo` を返すようになった。
  ソケット関連の 10 ファイルは個別診断でも 48 件全件成功した。個別診断は合計に含めていない。
  [ゲスト内の名前解決](runtime.md#database-and-gem-adapters)で localhost の正引きと逆引きに対応した。
  外部 DNS サーバーへの TCP 接続を要求する `test_make_tcp_requester` は引き続きエラーとなる。
- nio4r は全 8 ファイル、119 件中 118 件成功、UDP の 1 件は上流で保留。
- 全 13 件の集計は各モード 588 ファイル、37,974 件中 36,950 件成功、
  224 件失敗、524 件エラー、273 件スキップ・省略、3 件保留。

go-ruby `d74c7cd` で Nokogiri の全 101 ファイルを両モードで再実行した。
上流 C 拡張の 39 ファイルは無変更。XML 名前空間、XPath の文書・名前空間ノード、
兄弟要素の移動と HTML4 の IO 読み込みを改善した。各モードで 2,358 件中
1,932 件成功、125 件失敗、169 件エラー、132 件スキップ。前回の成功を維持し、
77 件が新たに成功した。他の 12 件の直近結果と合わせ、各モード 588 ファイル、
37,974 件中 37,027 件成功、208 件失敗、463 件エラー、273 件スキップ・省略、3 件保留。

go-ruby `0496527` で XML 正規化と大きなルート要素の転送を改善した。
Nokogiri の全 101 ファイルを seed 4321 で再実行し、上流 C 拡張の 39 ファイルが
無変更であることと、両モードのネイティブ実行を確認した。各モード 2,358 件、
7,738 アサーションで 1,948 件成功、123 件失敗、155 件エラー、132 件スキップ。
正規化の 11 件を含む 16 件が新たに成功した。他の 12 件の直近結果と合わせ、
各モード 588 ファイル、37,974 件中 37,043 件成功、206 件失敗、449 件エラー、
273 件スキップ・省略、3 件保留。

go-ruby `3219d86` で XML Reader に分割読み込みと IO 例外の伝播を実装した。
上流の 1 万要素の文書を含む 13 件が改善した。Nokogiri は両モードとも
全 101 ファイル、2,358 件、7,763 アサーションで 1,961 件成功、
121 件失敗、144 件エラー、132 件スキップ。上流 C 拡張の 39 ファイルは無変更。
ネイティブ実行を確認し、従来の成功ケースの脱落はなかった。
他の 12 件の直近結果と合わせ、各モード 588 ファイル、37,974 件中
37,056 件成功、204 件失敗、438 件エラー、273 件スキップ・省略、3 件保留。

go-ruby `3c00857` で DTD の読み込み、実体参照の保持と XML Reader を改善した。
同じディレクトリにある DTD と実体のファイルをゲスト側で読み込み、
[指定したオプションと制限](../ext/README.md#nokogiri-memory-readers-and-sax)のもとで展開する。
Nokogiri の上流 C 拡張 39 ファイルは無変更。両モードのネイティブ実行で
全 101 ファイル、2,358 件、8,243 アサーション、1,991 件成功、120 件失敗、
115 件エラー、132 件スキップ。従来の成功ケースを維持し、30 件が新たに成功した。
他の 12 件の直近結果と合わせ、各モード 588 ファイル、37,974 件中
37,086 件成功、203 件失敗、409 件エラー、273 件スキップ・省略、3 件保留。

go-ruby `1b167c9` では、長い SAX 文字列を分割転送し、DOM の実体展開を入力サイズに
応じて制限した。約 100 万文字の正当な展開と過大な展開の停止を含む 4 件が改善した。
Nokogiri の上流 C 拡張 39 ファイルは無変更。両モードのネイティブ実行で
全 101 ファイル、2,358 件、8,257 アサーション、1,995 件成功、120 件失敗、
111 件エラー、132 件スキップ。前回の成功を維持した。
他の 12 件の直近結果と合わせ、各モード 588 ファイル、37,974 件中
37,090 件成功、203 件失敗、405 件エラー、273 件スキップ・省略、3 件保留。

go-ruby `cc05e19` で 13 件すべてを再ビルドし、`--parallel-modes` で両モードを実行した。
各 Gem 自身の上流ソース計 627 ファイルの一致を確認した。同梱依存の重複分は含めていない。
`gem_report.py --audit` でビルドログ、ネイティブ登録、読み込み完了、テスト集計を照合した。
各モード 588 ファイル、37,974 件中 37,120 件成功、205 件失敗、373 件エラー、
273 件スキップ・省略、3 件保留。全件合格は date と io-console の 2 件。

RBS は各 238 ファイル、33 バッチ、4,798 件、76,667 アサーション、4,599 件成功。
ゲストのユーザー・グループ情報とホームディレクトリで 9 件、ファイル権限とコピーで 8 件、
仮想プロセスの属性で 10 件、CLI で 3 件が新たに成功した。
`ruby -S bundle install` が起動するようになり、従来エラーだった 13 件は
外部通信が許可されずアサーション失敗になった。前回比で失敗が 2 件増えたため、
旧集計との `--compare` は両モードでこの差を検出した。エラーは 32 件減り、
`--compare-cases` で比較できた範囲では、新たに失敗したテスト名はなかった。
残り 12 件の集計は前回と同じ。比較可能な名前とログの制約は
[ランナーの説明](../compat/README.md) に記載した。

go-ruby `c12587e` で OpenSSL と、同じ拡張を組み込む RBS・nio4r を再実行した。
OpenSSL 4.1.0 は上流ソース 57 ファイルの一致を確認。両モードとも 36 テストファイル、
686 件、4,974 アサーション、494 件成功。前回から 22 件増えた。
`X509::Store#verify` はゲストの信頼済み証明書と中間証明書を分け、
libcrypto でチェーンを検証する。エラー番号・理由・深さは上流 `ossl_x509store.c` から取得する。
ゲストの CA ファイル、証明書の有効期間・用途、クライアント証明書の選択、
TLS Finished メッセージの取得などを検証した。
[SDK の対応範囲と制限](../ext/README.md#openssl-primitives) も参照。

RBS は各 238 ファイル、4,798 件、76,749 アサーション、4,604 件成功。
SSL オプションと、従来省略されていたストアのフラグ操作 4 件が成功した。
nio4r は各 119 件中 118 件成功、1 件保留。
他の 10 件は `cc05e19` の結果を使用した。各モード 588 ファイル、37,974 件中
37,147 件成功、197 件失敗、358 件エラー、269 件スキップ・省略、3 件保留。
前回との集計比較とテスト名による比較の両方で新たな失敗は検出されなかった。

go-ruby `1449c48` と `2bdffc0` で CRL、証明書ストアの検証コールバック、
PKCS#12 を追加し、`2bdffc0` で OpenSSL・RBS・nio4r の上流テストを再実行した。
OpenSSL は上流ソース 57 ファイルの一致と 34 オブジェクトの組み込みを確認した。
両モードとも 36 テストファイル、686 件、5,155 アサーション、520 件成功。
前回から 26 件増え、`TestX509CRL`、`TestX509Store`、`TestPKCS12` は全件通った。
1,000 件の失効エントリー、証明書の失効判定、検証中の例外、秘密鍵のみの
PKCS#12 などを含む。TLS での失効判定と誤ったパスワードの拒否は SDK の追加テストでも確認した。

RBS は各 238 ファイル、4,798 件、76,802 アサーション、4,609 件成功。
CRL と PKCS#12 関連でエラー 4 件と省略 1 件が成功に変わった。
nio4r は各 119 件中 118 件成功、UDP ソケットの書き込み待ちが 1 件保留。

go-ruby `5b3a841` で Nokogiri を再実行した。上流 39 ファイルの一致と
36 オブジェクトの組み込みを確認した。両モードとも 101 テストファイル、
2,358 件、8,297 アサーション、2,005 件成功。前回から 10 件増えた。
上流の `xml_node.c` によるノードの順序比較と特殊文字の変換、
上流の Slop デコレーター、HTML タイトルの更新を検証した。
文書型宣言より前にある処理命令の順序を維持することも確認した。

この 4 件と `cc05e19` の残り 9 件を集計した。各モード 588 ファイル、
37,974 件中 37,188 件成功、195 件失敗、320 件エラー、268 件スキップ・省略、3 件保留。
前回より成功が 41 件増えた。未実行、スキップ・省略、保留は成功に含めていない。
`--audit --compare --compare-cases` でソース・ログ・集計を照合し、
名前で比較できた範囲では新たな失敗を検出しなかった。
`5b3a841` で `make test`、`make compat`（67 件）と Rails の拡張統合テスト
（各モード 19 拡張、ActiveSupport、ActiveRecord）も通った。
これらの件数は上流テストの集計には含めていない。

go-ruby `ee9d12c` で 13 件を両モードで再実行した。上流の C ソースとテストを
変更せず、独自の除外は設けていない。Nokogiri は上流の `xslt_stylesheet.c` で
スタイルシートの解析・変換・出力を行う。XPath と XSLT からゲストの Ruby 関数も呼び出せる。
システムの libexslt が追加で必要になる。Nokogiri の XPath・XSLT と
OpenSSL の CRL・失効項目・証明書ストア検証・PKCS#12 について、各 4 メソッドが
対象拡張の生成ファイルに登録されたことを実行ログで照合した。
この検査だけでは個々のテストで使用した経路までは判定できない。

Nokogiri は各 101 ファイル、2,358 件、8,509 アサーション、2,071 件成功。
前回から失敗が 10 件、エラーが 56 件減った。13 件の合計は各モード 588 ファイル、
37,974 件中 37,254 件成功、185 件失敗、264 件エラー、268 件スキップ・省略、3 件保留。
未実行、スキップ・省略、保留は成功に含めていない。
`--audit --compare --compare-cases` でソース・ログ・集計を照合し、
名前で比較できた範囲では新たな失敗を検出しなかった。
別途 `make test`、`make compat`（67 件）、Nokogiri の追加テスト、
Rails の統合テスト（各モード 19 拡張、ActiveSupport、ActiveRecord）も通った。

go-ruby `df7172e` で Nokogiri 1.20.0 の全 101 ファイルを seed 4321 で再実行した。
上流 C ソース 39 ファイルの一致と 36 オブジェクトの組み込みを確認した。
各モード 2,358 件、8,666 アサーション、2,149 件成功。失敗 49 件、エラー 28 件、
スキップ 132 件で、前回より成功が 78 件増えた。ノードの親の変更と XML Builder の
テストには失敗・エラーが残っていない。上流テストへの変更や独自の除外はない。

XML 要素の移動では接頭辞と URI の両方が一致する宣言を再利用する。
異なる URI が同じ接頭辞で宣言されていれば、移動した要素で元の URI を宣言する。
`remove_namespaces!` では上流の `xml_document.c` が名前空間を削除し、
SDK が走査後に宣言を解放する。削除前の Ruby オブジェクトには変更が反映されないため、
文書からノードを取得し直す必要がある。[SDK の対応範囲](../ext/README.md#nokogiri-memory-readers-and-sax) も参照。

他の 12 件には `ee9d12c` の結果を使用した。合計は各モード 588 ファイル、
37,974 件中 37,332 件成功、124 件失敗、247 件エラー、268 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` による照合で、名前で比較できた範囲では
新たな失敗を検出しなかった。成功数にはスキップ・省略、保留、未実行を含めていない。

同じ SDK で `make test`、`make compat`（67 件）、Nokogiri の追加テストと
Rails の統合テスト（各モード 19 拡張、ActiveSupport、ActiveRecord）も通った。
上流テストの成功数には加えていない。

go-ruby `86f08f9`、`75483b1`、`6a35670` の変更を検証するため、
13 件すべての上流テストを link と load で再実行した。各モードで 588 ファイルを読み込み、
13 拡張のネイティブ登録を確認した。テストと上流 C ソースへの変更、独自の除外はない。
各モードで 37,974 件中 **37,392 件成功**、89 件失敗、222 件エラー、
268 件スキップ・省略、3 件保留。未実行、スキップ・省略、保留は成功に含めていない。
`--audit --compare --compare-cases` でソース、実行ログ、件数を照合し、
名前で比較できた範囲では新たな失敗を検出しなかった。

Nokogiri は各モードで全 101 ファイル、2,358 件、8,803 アサーションを実行した。
上流 C ソース 39 ファイルの一致と 36 オブジェクトの組み込みを確認した。
成功は 2,209 件で前回より 60 件増えた。残りは失敗 14 件、エラー 3 件、スキップ 132 件。
上流の `nokogiri.rb` を使用し、SDK で XPath の大量の検索結果を分割して返す。
文書断片の検索、XInclude、UTF-16 の入出力、65,535 行を超える XML の行番号、
バージョン情報を調べる子 Ruby の起動を検証した。子 Ruby はゲストプロセスを
有効にした場合に別の Wasm セッションで実行する。

別途 `make test`、`make compat`（67 件）、Nokogiri の追加テスト、
Rails の統合テスト（各モード 19 拡張、ActiveSupport、ActiveRecord）も通った。
上流テストの成功数には加えていない。

go-ruby `229f684`、`3a33f52` でゲストのパイプ読み取り時の協調スレッド実行と、
OpenSSL の EC・HPKE を変更し、全 13 件を link と load で再実行した。
続いて `fc747cd`、`3bb8d96` で鍵パラメータと TLS を変更し、OpenSSL を組み込む
openssl、nio4r、rbs の 3 件を両モードで再実行した。残り 10 件は `3a33f52` の結果を使用した。

2026-12-31 の Rails 統合試験で 13 Gem の 627 ファイルと 14 拡張の 176 オブジェクトを再照合した。
上流テストは両モードで各 588 ファイル、37,974 件中 **37,496 件成功**（104 件増）、
80 件失敗、139 件エラー、256 件スキップ・省略、3 件保留。全 13 件のネイティブ登録を確認した。
上流テストの変更や独自除外はない。未実行、スキップ・省略、保留は成功に含めていない。
`--audit --compare --compare-cases` で照合し、名前で比較できた範囲で新たな失敗はなかった。

RBS は各モードで全 238 ファイル、4,798 件中 4,648 件成功（39 件増）。
OpenSSL の型テストでエラーが 27 件、HPKE とソケットへの証明書登録で省略が 12 件減った。

OpenSSL 4.1.0 は各モードで上流ソース 57 ファイルの一致、34 オブジェクトの組み込み、
EC・HPKE・パラメータ生成メソッドのネイティブ登録を確認した。OpenSSL 3.5.10 で
36 ファイル、686 件、5,511 アサーションを実行し、585 件成功（65 件増）。
EC、HPKE、DH、DSA、TLS の一時鍵取得、複数証明書の選択を検証した。
失敗とエラーの計 99 件のうち、TLS とセッションが 47 件、OCSP が 22 件、PKCS#7 が 21 件。
残り 9 件は PKey、Cipher、FIPS、Netscape SPKI、固定長比較に関するもの。

別途 `make test`、`make compat`（67 件）、OpenSSL の追加テスト、
Rails 統合テスト（各モード 19 拡張、ActiveSupport、ActiveRecord）も通った。
これらは上流テストの成功数に含めていない。

go-ruby `4af9999` で OpenSSL の OCSP に対応した。
[SDK の C ヘッダー](../ext/sdk/include/gruby/openssl_ocsp_api.h)から上流 `ossl_ocsp.c` の
証明書 ID の生成・比較、nonce、失効状態の追加、有効期間の判定、署名・検証、DER 出力を呼ぶ。
署名前の応答はゲスト側で入力を保持し、ネイティブ呼び出しごとに再構築する。
検証コールバックには現在の証明書、エラー番号、深さを渡す。チェーン全体と CRL の参照は未対応。
両モードで `__ocsp` と `__ocsp_constants` が同一のネイティブ拡張に登録されたことを確認した。

各モードで OpenSSL の 36 ファイル、686 件、5,594 アサーションを実行した。
OCSP の上流 22 件はすべて成功。OpenSSL 全体では 607 件成功、37 件失敗、40 件エラー、
FIPS 環境専用の 2 件は省略された。上流のテストと C ソースに変更はなく、独自除外もない。
`make test`、`make compat`（67 件）、OpenSSL の追加テスト、Rails 統合テストも通った。

今回も OpenSSL を組み込む openssl、rbs、nio4r を link と load で再実行した。
RBS の `OpenSSLOCSPBasicResponsePKITest#test_add_nonce` も両モードで成功した。
残り 10 件は `3a33f52` の実行結果を使用した。各モードで全 588 ファイルを読み込み、
37,974 件中 **37,519 件成功**（23 件増）、80 件失敗、116 件エラー、256 件スキップ・省略、
3 件保留。未実行・省略・保留を成功に含めていない。`--audit --compare --compare-cases`
でネイティブ登録と集計を照合し、名前で比較できた範囲で新たな失敗はなかった。

go-ruby `41d78ff` で [PKCS#7 と S/MIME](../ext/sdk/include/gruby/openssl_pkcs7_api.h)、
`8a4b031` で [Netscape SPKI](../ext/sdk/include/gruby/openssl_spki_api.h) に対応した。
上流 `ossl_pkcs7.c` の署名・検証、暗号化・復号、S/MIME の読み書きと、
`ossl_ns_spki.c` のチャレンジ処理、署名・検証、DER と Base64 の変換を使用する。
ゲストには DER を保持し、SDK が署名者・受信者の情報を取り出す。
PKCS#7 の暗号化は AES-CBC、署名者・受信者・証明書は各リスト 64 件まで。
ストリーミングには未対応。検証コールバックは OCSP と共通の実装を使用する。

各モードで OpenSSL 4.1.0 の全 36 ファイル、686 件、5,710 アサーションを実行した。
PKCS#7 の 21 件と SPKI の 2 件はすべて成功。OpenSSL 全体は 630 件成功、37 件失敗、
17 件エラー、2 件省略。上流の `cipher.rb` を読み込んだ際に発生した
`random_key` と `random_iv` の再定義を解消し、子 VM の 3 件も再び成功した。
`__pkcs7`、`__pkcs7_constants`、`__spki` の定義元をネイティブ登録の監査に追加した。

openssl、rbs、nio4r の上流テストを両モードで再実行し、残り 10 件は
`3a33f52` の実行結果を使用した。RBS は全 238 ファイル、4,798 件中 4,652 件成功。
PKCS#7 の定数とテキスト出力、SPKI の署名の 3 件でエラーを解消した。
上流 C ソースとテストへの変更や独自除外はない。

13 件の集計は各モードで全 588 ファイル、37,974 件中 **37,545 件成功**（26 件増）、
80 件失敗、90 件エラー、256 件スキップ・省略、3 件保留。
未実行・省略・保留は成功に含めていない。`--audit --compare --compare-cases` で
ネイティブ登録と集計を照合し、名前で比較できた範囲で新たな失敗はなかった。
`make test`、`make compat`（67 件）、OpenSSL の追加テスト、Rails 統合テストも通った。
統合試験で 13 Gem の 627 ファイル、14 拡張の 176 オブジェクトを再照合した。

2026-12-31、`7c67930` で OpenSSL の上流ソース 57 ファイルを変更せずに
34 オブジェクトをビルドした。libssl のハンドシェイクを中断し、ゲスト Ruby で
SNI の証明書選択、ALPN のプロトコル選択、クライアント側の証明書検証を行って再開する。
ALPN の取得には上流の `ossl_ssl.c` を使用。通信相手の IO、非同期処理、
コールバックの橋渡しは SDK が担当する。上流の MRI 用バインディング全体を
そのまま使用しているわけではない。

両モードとも OpenSSL は 686 件、5,845 アサーション、652 件成功（22 件増）、
16 件失敗、16 件エラー、2 件省略。TLS セッション再開などが残る。
追加テストでは同一の接続で SNI、ALPN、証明書検証を併用できることと、
信頼済みの証明書でもコールバックが拒否すれば接続に失敗することを確認した。
Rails 統合テストでは両モードで 19 件の API と Active Support、Active Record を確認した。

`88e73bc` で SSLSocket の min_version= と max_version= が引数をそのまま返すよう修正。
RBS で省略されていた 2 件が成功し、4,798 件中 4,654 件成功。全 238 ファイルを
33 組に分け、各モード 77,116 アサーションを確認した。openssl、rbs、nio4r は
この版で両モードを再実行し、残る 10 件は `3a33f52` の結果を使用した。
上流テストの変更・独自除外はない。`make test` と `make compat`（67 件）も成功。

各モードで 13 件、588 ファイル、37,974 件中 **37,569 件成功**（24 件増）、
59 件失敗、89 件エラー、254 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録と集計を照合し、
名前で比較できた範囲で新たな失敗はなかった。成功数には Wasm や Ruby に
処理を委ねる API も含む。未実行・省略・保留は含めていない。

2026-12-31、`ef7d733` で Nokogiri 1.20.0 の上流ソース 39 ファイルと
36 オブジェクトを照合した。SDK から libxml2 の `xmlAddChild`、`xmlAddPrevSibling`、
`xmlAddNextSibling` を呼び、テキストが結合された場合は元の Ruby オブジェクトからも
同じ内容を参照できるようにした。HTML4 は出力用のコピーで `htmlSetMetaEncoding` を呼ぶ。
この処理は SDK が担当し、上流の `xml_node.c` の移動処理全体を使う段階には至っていない。

Nokogiri の全 101 ファイルを変更・独自除外なしで seed 4321 で再実行。
各モードで 2,358 件、8,807 アサーション、2,213 件成功、10 件失敗、3 件エラー、
132 件スキップ。テキストの移動 3 件と HTML4 の文字コード変換 1 件が成功に変わった。
残り 12 Gem は `1357605` の集計を引き継いだ。13 件の合計は各モード 588 ファイル、
37,974 件中 **37,573 件成功**（4 件増）、55 件失敗、89 件エラー、
254 件スキップ・省略、3 件保留。ネイティブ登録と集計の監査に通り、
失敗・エラーの名前を比較した範囲で新たな失敗はなかった。
`make test`、`make compat`（67 件）、Nokogiri の追加テストと Rails 統合テストも成功した。

2026-12-31、`fc917a2` で SAX の外部実体をゲスト側のファイルから読み込めるようにした。
`replace_entities` が有効な場合のみ libxml2 で宣言を読み取り、置換データを上流の
SAX コールバックに渡す。未使用の宣言もゲストファイルの読み出しを伴うため、
信頼できる XML に限って有効にする。XSD の相対 `xs:include` は同じ名前空間で
既定の設定が一致する場合に SDK が宣言を結合し、上流の C 実装で検証する。
いずれもホストのファイルローダーは変更しない。[制限と対応範囲](../ext/README.md#sax-callbacks)。

Nokogiri の上流ソース 39 ファイル、36 オブジェクトを照合し、全 101 テストファイルを
変更・独自除外なしで seed 4321 で再実行。link、load とも 2,358 件、8,810 アサーション、
2,217 件成功、7 件失敗、2 件エラー、132 件スキップ。SAX 3 件とスキーマ 1 件が改善した。
他の 12 Gem は `bf36413` の結果を引き継いだ。13 件の合計は各モード 588 ファイル、
37,974 件中 **37,577 件成功**（4 件増）、52 件失敗、88 件エラー、254 件スキップ・省略、
3 件保留。ネイティブ登録と集計を照合し、Nokogiri の失敗・エラー名の比較でも
新たな失敗はなかった。`make test`、`make compat`（67 件）、Nokogiri の追加テスト、
Rails 統合テストも成功した。

2026-12-31、`4bd770e` で OpenSSL 4.1.0 の上流 `ossl_pkey.c` の
`encapsulate`、`decapsulate`、`sign` を SDK から呼び出した。libcrypto 3.5.10 で
EC と X25519 の DHKEM、ML-KEM-768、HMAC 鍵による署名が成功した。
固定長比較の引数は Wasm メモリを借りる前に両方の文字列変換を完了し、
変換中に最初の文字列が置き換わっても最新のバイト列を上流 C に渡す。
上流ソース 57 ファイル、34 オブジェクトを照合。両モードで全 36 ファイル、
686 件、5,862 アサーション、657 件成功（5 件増）、16 件失敗、11 件エラー、
2 件省略。追加テストでは ML-KEM-512 と ML-KEM-1024 の往復も確認した。

OpenSSL を組み込む RBS と nio4r も両モードで再実行した。RBS は全 238 ファイルを
33 組に分けて 4,798 件、77,131 アサーション、4,657 件成功。省略されていた
`encapsulate` と `decapsulate` の 2 件と、`to_int` の変換が必要な
`random_bytes` の 1 件が成功した。nio4r は 118 件成功、1 件保留。
他の 10 Gem は `5ef51e6` の集計を引き継ぎ、各モードで 588 ファイル、37,974 件中
**37,585 件成功**（8 件増）、52 件失敗、82 件エラー、252 件スキップ・省略、3 件保留。
上流テストの変更・独自除外はない。`--audit --compare --compare-cases` で
ネイティブ登録と集計を照合し、名前で比較できる範囲で新たな失敗はなかった。
`make test`、`make compat`（67 件）、OpenSSL の追加テスト、Rails 統合テストも成功した。

`87be026` と `50baa29` で OpenSSL 4.1.0 の上流ソース 57 ファイルを変更せず、
両モードで 34 オブジェクトをビルドした。CCM・OCB は上流 `ossl_cipher.c` の
設定関数を登録し、上流の条件付きテスト 2 件が新たに実行されて成功した。
GCM 復号は引き続き 16 バイトの認証タグを要求する。TLS は SDK が libssl の
ハンドシェイク開始と一時 DH パラメーター要求をゲストの Ruby に通知し、
クライアントの fallback SCSV 設定を libssl に渡す。この経路は上流の
`ossl_ssl.c` だけで動作するものではない。TLS の失敗・エラーが 4 件解消し、
各モードで 688 件、5,918 アサーション、663 件成功、15 件失敗、8 件エラー、2 件省略。

OpenSSL を組み込む RBS と nio4r も両モードで再実行した。RBS は 238 ファイル、
4,798 件、77,141 アサーション。OpenSSLCipherTest のエラーが 1 件解消し、
4,658 件成功。nio4r は 118 件成功、1 件保留。残り 10 Gem は `5c396a3` の結果を
引き継いだ。各モードで 588 ファイル、37,976 件中 **37,592 件成功**（7 件増）、
51 件失敗、78 件エラー、252 件スキップ・省略、3 件保留。上流テストの変更・
独自除外はない。`--audit --compare --compare-cases` でネイティブ登録と集計を
照合し、名前で比較できる範囲で新たな失敗はなかった。`make test`、
`make compat`（67 件）、OpenSSL の追加テストと Rails 統合テストも成功した。

`bb5c8ca` で OpenSSL 4.1.0 の上流 `ossl_ssl_session.c` を接続した。
上流ソース 57 ファイルは無変更。34 オブジェクトをビルドし、
`OpenSSL::SSL::Session` の読み込み、ソケットからの取得、複製、比較、
時刻と有効期間の設定、出力を両モードで確認した。ゲストには DER 形式の
スナップショットを保持する。接続をまたぐキャッシュと再開は未対応。
`test_resumption` はセッション取得を通過し、`SESSION_CACHE_OFF` 未定義で
失敗からエラーに変わった。各モードで 688 件、5,947 アサーション、
669 件成功（6 件増）、12 件失敗、5 件エラー、2 件省略。

上流テスト起動時に `__session` と `__tls_events` が同じネイティブ拡張に
登録されたことを確認し、`UPSTREAM_OPENSSL_SESSION` に記録した。
OpenSSL を組み込む RBS と nio4r も両モードで再実行し、結果に変化はなかった。
他 10 Gem は `d93379b` の結果を引き継いだ。各モードで 588 ファイル、
37,976 件中 **37,598 件成功**、48 件失敗、75 件エラー、252 件スキップ・省略、
3 件保留。上流テストの変更・独自除外はない。`--audit --compare --compare-cases`
で照合し、名前で比較できる範囲で新たな失敗はなかった。
`make test`、`make compat`（67 件）、OpenSSL の追加テストと Rails 統合テストも成功した。

`aea55aa` でゲスト内のソケットに `fileno`、`for_fd` と `SO_LINGER` を追加した。
番号は VM 内のソケットだけを参照し、ホストのファイル記述子は使わない。
TCP で待ち時間ゼロの強制切断を設定すると、相手側は受信済みデータを
読み終えた後で `ECONNRESET` を受け取る。OpenSSL 4.1.0 の
`test_fileno` と `test_connect_systemcallerror` が両モードで成功した。
各 688 件、5,954 アサーション、671 件成功、11 件失敗、4 件エラー、2 件省略。
`test_callback_close_underlying` は `TCPSocket.for_fd` の実行後、
`SESSION_CACHE_CLIENT` が未定義のため失敗する。

今回は共通ランタイムを変更したため、固定した 13 Gem の全 588 ファイルを
両モードで再実行した。上流のテストは変更せず、独自の除外もない。
各モードで 37,976 件中 **37,600 件成功**（2 件増）、47 件失敗、74 件エラー、
252 件スキップ・省略、3 件保留。全 Gem のビルドログで上流ソースの一致を
確認した。`--audit --compare --compare-cases` でネイティブ登録と集計を照合し、
名前で比較できる範囲で新たな失敗はなかった。`make test`、`make compat`
（67 件）、Rails 統合テストも成功した。

`d8f3928` で OpenSSL 4.1.0 のクライアント側セッションキャッシュを接続した。
上流ソース 57 ファイルは無変更。34 オブジェクトをビルドした。
モード設定、統計取得、削除には上流の `ossl_ssl.c` を使う。
キャッシュを有効にした同一の Ruby `SSLContext` で libssl の `SSL_CTX` を共有し、
証明書ストアと検証状態は接続ごとに保持する。SDK が通知を一時保存し、
libssl のエラー情報を取得した後にゲストの Ruby コールバックを呼び出す。

両モードで TLS 1.2 と 1.3 のクライアント通知、通知からの例外、通信中の切断、
削除通知時のエラー保持の計 5 件が新たに成功。各 688 件、5,997 アサーション、
676 件成功、7 件失敗、3 件エラー、2 件省略。追加テストでは 2 接続の統計、
セッションの複製からの削除、ホスト名不一致の拒否も確認した。
サーバーのキャッシュは接続ごとに独立し、セッション再開と外部検索は未対応。
`test_resumption` は `SESSION_CACHE_OFF` の設定を通過し、`session=` が
未定義のためエラーから失敗に変わった。

OpenSSL を組み込む RBS と nio4r も両モードで再実行し、結果に変化はなかった。
残り 10 Gem は `e82db6b` の実行記録を引き継いだ。各モードで 588 ファイル、
37,976 件中 **37,605 件成功**、43 件失敗、73 件エラー、252 件スキップ・省略、
3 件保留。上流テストの変更・独自除外はない。`--audit --compare --compare-cases`
でネイティブ登録と集計を照合し、名前で比較できる範囲で新たな失敗はなかった。
`make test`、`make compat`（67 件）、OpenSSL の追加テスト、Rails 統合テストも成功した。

`2807890` で OpenSSL 4.1.0 のサーバー側セッションキャッシュと接続再開に対応した。
上流ソース 57 ファイルは無変更。34 オブジェクトをビルドした。
`session_add` と `session=` は上流 `ossl_ssl.c` を使用する。外部検索は
libssl の要求時に SDK がゲストの `session_get_cb` を呼び出す。固定証明書の
サーバーでキャッシュを共有し、既定のセッション ID コンテキストはサーバーごとに
分ける。クライアントが相手を検証する場合、またはサーバーがクライアント認証、
ソケットごとの証明書、SNI・ALPN コールバックを使用する場合は完全な
ハンドシェイクを実行する。

両モードで `test_resumption`、`test_server_session_cache`、
`test_ctx_server_session_cb` が新たに成功。各 688 件、6,101 アサーション、
679 件成功、5 件失敗、2 件エラー、2 件省略。追加テストでは別のコンテキストの
チケットと外部キャッシュのセッションが再開されないこと、ホスト名不一致の拒否、
検索中の例外の伝播を確認した。

OpenSSL を組み込む RBS と nio4r も両モードで再実行し、結果に変化はなかった。
その他 10 Gem は `6c75a73` の集計を引き継いだ。各モードで 588 ファイル、
37,976 件中 **37,608 件成功**（3 件増）、41 件失敗、72 件エラー、252 件スキップ・省略、
3 件保留。上流テストの変更・独自除外はない。`--audit --compare --compare-cases` で
ネイティブ登録と集計を照合し、名前で比較できる範囲で新たな失敗はなかった。
`make test`、`make compat`（67 件）、OpenSSL の追加テストと Rails 統合テストも成功した。

`42c2b86` で子 VM からの TLS 接続とゲストの既定設定に対応した。
`ruby -` の後続引数を保持し、親 VM で待ち受け中の TCP ポートに子 VM から
接続できるようにした。ホストのソケットは使わない。ゲストの `OPENSSL_CONF` の
処理範囲は [SDK の説明](../ext/README.md) を参照。OpenSSL 4.1.0 の上流 57 ファイルは
無変更で、34 オブジェクトをビルドした。両モードで `test_ctx_options_config`、
`test_minmax_version_system_default`、`test_respect_system_default_min`、
`test_ractor_client` が新たに成功。各 688 件、6,129 アサーション、683 件成功、
1 件失敗、2 件エラー、2 件省略。

13 Gem 全体を両モードで再実行した。各 588 ファイル、37,976 件中 **37,612 件成功**
（4 件増）、37 件失敗、72 件エラー、252 件スキップ・省略、3 件保留。上流テストの
変更・独自除外はない。`--audit --compare --compare-cases` でネイティブ登録と
集計を照合し、名前で比較できる範囲で新たな失敗はなかった。
`make test`、`make compat`（67 件）、OpenSSL の追加テスト、Rails 統合テストも成功した。
統合テストでは 13 Gem の 627 ファイルと 176 オブジェクトを照合した。

`8a1fab5` で Nokogiri 1.20.0 の上流 39 ファイルと 36 オブジェクトを照合した。
両モードで 2,358 件、8,813 アサーション、2,220 件成功、5 件失敗、1 件エラー、
132 件省略。新たに通過した 3 件は次のとおり。

- SAX の `parse_file` が空のファイル名に対して `Errno::ENOENT` を返すように、
  Wasm 上の `File` と `FileTest` で空文字列の存在・ディレクトリ判定を修正した。
- `test_document_with_initial_space` では、libxml2 が回復時に処理命令として扱う
  XML 宣言を XPath 用の再読込後も保持する。新規作成時は予約名を拒否する。
- `test_create_element_with_invalid_namespace` では、不正な接頭辞の属性を
  Ruby のノードに保持し、名前空間宣言として出力しない。

13 Gem を両モードで再実行し、各 588 ファイル、37,976 件中 **37,615 件成功**（3 件増）、
35 件失敗、71 件エラー、252 件スキップ・省略、3 件保留。上流テストの変更・独自除外はない。
`--audit --compare --compare-cases` でネイティブ登録と集計を照合し、名前で比較できる
範囲で新たな失敗はなかった。`make test`、`make compat`（67 件）、Nokogiri の追加テスト、
Rails 統合テストも成功した。

`b1086ec` で Nokogiri 1.20.0 の同梱 Gumbo を有効にした。Gem の
`extconf.rb --gumbo-dev` で生成した 55 オブジェクトをビルドし、`gumbo-parser` を含む
88 ファイルが原本と一致した。文書・断片の解析に Gumbo と上流 `gumbo.c`、HTML5 出力に
上流 `xml_node.c` を使う。SDK が XML スナップショットを介して Wasm に渡すため、
名前空間や属性の保持に[制限がある](../ext/README.md#html5-documents-and-fragments)。

両モードとも上流 101 ファイルを読み込み、3,085 件、10,830 アサーション、
2,924 件成功、11 件失敗、3 件エラー、147 件省略。上流の条件分岐で実行対象が
727 件増え、成功は 704 件増えた。`--compare --compare-cases` は差分を検出して
終了コード 1。新しい失敗 10 件とエラー 2 件はいずれも HTML5 関連。以前の
メモリ使用量と XSD の 2 件も残る。省略は 15 件増えた。上流テストの変更・独自除外はない。

残り 12 Gem は `8a1fab5` での全体実行を使用した。各モードで 588 ファイル、
38,703 件中 **38,319 件成功**、41 件失敗、73 件エラー、267 件スキップ・省略、
3 件保留。`--audit` で HTML5 の解析・出力を含むネイティブ登録と集計を照合した。
`make test`、`make compat`（67 件）、Nokogiri の追加テスト、Rails 統合テストも成功。
統合テストでは 13 Gem の 676 ファイルと 195 オブジェクトを照合した。

### HTML5 の属性名を保持した後の再検証（`37340d4`）

Nokogiri の SDK で HTML5 の属性名を XML 保存時に可逆変換し、XPath 評価と
HTML 出力の前に復元するようにした。上流の C ソースとテストは無変更。
`link` と `load` でそれぞれ全 101 ファイルを再実行し、3,085 件、10,833 アサーション、
2,935 件成功、1 件失敗、2 件エラー、147 件省略。両モードで成功が 11 件増えた。

残り 12 Gem は `8a1fab5` の実行結果を使用。各モードで 588 ファイル、
38,703 件中 **38,330 件成功**、31 件失敗、72 件エラー、267 件スキップ・省略、
3 件保留。`--audit --compare --compare-cases` でネイティブ登録と集計を照合し、
新たな失敗・エラーがないことを確認した。成功数には SDK や Wasm 側が処理したケースも含む。
`make test`、`make compat`（67/67）、Nokogiri の追加テスト、Rails 統合テストも成功。

### ゲストのハードリンクと Timeout（`16acb1f`）

`rubywasm2go` の `3245d48` でゲストのメモリファイルシステムにハードリンクを実装。
ホストの `/data` を含むリンクは引き続き禁止している。Timeout の例外処理は
同梱の上流ライブラリに委ね、タイマーの監視には協調実行を使用する。

RBS 4.4.1 は両モードで上流 238 ファイルすべてを 33 バッチに分けて実行した。
各モードで 4,798 件、77,190 アサーション、4,665 件成功、22 件失敗、50 件エラー、
61 件省略。File、FileUtils、Pathname の 5 件と Timeout の 2 件が新たに成功。
Date は両モードで 168 件すべて成功。上流 C ソースとテストの変更・独自除外はない。
`make test`、`make compat`（67/67）、Rails の C 拡張統合テストも成功した。

その後、同じ版で残る 11 Gem も再実行。13 Gem 合計は各モードで 38,703 件中 **38,337 件成功**、
31 件失敗、65 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録と集計を照合し、
新たな失敗・エラーがないことを確認した。

### CRuby の CGI 拡張・XML 変換とゲストのファイルロック

`ruby-wasm` の `e644865` で CRuby の `ext/cgi/escape/escape.c` と
`enc/trans/escape.c` を Wasm に組み込んだ。`rubywasm2go` の `e4cd963` を使う
go-ruby `fbb815a` で 13 Gem の全 588 ファイルを両モードで再実行。
各モードで 38,703 件中 38,342 件成功、31 件失敗、60 件エラー、
267 件スキップ・省略、3 件保留。RBS の CGI 2 件と String・Encoding::Converter の
XML エスケープ 3 件が新たに成功した。

`9a261de` では `File#flock` をゲスト内のメモリファイルシステムのロックに接続した。
ホスト側のファイルにはロックを取得しない。RBS の全 238 ファイルを再実行し、
両モードで `FileInstanceTest#test_flock` も成功。各モードで 4,798 件、
77,656 アサーション、4,671 件成功、22 件失敗、44 件エラー、61 件省略。

下表は RBS に `9a261de`、残る 12 Gem に `fbb815a` の結果を使用。
各モードで 38,703 件中 **38,343 件成功**、31 件失敗、59 件エラー、
267 件スキップ・省略、3 件保留。上流 C ソースとテストは無変更で、独自除外はない。
両版で `--audit --compare --compare-cases` によりネイティブ登録と集計を照合し、
新たな失敗・エラーがないことを確認した。`make test`、`make compat`（67/67）、
Rails の C 拡張統合テストも両版で成功。

### ゲストの子プロセスとクロック（`4d35319`、`7d99f44`）

`ruby-wasm` の `871f208`、`rubywasm2go` の `c2f1ceb` を使用。
`Process.spawn` と `Kernel.spawn` を同じゲスト子 VM に接続し、標準入力の転送、
`WNOHANG`、未実行の子のキャンセル、タスクごとの `$?`、WASI の数値クロック ID に対応した。
実行中の子を強制終了する機能はなく、ホストへのシグナル送信も行わない。

`4d35319` で 13 Gem の上流テスト全体を実行。RBS では `to_int` のみを実装した
引数で待機処理がエラーになり、前回との比較が失敗した。`7d99f44` で修正して
RBS の全 238 ファイルを再実行。各モードで 4,798 件、77,775 アサーション、
4,677 件成功、18 件失敗、42 件エラー、61 件省略。前回から 6 件が新たに成功した。

RBS の再実行結果と `4d35319` の残る 12 Gem を合わせ、各モードで 588 ファイル、
38,703 件中 **38,349 件成功**、27 件失敗、57 件エラー、267 件スキップ・省略、3 件保留。
上流 C ソースとテストの変更・独自除外はない。`--audit --compare --compare-cases` で
ネイティブ登録、全ファイルの読み込みと集計を照合し、新たな失敗・エラーがないことを確認。
`make test`、`make compat`（67/67）、Rails の C 拡張統合テストも成功。

### SQLite のファイルロックと WAL（`ce78fa5`）

`ruby-wasm` の [WASI VFS](https://github.com/syumai/ruby-wasm/blob/597be90/wasi_sqlite.c) と
`rubywasm2go` の `b7a852a` を使用。通常の `:memory:` はネイティブ拡張、
ファイル DB は Wasm 内の SQLite が処理する。VM 専用ファイルでは同じ VM の接続間で
ロックと WAL 索引（DB ごとに最大 32 MiB）を共有する。ホストからマウントした
`/data` は従来のドットファイルによるロックを使い、WAL は使えない。

sqlite3 2.12.0 の 22 ファイルをシード 60866 で再実行。各モードで
465 件、821 アサーション、415 件成功、4 件失敗、2 件エラー、44 件省略。
ロックの競合、WAL の読み取りエラー、SQLite のメモリ使用量計測に依存する
`test_default_transaction_mode`、`test_serialize_page_read_error`、
`test_serialize_out_of_memory` が新たに成功した。

`ce78fa5` で全 13 Gem の上流テストを変更・独自除外なしで実行。link、load ともに
588 ファイル、38,703 件中 **38,352 件成功**、26 件失敗、55 件エラー、
267 件スキップ・省略、3 件保留。`--audit --compare --compare-cases` でネイティブ登録、
全ファイルの読み込みと集計を確認し、前回から新たな失敗・エラーがないことを照合した。

再生成で移動した CRuby の実行ループを `d0bfb7f` で Go の最適化対象に戻した。
`ce78fa5` と `d0bfb7f` の両方で `make test`、`make compat`（67/67）、
Rails の C 拡張統合試験（各モード 19 件、Active Support、Active Record）が成功した。

### SQLite の大きなコールバック引数と戻り値（`fc9ce28`）

ネイティブのメモリ DB で、SQLite とゲストの間の大きな文字列・BLOB を
同期呼び出し中にコピーする。1 値 8 MiB、1 ステップまたは 1 バッチの合計 32 MiB が上限。
上流の関数呼び出しと戻り値設定は変更していない。通常のコールバックなしの行取得には
引き続き SDK の 64 KiB の制限がある。

sqlite3 2.12.0 の全 22 ファイルをシード 60866 で再実行した。
各モードで 465 件、821 アサーション、416 件成功、4 件失敗、1 件エラー、44 件省略。
28,000 バイトの引数 127 個を結合する `test_function_gc_segfault` が新たに成功。
`scripts/test-sqlite3.sh` では上流の 14 ファイルと 6 オブジェクトを照合し、
GC、埋め込み NUL、集約、上限超過と例外後の再利用を両モードで確認した。

他 12 Gem は `ce78fa5` の結果を使用。合計は各モード 588 ファイル、
38,703 件中 **38,353 件成功**、26 件失敗、54 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録、全ファイルの読み込み、
集計と前回から新たな失敗・エラーがないことを確認した。
`make test`、`make compat`（67/67）、Rails の C 拡張統合試験（各モード 19 件、
Active Support、Active Record）も成功した。

### 例外後の GC とゲストスレッドのロック（`5b84eaa`、`73e8e48`）

`ruby-wasm` の `7f4ca39`、`rubywasm2go` の `e7b6482` を使用。
例外で呼び出し元に戻るとき、破棄した C スタックに残るレシーバーのアドレスを
GC が生きた参照と判定していた。Wasm の例外処理でスタックポインタを戻す前に
破棄する領域をクリアした。SQLite を使わない[回帰テスト](https://github.com/syumai/ruby-wasm/blob/7f4ca39/test.mjs)
でも修正前の失敗と修正後の成功を確認した。

`5b84eaa` で全 13 Gem を再実行。各モードで 38,703 件中 38,354 件成功、
25 件失敗、54 件エラー、267 件スキップ・省略、3 件保留。
sqlite3 の `test_aggregate_instance_is_released_after_an_exception_in_step` が新たに通り、
各モードで 465 件、821 アサーション、417 件成功、3 件失敗、1 件エラー、44 件省略。

`73e8e48` ではゲストの協調スレッドが終了するときに所有する Mutex と Monitor を解放する。
ワーカーの `Mutex#sleep` はロックを解放して待機し、`wakeup` またはタイムアウト後に
再取得する。途中のビルドでは Monitor へのメソッド追加後に標準ライブラリが別名を定義し、
子 VM の警告で date 1 件、BigDecimal 2 件、OpenSSL 6 件が各モードで失敗した。
標準ライブラリを先に読み込み、別名にもロックの追跡を適用した。

修正後の `73e8e48` で 13 Gem の上流テストを変更・独自除外なしで再実行し、
警告による失敗 9 件が解消した。RBS の全 238 ファイル、4,798 件、77,785 アサーションで
`MonitorMixinConditionVariableInstanceTest#test_wait_1` と
`ThreadMutexInstanceTest#test_sleep` が新たに通った。
各モードで 4,679 件成功、18 件失敗、40 件エラー、61 件省略。

13 Gem の合計は link、load ともに 588 ファイル、
38,703 件中 **38,356 件成功**、25 件失敗、52 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録、全ファイルの読み込み、
集計を照合し、`fc9ce28` と `5b84eaa` の各結果から新たな失敗・エラーがないことを確認した。
`make test`、`make compat`（67/67）、Rails の C 拡張統合試験（各モード 19 件、
Active Support、Active Record）も両版で成功した。

### RBS の RubyGems 依存解決

`3a3c42e` で RBS のテスト依存に rake 13.4.2 を追加し、
`gruby gem install -gem-home` で gemspec と Ruby スクリプトを同梱した。
上流の C ソースとテストは変更せず、独自除外なしで全 238 ファイルを再実行した。
link、load ともに 4,798 件、77,790 アサーション、4,681 件成功、
18 件失敗、38 件エラー、61 件省略。
`GemSingletonTest#test_bin_path` と `#test_finish_resolve` が両モードで通った。
`make test`、`make compat`（67/67）、`sh scripts/test-lock.sh` も成功した。

残る 12 Gem は `73e8e48` の結果を使用した。各モードで計 588 ファイル、
38,703 件中 **38,358 件成功**、25 件失敗、50 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録と全ファイルの読み込みを確認し、
前回から新たな失敗・エラーがないことを照合した。

### ゲスト内の UNIX ソケット

`6cad13e` で `Socket.unix_server_socket` と `UNIXServer` が同じゲスト内の
待ち受け先を使用し、`File.socket?` と `FileTest.socket?` で認識できるようにした。
ホストのソケットには接続せず、ファイルシステム上にソケットの inode は作らない。
双方向通信、重複バインド、例外時の解放、通常ファイルの保護、
`BasicObject` からのパス変換を検証した。`make test`、`make compat`（67/67）も成功。

RBS と nio4r の上流テストを変更・独自除外なしで両モードで再実行した。
RBS は 238 ファイル、4,798 件、77,795 アサーションで
`FileSingletonTest#test_socket?` が新たに成功。nio4r は 8 ファイル、
119 件中 118 件成功、上流の UDP テスト 1 件は保留のまま。
残る 11 Gem は `73e8e48` の結果を使用した。各モードで計 588 ファイル、
38,703 件中 **38,359 件成功**、25 件失敗、49 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録、全ファイルの読み込み、
前回から新たな失敗・エラーがないことを確認した。

### ゲスト内の名前付きパイプ

`9d19343` で `File.mkfifo` に対応した。WASI のゲスト用 MemFS に名前を作り、
同じ VM 内の読み手と書き手各 1 つを `IO.pipe` で接続する。
ホストのマウント先、別 VM との通信、複数の同時読み手・書き手、読み書き兼用の
オープンには対応しない。協調スケジューラで相手を実行できない場合は
ホストをブロックせず `EAGAIN` を返す。読み書きの開始順、リネーム、
再オープン、外部マウントでの作成拒否を[回帰試験](../fifo_test.go)で確認した。

RBS の上流テスト全 238 ファイルを変更・独自除外なしで再実行した。
両モードで 4,798 件、77,810 アサーション、4,683 件成功、18 件失敗、
36 件エラー、61 件省略。`FileSingletonTest#test_mkfifo` が新たに通った。
`make test`、`make compat`（67/67）も成功した。

nio4r は `6cad13e`、残る 11 Gem は `73e8e48` の結果を使用した。
各モードで計 588 ファイル、38,703 件中 **38,360 件成功**、25 件失敗、
48 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録、全ファイルの読み込み、
前回から新たな失敗・エラーがないことを確認した。

### 子 VM の Ractor ハンドル

[ruby-wasm `f9ff60a`](https://github.com/syumai/ruby-wasm/commit/f9ff60a) で
WASI 向けの CRuby 本体に親 VM 用のハンドルを追加し、
[rubywasm2go `c19dd4d`](https://github.com/syumai/rubywasm2go/commit/c19dd4d) を再生成した。
go-ruby `4f2f341` では CRuby の割り当て・初期化処理を通した
`Ractor::Guest < Ractor` と親 VM の標準ポートを使用する。
実行待ちの処理、監視先、結果は親 VM の弱キーのマップに保持する。
[子 VM は join 時に実行](runtime.md)し、親と並列には動かない。
実行中の双方向通信や、ポートと子 VM を混ぜた select は未対応。

RBS の `Ractor_test.rb` は両モードで 25 件、190 アサーションがすべて成功した。
`join`、`send`、`unmonitor`、`select` の型エラーが解消した。
RBS 全 238 ファイルでは 4,798 件、77,834 アサーション、
4,687 件成功、14 件失敗、36 件エラー、61 件省略。

公開モジュールを使用し、13 Gem の上流テストを変更・独自除外なしで全件再実行した。
上流 C 拡張の対象 676 ファイルは無変更。link、load ともに 588 ファイル、
38,703 件中 **38,364 件成功**、21 件失敗、48 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録、全ファイルの読み込み、
前回から新たな失敗・エラーがないことを確認した。
`npm test`、`make verify`、`sh scripts/verify-runtime.sh`、`make test`、
`make compat`（67/67）、Rails の C 拡張統合試験（各モード 19 件、
Active Support、Active Record）も成功した。

### sqlite3 のバインドと実行完了時の割り当て

[ruby-wasm `c596326`](https://github.com/syumai/ruby-wasm/commit/c596326) と
[rubywasm2go `00f4286`](https://github.com/syumai/rubywasm2go/commit/00f4286) を
go-ruby `828c8b4` で使用した。整数ハンドルとインデックス付きの文字列を
CRuby から既存の SDK 形式で渡し、上流 C の `bind_param` と `step` を実行する。
行と例外のデータは再利用するバッファからコピーし、通常のデコーダーで処理する。
上流の `test_bind_text_does_not_allocate` と `test_step_does_not_allocate_when_done`
でウォームアップ後の Ruby オブジェクト割り当てが 0 件になった。
sqlite3 は両モードとも 465 件、823 アサーション、419 件成功、1 件失敗、
1 件エラー、44 件スキップ。ホストファイルを開く ATTACH と任意の共有ライブラリの
ロードは引き続き禁止している。

13 Gem すべての上流テストを変更・独自除外なしで公開モジュールから再実行し、
C 拡張の対象 676 ファイルが無変更であることを確認した。
link、load ともに 588 ファイル、38,703 件中 **38,366 件成功**、
19 件失敗、48 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` でネイティブ登録、全ファイルの読み込み、
前回から新たな失敗・エラーがないことを確認した。
`npm test`、`make verify`、`sh scripts/verify-runtime.sh`、`make test`、
`make compat`（67/67）、`sh scripts/test-sqlite3.sh`（厳格なライセンス確認を含む）、
Rails の C 拡張統合試験（各モード 19 件、Active Support、Active Record）も成功した。

### sqlite3 のゲストファイル接続

`81491a0` で sqlite3 2.12.0 の上流 14 ファイルを変更せず、SDK 側で
ゲストの既存 DB をメモリ上の別スキーマにコピーできるようにした。
ネイティブ側には固定 SQL とスキーマ名だけを渡す。書き戻しは明示的な
DETACH または close 時に行う。対象はゲストの `/tmp/` 以下、最大 64,000 バイト、
WAL なしの排他利用に限る。詳しくは [SDK の制限](../ext/README.md) を参照。

両モードで sqlite3 の上流全件を再実行し、465 件、824 アサーション、
420 件成功、1 件失敗、0 件エラー、44 件スキップ。
`test_filename_with_attachment` は成功し、拡張ロード API の有無を確認する
`test_load_extension_is_defined_on_expected_platforms` が失敗した。
他の 12 件は `828c8b4` の結果を使用した。各モードの合計は 38,703 件中
**38,367 件成功**、19 件失敗、47 件エラー、267 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` で新たな失敗・エラーがないことを確認した。

### Nokogiri の文書サイズ計測

`fddd9cd` で上流の `xml_document.c` の `memsize` を SDK から呼び出し、
`ObjectSpace.memsize_of` で現在の文書をネイティブ側に復元したときの推定サイズを加算するようにした。
計測後に文書を解放するため、常駐メモリ量とは異なる。DTD 宣言を含む場合や
8 MiB を超える場合などは保存したスナップショットのバイト数を使う。
上流 88 ファイルは無変更で、55 オブジェクトを確認した。
ネイティブ登録の検査に `document_size` を追加した。

Nokogiri 1.20.0 の上流全件を両モードで再実行した。各 3,085 件、
10,836 アサーション、2,936 件成功、0 件失敗、2 件エラー、147 件スキップ。
子要素・属性・文字列・タグ名の増加に伴うサイズの変化を確認する試験が成功した。
sqlite3 は `81491a0`、残る 11 件は `828c8b4` の結果を使用した。
各モード合計で 38,703 件中 **38,368 件成功**、18 件失敗、47 件エラー、
267 件スキップ・省略、3 件保留。比較監査で新たな失敗・エラーはなかった。

### WASI 上の GC 圧縮とゲストのスレッド ID

go-ruby `599751f`、ruby-wasm `8779562`、rubywasm2go `705cfdc` の公開ランタイムで
13 Gem の上流テストを変更・独自除外なしで再実行した。
両モードで各 588 ファイルを読み込み、上流 C 拡張の対象 676 ファイルが無変更であることを確認した。
各モードで **38,706 件中 38,402 件成功**、18 件失敗、40 件エラー、
243 件スキップ・省略、3 件保留。date、io-console、json の 3 件が全件成功した。

`13a324e` では生存中の協調スレッドが WASI の実行スレッドの ID を共有し、
終了後に `nil` を返すようにした。RBS のエラーが 36 件から 35 件に減った。
`system` と `spawn` は出力先の数値指定にも対応した。Git のテストは
`2 => IO::NULL` を処理できるようになったが、ゲストに git がなくエラーが残る。

CRuby の移動 GC をシングルスレッドのリアクターで同期実行するようにした。
圧縮中はオブジェクトの移動と参照更新が終わるまで Ruby の実行を再開しない。
ホストのシグナルやメモリ保護を使わない。マルチスレッドの Wasm は対象外。

- RBS の GC 関連 6 件が成功し、エラーは 29 件に減った。全 238 ファイルで 77,934 アサーション。
- json のコールバック内圧縮 2 件、sqlite3 の 6 件、Nokogiri の 16 件がスキップから成功に変わった。
- ffi は GC 圧縮の有無で定義が変わる 3 件も実行し、成功した。

`--audit --compare --compare-cases` で前回および圧縮対応直前の全件結果を照合し、
新たな失敗・エラーがないことを確認した。`npm test`、`make verify`、
`sh scripts/verify-runtime.sh`、`make test`、`make compat`（67/67）、
Rails の C 拡張統合試験（各モード 19 件、Active Support、Active Record）も通過した。

### RBS の Git コレクションと Gem 同梱の型定義

`48f6682` で RBS 4.4.1 の上流 238 ファイルを変更・除外せず再実行した。
link、load ともに 4,798 件、77,988 アサーション。4,715 件成功、14 件失敗、
8 件エラー、61 件省略。Git が見つからなかった 21 件が成功した。
ビルド時に取得した 6 コミットの Git オブジェクトをゲスト内で読み、
テスト中に作成するローカルリポジトリも同じセッションで扱う。
`gruby gem install` で型定義を保持し、上流が依存する mutex_m 0.3.0 を同梱した。
ゲストからホストの Git や外部ネットワークにはアクセスしない。

残り 12 件は `599751f` の結果を使用した。各モードで **38,706 件中 38,423 件成功**、
18 件失敗、19 件エラー、243 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases` で生ログと前回結果を照合した。
ネイティブ登録は各 VM で確認している。成功数には SDK や Wasm 版を介した処理も含む。

### SQLite の組み込み拡張とテスト単位の照合

`eebd565` で sqlite3 2.12.0 の上流 22 ファイルを変更・除外せず再実行した。
link、load ともに **465 件中 433 件成功**、851 アサーション、失敗・エラーなし、
32 件スキップ。失敗 1 件とスキップ 6 件が成功に変わった。上流 C 拡張の
14 ファイルを原本と照合し、6 オブジェクトをビルドした。両モードで
`prepare`、`step`、`enable_load_extension`、`load_extension_internal`
の登録元と全 465 件のテスト名・結果を照合した。

メモリ DB では上流 Gem の C メソッドから SDK を経由し、ビルド時に組み込んだ
[SQLite の UINT 照合順序](../ext/README.md#sqlite-in-memory)を接続単位で登録する。
ホストの共有ライブラリを開く操作と SQL からのロードは許可しない。
上流が省略したのは fork 10 件、Ractor 対応ビルド 10 件、32 ビット環境の
文字列長制限 7 件、システム SQLite の URI 3 件、sqlite_dbpage と dbstat 各 1 件。

RBS は `48f6682`、その他 11 件は `599751f` の結果を使用した。各モードで
**38,706 件中 38,430 件成功**、17 件失敗、19 件エラー、237 件スキップ・省略、
3 件保留。`make test`、`make compat`（67/67）、SQLite 個別試験、
Rails 統合試験（各モード 19 件と Active Support、Active Record）が通過した。

### Bundler からの Ruby 実行と全 13 Gem の再検証

go-ruby `2b165db`、ruby-wasm `8779562`、rubywasm2go `705cfdc` で全 13 件を
link と load の両方で再実行した。各モードで上流 588 ファイルを変更・除外せず
読み込み、**38,706 件中 38,444 件成功**、3 件失敗、19 件エラー、
237 件スキップ・省略、3 件保留。全 Gem でネイティブ登録を確認した。
この件数には SDK と Wasm 版の処理も含む。`--audit --compare --compare-cases`
で前回との差分と生ログを照合した。`make test` と `make compat`（67/67）も通過した。

RBS の CLI 関連の失敗 14 件が成功に変わった。RBS 全 238 ファイルで
4,798 件、78,049 アサーション。各モード 4,729 件成功、失敗なし、8 件エラー、
61 件省略。上流が生成した Gemfile を使い、実際の `bundle install` と
`bundle exec` をゲスト内で実行する。ビルド時に[固定した 9 パッケージ](../compat/gemext/rbs-bundle.txt)
から RubyGems ミラーを作成する。外部ネットワークへの接続は許可しない。
[子 VM](runtime.md) は一時プロジェクトに作成・更新した通常ファイルを終了時に
親へ返す。削除やシンボリックリンクの反映、ホストコマンドの実行には対応していない。

### Nokogiri の XSD import とスキーマ用 libxml2

`2774944` で Nokogiri 1.20.0 の上流 101 ファイルを変更・除外せず両モードで再実行した。
各 3,085 件、10,853 アサーション。**2,953 件成功**、失敗なし、1 件エラー、
131 件スキップ。SAML スキーマの `xsd_with_dtd` が成功した。
上流 88 ファイルと 55 オブジェクトを照合し、`schema_check` と `schema_include` も
ネイティブ登録の検査対象に加えた。

XSD と Relax NG の上流 C 実装を、Gem 同梱の libxml2 2.13.9 とともに独立したモジュールにまとめる。
ゲストが保持する同一ディレクトリの XSD をメモリから読み込み、別の名前空間にある型も
検証する。ホスト全体の読み込み設定は変更しない。ビルドには xz 対応の tar と nm が
必要で、ライセンス出力には `LIBXML2-SCHEMA.LICENSE` を追加した。
[対応範囲と上限](../ext/README.md#nokogiri-memory-readers-and-sax)を参照。

残り 12 件は `2b165db` の結果を使用した。各モードで **38,706 件中 38,445 件成功**、
3 件失敗、18 件エラー、237 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases`、`make test`、`make compat`（67/67）、
Nokogiri 個別試験、Rails 統合試験（各モード 19 件と Active Support、Active Record）が通過した。

### Nokogiri の HTML5 書式要素の複製

`5300186` で Nokogiri 1.20.0 の上流 101 ファイルを変更・除外せず、
link と load で再実行した。各 3,085 件、10,857 アサーション、
**2,954 件成功**、失敗・エラーなし、131 件スキップ。両モードで
ネイティブ登録を確認し、上流ソース 88 ファイルの一致と 55 オブジェクトを照合した。

`max_tree_depth: -1` を上流 Gumbo に渡し、SDK はこの指定時に解析用の割り当てを
96 MiB、マークアップを 64 MiB に制限する。XPath の再解析では libxml2 に
大きな入力を分割して渡す。文書・フラグメントの両方で 5,001 個の書式要素を
検索でき、割り当て上限で例外を返した後も解析できることを確認した。
[HTML5 の制限](../ext/README.md#html5-documents-and-fragments)を参照。

追加の link 詳細実行で 131 件中 67 件のスキップ理由が
`MockServer not supported` だった。上流の
[ProcessListener](https://github.com/sparklemotion/nokogiri/blob/v1.20.0/test/helpers/mock_server.rb)
は CRuby で `Process.fork` を必要とする。他にも文字コード、libxml2 のバージョン、
LP64、JRuby 固有の条件によるスキップがある。

残り 12 件は `2b165db` の結果を使用した。各モードで **38,706 件中 38,446 件成功**、
3 件失敗、17 件エラー、237 件スキップ・省略、3 件保留。
`--audit --compare --compare-cases`、`make test`、`make compat`（67/67）、
Nokogiri 個別試験、Rails 統合試験（各モード 19 件と Active Support、Active Record）が通過した。

### RBS の RubyGems ソース参照

`56a9c40` で RBS 4.4.1 の上流 238 ファイルを変更・除外せず、
link、load で各 33 グループに分けて再実行した。各 4,798 件、78,059 アサーション、
**4,732 件成功**、失敗なし、5 件エラー、61 件省略。
全グループでネイティブ登録と全ファイルの読み込みを確認した。
RBS の上流 42 ファイルに加え、同時に組み込む Prism 120 ファイル、
io-console 3 ファイル、OpenSSL 57 ファイルも無変更。

上流の RubyGems が読むゲストの `/tmp/.gemrc` にローカルソースを設定した。
ミラーに[固定版の fileutils と rubygems-update](../compat/gemext/rbs-catalog.txt)
を追加し、ゲストの Gem ホームへのインストールと分離した。
`test_latest_rubygems_version`、`test_latest_spec_for`、`test_latest_version_for`
が成功した。ここでいう最新版はミラー内の最新版であり、外部ネットワークは使用しない。

Nokogiri は `5300186`、他の 11 件は `2b165db` の結果を使用した。
各モードで **38,706 件中 38,449 件成功**、3 件失敗、14 件エラー、
237 件スキップ・省略、3 件保留。`--audit --compare --compare-cases`、
`make test`、`make compat`（67/67）が通過した。

### sqlite3 の同梱エンジンとファイル URI

`ff906cf` で sqlite3 2.12.0 の上流 22 ファイルを変更・除外せず、
link、load ともに seed 60866 で実行した。各 465 件、855 アサーション、
**438 件成功**、失敗・エラーなし、27 件スキップ。実装途中の seed 19300 も同数。
上流ソース 14 ファイルが無変更で、6 オブジェクトすべてを確認した。

上流の `extconf.rb` が Gem に含まれる SQLite 3.55.0 をビルドする。
`module.o` と `module.so` に外部 SQLite への未解決参照がないことを確認した。
`Init_sqlite3_native` の定数登録時に SDK が公開する `packaged_version` で、
ビルド設定と Wasm 側とのバージョン一致を確認する。
メモリ DB はネイティブで `dbstat` と `sqlite_dbpage` を読み取れる。
ファイル DB はゲスト側の SQLite に URI フラグを渡す。上流の相対・絶対・
読み取り専用 URI 3 件と仮想テーブル 2 件がスキップから成功に変わった。
個別試験で生ページへの書き込み拒否と `licenses -strict` の配布注記を確認した。
[ビルド要件と制約](../ext/README.md#sqlite-in-memory)を参照。

RBS は `56a9c40`、Nokogiri は `5300186`、他の 10 件は `2b165db` の結果を使用した。
各モードで **38,706 件中 38,454 件成功**、3 件失敗、14 件エラー、
232 件スキップ・省略、3 件保留。`--audit --compare --compare-cases`、
`make test`、`make compat`（67/67）、Rails 統合試験（各モード 19 件と
Active Support、Active Record）が通過した。

### ffi の埋め込み拡張からのコールバック

`a69c529` で ffi 1.17.4 の上流 37 ファイルを変更・除外せず、
`FFI_TEST_GC=true` で両モードとも一括実行した。各 5,054 件中 **5,053 件成功**、
失敗・エラーなし、fork を使う非同期コールバック 1 件が保留。
上流 255 ファイルの一致と ffi_c の 23 オブジェクトを確認した。

[上流の embed.c](https://github.com/ffi/ffi/blob/v1.17.4/spec/ffi/embed-test/ext/embed.c)
を付属の extconf.rb とホストの mkmf、make でビルドし、embed.o を ffi_c に組み込む。
`Init_embed_test` が登録した `testfunc` と ffi_c のネイティブ登録元が一致し、
実際に C の出力が 1 回あることをログで照合した。
`do_work` が戻った後に `EmbedTest.testfunc` が C 側に保持した関数を呼び、
ゲストの Ruby に文字列・整数を渡す。別スレッドから任意の時点で呼ぶ機能はない。

ゲストの mkmf 補助処理と make はビルド済みの対象・入力・生成物を確認する。
新規コンパイルやホストへのコマンド転送は行わない。
[検証の仕組みと範囲](../compat/README.md#full-upstream-tests-for-the-13-explicit-native-profiles)を参照。

sqlite3 は `ff906cf`、RBS は `56a9c40`、Nokogiri は `5300186`、
他の 9 件は `2b165db` の結果を使用した。
各モードで **38,706 件中 38,455 件成功**、2 件失敗、14 件エラー、
232 件スキップ・省略、3 件保留。`--audit --compare --compare-cases`、
`make test`、`make compat`（67/67）、ffi 個別試験が通過した。

### Prism の正規表現リテラルの文字コード

`cef9328` で Prism 2.3.0 の上流 79 ファイルを両モードで再実行した。
SDK は libprism の正規表現検証を呼び出し、コメントの非 ASCII バイトが
文字コードの推定から落ちる場合に、シリアライズ前に US-ASCII 強制フラグを外す。
上流の 120 ファイルは無変更。個別試験でも parse と dump/load の結果を照合した。
両モードで Rails の 19 API 試験、Active Support、Active Record が成功し、
`make test`、`make compat`（67/67）と集計の監査・差分検査が通過した。

ffi は `a69c529`、sqlite3 は `ff906cf`、RBS は `56a9c40`、
Nokogiri は `5300186`、他の 8 件は `2b165db` の結果を使用した。
各モードで **38,706 件中 38,456 件成功**、1 件失敗、14 件エラー、
232 件スキップ・省略、3 件保留。

### OpenSSL の FIPS 設定と X.509 の診断

`72a15c7` と `7e6981f` で OpenSSL 4.1.0 の 36 ファイルと
RBS 4.4.1 の 238 ファイルを両モードで再実行した。
OpenSSL の 57 ソースは無変更。SDK はホストの FIPS 設定を読み取り、
同じ値の再指定を許容する。異なる値を指定すると OpenSSLError が発生し、
プロセス全体の設定は変わらない。上流の再指定試験が成功した。

X.509 証明書のデコード失敗時はネイティブのエラーキューから診断を取り出し、
CertificateError に保持する。手動で生成した OpenSSLError の errors は nil。
RBS の OpenSSLError#errors の省略が解消し、各モードでアサーションが 10 件増えた。
OpenSSL 個別試験、Rails の各 19 API と Active Support・Active Record の確認、
`make test`、`make compat`（67/67）、集計の監査と差分検査が通過した。

Prism は `cef9328`、ffi は `a69c529`、sqlite3 は `ff906cf`、
Nokogiri は `5300186`、他の 7 件は `2b165db` の結果を使用した。
各モードで **38,706 件中 38,458 件成功**、失敗 0 件、14 件エラー、
231 件スキップ・省略、3 件保留。

### io-console の仮想端末と子 VM

`a642ec8` で io-console 0.9.6 の 2 ファイルと RBS 4.4.1 の
238 ファイルを両モードで再実行した。io-console の上流 3 ソースは無変更。
ANSI 出力に加えて、上流 C の raw・cooked 切り替えを SDK 内の termios に適用する。
Ruby 側の仮想端末が入出力、エコー、改行、端末状態の保存と復元を処理する。
`PTY.spawn` の Ruby 子 VM はゲストプロセスを有効にした場合に利用できる。
ホストの端末、任意の外部コマンド、OS のジョブ制御にはアクセスしない。
[対応範囲と使用例](../ext/README.md#console-output-and-virtual-terminals)を参照。

各モードで io-console は 9 件から 40 件に増え、150 アサーションがすべて成功。
RBS は PTY の 6 件が加わり、端末関連の省略が 18 件減った。
4,804 件、78,233 アサーションで、既知の 5 エラーと 42 件の省略が残る。
個別試験、Rails の各 19 API と Active Support・Active Record の確認、
`make test`、`make compat`（67/67）、集計の監査と差分検査が通過した。

OpenSSL は `7e6981f`、Prism は `cef9328`、ffi は `a69c529`、
sqlite3 は `ff906cf`、Nokogiri は `5300186`、他の 6 件は `2b165db` の結果を使用した。
各モードで **38,743 件中 38,513 件成功**、失敗 0 件、14 件エラー、
213 件スキップ・省略、3 件保留。

### HTML5 の文字コード変換と 13 件の再検証

ruby-wasm [20c4f40](https://github.com/syumai/ruby-wasm/commit/20c4f40) で
ISO-8859-8-I を ISO-8859-8 の別名として登録し、CRuby の変換テーブル生成器で
Windows-1258 に対応した。基底文字と声調記号を別々の入力で受け取った場合も合成する。
rubywasm2go [3f3e4ad](https://github.com/syumai/rubywasm2go/commit/3f3e4ad) に変換し、
go-ruby `de56033` で同じセッションの 2 回の Eval の間に GC を挟んで検証した。

13 件すべての固定リリースを再ビルドし、各モードで全 588 ファイルの読み込みと
ネイティブ登録を確認した。上流テストと C ソースは無変更。
**各 38,743 件中 38,523 件成功**、失敗 0 件、エラー 14 件、
スキップ・省略 203 件、保留 3 件。前回結果の流用はない。

Nokogiri は各 3,085 件、10,883 アサーション。
以前の link 詳細ログと両モードの全テスト名を照合し、2 文字コードの各 5 件が
スキップから成功に変わった。以降は両モードの詳細ログを保存する。
`npm test`、生成物とライセンスの照合、Go テスト、互換試験 67 件、
Nokogiri 個別試験、Rails 統合試験（各 19 API と Active Support・Active Record）、
集計処理の単体試験 24 件と `--audit --compare --compare-cases` が通過した。

### RBS の外部通信とストリーム展開

go-ruby `1c76c08` で 13 件を再ビルドし、両モードで全 588 ファイルを再実行した。
各モード **38,743 件中 38,526 件成功**、失敗 0 件、エラー 11 件、
スキップ・省略 203 件、保留 3 件。独自除外と前回結果の流用はない。
Rails 統合試験では上流 676 ファイルの一致、各 19 API、Active Support と
Active Record の動作を確認した。これらの試験は全呼び出しの実装元を追跡していない。

RBS に限りホストから www.ruby-lang.org の TCP 80・443 番と 8.8.8.8 の TCP 53 番を
許可し、公開 CA 証明書を同梱した。既定では外部 TCP 接続を許可しない。
ruby-wasm [7788b33](https://github.com/syumai/ruby-wasm/commit/7788b33) で
CRuby 同梱 zlib の rb_protect コールバックの型を修正し、
rubywasm2go [35491ba](https://github.com/syumai/rubywasm2go/commit/35491ba) に反映した。
対象 13 Gem のソースとテストは無変更。RBS は各 238 ファイル、4,804 件、
78,258 アサーション。Net::HTTP、URI.open、Resolv::DNS の 3 件が両モードで通った。

### SQLite の Ractor コールバックと Nokogiri の ZIP 出力

go-ruby `6692bbb` で 13 件すべてを再ビルドし、上流 C ソースとテストを変更せず
全 588 ファイルを link・load の両方で再実行した。独自除外と前回結果の流用はない。
各モード **38,743 件中 38,536 件成功**、失敗 0 件、エラー 11 件、
スキップ・省略 193 件、保留 3 件。Go テスト、通常の互換試験 67 件、
Rails 統合試験の各 19 API と Active Support・Active Record が通った。

sqlite3 は SDK で上流の rb_ext_ractor_safe 宣言を受け取り、ゲストプロセスを有効にした
独立 VM でメモリ DB、集約、照合、子から親への通知と終了時の解放を検証した。
各 465 件、872 アサーション、447 件成功。IntegrationRactorTestCase の 10 件はすべて成功。
`--audit --compare` は通過した。前回との `--compare-cases` は両モードで
`test_non_main_ractor_cannot_open_a_database_unless_ractor_safe` の成功からスキップへの
変化だけを報告し、非ゼロで終了した。上流が Ractor 非対応ビルドだけを対象にする試験で、
今回の成功数に含めていない。ゲスト Ractor は協調実行で、ホストの並列実行は検証していない。

Nokogiri の上流 Gemfile が指定する rubyzip 2.3.2 をテスト依存に追加した。
XML を Zip::OutputStream へ書き出して再読込する試験が両モードで成功した。
各 3,085 件、10,886 アサーション、2,965 件成功。

### Nokogiri の MockServer とゲスト内のブロック形式の fork

go-ruby `6d4a87a` で `GRUBY_GUEST_FORK=1` を追加した。Nokogiri の
[上流リスナー](https://github.com/sparklemotion/nokogiri/blob/v1.20.0/test/helpers/mock_server.rb)
のブロックを別の Wasm VM で実行し、ゲストの TCPServer と IO.pipe を親子で共有した。
ゲストのリスナーが接続を受け付け、親が TERM と wait で子を回収して接続数を読む。
ネイティブの XML パーサーには引き続き NONET を指定する。明示的に NONET を解除した
XInclude と XSD import に限り、SDK が VM 内のループバックから取得した内容を渡す。
ホストのポートは開かず、ホストのネイティブコードによる任意の通信は観測しない。

Nokogiri は link・load とも全 101 ファイル、3,085 件、10,963 アサーション、
**3,032 件成功**、失敗・エラーなし、53 件スキップ。両モードで前回と全テスト名が一致し、
67 件がスキップから成功に変わった。上流 C ソース 88 ファイル、55 オブジェクトを照合した。
SDK の `schema_import` の登録も検査した。個別試験では子 VM が返した XML を取り込み、
取得した XSD で正しい整数と不正な文字列を判別できた。

#### 同じ fork 設定による追加検証

下の 13 件一括実行では Nokogiri だけに `--guest-fork` を指定した。別途、fork を条件にする
3 Gem でも同じフラグを有効にして上流テスト全体を実行した。
いずれも両モードで上流ソース、全テストファイル読み込み、ネイティブ登録を確認した。
下表の数値は各モードの結果。最新集計に重複して加算しない。

| Gem | 実行 | 失敗 | エラー | スキップ | 保留 | 残る問題 |
| --- | ---: | ---: | ---: | ---: | ---: | --- |
| bootsnap 1.27.1 | 196 | 0 | 8 | 4 | 0 | キャッシュされた命令列からブロックのソースを取得できない |
| ffi 1.17.4 | 5,058 | 4 | 0 | 0 | 0 | 匿名モジュール・Proc の複製と `IO.popen("-")` |
| sqlite3 2.12.0 | 465 | 1 | 9 | 8 | 0 | IO・StringIO の複製、子 VM の proc_exit、コールバック例外後の待機 |

`--guest-fork` は対象の全 Gem に適用される。追加検証は別の作業ディレクトリで
`python3 -B compat/gem_suites.py --guest-fork --parallel-modes --timeout 720 --seed 60866 bootsnap ffi sqlite3`
を実行した。上表は VM 複製の導入前の結果。
[動作範囲](runtime.md)を参照。

#### ffi の再検証（VM 複製の導入後）

- [x] ffi 1.17.4 の上流 37 ファイルすべてを再実行。link、load とも **5,058 件成功、失敗 0、エラー 0、スキップ・保留 0**。
  `FFI_TEST_GC=true` で GC 試験を含め、ネイティブ登録とテスト用 C 関数の実行を確認した。
  `python3 -B compat/gem_suites.py --guest-fork --parallel-modes --timeout 720 --seed 60866 ffi` で再現できる。

通常のブロックでは親を一時停止し、Wasm の線形メモリとグローバル変数を子にコピーする。
これで無名モジュールや Proc を含むブロックが実行でき、`IO.popen("-")` の子からバイナリ出力も受け取れる。
ネイティブ拡張は子で別途初期化する。ホストのファイル記述子や接続は引き継がない。
この再検証は ffi 単体のため、下記の一括実行の集計には含めていない。

#### 終了処理中の fork とゲストファイルの継承を実装した後の再検証

ruby-wasm `2f24a88`、rubywasm2go `c370f81`。上流のテストファイルは無変更。
下表の結果は各モードの実行 / 失敗 / エラー / スキップ / 保留。6 実行とも
ネイティブ登録と全ファイルの読み込みを確認し、テストプロセスの終了コードは 0。
スキップがある場合、検証ランナーは引き続き非ゼロで終了する。

| Gem | 上流テストファイル | link | load |
| --- | ---: | --- | --- |
| [x] ffi 1.17.4 | 37 | 5058 / 0 / 0 / 0 / 0 | 5058 / 0 / 0 / 0 / 0 |
| [ ] bootsnap 1.27.1 | 22 | 196 / 0 / 0 / 4 / 0 | 196 / 0 / 0 / 4 / 0 |
| [ ] sqlite3 2.12.0 | 22 | 465 / 0 / 0 / 8 / 0 | 465 / 0 / 0 / 8 / 0 |

- Bootsnap はキャッシュ済みのブロック、ワーカープール、標準出力のリダイレクトが通過した。
  静的ライブラリの読み込み試験には Prism 2.3.0 の拡張も組み込む。YJIT 1 件と所有者判定 3 件がスキップ。
- sqlite3 は `Process._fork` のフック、継承した書き込み接続の破棄、コールバック例外後の接続再利用が通過した。
  子 VM で親のネイティブハンドルを無効化し、集約処理で上流と同じ順序で Ruby のハンドラーと保持用オブジェクトを作る。
  32 ビットの長さ制限に関する 7 件と Ractor 非対応ビルド専用の 1 件がスキップ。

再現コマンドは `python3 -B compat/gem_suites.py --guest-fork --parallel-modes --timeout 720 --seed 60866 sqlite3 bootsnap ffi`。
以下の一括実行の結果とは別に記録する。

#### Bootsnap の非 root 実行

- [ ] Bootsnap 1.27.1 の上流テスト 22 ファイルを UID 1001 で実行。
  link、load とも 196 件中 195 件成功、487 アサーション、失敗・エラー・保留は 0 件。
  YJIT の切り替え試験 1 件がスキップされた。

ruby-wasm `129a9a9` と rubywasm2go `9dce59c` では、メモリ上のイメージの所有者を root、
その後に作成したファイルの所有者を指定したゲスト UID として報告する。
Bootsnap の上流 C 関数 `bs_trusted_owner_p` にゲストで取得した所有者情報を渡す。
別ユーザーのキャッシュの拒否、ソースとキャッシュの所有者が同じ場合の再利用、
読み込みパスのキャッシュの所有者検査が通過した。ファイルの内容を直接バイトコードとして実行しない。
この設定はホストの権限を変更しない。既定のゲスト UID は 0 のまま。

```sh
GRUBY_GUEST_UID=1001 python3 -B compat/gem_suites.py --guest-fork --parallel-modes --timeout 720 --seed 60866 bootsnap
```

### Nokogiri 1.20.0 の同梱 XML ライブラリでの再検証

Gem の `extconf.rb` が適用する libxml2 用 6 件、libxslt 用 1 件のパッチを含む。
上流の拡張ソース 88 ファイルが元の Gem と一致し、55 オブジェクトを確認した。
文書処理用の静的ライブラリは拡張内に閉じ、スキーマ用の独立した読み込み制限を維持した。
macOS arm64 で共有ライブラリの依存先にシステムの libxml2・libxslt がないことを確認した。

両モードとも seed 55924、ゲスト fork 有効で全 101 ファイルを読み込んだ。
各 3,083 件中 **3,062 件成功**、11,038 アサーション、失敗 0、エラー 0、スキップ 21。
上流の終了コードは 0。未完了を示す検証ランナーの終了コードは 1。
スキップは Java・JRuby 用 7 件、LP64 用 4 件、文字コード関連 7 件、その他 3 件。
Go テスト、ランナー 29 件、互換試験 67 件、Rails 統合試験、両モードの個別試験とライセンス検査も通過した。

システム版 2.9.13 との比較では、同名のテストのうち 32 件がスキップから成功に変わり、
成功からの後退はなかった。上流が libxml2 2.10 以降で
[FTP の試験](https://github.com/sparklemotion/nokogiri/blob/v1.20.0/test/xml/test_schema.rb#L401)
を 6 件から 4 件に切り替え、
[HTML コメント 2 件](https://github.com/sparklemotion/nokogiri/blob/v1.20.0/test/html4/test_comments.rb#L25)
の名前と期待値も変更する。旧版に対する件数比較と個別名比較はこの差を検出する。
比較ツールの除外規則は追加していない。新しい 6 件も両モードで成功した。

### 上流テストの最新集計（wasm32、13 件すべて再実行）

各モードで全 588 ファイルを読み込み、**38,762 件中 38,703 件成功**。
失敗 0 件、エラー 10 件、スキップ・省略 47 件、保留 2 件。5 Gem が全件成功。
上流 C ソースとテストは無変更。独自の除外はない。

- `4b6fb6b` で 13 件すべてを link と load で再実行。各モードで 13 件すべてのネイティブ経路を確認した。
  RBS は `--rbs-jobs 2` で実行した。ログ監査、前回との件数比較・ケース比較はいずれも通過した。
- `97cb710` の DTLS 対応で OpenSSL、RBS、nio4r を再実行し、残り 10 件は前回の結果を引き継いだ。
  両モードで OpenSSL の実行数が 16 件増え、RBS の省略が 7 件減った。
  ログの監査、前回との件数比較とケース比較は通過した。BigDecimal の 64 ビット指数は
  [検証ブランチ](https://github.com/syumai/go-ruby/tree/bigdecimal-wide-exponents) で別途検証中で、この表は main の結果を示す。
- go-ruby `4b1409f` 相当のビルドで 13 件を再実行。各 38,746 件中 38,658 件成功、
  エラー 11 件、スキップ・省略 75 件、保留 2 件。前回（`7c47fef`）に対する
  件数・個別ケース比較では、前節の Nokogiri のバージョン分岐だけが差として検出された。
- `9c4097e` で RBS を再実行した。RBS は各モードで
  固定したリリースの 238 ファイルを 34 バッチに分けて各 1 回読み込み、
  4,804 件、78,291 アサーション。スキップ・省略は 42 件から 30 件に減った。
  パス依存の rbs-amber で 6 件、Minitest と RSpec で 3 件、パイプの
  pathconf・容量変更と主スクリプトの DATA で各 1 件が通過した。
  RubyGems の索引再構築後もテスト用 Gem を再解決できることを確認した。
- RBS は `5158580` で全 238 ファイルを再実行した。上流ソース 42 ファイルを
  照合し、両モードで各 4,804 件、78,321 アサーション。ゲストの
  `Etc::Passwd` で age、comment、quota の読み書きが通過し、省略が 30 件から
  27 件に減った。各モード 34 バッチを `--rbs-jobs 3` で実行した。
- RBS は `63708cb` で 238 ファイルを再実行した。両モードとも 4,804 件、
  78,325 アサーション。`File::TMPFILE` の試験が通り、省略は 26 件になった。
  ゲストメモリ上の匿名ファイルの読み書き、権限、ホストマウントでの拒否は
  `TestAnonymousGuestFile` で別途確認した。
- RBS は `ca0615e` で全 238 ファイルを両モードで再実行した。各 4,804 件、
  78,333 アサーション。`File::NOATIME` と `File::DIRECT` の定数の検査が通り、
  省略は 24 件になった。`TestGuestMemoryOpenFlags` では読み取り時のアクセス時刻、
  同期書き込み、追記、読み取り専用ファイルとホストマウントでの拒否を確認した。
- RBS は `37e98dd` で全 238 ファイルを再実行した。両モードとも 4,804 件、
  78,357 アサーション。`test_lock_types` が通り、省略は 23 件になった。
  `TestGuestRecordLocks` でゲストのメモリを複製する fork でのロック競合、
  部分解除、読み取り専用記述子の検査、別の記述子を閉じた際の解除を確認した。
- RBS は `53a483c` で全 238 ファイルを再実行した。各モードで 4,804 件、
  78,369 アサーション。`test_dup2fd` が通り、省略は 22 件になった。
  `TestGuestDescriptorDuplication` では複製元との読み取り位置の共有、
  使用中の記述子の置き換え、予約済み記述子の保護、パイプの
  `FD_CLOEXEC` の読み書きと `close_on_exec=` の戻り値を確認した。
- RBS は `222a383` と rubywasm2go `dc35c685` で全 238 ファイルを再実行した。
  各モードで 4,804 件、78,389 アサーション。`test_preallocate` が通り、
  省略は 21 件になった。上流は定義された定数の型を検査する。
  `TestGuestFilePreallocation` と `TestPreallocateMemFile` で実際の容量確保、
  内容・サイズ・位置の保持、共有イメージの分離とマウント拒否を検証した。
  ゲストのメモリファイルは `F_PEOFPOSMODE` に対応し、物理ボリュームを
  指定する `F_VOLPOSMODE` は未対応。明示的な予約後の容量上限は 64 MiB。
  別集計の `compat/upstream.sh` は 22 スイート、5,583 件（省略 11 件）。
  Railties は 65 件、Action Pack は 547 件が成功。ゲストプロセス無効時の
  `system` の誤判定を修正したため、Graphviz が必要な SVG 生成は上流の
  実行条件を満たさず、成功数に含めていない。
- bigdecimal は `2a43800` で全 6 ファイルを再実行した。各モードで
  286 件、13,416 アサーション、279 件成功。上流の 11 ファイルを照合し、
  `bigdecimal.o` と `missing.o` の組み込みを確認した。SDK で
  `erf` の誤差の上界から丸め結果を確定できる場合に中間値の
  アンダーフローを避け、`test_erf` が両モードで通過した。
  比較用に同じソースを arm64 の CRuby 4.1.0 で
  `BIGDECIMAL_USE_VP_TEST_METHODS=true` を指定してビルドすると、
  286 件、13,680 アサーションが省略なしで成功した。ホストの結果は集計対象外。
- リリースの SHA-256、ビルド時の上流ソース照合、ネイティブ登録、
  両モードの実行ログと集計を監査した。Nokogiri、ffi、Bootsnap、sqlite3 は
  ゲスト内のブロック形式の fork を有効にした。Bootsnap はゲスト UID 1001、
  RBS は限定した TCP 接続を使用した。

[固定リリース一覧](../compat/gemext/releases.txt) の各テストツリーをそのまま収録した。
各欄は **実行数 / 失敗 / エラー / スキップ・省略 / 保留** の順。
両モードで全ファイルを読み込み、終了コード 0 で、実行数以外の 4 項目がすべて 0 の場合だけチェックを付ける。
RSpec のテスト外エラーはエラー欄に含める。読み込み未完了や集計前の停止は合格に含めない。

| Gem | link | load |
| --- | --- | --- |
| [x] date 3.7.1 | 168 / 0 / 0 / 0 / 0 | 168 / 0 / 0 / 0 / 0 |
| [ ] bigdecimal 4.1.4 | 286 / 0 / 6 / 1 / 0 | 286 / 0 / 6 / 1 / 0 |
| [x] json 3.3.2 | 742 / 0 / 0 / 0 / 0 | 742 / 0 / 0 / 0 / 0 |
| [x] io-console 0.9.6 | 40 / 0 / 0 / 0 / 0 | 40 / 0 / 0 / 0 / 0 |
| [ ] openssl 4.1.0 | 704 / 0 / 2 / 2 / 0 | 704 / 0 / 2 / 2 / 0 |
| [x] prism 2.3.0 | 22623 / 0 / 0 / 0 / 0 | 22623 / 0 / 0 / 0 / 0 |
| [ ] rbs 4.4.1 | 4804 / 0 / 2 / 14 / 0 | 4804 / 0 / 2 / 14 / 0 |
| [ ] msgpack 1.8.8 | 474 / 0 / 0 / 0 / 1 | 474 / 0 / 0 / 0 / 1 |
| [ ] nio4r 2.8.1 | 119 / 0 / 0 / 0 / 1 | 119 / 0 / 0 / 0 / 1 |
| [x] ffi 1.17.4 | 5058 / 0 / 0 / 0 / 0 | 5058 / 0 / 0 / 0 / 0 |
| [ ] bootsnap 1.27.1 | 196 / 0 / 0 / 1 / 0 | 196 / 0 / 0 / 1 / 0 |
| [ ] nokogiri 1.20.0 | 3083 / 0 / 0 / 21 / 0 | 3083 / 0 / 0 / 21 / 0 |
| [ ] sqlite3 2.12.0 | 465 / 0 / 0 / 8 / 0 | 465 / 0 / 0 / 8 / 0 |

全 13 件で拡張のロードと対象メソッドのネイティブ登録を確認した。
個々の呼び出しでは上表の範囲で Wasm・Ruby・Go への委譲がある。
上流の条件分岐で WASI 上に定義されないテスト、実端末や OS スレッドの動作は保証しない。
date のアサーションは各 162,807 件、io-console は各 150 件。

- **json** は GC 圧縮中の生成・解析コールバックを含む 742 件、4,760 アサーションが成功した。
- **msgpack** は [上流の spec](https://github.com/msgpack/msgpack-ruby/blob/v1.8.8/spec/msgpack_spec.rb#L119) に無条件の `skip` がある。未変更のままでは保留 0 件にならない。
- **bigdecimal** のネイティブ比較・乗算から指数の絶対値 100 万の制限を外した。
  Ruby オブジェクトを保持する Wasm 版の `Real.exponent` は引き続き 32 ビットの
  `SIGNED_VALUE`。入力の指数が範囲を超える `test_add_sub_huge_exponent_difference`
  と `test_log`、演算で範囲を超える `test_erfc`、`test_exp_rational`、`test_expm1`、
  `test_gamma` がエラーになる。上流は `EXPONENT_MAX` に応じて
  `test_power_almost_infinite` を省略する。
- **prism** は [test_encoding_cases](https://github.com/ruby/prism/blob/v2.3.0/test/prism/regexp_parity_test.rb#L152) を含む各 22,623 件、2,530,034 アサーションが成功した。
- **rbs** は DBM の読み込み、RDoc 索引作成、引数転送構文、子 VM の作業ディレクトリ、Ractor の受信タイムアウトでの異常終了を修正した。外部通信を許可した実行では OpenSSL の AES-GCM と keylog_cb で 2 件のエラーが残る。
- **ffi** は go-ruby `a69c529` で上流 255 ファイルの一致を確認した。
  上流の GNUmakefile で事前にビルドし、テスト用の 14 オブジェクトと別途ビルドした embed.o を組み込んだ。
  ゲストは上流の MAKE 設定を通して引数、入力と生成物のハッシュを照合する。
  PointerTest.c と StringTest.c の関数に渡すデータは SDK で範囲を確認してコピーする。
  メモリ確保・解放、ファイル操作、時刻とプロセス ID はゲスト側の API を使う。
  同期コールバックはビルド時に型を指定し、上流 C 関数から Wasm 内の Ruby を呼び戻す。
  可変長引数には上流の VariadicInvoker と libffi の ffi_prep_cif_var を使用する。
  ブロッキング処理では上流 FunctionTest.c のパイプでワーカー同士が通信する。
  別スレッドからの整数通知はネイティブ側で収集し、生成元の関数が全スレッドを待って戻った後、
  ゲストの協調スレッドで処理する。呼び出し終了後も続く通知は未対応。
  StructTest.c では型の異なるフィールドを持つ構造体の値渡しと書き戻し、
  構造体内部を指すポインタ、ネイティブ側で確保した文字列のコピーと解放を検証した。
  ClosureTest.c のコールバックは構造体の値渡し、関数の受け渡し、ポインタの同一性に対応。
  Fiddle 1.1.9 の上流 ffi バックエンドを使用し、ホストのアドレスをゲストに公開しない。
  上流の `FFI_TEST_GC=true` を有効にして既定で除外される 3 件も実行した。
  全 37 ファイルで fork を含め各 5,058 件すべて成功。
  Ractor 関連 14 件、ObjectSpace.memsize_of の 6 件、埋め込み拡張からの呼び戻しが通過した。
  圧縮対応前の [個別診断](../compat/README.md#full-upstream-tests-for-the-13-explicit-native-profiles)
  `--isolate-ffi` では両モードで 37 ファイル、各 5,051 件を確認した。
  32 ファイルが全件通過。fork、gc_compact、io は実行 0 件で、合格には含めていない。
  個別診断は一括実行の集計に加えていない。
- **nio4r** は go-ruby `6f4bcb5` で両モードとも全 8 ファイルを読み込み、各 114 件中 108 件に成功した。
  上流ソース 26 ファイルの一致を確認した。`5c5cb82` で再実行し、RSpec の処理ファイル一覧と
  ByteBuffer の 8 メソッドのネイティブ登録も確認した。Selector と Monitor は上流 Ruby 版。
  当時は TLS 1.2 で 5 件失敗、TLS 1.3 が未実行だった。今回の検証では両方とも成功した。
  [上流の UDP テスト](https://github.com/socketry/nio4r/blob/v2.8.1/spec/nio/selectables/udp_socket_spec.rb#L51)
  は書き込み不能なソケットを用意する箇所で `pending` を呼ぶ。
- **sqlite3** は fork 10 件が成功し、Ractor 非対応ビルド専用 1 件、文字列長制限 7 件がスキップ。ネイティブ接続ではホストファイルを開く ATTACH と任意の拡張ロードを許可していない。
- **openssl** は Gem 4.1.0 の上流ソース 57 ファイルの一致と、両モードで
  `__dtls_open` が TLS と同じ拡張に由来することを確認した。表には libssl 4.1.1 の結果を採用した。
  各 6,329 アサーションで DTLS 1.3 を含む DTLS 全 16 件が成功した。
  AES-GCM のタグ長指定と鍵ログの通知にエラーが残る。省略された 2 件は FIPS モード専用。
  libssl 3.5.10 では各 704 件、6,319 アサーション、失敗 0 件、エラー 2 件、省略 3 件。
  DTLS 1.3 が省略される。RBS は libssl 3.5.10 で各 78,452 アサーションを実行し、
  DTLS ソケット、再送タイマー、MTU と SRTP に関する 7 件が新たに成功した。
  ゲスト内で接続した UDP ソケットを使用し、ホストの UDP 通信は許可していない。
- **bootsnap** は fork の試験が通過した。非 root の所有者判定 3 件が通過し、YJIT 1 件はスキップ。
- **nokogiri** は HTML5 の複製上限のテストも成功した。上流のスキップが 21 件残る。

再現手順は [テストランナーの説明](../compat/README.md) を参照。
OpenSSL 単体では libssl 4.1.1 の `lib/pkgconfig` を `PKG_CONFIG_PATH` の先頭に置き、
`python3 compat/gem_suites.py --timeout 900 --parallel-modes --seed 60866 openssl`
を実行する。libssl のバージョンは `UPSTREAM_OPENSSL` 行で確認する。
各 VM のメモリ上限は 1 GiB。今回の ffi は全体実行のみ。Nokogiri の seed は両モードとも 55924、sqlite3 と Bootsnap は seed 60866 で実行した。

```sh
make gruby
python3 compat/gem_suites.py --timeout 2400 --rbs-jobs 3 --rbs-network /etc/ssl/cert.pem --parallel-modes --seed 60866 \
  date bigdecimal json io-console openssl prism rbs msgpack nio4r
python3 compat/gem_suites.py --timeout 2400 --parallel-modes --guest-fork --seed 60866 ffi sqlite3
GRUBY_GUEST_UID=1001 python3 compat/gem_suites.py --timeout 2400 --parallel-modes --guest-fork --seed 60866 bootsnap
python3 compat/gem_suites.py --timeout 2400 --parallel-modes --guest-fork --seed 55924 nokogiri
python3 compat/gem_report.py --audit --compare
```
