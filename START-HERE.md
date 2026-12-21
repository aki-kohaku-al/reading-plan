# 読書予定管理 ｜ 開発開始から自宅運用まで

実装済みの作業ツリーでは再展開や再実装は不要。試験結果を確認し、手順3から進める。手順1〜4はWindowsのWSL、5以降は自宅のUbuntuサーバーで実行する。コード枠は一つずつ実行し、エラーが出たら次へ進まない。

| 担当 | 作業 |
|---|---|
| 自分 | ZIP展開、依頼、画面確認、Git操作、サーバーとTailscaleの設定、バックアップの保管 |
| Codex | 実装、テスト、修正、README・設計書・運用書・試験記録の作成と更新 |

初期値はリポジトリ reading-plan、ブランチ m@ster、ホスト側 18080、Tailscale HTTPS 8443。以前の開発で使ったブランチ名に合わせた。変更する場合は関連する手順も揃える。自宅側はDocker Engine 28以降の更新済み環境、Compose v2、ホストに導入済みのTailscaleを想定。

## 1　WSLで展開する

Windowsのダウンロードフォルダーに reading-plan-kit.zip を保存。WSLのBashで実行する。Downloadsを移動している場合は ZIP 変数を実際のパスにする。Windows側にVS CodeとWSL拡張、WSL側にGit、unzip、Docker Compose、GitHub CLI（gh）が必要。Docker Desktopを使う場合は対象ディストリビューションのWSL連携を有効にする。

```bash
git --version
docker version
docker compose version
gh --version
command -v unzip
WIN_HOME="$(wslpath "$(cmd.exe /c 'echo %USERPROFILE%' 2>/dev/null | tr -d '\r')")"
ZIP="$WIN_HOME/Downloads/reading-plan-kit.zip"
unzip -l "$ZIP"
mkdir -p ~/projects
cd ~/projects
test ! -e reading-plan && unzip "$ZIP"
```

既存の reading-plan がある場合は上書きしない。別の空の親フォルダーに展開して以降のパスを読み替える。ZIP内に既に reading-plan/ があるので二重に作らない。

```bash
cd ~/projects/reading-plan
ls -a
git init -b 'm@ster'
git rev-parse --show-toplevel
git status --short
code .
```

ルート直下に .git、AGENTS.md、START-HERE.md、docs/ と除外設定が並ぶ。docs/ に個別ファイルが表示されなくても、未追跡のディレクトリ単位で表示されていれば正常。ここではGitHubに送らない。

## 2　VS CodeでAIに実装を依頼する

1. 左下の接続先がWSLで、開いたフォルダーが reading-plan であることを確認する。Codex拡張をそのウィンドウで有効にし、サインインする。拡張からローカル作業を依頼できればCLIの別操作は不要。
2. docs/SPEC.md の冒頭と購入時期の判定を確認する。変更したい場合は先に仕様書を直す。
3. docs/CODEX-PROMPTS.md の **A** の枠内をCodexへ送る。必要な依存取得やプロジェクト内の検証に対する許可は内容を見て判断する。途中で止まった場合は **C** を使う。
4. 完了後、別スレッドで **B** を送る。docs/TEST-RESULTS.md の未実施事項を確認する。DB移行・復元や公開範囲に重大な問題が残る場合は本番作業を見送る。

## 3　WSLで自分が動作確認する

以下は実装完了後のみ。初回の .env 作成は一度。開発と本番で異なるパスワードを生成する。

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

再起動後はhealthyになるのを待って再読込する。不具合は依頼文Dで直し、再ビルドする。開発データはGitHubへ送られず、本番は空の本棚から始まる。

## 4　WSLからGitHub Privateへ初回登録する

WSLで `gh --version` が見つからない場合は、[GitHub CLI の導入手順](https://github.com/cli/cli/blob/trunk/docs/install_linux.md) に従い、WSL側で使えるようにする。Windows側だけにインストールしている場合も、以下のコマンドを実行するシェルで確認する。

```bash
gh auth status
git branch --show-current
git remote -v
git status --short --untracked-files=all
git add --dry-run .
```

未ログインなら gh auth login で GitHub.com、HTTPS、ブラウザー認証を選ぶ。アカウントとGitの作成者設定を確認。初回はリモートなしを想定。秘密鍵、.env、ダンプ、個人の読書記録が含まれず、.env.example は空の見本であることを確認する。

```bash
git add .
git diff --cached --stat
git diff --cached
```

問題があればコミットせずに除外設定を直し、対象を git rm --cached -- ファイル名 でステージから外して再確認する。差分表示は q で終了。リポジトリ作成時に所有者を間違えないよう、先に gh auth status のアカウントを確認する。確認後に実行する。

```bash
git commit -m "Implement personal reading planner"
gh repo create reading-plan --private --source=. --remote=origin
gh repo view --json nameWithOwner,visibility
```

**PRIVATE と自分の所有者名を確認してから** 送信する。同名リポジトリが既にある場合は作成を繰り返さず、接続先と履歴を確認する。

```bash
git push -u origin 'm@ster'
git rev-parse HEAD
git ls-remote --exit-code origin 'refs/heads/m@ster'
```

2つのコミットIDが一致したら控える。スマホで本人のGitHubアカウントにサインインし、Privateの reading-plan で START-HERE.md と docs/OPERATIONS.md が読めることを確認する。手順5に進む前に、WSLで手順3の開発環境を起動している場合は次で停止する。

```bash
docker compose stop
```

以降の更新ではリポジトリの再作成は不要。

## 5　自宅サーバーの準備と取得

自宅サーバーの一般ユーザーでログインする。以下は同じBashセッションで行う。Dockerを操作できる信頼済みユーザーを使う。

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

**GitHubの読み取り専用Deploy key** をこのリポジトリ専用に作成する。既存鍵を上書きしない。パスフレーズを付ける場合は取得時に入力する。

```bash
install -d -m 700 ~/.ssh
test ! -e ~/.ssh/reading_plan && ssh-keygen -t ed25519 -f ~/.ssh/reading_plan -C reading-plan-home
cat ~/.ssh/reading_plan.pub
```

GitHubの対象リポジトリ → Settings → Deploy keys → Add deploy key に **.pub の内容だけ** を貼る。Allow write access はオフ。初回SSH接続では[公式のホスト鍵指紋](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/githubs-ssh-key-fingerprints)と照合してから承認する。

```bash
read -rp 'GitHubの所有者名を入力: ' OWNER
mkdir -p ~/apps
cd ~/apps
git clone -c core.sshCommand="ssh -i $HOME/.ssh/reading_plan -o IdentitiesOnly=yes" -b 'm@ster' "git@github.com:${OWNER}/reading-plan.git"
cd ~/apps/reading-plan
git rev-parse HEAD
```

手順4のコミットIDと一致することを確認する。サーバーに開発PCの秘密鍵や .env をコピーしない。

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
| GitHub取得失敗 | 所有者名、対象リポジトリのDeploy key、git config --get core.sshCommand |

## 公式リファレンス

[WSLとVS Code](https://code.visualstudio.com/docs/remote/wsl) ／ [GitHub CLI](https://cli.github.com/manual/gh_repo_create) ／ [Deploy keys](https://docs.github.com/en/authentication/connecting-to-github-with-ssh/managing-deploy-keys) ／ [Dockerのポート公開](https://docs.docker.com/engine/network/port-publishing/) ／ [Tailscale Serve](https://tailscale.com/docs/reference/tailscale-cli/serve) ／ [アクセス制御](https://tailscale.com/docs/features/access-control) ／ [HTTPS証明書](https://tailscale.com/docs/how-to/set-up-https-certificates)
