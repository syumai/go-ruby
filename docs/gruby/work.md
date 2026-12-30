# gperl との比較と対応一覧

[構造図](README.md)の各経路に沿い、gperl 解説の 01、02、03、04、05、05a、05b、06、07 を検討した。参照したソースは [gperl](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/internal/gperl)、[依存管理](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/internal/mod)、[XS](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/xs)、[PSGI](https://github.com/goccy/go-perl/tree/98469560e8d967bddbb5c710f672078a6c3ad5ed/psgi)。未計測のコストは仮説として扱う。

## 完了した項目

| ID | 起点となった差分 | 変更と検証先 |
|---|---|---|
| 01 | 依存選択・取得・CLIが同居 | [internal/mod](../../internal/mod/cache.go) に固定版選択、並列取得、検証を分離。カスタムランタイムの [bundle.sh](../../bundle.sh) にも追加 |
| 02 | キャッシュ確認で全Gemを一時展開 | download はSHA-256確認で完了。[破損テスト](../../internal/gruby/project_test.go) |
| 03 | download が install と別の引数処理 | キャッシュ・オフライン・プラットフォーム・Bundler固定を[共通化](../../internal/gruby/gems.go) |
| 04 | VM上限が一律256 MiB | [Config.MaxMemoryBytes](../../config.go) と直接実行・Rackの `-max-memory`。上下限テスト |
| 05 | 1つのVMに全HTTP評価が集中 | [NewPool](../../rack/pool.go) で独立VMを事前起動。既定は1台 |
| 06 | 混雑時の待機キャンセル | コンテキスト付きで空き枠を取得。待機中は既存VMを保持 |
| 07 | キャンセルされたVMを再利用して以降も失敗 | 評価中断・exit後は次回の貸し出し時に再作成。通常の例外では状態を維持 |
| 08 | 長寿命ワーカーの世代管理なし | `-max-requests` で件数に応じて交換。再生成時の起動コストは残る |
| 09 | サーバーの設定経路が分散 | [ビルド既定値](../../internal/gruby/build.go)、環境変数、実行時引数の順に上書き。拡張付き run でも転送 |
| 10 | 全応答を連結してから上限を検査 | [bridge.rb](../../rack/bridge.rb) でチャンク追加前に判定。上限超過時も後続リクエストで状態を確認 |
| 11 | 本文をJSON内外で二重にBase64化 | [rack.go](../../rack/rack.go) でメタデータと本文を分離。バイナリと複数Set-Cookieを検査 |
| 12 | 通常の疎通だけではプール退行を検出できない | [回帰テストとベンチマーク](../../rack/pool_test.go) で交替、停止、並行実行、評価中の中断、空き枠待ちを検証 |
| 13 | 起動コストの内訳が不明 | [起動ベンチマーク](../../internal/startup_test.go) で標準ライブラリ展開・FS準備・CRuby初期化を分離。下記にサーバーのピークRSSも記録 |

## ID 14–42 の実装・検証結果

番号は着手順。下表は着手時の課題と評価条件を示す。以下に29項目の検証範囲と制約を記録する。

[examples の上流テスト](https://github.com/syumai/go-ruby-examples/tree/main/results) は22組、5,583件、27,029アサーション、失敗・エラー0件。Railsの選択範囲は3,493件、9,745アサーション、スキップ0件。他のスキップはsqlite3が13件、Sinatraが1件、Setが4件。別途、[Rails URL Shortener](https://github.com/syumai/go-ruby-examples/tree/main/rails-url-shortener) の固定Gemを組み込んだ専用ランタイムで18件、95アサーションが成功。再起動後にも短縮URLの統計を取得できた。

- 14–15 [snapshot.go](../../internal/gruby/snapshot.go) がキャッシュを原子的に更新し、同名ファイルと親子衝突を拒否。破損・並行生成・内容変更をテスト。gems.txtに加えて[ロック済みGem](../../internal/gruby/repository.go)の展開結果とゲスト生成のgemspecをRubyランタイムとアーカイブのダイジェスト別に保存。Rails URL Shortenerの88件でオフラインの build -list を比較。変更前4回の中央値1.62秒、初回2.91秒、再利用3回の中央値0.066秒、1件破損後の修復0.95秒。6,060行の一覧のSHA-256は全回一致。
- 16 [MemFS の共有](https://github.com/syumai/rubywasm2go/commit/425bc69) と書き込み時の分離を導入。削除、切り詰め、別VMでの読み取りを race 検査。MountStdlib の3回平均は2.04 ms / 8.00 MBから0.94 ms / 0.74 MBへ変化。
- 17 [初期化済みCRuby](../../internal/image.go) の復元を実装。アプリをマウントする前に保存し、復元ごとにWASI、ファイル、割り込み状態と乱数シードを分離。[テスト](../../template_test.go) でFD、GC、終了フック、キャンセルを検証。実時間と単調時計をホストの前後の計測値と比較し、復元先だけが拡張を開いて独立に閉じることを5回反復確認。5回の生成・終了の平均は通常185.7 ms、テンプレート作成後16.6 ms。Goの割当量は18.4 MBと0.83 MB。マッピングとテンプレート保持分は別途必要。
- 18 Rack の -snapshot 1 はプール内でCRubyを複製。[-snapshot 2](../packaging.md#rack-preloading) は検証したRack 3.2.9の5ファイルだけを追加し、RubyGemsとRack::Builderのロード後に保存。[実HTTPでの比較](../../scripts/test-rack-image.py) では2ワーカー、各2件で交替、合計12件。交換直後4件の中央値は2試行で582→75 ms、489→74 ms。各VMで別の乱数をファイルに保存し、同じVMで再読、交換後の分離を確認。config.ru の処理は各VMで実行する。起動イメージにはネイティブ拡張、DB権限、/dataを含めず、各VMの生成時だけ設定。[HTTP試験](../../scripts/test-callback.py)でsnapshot 1と2の両方でlink・loadのカウンター、再入中の切断、Cの中断、VM交換、終了フックを確認。アプリ初期化後の無条件の[複製実験](../../internal/snapshot_test.go)では乱数が一致し、FDが EBADF になるため、使用しない。
- 19–22 [設定方法](../packaging.md) と [回帰テスト](../../rack/pool_test.go) を追加。先行補充、期限付きHTTP終了、明示ルートの変更監視と起動失敗時の旧世代維持、受付制限。[交替計測](../../bench/recycle.py) では201回の連続GET、1 VM、20件ごとに交換。先行補充なしでp99 1.54秒 / 113 MiB、ありで1.56秒 / 116 MiB。待ち時間がほぼない連続アクセスでは改善しなかった。送信途中のリクエストを残し、追加受付が503、SIGTERM後に約1秒で終了することを確認。ネイティブ呼び出し中の終了期限は未保証。
- 23–24 本文のBase64を廃止。[WASIファイル](../../internal/exchange.go) で評価ごとに入出力を接続。ストリーミングは選択制。送信後の例外は接続を打ち切る。実HTTPで8 MiBの入力成功、超過時の413、17 MiBのストリーム送信、[切断時のbody.close](../../rack/disconnect_test.go) と次リクエストの成功を確認。Goハンドラー単体の256 KiB往復は従来約2.65 msから5回平均0.47 ms。下表のHTTP計測とは条件が異なる。

- 25–28 [固定依存](../../internal/gruby/locked.go) と [ゲストBundlerの統合試験](../../scripts/test-lock.sh) を追加。gems.txt が優先。RubyGems.org の CHECKSUMS、旧形式のロック用の [GRUBY_LOCK_PINS](../../internal/mod/legacy.go)、ローカル PATH、明示した Git リポジトリの固定コミット、lib 以下の固定サブモジュール、候補内の保守的な更新に対応。ワークツリー変更後もコミットの内容を使用。GRUBY_GEM_PLATFORM、GRUBY_BUNDLE_WITH、GRUBY_BUNDLE_WITHOUTでゲストBundlerの解決条件を指定。[Rails URL Shortener](https://github.com/syumai/go-ruby-examples/tree/main/rails-url-shortener)の上流ロックで全88件と開発・テスト除外時70件の版を照合。GRUBY_BUNDLE_PRUNE=1 で未選択のレジストリGemとgemspecを削除し、削減前後でBundlerの解決結果が一致することを確認。[複数レジストリ](../../internal/mod/registry.go)はGRUBY_GEM_REGISTRIESで追加のHTTPS取得元を指定。ローカルTLSで取得・キャッシュ分離・転送拒否を検証し、別の取得元を指定したRack 3.2.9をオフラインで起動。認証付きレジストリと同一GEM節の複数remoteは対象外。プロジェクトの検索パスは projectPaths から生成。[検索順の試験](../../scripts/test-rack-image.py)でlib/rack.rbがGemと競合する場合のrun、test、build、rack run、rack buildの一致を確認。snapshot 2では事前ロード対象の上書きを検出し、snapshot 1の利用を案内。
- 29 [test -isolate](../../internal/gruby/project.go) はファイルごとにVMを再起動し、at_exit の最初の失敗ステータスを残して続行。依存の準備は1回。[-c との併用](../../scripts/test-isolate.sh) でソースを外しても3ファイルを実行し、終了値7、9、0のうち7を返す。Minitestで同名クラスの独立と各1件のスキップを確認。集計表示は各ランナーに任せる。
- 30–33 [実行キャッシュ](../../internal/gruby/runner.go) はビルド直前の全入力をハッシュ化。実測1回で初回12.4秒、再利用3.2秒。スクリプト変更で出力が変わることを確認。[拡張](../../internal/gruby/extension.go) にSDKとlibcの照合を追加。GemのビルドRubyとコンパイラを記録。同名のCグローバルを持つ [2拡張](../../examples/ext) をmacOSで実行。Linux CIでも両モードを実行。[ELFとMach-Oの検査](../../internal/gruby/abi.go)で実ファイルの種別、CPU、glibcの数値版、macOSの最低版を照合。loadの直接依存とシンボル版・互換版は配布マニフェストにも記録。配布先の推移的依存の事前確認とホストRuby依存の除去は残る。
- 34 [SDKベンチマーク](../../bench/sdk.rb) に配列更新とGC.statによる割り当て計測を追加。SDK 8で整数の一括転送、参照ID配列の返却、空の引数表のVM内再利用に対応。005285bとの[交互比較](../../bench/README.md#sdk-protocol-8) でlinkの128要素配列コピーは500→126 µs、1回のRubyオブジェクト割り当ては約3,623→23個。Cの出力バッファは呼び出しごとに確保。
- 35–36 [SDKのオブジェクト操作](../../ext/sdk/include/ruby/objects.h) に配列・Hashキーの構造比較、例外前の変更反映、TypedDataのゲスト管理参照を追加。SDK 6では入力配列とHashの循環、相互参照、循環キーの検索を検証。両モードで自己参照、GC、参照解除、凍結、別名を検証。[RUBY_TYPED_DECL_MARKING](../../examples/ext/flags.c)の宣言済みVALUEフィールドは呼び出し中だけ復元し、書き戻しではポインタ部分をゼロ化。重複・範囲外・未整列のオフセット拒否をASanとUBSanで確認。SDK 10でHashのcompare_by_identityと非ASCII文字列のエンコーディング差を反映。[同じCソースでの比較](../../scripts/test-native-parity.sh)でホストCRuby 2.6.10と両モードの21行が一致。[両モードの試験](../../examples/ext/both.rb) でGC.stressを有効化し、任意のObject、自己参照、真偽値の保持・置換・解除を確認。再入可能なメソッドでは配列・Hashの操作をRubyに委譲し、独自のhashとeql?、デフォルトProc、IndexError直前の変更を検証。任意のdmark、dfree、dcompactや通常のCメソッド内のユーザー定義eql?は未対応。
- 37 [load](../../internal/gruby/adapters/load.txt) はVMごとにライブラリを開いて終了時に解放。2ワーカーのC静的カウンターは link で 1,2,3,4、load で 1,1,2,2。[gruby_vm_data](../../ext/README.md#per-vm-native-state) のカウンターは両モードで 1,1,2,2。続く20件を4並列で送り、応答した全カウントとVMごとの終了値の一致、HTTP切断時と終了時の解放フックを検証。link の通常のCグローバルと外部依存ライブラリの状態は共有され得る。
- 38 [gruby_return_call](../../ext/README.md) でネイティブ処理から戻った後にpublicメソッドを実行。[専用の登録](../../examples/ext/flags.c) では rb_funcall の戻り値をCで使える。link / load で同一呼び出し中の2回の再入、別拡張の呼び出し、GC、大量割当、例外後の再利用、SDK 7で同一拡張への再帰、内側の例外からの復帰、16段の上限を検証。呼び出しごとにSDK領域を持ち、VMごとに応答の順序を照合。[中断試験](../../ext/testdata/abort.c) はASanとUBSan付きで10回成功。待機中のCにはゲストのポインタを渡さない。[HTTP切断試験](../../scripts/test-callback.py) で両モードとも再帰中に別VMから同じモジュールを使用。Rubyでの待機中とCでの実行中に切断し、VM交換後に42応答を確認。SDK 9でブロック引き渡し、rb_yield、rb_funcallv、rb_respond_toを追加。入れ子のブロック、GC、break、例外後の再利用、2段のrb_funcallとyieldの待機中のHTTP切断を検証。Cの処理にはgruby_interruptedとrb_thread_check_intsによる協調的な中断を追加。
- 39–41 [配布手順](../packaging.md#preview-files-and-package-linux-executables) にサイズ一覧、要確認ファイルの警告、静的Linux実行ファイルのOCI出力を追加。Linux arm64向けにクロスビルドし、Dockerでオフラインのライセンス検査とHTTP応答を確認。[-runtime](../../internal/gruby/oci_runtime.go) で明示したローダー、共有ライブラリ、ライセンスを同梱。Linux arm64の動的ELFをDockerでオフライン実行し、UID 65532、libm呼び出し、ライセンス読み取り、依存不足とシンボリックリンクの拒否を確認。Linux amd64のlinkとloadを[CI](https://github.com/syumai/go-ruby/actions/runs/52650002732)で起動。[C拡張のクロスビルド](../../scripts/test-cross-load.sh)でmacOSからLinux arm64のglibc向けにコンパイルし、loadを選んだアプリのlicenses -strictと42応答をオフラインで確認。dlopen固有の依存選択とツールチェーン配備は手動。
- 42 [互換性CI](../../.github/workflows/compat.yml) が [計測結果](../../bench/compat.py) を同じ実行の成果物に保存する。[履歴比較](../../bench/trends.py) は同一OS・CPUアーキテクチャ・Go版のmain成功実行を最大5リビジョン集計。3件以上で中央値から20%かつ中央絶対偏差の3倍を超える増加に確認印を付ける。閾値は参考値でCIを失敗させない。8ac83ecのLinux実測を過去5件と比較し、旧形式のレポートにも対応。

### 評価条件

| ID | 課題 | 実装・検証の条件 |
|---|---|---|
| 14 | run と build のたびに Gem を展開 | ダイジェストと展開処理の版でキャッシュし、破損・並列作成・更新を検証 |
| 15 | project がホスト一時ツリーを作り、VMが再コピー | 読み取り専用の合成FSを run と build に共有し、同名ファイルの優先順を固定 |
| 16 | 標準ライブラリを VM ごとにコピー | 読み取り専用下層と変更時コピーを試し、削除・上書き・別VMへの漏出を検査 |
| 17 | VMごとに同じ初期化を実行 | 初期化済みメモリとグローバルの復元を試験。乱数・時刻・FD・割り込み状態を分離 |
| 18 | Rack起動時に全ワーカーでアプリをロード | 静止点からの複製を検討。DB、ネイティブ状態、at_exit に複製禁止条件を設ける |
| 19 | 交換時の最初のリクエストが再起動コストを負う | 先行補充を試し、ピークメモリとp99を測る |
| 20 | 停止中の書き込みと長時間処理 | 終了期限と排出処理を実装し、遅いクライアント・SIGTERMで確認 |
| 21 | モジュールの変更監視なし | 新プールの起動成功後に切り替え、起動失敗時は旧プールを維持 |
| 22 | 同時アップロードの総量に上限なし | 評価枠とは別の受付制限を試し、飽和時の応答を検査 |
| 23 | 本文にBase64が1回ずつ残る | リクエスト単位のバイナリ転送を試し、残留データと境界サイズを検証 |
| 24 | Rackストリーミングなし | チャンク転送、切断、body.close、送信後例外、バックプレッシャーを検証 |
| 25 | 自動準備は gems.txt 中心 | Gemfile.lock の標準経路を追加し、source、platform、group、Bundler版を上流と比較 |
| 26 | Git・path依存は別のSDK工程 | 固定コミット・サブモジュール・ローカルパスの再現性を検証 |
| 27 | 依存の解決と固定版更新 | ゲストBundlerで解決し、更新対象外の版とチェックサム維持を検査 |
| 28 | プロジェクト内の検索順が複数箇所に分散 | 同一の依存計画から run、test、Rack、build の検索順を生成し衝突をテスト |
| 29 | テストは原則1 VM | ファイル単位の隔離実行を追加し、at_exit、終了値、スキップ、順序依存を検証 |
| 30 | 拡張付き run が毎回ビルド | SDK、Go、ABI、依存、ターゲットの指紋で生成物を再利用し、入力変更を検出 |
| 31 | ネイティブ拡張の対象判定は主にOS/CPU | libc・SDKヘッダー・リンク先の差を識別し、不一致を起動前に拒否 |
| 32 | 複数のC拡張の衝突検証が限定的 | 同名の外部シンボルを持つ2拡張をELFとMach-Oの両モードで実行 |
| 33 | host Ruby と mkmf が必要 | 設定時のホスト検出を記録し、対象環境との不一致を診断可能にする |
| 34 | C呼び出しごとにRubyが引数表を構築 | 小さい呼び出しの固定費、巨大文字列、配列変更の割当量を測りフレームを再利用 |
| 35 | Array・Hashの参照処理は一時ハンドル | 循環参照、同一オブジェクト、例外時の部分変更をCRubyと比較 |
| 36 | TypedData は自己完結する構造体のみ | ゲスト側の参照保持・移動・解放の契約を設計し、GCストレスと終了時に検証 |
| 37 | Cグローバルとロックを共有 | VM単位の状態と解放フックを試し、並列Rackで競合と漏出を測る |
| 38 | CからRubyへのコールバック | 再帰、VMごとの応答照合、例外、協調的な中断を検証。ポーリングしないC処理やブロッキングI/Oは強制停止しない |
| 39 | 配布物に収録されるファイルが分かりにくい | 収録予定一覧とサイズを出力し、秘密情報や過去のビルド成果物の混入を検査 |
| 40 | クロスビルドとツールチェーン管理 | 対象別にコンパイラとライブラリを検査し、成果物を実機で起動 |
| 41 | OCI出力なし | Linuxの静的・動的依存を判定し、オフラインtarの起動から検証 |
| 42 | 互換性CIと性能評価が別 | 代表的な依存セットでcold/warmの時間・メモリ・サイズの推移を保存 |

CPANの版選択、TAP専用の判定、fork、ホスト全体の直接公開はそのまま移植しない。RubyGems・Bundlerやテストランナーの挙動、明示的なホスト権限を優先する。

## 測定と再現

macOS arm64、Apple M2 Pro、Go 1.27.5。ローカル測定であり、CIの合格閾値ではない。

| 対象 | 変更前 | 変更後 | 条件 |
|---|---:|---:|---|
| キャッシュ済み `mod download` | 416 ms | 10 ms | Rails例の44件。オフライン、プロセス起動込み、最初の1回を除く5回の中央値 |
| 256 KiBのPOSTと同じバイト列の応答 | 5.42 ms | 2.46 ms | 1ワーカー、ループバックHTTP、接続再利用、先頭2回を除く5回の中央値 |
| 同じHTTP処理で空の本文 | 0.34 ms | 0.38 ms | 同じ条件。改善は観測されなかった |

### 起動時のコスト

Goベンチマークの各区間は3回平均。割当量は累積のGo割り当てで、常駐量とは異なる。MountWithApp はディスク上の Rails 例の `.local/app` を指定した。ZIP内のファイルを使う単体サーバーとは読み込み経路が異なる。

| 区間 | 時間 | 割当量 / 回 |
|---|---:|---:|
| 標準ライブラリの展開。通常はプロセスで1回 | 34.0 ms | 8.10 MB |
| 展開済み標準ライブラリのVM配置 | 2.04 ms | 8.00 MB |
| 標準ライブラリとRailsのVM配置 | 324.9 ms | 52.98 MB |
| FS準備後のCRuby起動 | 165.1 ms | 17.66 MB |

単体サーバーはプロセス起動から待受アドレスを読み取り、直後に終了させるまでを各1回測定。macOSの wait4 からピークRSSを得た。負荷試験の結果や定常時の常駐量には使えない。

| アプリ | 1ワーカー | 2ワーカー |
|---|---:|---:|
| Rack echo | 0.87 s / 100 MiB | 1.50 s / 117 MiB |
| Rails例 | 10.28 s / 187 MiB | 23.35 s / 240 MiB |

ワーカーを増やすと初期化が繰り返される。まず単一VMで開始し、同時実行の効果を測ってから増やす。Railsでは低い件数での定期交換が次の利用者の待ち時間に直結する。

### 再現手順

HTTPはプール導入後のフレーム変更前後を比較した。`config.ru` は `run ->(env) { [200, {}, [env['rack.input'].read]] }` とし、0から255までを繰り返したバイト列を送り、内容の一致を確認した。下記のGoベンチマークはネットワークを除きハンドラーだけを計測する。

```sh
make test
make gruby
GRUBY_BENCH_ROOT=../go-ruby-examples/rails/.local/app go test ./internal -run '^$' -bench BenchmarkStartupStages -benchmem -benchtime=3x
go test ./rack -run '^$' -bench BenchmarkRackEcho -benchmem
gruby=./bin/gruby
pins=../go-ruby-examples/rails/gems.txt
"$gruby" mod download "$pins"
time env GRUBY_OFFLINE=1 "$gruby" mod download "$pins"
python3 compat/run.py
sh scripts/test-extensions.sh
sh scripts/test-gem-extensions.sh
```
