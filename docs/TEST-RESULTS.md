# 初版の試験記録

2026-12-17、WSLのローカル作業ツリーで実施。Go 1.26.8、Node.js 26.15.0、Vite 7.3.8、Playwright 1.58.2、PostgreSQL 18.7、Docker Compose v5.8.1を使用しました。Composeの指定はPostgreSQL 17です。OS設定の変更、本番接続、利用者用 .env 作成は行っていません。

## 再実行コマンド

READMEの開発用依存を準備し、ルートから実行します。

```bash
bash scripts/build.sh
(cd frontend && npm audit && npx prettier --check main.tsx style.css test.mjs)
(cd backend && CGO_ENABLED=0 go build -trimpath -o ../bin/container-app .)
bash scripts/test.sh
(cd frontend && npx playwright install chromium --only-shell)
RP_UI=1 bash scripts/test.sh
bash scripts/test-compose.sh
```

今回の環境ではPostgreSQLの配布パッケージと必要な共有ライブラリをbin内に展開しました。Playwrightのインストーラーはダウンロード後の展開が停止したため、取得済みのChromiumアーカイブを手動展開しました。PATH、LD_LIBRARY_PATH、RP_BROWSERを設定した上で `RP_UI=1 bash scripts/test.sh` を実行しました。この1本でGoの全試験、実DB、UI、DB再起動、ダンプ復元を順に実行できます。テスト用クラスタは固有のディレクトリ内に作成し、HTTPは空きポートを使用しました。

|ID|結果|実測内容と試験箇所|
|---|---|---|
|T1|合格|TestDBとtest.mjs。書名のみ、空白拒否、時期未定、過去の思いつき日と理由の保持。初回に既定値の反映漏れを発見し、修正後に再試験|
|T2|合格|TestDates、TestDB、TestWishOrder。仕様の各日付、期限のみ、逆転拒否、月末と日本の0時、区分順・空日付・同順ID、絞り込み前の件数|
|T3|合格|TestDB。過去発売と未発売、購入済みで予定から除外、未読と期間の保持、予定へ復帰|
|T4|合格|TestDB、test.mjs。33冊でoffset 30の残り3冊、区分絞り込み、理由の日本語・%・_・大小文字、ブラウザで続きの表示・解除・検索|
|T5|合格|TestDB、test.mjs。総数不明と123/300、301拒否、読了で300、読了日の提案・変更、日付を消して中断|
|T6|合格|test.mjs。改行・絵文字・script風文字列をあらすじと感想に保存し再読込、実行なし。2画面で先に更新後、再取得を挟んでも古い版を拒否し入力保持|
|T7|合格|TestDB、test.mjs。ページのみ・シーンのみ・両方、編集と個別削除、空・上限超過・親違い・総数縮小を拒否、親削除時の連動、画面で連続追加|
|T8|一部合格|test.sh。実DBで移行前503・移行2回後200、停止・再起動、pg_dump -Fc、pg_restore --list、別DBへの復元とcheck.sql成功。再起動前後と復元先が本37冊・お気に入り4件で一致。Compose起動と運用スクリプト経由の復元は未確認|
|T9|一部合格|TestDB。別Origin、専用ヘッダーなし、不正JSON、管理列、過大本文、版なしを拒否。Compose設定上はappだけループバック公開。実コンテナのポートと本番の到達範囲は未確認|
|T10|合格|test.mjs。Chromiumの360×800・1280×800で書名登録から読了、通信遮断と再保存、詳細URL再読込、検索、横幅超過なし。実機は未確認|

## ビルドと運用確認

- npm ci、tsc --noEmit、vite build、go vet、go build、CGO無効のビルド、Prettier検査、各シェルの bash -n が成功。Viteとesbuildの依存警告に対応し、再実行した npm audit は0件です。
- init-env.sh を一時ディレクトリにコピーし、権限600、64桁の16進数、既存ファイル上書き拒否を確認。backup.sh はリポジトリ内の出力先を拒否しました。
- 次の検査で設定が通り、空の見本だけでは起動設定を生成できないことも確認しました。

```bash
POSTGRES_PASSWORD=$(openssl rand -hex 32) APP_ORIGIN=http://127.0.0.1:18080 \
 docker compose --env-file .env.example -p rpcheck$$ config --quiet
```

## 残る確認

