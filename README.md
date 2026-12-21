# 本のしおり

スマホで自宅サーバーの作業を進めるときは、[構築手順の手順5から](START-HERE.md) 読んでください。導入後は [バックアップと復旧](docs/OPERATIONS.md) を参照してください。

買うのを見送った本と、そのときの理由を控える本人専用アプリです。スマホで「＋ 本を控える」を開き、書名を入れて「保存」。あとから編集で購入期間や理由を追加できます。購入予定で「今日まで」などの件数を押すと候補を絞れます。購入済みにした本は本棚から編集して購入予定に戻せます。

「本棚」には購入済みの本が並びます。本棚から登録すると購入済みが初期選択されます。「すべての本」では購入予定・購入済み・購入対象外をまとめて検索できます。

## WSLで起動

Docker Engine 28以降とCompose v2相当、Bash、curlを用意します。初回だけ次を実行します。

```bash
cd ~/projects/reading-plan
bash scripts/init-env.sh http://127.0.0.1:18080
git check-ignore .env
```

起動と確認には次を使います。

```bash
docker compose config --quiet
docker compose up -d --build --wait
docker compose ps
curl -fsS http://127.0.0.1:18080/api/health
```

[購入予定](http://127.0.0.1:18080) を開きます。localhost は別のOriginです。停止は `docker compose stop`、再起動は `docker compose restart` の後に両サービスが healthy になるまで待ちます。

**ログイン機能はありません。** サーバーでの利用は [START-HERE.md](START-HERE.md) 手順5〜7の本人限定設定と端末確認が前提です。公開インターネットに接続しないでください。

## 開発とテスト

Dockerだけでアプリをビルドできます。Compose一式の試験にはPython 3も使用します。プロジェクト名、ポート、DBを自動分離し、試験用の資源だけ片付けます。利用者用の .env は不要です。

```bash
bash scripts/test-compose.sh
```

ローカルの詳細試験にはGo 1.26.8、Node.js 24または26とnpm、PostgreSQLのサーバー・クライアント、Chromiumの実行に必要なライブラリを使います。一般ユーザーで実行してください。PostgreSQLの bin がPATHにない場合は先に `export PATH="$(pg_config --bindir):$PATH"` を実行します。

```bash
bash scripts/build.sh
bash scripts/test.sh
(cd frontend && npx playwright install chromium --only-shell)
RP_UI=1 bash scripts/test.sh
(cd frontend && npm audit && npx prettier --check main.tsx style.css test.mjs)
```

build.sh で npm ci、strict 型検査、Vite、go vet、Goビルドの順に実行します。Goは backend/dist を埋め込むので画面変更後は再ビルドしてください。test.sh は bin 以下に一時クラスタを作り、専用Unixソケットだけで接続します。UI試験時はGoがループバックの空きポートで起動します。既存Chromiumの使用時は RP_BROWSER に実行ファイルの絶対パスを指定できます。

[仕様](docs/SPEC.md) ・ [設計](docs/DESIGN.md) ・ [運用](docs/OPERATIONS.md) ・ [試験記録](docs/TEST-RESULTS.md)
