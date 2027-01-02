# Memory64 と BigDecimal の指数範囲

このブランチでは [ruby-wasm 8e0db9e53e67](https://github.com/syumai/ruby-wasm/tree/8e0db9e53e67/experimental/wasm64)
から [rubywasm2go 61298c88618a](https://github.com/syumai/rubywasm2go/tree/61298c88618a)
を生成した。CRuby 4.1.0 のポインター、long、ssize_t は 8 バイト。
WASI Preview 1 の入出力は libc 側で変換する。リンク時のメモリ上限は 3 GiB。各 VM の上限は起動時の設定で制限される。

BigDecimal 4.1.4 はポインター幅から指数の範囲を決める。ゲストと
`RbConfig::LIMITS` が同じ ABI を使うため、Gem の型定義や上流テストの変更は不要。
`BigDecimal("0.1e#{n}")` で指数を保持できる範囲は
−9,223,372,036,854,775,808 から 9,223,372,036,854,775,800 まで。
例外モードが無効なとき、その直下では正のゼロ、直上では正の無限大になる。

## 実行経路

CRuby に同梱された Gem の C ソースを Wasm 側でビルドする。さらに
`gruby ext build` で上流ソースからネイティブ拡張を作り、比較と乗算を
SDK 経由で呼び出す。指数のブロック数は切り上げ前に割り算し、
積の指数を 10 進数に戻す前に範囲を確認する。表現できない積や精度指定時は
ゲストの C 実装が処理する。例外や符号付きゼロもゲストの挙動に合わせる。

`link` は拡張を実行ファイルに組み込み、`load` は実行時に読み込む。
どちらもネイティブ部分には信頼できるコードだけを使う。
`erf` の大きな負の引数には、上流が正の値を丸めてから符号を反転するため、
SDK が切り上げと切り下げを入れ替えて上流を呼び出す。

## 再現手順

このブランチをチェックアウトし、Go 1.27.5、ホスト Ruby 4.1.0、
C コンパイラが使える環境で実行する。初回は Go モジュールと Gem の取得が必要。
大きな Go 関数のコンパイルに時間がかかる。

```sh
go mod verify
make gruby
export GRUBY_SOURCE="$PWD"
bin/gruby -e 'require "bigdecimal"; require "rbconfig/sizeof"; p [RUBY_PLATFORM, RbConfig::SIZEOF["void*"], BigDecimal("1e1000000000000").split]'
bash scripts/test-bigdecimal.sh
python3 -B compat/gem_suites.py --timeout 5400 --seed 60866 --parallel-modes bigdecimal
cat bin/gemtests/bigdecimal.json
```

ローカルのビルドでソースのパスを除去した場合も、
`GRUBY_SOURCE` で同一リビジョンのチェックアウトを指定する。
CLI は埋め込んだ `ruby.sha256` とビルド用のファイルが一致することを検査する。

公開モジュールと同梱の Go ブリッジはセットで使用する。
配布時は [追加ライセンス](../licenses/wasm64/) も含める。
[13 Gem の集計](rails-c-extensions.md) は旧 wasm32 での結果。

## 計測とビルド

このリアクターでは Wasm の関数 9025 (`vm_exec_core`) が `p12` にある。
`flags.sh` と `gruby build` が同じパッケージの Go 最適化を有効にする。
リアクターを再生成すると配置が変わりうる。必要なら
`GRUBY_VM_PACKAGE` を対応するパッケージ名に設定する。

macOS arm64、Go 1.27.5 で下の処理を各設定で 12 回測定した。
実行ループの最適化を有効にすると中央値は 170.7 ms から 143.7 ms に短縮した。
起動時間を除く局所的な比較で、全回の結果は `0.92353965994e1` だった。

```ruby
require "bigdecimal"
x = BigDecimal("1.25")
start = Process.clock_gettime(Process::CLOCK_MONOTONIC)
20_000.times { x = (x * BigDecimal("1.0001")).round(12) }
p [x.to_s, Process.clock_gettime(Process::CLOCK_MONOTONIC) - start]
```

通常の Go コンパイラでも CLI をビルドし、指数の両端を確認した。
検証時間短縮のため、別キャッシュで `p1` と `p4` に限り Go の arm64
アセンブラが一巡で複数の長距離分岐を調整するよう変更してビルドした。
上記の計測、SDK と上流のテストにはこの検証用ビルドを使用した。
このコンパイラ変更はリポジトリに含まれない。

## 2027-01-01 の上流テスト

[13 Gem の両モード集計と残件](wasm64-upstream.md)を参照。

GC の修正を含む `70a496aa` で、BigDecimal 4.1.4 の 6 ファイルを両モードとも読み込んだ。
各 286 件、13,680 アサーション、失敗・エラー・省略・保留はすべて 0 件。
上流 C ソース 11 ファイルを照合し、`BigDecimal.__native_decimal` の登録元を確認した。
全件実行に約 51 分かかったため、上のコマンドではタイムアウトを 90 分に設定した。
GC ストレス時に Wasm のローカル変数を保持できるかは `TestGCStressWasmLocals` でも検査する。

追加のローカルビルドでは ruby-wasm の `experimental/wasm64` の変更も使用した。
この変更を利用するには別の作業ツリーでランタイムを生成し、go-ruby の新しい作業コピーに
`LOCAL_RUNTIME=1 sh scripts/sync.sh "$SDK/.wasmify/lp64"` で取り込んでからビルドする。
`SDK` は ruby-wasm の作業ツリーを指す。v0.2.0 では同じ Wasm から生成した公開モジュールを使用する。
`--max-memory` は VM ごとの上限をバイト単位で指定する。リンク時の上限を超える指定は起動時に拒否する。
`python3 -B compat/gem_report.py --platform wasm64-wasi` はテストの集計とソース照合に加えて
全 VM のプラットフォームを監査する。監査が通っても、テストの失敗や省略がある Gem は未合格とする。