`bash scripts/test-compose.sh` は設定検査後のDocker API接続で /var/run/docker.sock の permission denied となりました。Docker利用可能なWSLで同じコマンドを再実行してください。イメージビルド、PostgreSQL 17、起動・再起動、データ保持、backup.sh と verify-restore.sh の一連の実行が対象です。起動試験が成功するまで本番導入は保留してください。

実端末・本番の確認は [START-HERE.md](../START-HERE.md) 手順6〜7に従い本人が行います。DBポート非公開、別LAN端末からの直結不可、許可端末からだけHTTPSで更新可能、Tailscaleオフ時の拒否、サーバー再起動後の保持を確認してください。

## 2026-12-18　検索時の400を修正

本棚で購入状態と読書状態がともに「すべて」のとき、空の reading_status がAPIへ送られ、検索前に400となる事象を再現しました。画面で値のある検索条件だけを組み立てるよう修正しました。

`(cd frontend && npm run build) && cp -R frontend/dist/. backend/dist/ && RP_UI=1 bash scripts/test.sh` で再試験しました。Chromiumの360pxと1280pxで、本棚・購入予定の両方で該当なしの検索が200と0冊表示になり、検索語を消して再検索すると一覧が戻りました。Go統合試験と隔離復元も合格しました。起動中のWSL環境への反映にはsudoの対話認証が必要です。

## 2026-12-18　本棚と全件一覧の分離（T3・T4・T10）

上記のビルドと RP_UI=1 の試験を再実行し、360px・1280pxで合格しました。購入予定の本が本棚に出ず、購入済みにすると本棚に表示され、購入対象外に変更すると本棚から外れて「すべての本」に残ることを確認しました。本棚からの登録時の購入済み初期選択と、編集後に本棚へ戻る操作も確認しました。

## 2026-12-21　依頼Aの再判定

前回の検索修正、本棚と全件一覧の分離を含む作業ツリーで再試験しました。上の表の合格項目は維持し、T8・T9は引き続き一部合格です。

|対象|今回の結果|
|---|---|
|T1〜T7、T10|合格。PostgreSQL 18.7 と 17.12 の両方で TestDates、TestDB、TestWishOrder が成功。Chromium の 360×800 と 1280×800 で操作試験が成功|
|T8 実DB|両バージョンで空DBの移行・再適用、DB再起動、ダンプの目録確認、別DBへの復元、check.sql が成功。再起動前・再起動後・復元先で本37冊、お気に入り4件が一致。17.12では運用時と同じ所有者・権限を復元しない指定と標準入力での復元も確認|
|T8 運用スクリプト|補助試験で Docker 呼び出しを一時的な Bash 関数に置き換え、専用ソケットの別クラスタで PostgreSQL 17.12 の実コマンドを実行。backup.sh の保存権限600、存在しないDBでの失敗と一時ファイルの片付け、verify-restore.sh の破損ダンプ拒否、正常復元で本1冊・お気に入り1件、整合性と終了時のDB停止を確認。コンテナの隔離・破棄は未検証|
|T9 ローカル|TestDB の拒否試験と分離した Compose 設定検査が成功。実コンテナのポートは未検証|
|ビルド|TypeScript、Vite、Prettier、go vet、CGO無効のGoビルド、scripts 内の全シェルの bash -n が成功|

試験用バイナリは Git 除外済みの bin 内に展開しました。サンドボックス内ではDBのソケット作成が拒否されたため、許可を得て再実行しました。標準環境では README に従って対象バージョンの PostgreSQL と Chromium を用意し、次を実行します。

```bash
(cd frontend && npm run build && npx prettier --check main.tsx style.css test.mjs)
mkdir -p bin backend/dist
cp -R frontend/dist/. backend/dist/
(cd backend && go vet ./... && CGO_ENABLED=0 go build -trimpath -o ../bin/container-app .)
for script in scripts/*.sh; do bash -n "$script" || break; done
RP_UI=1 bash scripts/test.sh
```

### 未完了の実機検証と再開方法

`bash scripts/test-compose.sh` は `config --quiet` 成功後、Docker API（/var/run/docker.sock）への接続が permission denied となり、ビルド前に終了しました。非対話の sudo も認証が必要でした。Docker イメージのビルド、両サービスの起動・再起動と保持、実際のポート公開、コンテナ経由のバックアップと隔離復元は未検証です。

