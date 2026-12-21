# 初版の設計

## 構成と採用判断

スマホ → 本人限定の Tailscale Serve HTTPS 8443 → ホストの 127.0.0.1:18080 → app:8080 → db:5432 という経路です。WSLではループバックから直接使います。DBのホストポートはありません。ローカルプロセスとサーバー管理者も信頼範囲に含みます。

- Reactとstrict TypeScriptで描画し、Viteの成果物をGoに埋め込みます。履歴に残す検索条件はURLに入れ、詳細直リンクはGoがindex.htmlを返します。テキストはReactでエスケープします。
- Go標準のnet/httpとdatabase/sql、pgx/stdlibを使用。アプリは非rootです。Hostは設定先とローカルの疎通先に限定し、書き込みはOriginの完全一致と専用ヘッダーを要求します。転送ヘッダーは信頼しません。認証は提供しません。
- migrations のSQLを名前順に実行し、同名の適用履歴を読み飛ばします。トランザクション単位のアドバイザリロックを取得し、失敗時には履歴を含めロールバックして起動を中止します。変更は新しい連番ファイルで追加します。
- 書名の重複を許し、購入と読書の状態を分離しています。日付はDATE、更新日時はtimestamptzで接続はUTCです。IDはJSON文字列です。

## ER図

```mermaid
erDiagram
  books ||--o{ favorites : "削除時に連動"
  books {
    bigint id PK
    text title
    text author
    date wanted_on
    text reason
    date purchase_start
    date purchase_due
    date release_on
    text purchase_status
    text reading_status
    integer total_pages
    integer current_page
    text synopsis
    text review
    date finished_on
    timestamptz created_at
    timestamptz updated_at
    bigint version
  }
  favorites {
    bigint id PK
    bigint book_id FK
    integer page_no
    text scene
    timestamptz created_at
    timestamptz updated_at
    bigint version
  }
  migrations {
    text name PK
  }
```

本の変更とお気に入り操作では先に親を FOR UPDATE でロックします。親の総数縮小時にはお気に入りの最大ページも確認します。子の変更も親の版と更新時刻を進めます。編集中は再取得後も編集開始時の版を保持し、古い入力による上書きを防ぎます。

## 購入予定

差し替え可能な時計からGoが日本の当日を確定します。期限超過、今日まで、開始前、時期未定、購入可能の順で判定します。表示では購入可能を3番目にし、期限、開始日、ID降順で同区分を整列します。日付未設定は後ろです。未発売は独立した表示です。

PostgreSQLの lower と strpos で検索し、% と _ もそのまま照合します。個人用の規模を前提に一致した本をGoで集計し、区分選択とページ分割を行います。全件一致時のメモリ使用量は本の数と文章量に比例します。お気に入りはSQLで分割取得します。X-Today と X-Refresh-Ms で日本の今日と翌日までの待ち時間を渡し、画面は日付変更・タブ復帰・更新成功時に再取得します。

## API例

開発用に書き込む例です。実行すると本が1冊増えます。

```bash
base=http://127.0.0.1:18080
curl -fsS "$base/api/books" -H "Origin: $base" -H 'X-Reading-Plan: 1' \
  -H 'Content-Type: application/json' -d '{"title":"海辺の記憶","reason":"旅の前に読みたい"}'
curl -fsS "$base/api/books?purchase_status=wish&bucket=unset&limit=30&offset=0"
```

一覧は items、total、today、counts を返します。詳細は GET /api/books/1、子の一覧は GET /api/books/1/favorites です。PUTは編集可能な列をすべて送り、空の日付にはnullを使います。PUTとDELETEには取得した版を引用符付きで指定します。たとえば版3なら `If-Match: "3"` です。欠落は428、競合は412です。入力不備は422で、例は次の通りです。

```json
{"code":"validation","fields":{"purchase_due":"購入期限は開始日以降にしてください"}}
```

本文は最大1MiBです。全経路とエラーの一覧は [仕様5節](SPEC.md) にあります。
