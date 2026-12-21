# 本のしおり

「今は読めないから、買うのはまた今度」。そんな本を、読みたくなった理由と一緒に残しておく個人用の読書管理アプリです。スマホから書名だけで登録できます。

例えば、旅行の前に読みたい本なら、「京都に行く前に庭園の見方を知りたい」と書き、購入期限を出発の一週間前に設定します。あとで「購入予定」を開くと、期限が近い本とその理由をまとめて見返せます。

- **購入予定** では期限超過、今日まで、購入可能の件数をタップして絞り込めます。発売前の本も登録できます。
- **本棚** には購入済みの本が並びます。購入と読書の状態は別々に管理できます。
- **すべての本** では書名・著者・理由を検索できます。借りた本も「購入対象外」として記録できます。
- **本の詳細** には既読ページ、読了日、感想、お気に入りのページやシーンを残せます。

> **ログイン機能はありません。** 接続できる人は読書記録を閲覧・変更・削除できます。アプリをインターネットに直接公開しないでください。自宅サーバーで使う場合は [構築手順](START-HERE.md) の手順5〜7で本人だけが接続できるようにします。

## ローカルで試す

WSL または Linux で Git、Docker Engine 28以降、Compose v2相当、Bash、curl を用意します。初回は次のコマンドで取得します。

```bash
git clone --branch 'm@ster' https://github.com/aki-kohaku-al/reading-plan.git
cd reading-plan
```

すでに取得済みならリポジトリのルートで作業します。`.env` の作成は初回だけです。

```bash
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

アドレスは `127.0.0.1` のまま使ってください。`localhost` に変えると保存時に Origin が一致しません。停止は `docker compose stop`、再起動は `docker compose restart` を使い、再起動後は両サービスが healthy になるまで待ちます。

[購入予定](http://127.0.0.1:18080) で「＋ 本を控える」を開き、書名を入れて「保存」を押します。理由や購入期間は後から編集できます。データは PostgreSQL の名前付きボリュームに保存されます。[バックアップと復旧](docs/OPERATIONS.md) も確認してください。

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

## 開発について

個人で使うために考えた機能をもとに、OpenAI Codex を使って設計の具体化、実装、テスト、文書作成を進めました。画面は React と TypeScript、API は Go、データベースは PostgreSQL です。[開発時の依頼文](docs/CODEX-PROMPTS.md) も公開しています。

## ライセンス

[MIT License](LICENSE)
