# 運用と復旧

サーバーでの実行は本人が担当します。リポジトリのルートで、各コマンドが成功したことを確認して進んでください。初期構築と公開範囲の確認は [START-HERE.md](../START-HERE.md) 手順5〜7を使用します。既存ボリュームは削除しません。

## バックアップ

記録が増えた日と更新直前に実施します。更新直前は先に `docker compose stop app` で書き込みを止めます。dbは起動しておきます。

```bash
cd ~/apps/reading-plan
install -d -m 700 ~/backups/reading-plan
bash scripts/backup.sh "$HOME/backups/reading-plan"
read -rp '今回のダンプのファイル名だけを入力: ' DUMP
dump="$HOME/backups/reading-plan/$DUMP"
bash scripts/verify-restore.sh "$dump"
```

pg_dump -Fc の結果を pg_restore --list で点検し、成功時のみ同じ保存先にハードリンクで確定します。ハードリンク対応のローカルディスクを使ってください。検証は外部ネットワークなしの一時PostgreSQL 17に復元し、件数、親子関係、進捗・ページ範囲、日付順、移行履歴を確認します。終了時にそのコンテナと匿名ボリュームを破棄します。信頼できるダンプだけを使用してください。停止中の元DBと比較するには次を実行します。

```bash
docker compose exec -T db sh -ec 'psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < scripts/check.sql
```

件数が違う場合やエラー時は更新を中止し、直前の正常なバックアップを残してください。ダンプを暗号化し、別ストレージにも保管します。.env は別途安全に保管します。ダンプにDBロールのパスワードは含まれません。

## 空環境と別ボリュームへの復元

1. ダンプ取得時のコードを用意します。新しい空環境では手順6の init-env.sh で新しい秘密を作り、まだappは起動しません。既存環境では元の .env とプロジェクト名、旧コミット、旧ボリューム名を控えます。元のappへの書き込みを止め、Serveの当該転送だけを手順7に従って停止します。既存環境のdbは残します。復元先appが同じ18080を使うため旧appを起動したまま進めないでください。
2. 新しいシェルでは dump にダンプの絶対パスを再設定します。検証用の名前は毎回新しく生成します。

```bash
bash scripts/verify-restore.sh "$dump"
restore_project="rp_restore_$(date +%Y%m%d%H%M%S)_$RANDOM"
echo "$restore_project"
docker volume ls --filter "name=${restore_project}_books"
docker compose -p "$restore_project" config --quiet
docker compose -p "$restore_project" ps -a
```

3. 既存の同名ボリュームやコンテナがあれば別名でやり直します。以下は新規DBだけに実行します。シェルを開き直した場合は手順2から再開します。失敗したらそのDBへの再投入は避け、新しい名前で手順2に戻ります。

```bash
docker compose -p "${restore_project:?手順2から再開してください}" up -d --wait db &&
docker compose -p "${restore_project:?手順2から再開してください}" exec -T db sh -ec 'pg_restore --single-transaction --no-owner --no-privileges -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "$dump" &&
docker compose -p "$restore_project" exec -T db sh -ec 'psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < scripts/check.sql
```

4. 件数が検証結果と一致したらappを起動します。

```bash
docker compose -p "$restore_project" up -d --build --wait
docker compose -p "$restore_project" ps
curl -fsS http://127.0.0.1:18080/api/health
curl -fsS 'http://127.0.0.1:18080/api/books?limit=1' >/dev/null
```

5. 採用する場合は旧プロジェクトのまま `docker compose stop` で旧dbも停止してから、.env の COMPOSE_PROJECT_NAME だけを表示済みの復元先名に変更します。空環境の場合は名前の変更だけ行います。シェルの同名環境変数が上書きしていないことを確認し、通常の `docker compose ps` が復元先を指すことを確認します。本人限定のServeを再開し、既存本・理由・お気に入り・編集・再バックアップを確認します。旧ボリュームは保持します。
6. 採用しない場合は `docker compose -p "$restore_project" stop` を実行し、旧プロジェクト名と対応するコードに戻してから旧環境を起動します。切替後の追加入力は旧DBに反映されないため、切り戻す前に別途退避してください。

## 更新と切り戻し

START-HERE.md 手順8に沿って差分と移行の互換性、作業ツリー、旧コミットIDを確認します。書き込み停止後のバックアップと復元試験に失敗した場合は更新を中止し、旧版を `docker compose start app` で戻します。

```bash
git merge --ff-only 'origin/m@ster' &&
docker compose config --quiet &&
docker compose up -d --build --wait &&
curl -fsS http://127.0.0.1:18080/api/health
```

更新後に失敗したらappを停止します。DBが旧コードと互換の場合だけ、作業ツリーを確認して `git switch --detach 旧コミットID`、`docker compose up -d --build --wait` の順に戻します。次回更新前に `git switch 'm@ster'` で復帰します。互換性不明または非互換なら旧コードと更新直前のダンプで上の別ボリューム復元を行います。

## 障害対応

|症状|確認と対処|
|---|---|
|想定外の端末から到達|当該Serve転送とappを停止し、ポート、Funnel、アクセス許可、直接ルーティングを再確認|
|起動失敗・503|docker compose ps、docker compose logs --tail=100 app db、ディスク空き、ポート競合、移行履歴を確認。初期化済みDBのパスワードは.env変更だけでは変わらないため以前の設定と照合|
|403|ブラウザーのURLとAPP_ORIGINの完全一致、転送先Hostを確認。修正後は docker compose up -d|
|412|入力中の内容を控えて再読込し、差分を確認して再編集|
|スマホだけ不可|両端末のTailscale、DNS、Serve、8443の許可を確認|
|Docker権限エラー|WSL連携と対象Dockerコンテキストを確認。権限を広げず管理者に相談|

ログは手元で確認し、個人の記録や秘密を共有しないでください。