WSL で Docker Desktop を使う場合は起動と対象ディストリビューションの WSL 連携を確認します。Docker Engine の場合はデーモンの稼働と利用アカウントのアクセス権を管理者に確認します。ソケットの権限を広げず、通常の利用者で次を順番に実行してください。利用者用の .env は不要です。

```bash
cd ~/projects/reading-plan
docker context show
docker info --format '{{.ServerVersion}}'
docker compose version
bash scripts/test-compose.sh
```

接続先が意図したローカル環境で、各コマンドが成功することを確認してください。試験は app のループバック公開と db の非公開、再起動前後の書名・お気に入り件数、復元後の本1冊・お気に入り1件を自動判定します。成功後は START-HERE.md 手順3へ進み、既存の .env があれば初回作成を省きます。本番の HTTPS・LAN・端末制限とサーバー再起動は本人の確認対象です。

## 2026-12-21　依頼Bの公開前レビュー

**高**　現時点でデータ消失や外部公開につながる不具合は確認していません。Docker API への接続は今回も権限不足でした。前節の Compose 試験の成功を確認してから本番に進んでください。LAN と HTTPS の到達範囲は実機での確認が必要です。

**中**　専用ヘッダー、Content-Type、If-Match が複数ある場合、先頭の値だけで処理していました。1個に限定し、重複時の拒否を TestDB に追加しました。従来の Origin 重複拒否も試験しています。Git 除外を鍵・SQL ダンプ等に広げ、Docker ビルド対象を必要なソースに限定しました。復元先変数が空の場合に復元コマンドが進まないよう運用手順も修正しました。

**低**　空の ddd.txt は手元に保持して除外しました。Git 登録候補35ファイルの確認で、実際の .env、秘密鍵、ダンプ、ビルド成果物は含まれず、見本のパスワードと Origin は空でした。GitHub CLI はこの環境の PATH にありません。手順4に導入先とスマホでの確認方法を追記しました。

### 再現手順と結果

初回コミット前のため、リモートの clone に代えて Git の対象ファイルだけを新しい一時ディレクトリに展開しました。実行時は依存キャッシュと bin 内の PostgreSQL 17.12、Chromium を利用しました。通常環境では README の依存を用意して次を実行します。コピー先は試験専用です。

```bash
git add --dry-run .
check_dir=$(mktemp -d /tmp/rpclean.XXXXXXXX) &&
git ls-files -co --exclude-standard -z | tar --null -T - -cf - | tar -xf - -C "$check_dir"
(
  set -e
  cd "${check_dir:?}"
  bash scripts/build.sh
  (cd backend && go mod verify && CGO_ENABLED=0 go build -trimpath -o ../bin/container-app .)
  RP_UI=1 bash scripts/test.sh
  (cd frontend && npx prettier --check main.tsx style.css test.mjs)
  for script in scripts/*.sh; do bash -n "$script"; done
)
```

全項目合格。検索条件適用後・区分選択前の件数、別の親からの編集拒否、お気に入りの古い版での削除拒否、子の変更後の古い親の更新拒否を追加確認しました。360px・1280px の操作、再起動と復元後の本37冊・お気に入り4件の一致も確認しました。一時コピーでの初期設定作成、権限600、上書き拒否、固有名での Compose 設定検査も成功しました。GitHub への送信、実際の clone、本番操作は実施していません。

## 2026-12-22　公開用ドキュメントの確認

GitHub の公開設定は Public、既定ブランチは `m@ster`。次の読み取り専用コマンドで HTTPS からブランチを参照し、公開済みのコミットIDと変更前のローカル HEAD が一致しました。

```bash
GIT_TERMINAL_PROMPT=0 git -c credential.helper= ls-remote --exit-code https://github.com/aki-kohaku-al/reading-plan.git 'refs/heads/m@ster'
git rev-parse HEAD
git diff --check
```

ローカルの全参照から到達できる1コミット・35ファイルを対象に、ファイル名と代表的な秘密鍵、アクセストークン、DBパスワードのパターンを確認しました。該当する秘密情報は見つかりませんでした。作成者とコミット者のメールは GitHub の noreply 形式でした。パターン照合で全種類の秘密情報を検出できる保証はありません。

README、START-HERE、OPERATIONS の相対リンク先と、Bash コード枠28個の構文を確認しました。変更は文書とライセンスのみです。サーバーでの clone、Compose 起動、端末からの接続確認は [手順5〜7](../START-HERE.md) で本人が実施します。
