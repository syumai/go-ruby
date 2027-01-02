# Wasm CRuby 4.1.0 上流 Gem テスト記録

2027-01-01、macOS arm64、Go 1.27.5。各モードで 13 Gem、588 ファイル、38,762 件を実行。
**成功 38,721 件、失敗 0 件、エラー 4 件、スキップ・省略 35 件、保留 2 件。**
全件成功は 6 Gem。スキップ・保留・中断した試行は成功数に含めず、再試行も二重計上していない。

[固定バージョンと上流アーカイブのハッシュ](../compat/gemext/releases.txt)を使い、
上流テスト、Gem の C ソースともに無変更。独自除外なし。
表の数値は実行 / 失敗 / エラー / スキップ・省略 / 保留の順。
チェックは両モードとも未解決が 0 件の Gem に限る。

| Gem | link | load |
| --- | --- | --- |
| [x] date 3.7.1 | 168 / 0 / 0 / 0 / 0 | 168 / 0 / 0 / 0 / 0 |
| [x] bigdecimal 4.1.4 | 286 / 0 / 0 / 0 / 0 | 286 / 0 / 0 / 0 / 0 |
| [x] json 3.3.2 | 742 / 0 / 0 / 0 / 0 | 742 / 0 / 0 / 0 / 0 |
| [x] io-console 0.9.6 | 40 / 0 / 0 / 0 / 0 | 40 / 0 / 0 / 0 / 0 |
| [ ] openssl 4.1.0 | 704 / 0 / 2 / 2 / 0 | 704 / 0 / 2 / 2 / 0 |
| [x] prism 2.3.0 | 22623 / 0 / 0 / 0 / 0 | 22623 / 0 / 0 / 0 / 0 |
| [ ] rbs 4.4.1 | 4804 / 0 / 2 / 14 / 0 | 4804 / 0 / 2 / 14 / 0 |
| [ ] msgpack 1.8.8 | 474 / 0 / 0 / 0 / 1 | 474 / 0 / 0 / 0 / 1 |
| [ ] nio4r 2.8.1 | 119 / 0 / 0 / 0 / 1 | 119 / 0 / 0 / 0 / 1 |
| [x] ffi 1.17.4 | 5058 / 0 / 0 / 0 / 0 | 5058 / 0 / 0 / 0 / 0 |
| [ ] bootsnap 1.27.1 | 196 / 0 / 0 / 1 / 0 | 196 / 0 / 0 / 1 / 0 |
| [ ] nokogiri 1.20.0 | 3083 / 0 / 0 / 17 / 0 | 3083 / 0 / 0 / 17 / 0 |
| [ ] sqlite3 2.12.0 | 465 / 0 / 0 / 1 / 0 | 465 / 0 / 0 / 1 / 0 |

## 実行経路と集計条件

[モード別 CSV](wasm64-upstream.csv) に全 26 行のランタイム SHA-256、メモリ上限、
読み込み状態、ネイティブ登録元を記録した。今回は 13 Gem の link と load すべてで
同じローカルビルドの Wasm CRuby を使用し、全スイートを再実行した。
SHA-256 は `82505623e9f581cb977fe4b4a53a9a3af19bd69ba44d113f6dc6ffb42443476b`。
実行元ツリーの ruby.sha256 と元の ruby.wasm を照合した。各実行ファイルは Gem とモード別に生成している。
各 VM の wasm64-wasi、モード、Gem のバージョン、生成モジュールの定義元を照合し、
全 26 行でネイティブ登録を確認した。API ごとの Wasm・Ruby への委譲は残っている。
[上流 C と SDK の分担](rails-c-extensions.md)を参照。

以下は最終ビルドまでの修正履歴。

- 2d09570b は GC 修正後のランタイム。BigDecimal の指数と GC ストレスの試験が成功した。ffi の検証用ビルドは実行する CRuby から CPU を取得する。
- db189225 は WASI Preview 1 の fcntl で未実装の複製操作をヘッダーで宣言せず、CRuby の dup を使う。Bootsnap の標準出力と標準エラーの捕捉を確認した。
- 24fa3556 は C スタックと Asyncify の保存領域を拡張した。Prism の深い配列比較が通った。別途 300 段の比較ではトラップが残る。
- 98ee1107 は未実装の dup3 を使わず dup2 を使う。RBS の IO 再オープンが通った。
- 82505623 は CRuby で専有バッファの終端幅を変更する際に再割り当てを使う。SDK は SQLite が受け取れる長さを転送前に確認する。2 GiB の文字列を扱う 7 件が成功した。

sqlite3 と Nokogiri は各 VM 3 GiB、他は 1 GiB。sqlite3 は全 22 ファイルを単一 VM で実行した。
別途ファイルごとの実行でも各 465 件、902 アサーション、スキップ 1 件だった。
RBS は 238 ファイルを 34 バッチに分け、各ファイルを 1 回読み込んだ。
Nokogiri は seed 55924、sqlite3 と Bootsnap は 60866。Bootsnap のゲスト UID は 1001。
RBS は 2 並列でテスト用の通信先を限定し、OpenSSL 単体は libssl 4.1.1 を使用した。

