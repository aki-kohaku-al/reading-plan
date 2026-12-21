# 本のしおり ｜ ローカルでの試用から自宅運用まで

ソースコードは [GitHub](https://github.com/aki-kohaku-al/reading-plan) で公開しています。アプリは本人専用です。自宅サーバーでは Tailscale を使い、接続できる端末と利用者を制限します。

| 目的 | 読む手順 |
|---|---|
| WSLで試す | 1〜3。取得済みなら2から |
| 自分の変更をGitHubに送る | 4。利用するだけなら不要 |
| スマホを見ながら自宅サーバーに導入する | 5〜7。WSLでの作業やGitHubへの登録は不要 |
| バックアップや更新を行う | 8 と [運用・復旧手順](docs/OPERATIONS.md) |

コード枠は一つずつ実行し、エラーが出たら次へ進まない。ブランチは `m@ster`、ホスト側は 18080、Tailscale HTTPS は 8443 を使う。

## 1　WSLで取得する

Git、Docker Engine 28以降、Compose v2相当、Bash、curl、Python 3 を用意する。Docker Desktopを使う場合は対象ディストリビューションのWSL連携を有効にする。既存の reading-plan ディレクトリがあれば上書きせず、取得先を確認する。

```bash
mkdir -p ~/projects
cd ~/projects
git clone --branch 'm@ster' https://github.com/aki-kohaku-al/reading-plan.git
```

## 2　分離した環境で試験する

```bash
cd ~/projects/reading-plan
git branch --show-current
docker version
docker compose version
bash scripts/test-compose.sh
```

この試験は固有のプロジェクト名、空きポート、使い捨てDBで起動・再起動とバックアップ・復元を確認する。利用者用の .env は不要。[試験記録](docs/TEST-RESULTS.md) も参照する。

## 3　WSLで自分が動作確認する

既存の .env があれば init-env.sh は省く。開発と本番で異なるパスワードを生成する。

```bash
cd ~/projects/reading-plan
bash scripts/init-env.sh http://127.0.0.1:18080
git check-ignore .env
docker compose config --quiet
docker compose up -d --build --wait
docker compose ps
curl -fsS http://127.0.0.1:18080/api/health
```

Windowsのブラウザーで [購入予定](http://127.0.0.1:18080) を開く。localhost ではOriginが変わるためURLを揃える。

- [ ] 書名のみの登録、本の理由と日付の編集、今日が期限の表示を確認した。
- [ ] 未来発売の本を購入済みにしても本棚では未読だった。
- [ ] 既読ページ、感想、複数のお気に入り、読了日が再起動後も残った。
- [ ] 画面幅360pxで操作できた。試験用の本を消しても他の本が残った。

```bash
docker compose restart
docker compose ps
```

再起動後はhealthyになるのを待って再読込する。開発データはGitHubへ送られず、本番は空の本棚から始まる。

## 4　WSLから変更を送る場合と作業の終了

**リポジトリの管理者向け。** すでに push 済みならコミットと送信を省く。自分のフォークで運用する場合は手順5の取得先も自分のリポジトリに合わせる。

```bash
git branch --show-current
git status --short --untracked-files=all
git diff
```

ブランチが `m@ster` であることを確認する。意図したファイルだけをステージし、次のコマンドで送信前に確認する。

```bash
git diff --cached --stat
git diff --cached
```

公開履歴には作成者名とメールアドレスも残る。必要に応じてGitHubの非公開用アドレスを使う。秘密鍵、.env、ダンプ、個人の読書記録が含まれていないことを確認する。下記のコミットメッセージは変更内容に合わせる。

```bash
git commit -m "Document public installation and licensing"
git push origin 'm@ster'
git rev-parse HEAD
git ls-remote --exit-code origin 'refs/heads/m@ster'
```

2つのコミットIDが一致したら控える。スマホから [手順書](https://github.com/aki-kohaku-al/reading-plan/blob/m%40ster/START-HERE.md) と [復旧手順](docs/OPERATIONS.md) が読めることを確認する。

**WSLでの作業を終えるとき** は、手順3で起動した開発環境を停止する。

```bash
cd ~/projects/reading-plan
docker compose stop
```

## 5　自宅サーバーの準備と取得

Ubuntuサーバーに Git、curl、Python 3、Docker Engine 28以降、Compose v2相当、Tailscale を用意し、一般ユーザーでログインする。以下は同じBashセッションで行う。Dockerを操作できる信頼済みユーザーを使う。

```bash
hostname
git --version
docker version --format '{{.Server.Version}}'
docker compose version
tailscale status
sudo tailscale serve status
sudo tailscale funnel status
sudo ss -lntp | grep -E ':(18080|8443)\\b' || true
docker ps --format '{{.Names}} {{.Ports}}'
```

既存のServe、Funnel、他サービスと競合する場合は停止・上書きせず空きポートに変更する。古いDockerにはlocalhost公開ポートへ同一LANから届く場合がある。28未満は先に更新する。標準bridgeを想定し、直接ルーティングや既存の外向きプロキシ設定も確認する。

公開リポジトリを HTTPS で取得する。サーバーにGitHubの認証情報は不要。既存の ~/apps/reading-plan がある場合は上書きせず、更新なら手順8に進む。

```bash
mkdir -p ~/apps
cd ~/apps
git clone --branch 'm@ster' https://github.com/aki-kohaku-al/reading-plan.git
cd ~/apps/reading-plan
git rev-parse HEAD
```

手順4で控えたコミットID、またはGitHubの `m@ster` の最新コミットIDと照合する。サーバーには新しい .env を作成する。

## 6　Tailscale経由に限定して起動する

アプリにログインはない。**接続できる人は全員、閲覧・変更・削除ができる。** 管理画面で対象サーバーのTCP 8443へのアクセスを本人に限定する。共有端末、他ユーザー、既存の全許可ルールを確認する。許可ルールは加算されるため本人用ルールの追加だけでは既存の広い許可を取り消せない。既存のSSHや他サービスの権限は維持し、意図した制限を確認できるまでServeは開始しない。サーバー内のローカルアクセスは別途信頼できることが前提。

管理画面でMagicDNSとHTTPS証明書を確認する。証明書発行時にホスト名が公開ログに載り得るため、機微な名前を避ける。次のコマンドで自分のサーバーの完全なDNS名を確認する。

```bash
cd ~/apps/reading-plan
DNS_NAME="$(tailscale status --json | python3 -c 'import json,sys; print(json.load(sys.stdin)["Self"]["DNSName"].rstrip("."))')"
printf 'https://%s:8443\n' "$DNS_NAME"
```

表示が https://端末名.ネットワーク名.ts.net:8443 の形式であることを確認。空や想定外なら止める。末尾に / を付けない。

```bash
bash scripts/init-env.sh "https://$DNS_NAME:8443"
docker compose config --quiet
docker compose up -d --build --wait
docker compose ps
curl -fsS http://127.0.0.1:18080/api/health
```

appだけに 127.0.0.1:18080 からの転送があり、dbにホスト側ポート転送がないことを確認。5432/tcp だけの表示はホスト公開を意味しない。0.0.0.0 や [::] への公開なら停止して直す。

```bash
sudo tailscale serve --bg --https=8443 http://127.0.0.1:18080
sudo tailscale serve status
```

表示されたURLを使う。Funnel、ルーターのポート開放、VPSへの転送は不要。既存のServe設定をまとめて消す reset は使わない。

## 7　スマホで本番確認する

- [ ] GalaxyのWi-Fiを切り、モバイル回線＋TailscaleオンでHTTPSのURLを開く。テスト本を登録し、PCで同じ本を確認する。
- [ ] Tailscaleオフのモバイル回線で同じURLの /api/health に接続できない。キャッシュ済みの画面表示だけで判定しない。
- [ ] Tailscaleオフの別のLAN端末で http://サーバーのLAN内IP:18080/api/health に接続できない。ほかの利用者がいる場合は権限外から8443に接続できないことも確認する。
- [ ] サーバー再起動が可能なタイミングで自動復帰とデータ保持を確認する。事前に他の自宅サービスへの影響を確認する。

意図しない接続があれば、まずこの転送のみを解除し、アプリを止める。次は異常時または運用停止時だけ実行する。

```bash
sudo tailscale serve --bg --https=8443 http://127.0.0.1:18080 off
cd ~/apps/reading-plan
docker compose stop app
```

## 8　バックアップと更新

本を入れたら初回バックアップと復元テストを行う。以後は記録が増えた日と更新直前に実施。ダンプは個人情報として別のストレージにも暗号化保管する。.env はパスワード管理ツール等に別途保管する。GitHubにDBの中身は保存されない。

```bash
cd ~/apps/reading-plan
install -d -m 700 ~/backups/reading-plan
bash scripts/backup.sh "$HOME/backups/reading-plan"
ls -lt ~/backups/reading-plan
read -rp '今回のダンプのファイル名だけを入力: ' DUMP
bash scripts/verify-restore.sh "$HOME/backups/reading-plan/$DUMP"
```

**更新時** はWSLで変更・試験・差分確認・コミット・git push を行う。サーバーで次を実行し、新しいコミットと移行手順を確認する。

```bash
cd ~/apps/reading-plan
git status --short
git fetch origin
git log --oneline HEAD..'origin/m@ster'
git diff HEAD 'origin/m@ster' -- docs/OPERATIONS.md compose.yaml
git rev-parse HEAD
```

作業ツリーが空で、移行・復旧手順を確認できたら旧IDを控える。docker compose stop app で書き込みを止め、dbを起動したまま上のバックアップ・復元テストを再実施。失敗時は更新せず docker compose start app で旧版に戻す。成功したら次を実行する。

```bash
git merge --ff-only 'origin/m@ster' &&
docker compose config --quiet &&
docker compose up -d --build --wait &&
curl -fsS http://127.0.0.1:18080/api/health
```

更新後はスマホで既存本と編集を確認。障害時は docker compose ps と docker compose logs --tail=100 app db を手元で調べる。ログ共有前に秘密を除く。DB互換性が確認できるときだけ git switch --detach 旧コミットID で旧版を再ビルドする。次の更新前に git switch 'm@ster' で復帰する。非互換・不明なら書き込みを止め、docs/OPERATIONS.md に従い別ボリュームに旧DBを復元して検証する。既存ボリュームを消す down -v は使わない。

| 症状 | 最初に見る箇所 |
|---|---|
| ローカル疎通も失敗 | compose ps、ログ、ポート重複、DBの初期化状態 |
| ローカル正常、スマホだけ不可 | 両端末のTailscale、DNS、Serve status、8443のアクセス設定 |
| 閲覧可、保存は403 | アドレス欄のスキーム・ホスト・ポートとAPP_ORIGINの一致。修正後は compose up -d で反映 |
| GitHub取得失敗 | 取得先の HTTPS URL、リポジトリの公開状態、ブランチ名、DNSと通信状況 |

## 公式リファレンス

[WSLとVS Code](https://code.visualstudio.com/docs/remote/wsl) ／ [GitHub CLI](https://cli.github.com/manual/gh_repo_create) ／ [Gitでのclone](https://git-scm.com/docs/git-clone) ／ [Dockerのポート公開](https://docs.docker.com/engine/network/port-publishing/) ／ [Tailscale Serve](https://tailscale.com/docs/reference/tailscale-cli/serve) ／ [アクセス制御](https://tailscale.com/docs/features/access-control) ／ [HTTPS証明書](https://tailscale.com/docs/how-to/set-up-https-certificates)