## 未解決の内訳

[ケース名とログの理由](wasm64-unresolved.csv)をモードごとに記録した。
以下の件数は各モードの値。ファイル名と行番号は固定版の上流アーカイブに対応する。

| Gem | 件数 | 上流の条件またはエラー箇所 |
| --- | ---: | --- |
| OpenSSL、RBS | 各 2 エラー | `test_aes_gcm` のタグ長指定で CipherError、`test_keylog_cb` のコールバック API で NoMethodError |
| OpenSSL | 2 省略 | `test/openssl/test_fips.rb` の 8、41 行は FIPS 有効時専用。逆に有効時は 18 行の条件で無効時専用の試験が省略される |
| RBS | 14 省略 | JRuby の WebAssembly パーサー専用 7 件、YJIT 専用 3 件。残りは `test/rbs/runtime_prototype_test.rb:376` の Ruby 3.4 以降の条件、`test/stdlib/rubygems/Gem_test.rb:252,302` と `test/stdlib/uri/generic_test.rb:203` の明示的な省略 |
| Nokogiri | 17 スキップ | Java・JRuby 専用 7 件、`test/html5/test_encoding.rb` の replacement 非対応 5 件と ISO-2022-JP の既知問題 2 件。残りは XML の属性名、HTML5 の直列化、時間依存の XPath 試験 |
| Bootsnap | 1 スキップ | YJIT を切り替える試験。今回の Wasm CRuby では YJIT が使えない |
| sqlite3 | 1 スキップ | `test/test_sqlite3.rb:25` は Ractor 非対応時専用。非対応にすると `test/test_integration_ractor.rb:23` がスキップされる |
| msgpack | 1 保留 | `spec/msgpack_spec.rb:119` で上流が明示的に skip |
| nio4r | 1 保留 | `spec/nio/selectables/udp_socket_spec.rb:51` の書き込み待ち UDP ソケットの準備が pending |

このため、上流無変更・同一環境の制約下では、ランタイムの修正だけでスキップ・保留をゼロにできない。

### sqlite3 の追加検証

通常のホスト Ruby 4.1.0 に加え、拡張のビルドにだけ Ruby 3.3.10 を使った。
上流の extconf.rb が後者で `rb_thread_lock_native_thread` を検出しなかったため、
同じ sqlite3 2.12.0 のソースから Ractor 非対応の拡張が生成された。
Wasm CRuby の SHA-256、seed 60866、メモリ上限 3 GiB、全 22 ファイルは共通。

| ビルド用 Ruby | モード | 件数 | 成功 | 失敗 | エラー | スキップ | 保留 | アサーション |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 4.1.0 | link、load 各 | 465 | 464 | 0 | 0 | 1 | 0 | 902 |
| 3.3.10 | link、load 各 | 465 | 455 | 0 | 0 | 10 | 0 | 885 |

追加構成で `test_non_main_ractor_cannot_open_a_database_unless_ractor_safe` が両モードで成功し、
`IntegrationRactorTestCase` の 10 件はすべてスキップされた。残り 454 件は両構成、両モードで成功。
両構成でケース名の集合が一致し、全 VM でネイティブ登録とファイル読み込みを確認した。
追加構成は上の集計に合算していない。ログ一式の `sqlite-host33/comparison.csv` にモード別の全件を記録した。
`.` は成功、`S` はスキップを示す。作業ツリーのルートから
`python3 -B bin/unified64/sqlite-host33/check.py` で再照合できる。

[ビルド手順](wasm64.md)と[ランナーの説明](../compat/README.md)を参照。
生ログのある作業ツリーでは次のコマンドで監査できる。
修正段階ごとに 5 ビルドを使った前回集計と比べて、件数と未合格ケースは同じだった。
4b6fb6b の wasm32 全件実行と比べると成功は各モードで 18 件増えた。
監査の成功は記録の整合性を示す。各テストの合否は表に記載した。

```sh
python3 -B compat/gem_report.py bin/unified64 --platform wasm64-wasi --compare --compare-cases bin/verified64 --unresolved bin/unified64/unresolved.csv
python3 -B compat/gem_report.py bin/unified64 --platform wasm64-wasi --compare --compare-cases ../../../../gemtests/full369.OVsd/bin/gemtests
```

## 2027-01-02 の追加検証

OpenSSL SDK で認証タグを代入した時点のバイト列を保持するように変更した。
同じ Wasm で OpenSSL と RBS の全ファイルを両モードで再実行し、上記と同じ件数と未合格ケースを確認した。
13 Gem の表は 1 月 1 日の記録で、リリース時に追加した Rails アダプター等は含まない。
