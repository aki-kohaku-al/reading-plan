import { useState, useEffect, ReactNode } from "react";
import { createRoot } from "react-dom/client";
import "./style.css";
type Row = Record<string, string | number | boolean | null>;
type Book = Row & {
  id: string;
  title: string;
  version: number;
  purchase_status: string;
  reading_status: string;
  bucket: string | null;
  is_unreleased: boolean;
};
type Page = {
  items: Book[];
  counts: Record<string, number>;
  today: string;
  total: number;
};
const labels: Record<string, string> = {
  title: "書名",
  reason: "読みたい理由",
  wanted_on: "読みたいと思った日",
  purchase_start: "購入開始日",
  purchase_due: "購入期限",
  release_on: "発売日",
  author: "著者",
  purchase_status: "購入状態",
  reading_status: "読書状態",
  total_pages: "総ページ数",
  current_page: "既読ページ",
  finished_on: "読了日",
  synopsis: "あらすじ",
  review: "感想",
  page_no: "ページ",
  scene: "シーン",
};
const purchase = { wish: "購入予定", owned: "購入済み", skip: "購入対象外" },
  reading = {
    unread: "未読",
    reading: "読書中",
    finished: "読了",
    paused: "中断",
  },
  buckets = {
    overdue: "期限超過",
    today: "今日まで",
    available: "購入可能",
    upcoming: "開始前",
    unset: "時期未定",
  };
const names: Record<string, string> = { ...purchase, ...reading, ...buckets };
const path = location.pathname,
  query = new URLSearchParams(location.search),
  shelf = path === "/shelf",
  allBooks = path === "/books",
  wishes = path === "/",
  list = shelf || allBooks || wishes,
  fresh = path === "/books/new",
  editing = path.endsWith("/edit"),
  bookPath = path.replace(/\/edit$/, "");
const back = query.get("from") || "/",
  from = /^\/(books|shelf)?(\?.*)?$/.test(back) ? back : "/";
const here = path + location.search,
  originParam = "?from=" + encodeURIComponent(list ? here : from);
const fields = Object.keys(labels).slice(0, -2);
function values(row: Row, child = false) {
  return Object.fromEntries(
    (child ? ["page_no", "scene"] : fields).map((k) => [k, row[k] ?? null]),
  );
}
let timer: number;
async function api<T = Book>(
  url: string,
  method = "GET",
  body?: Row,
  version?: number,
): Promise<T> {
  const res = await fetch("/api" + url, {
    method,
    headers: {
      "Content-Type": "application/json",
      "X-Reading-Plan": "1",
      ...(version ? { "If-Match": '"' + version + '"' } : {}),
    },
    body: body && JSON.stringify(body),
  });
  const data = res.status === 204 ? null : await res.json();
  if (!res.ok)
    throw new Error(
      res.status === 412
        ? "他の画面で変更されました。入力を控えてから再読込してください。"
        : data.fields
          ? Object.entries(data.fields)
              .map(([k, v]) => (labels[k] || k) + "　" + v)
              .join(" ")
          : "処理できませんでした（" + res.status + "）",
    );
  clearTimeout(timer);
  timer = window.setTimeout(
    () => window.dispatchEvent(new Event("refresh")),
    Number(res.headers.get("X-Refresh-Ms")),
  );
  if (data) data.today = res.headers.get("X-Today");
  return data;
}
function message(e: unknown) {
  return e instanceof Error && !(e instanceof TypeError)
    ? e.message
    : "通信できませんでした。接続を確認して再試行してください。";
}
function useLoad<T>(url: string) {
  const [data, set] = useState<T>(),
    [error, err] = useState(""),
    [tick, retry] = useState(0);
  useEffect(() => {
    let active = true;
    function reload() {
      if (!document.hidden) retry((t) => t + 1);
    }
    err("");
    api<T>(url)
      .then((v) => active && set(v))
      .catch((e) => active && err(message(e)));
    document.addEventListener("visibilitychange", reload);
    window.addEventListener("refresh", reload);
    return () => {
      active = false;
      document.removeEventListener("visibilitychange", reload);
      window.removeEventListener("refresh", reload);
    };
  }, [url, tick]);
  return {
    data,
    status: error ? (
      <p role="alert">
        {error} <button onClick={() => retry(tick + 1)}>再試行</button>
      </p>
    ) : !data ? (
      <p>読み込み中…</p>
    ) : null,
  };
}
function useSave() {
  const [busy, set] = useState(false),
    [error, err] = useState("");
  async function save(fn: () => Promise<void>) {
    if (busy) return;
    set(true);
    err("");
    try {
      await fn();
    } catch (e) {
      err(message(e));
      set(false);
    }
  }
  return {
    save,
    busy,
    error: error && (
      <p role="alert">
        {error}{" "}
        <button type="button" onClick={() => location.reload()}>
          再読込
        </button>
      </p>
    ),
  };
}
function options(o: Record<string, string>) {
  return Object.entries(o).map(([k, v]) => (
    <option key={k} value={k}>
      {v}
    </option>
  ));
}
function Badges({ b }: { b: Book }) {
  return (
    <div className="tags">
      <span className={b.bucket || ""}>
        {names[b.bucket || b.purchase_status]}
      </span>
      {!!b.is_unreleased && <span>未発売</span>}
      <span>{names[b.reading_status]}</span>
    </div>
  );
}
function Card({ b }: { b: Book }) {
  const [open, toggle] = useState(false),
    { busy, save, error } = useSave();
  return (
    <article>
      <Badges b={b} />
      <h2>
        <a href={"/books/" + b.id + originParam}>{b.title}</a>
      </h2>
      {b.author && <small>{b.author}</small>}
      {b.reason && (
        <>
          <p className={open ? "" : "clamp"}>{b.reason}</p>
          <button
            className="link"
            aria-expanded={open}
            onClick={() => toggle(!open)}
          >
            {open ? "閉じる" : "理由を全文表示"}
          </button>
        </>
      )}
      <footer>
        <div>
          購入　{b.purchase_start || "未定"} 〜 {b.purchase_due || "未定"}
          <br />
          発売　{b.release_on || "未定"}
        </div>
        {b.purchase_status === "wish" && (
          <button
            disabled={busy}
            onClick={() =>
              save(async () => {
                await api(
                  "/books/" + b.id,
                  "PUT",
                  { ...values(b), purchase_status: "owned" },
                  b.version,
                );
                location.reload();
              })
            }
          >
            購入済みにする
          </button>
        )}
      </footer>
      {error}
    </article>
  );
}
function Paged({
  url,
  render,
}: {
  url: string;
  render: (b: Book) => ReactNode;
}) {
  const [offset, more] = useState(0);
  return (
    <>
      {Array.from({ length: offset + 1 }, (_, i) => (
        <Chunk
          key={url + i}
          url={url}
          i={i}
          render={render}
          next={i === offset ? () => more(i + 1) : undefined}
        />
      ))}
    </>
  );
}
function Chunk({
  url,
  i,
  render,
  next,
}: {
  url: string;
  i: number;
  render: (b: Book) => ReactNode;
  next?: () => void;
}) {
  const { data, status } = useLoad<Page>(
    url + (url.includes("?") ? "&" : "?") + "offset=" + i * 30,
  );
  return (
    <>
      {status}
      {data && (
        <>
          {data.items.map(render)}
          {!data.total && !i && <p>お気に入りはありません</p>}
          {next && data.total > (i + 1) * 30 && (
            <button onClick={next}>続きを表示</button>
          )}
        </>
      )}
    </>
  );
}
function Index() {
  const q = new URLSearchParams();
  for (const key of ["q", "purchase_status", "reading_status", "bucket"]) {
    const value = query.get(key);
    if (value) q.set(key, value);
  }
  if (!wishes) q.delete("bucket");
  if (!allBooks) q.set("purchase_status", shelf ? "owned" : "wish");
  const pages = Math.max(1, Math.floor(Number(query.get("pages")) || 1));
  const url = "/books?" + q;
  const { data: d, status } = useLoad<Page>(url);
  function link(bucket: string, n = 1) {
    const p = new URLSearchParams(query);
    p.delete("added");
    if (bucket) p.set("bucket", bucket);
    else p.delete("bucket");
    p.set("pages", String(n));
    return path + "?" + p;
  }
  const selected = q.get("bucket") || "";
  return (
    <>
      <h1>
        {shelf ? "本棚" : allBooks ? "すべての本" : "購入予定"}{" "}
        <small>{d?.today}</small>
      </h1>
      {query.get("added") && (
        <p role="status">
          登録しました　
          <a
            href={
              "/books/" + encodeURIComponent(query.get("added")!) + originParam
            }
          >
            追加した本を見る
          </a>
        </p>
      )}
      {wishes && d && (
        <section className="stats">
          {["", "overdue", "today", "available"].map((k) => (
            <a
              key={k}
              className={selected === k ? "active" : ""}
              href={link(k)}
            >
              {names[k] || "すべて"}
              <strong>
                {k
                  ? d.counts[k]
                  : Object.values(d.counts).reduce((a, b) => a + b, 0)}
              </strong>
            </a>
          ))}
        </section>
      )}
      <form className="search">
        <input
          name="q"
          aria-label="検索"
          defaultValue={q.get("q") || ""}
          placeholder="書名・著者・理由を検索"
        />
        {allBooks && (
          <select
            name="purchase_status"
            aria-label="購入状態"
            defaultValue={q.get("purchase_status") || ""}
          >
            <option value="">購入状態すべて</option>
            {options(purchase)}
          </select>
        )}
        <select
          name="reading_status"
          aria-label="読書状態"
          defaultValue={q.get("reading_status") || ""}
        >
          <option value="">読書状態すべて</option>
          {options(reading)}
        </select>
        {selected && <input type="hidden" name="bucket" value={selected} />}
        <button>検索</button>
        {location.search && <a href={path}>解除</a>}
      </form>
      {status}
      {d && (
        <>
          <small>{d.total} 冊</small>
          {!d.total && (
            <article>
              <h2>{wishes ? "予定はありません" : "本はありません"}</h2>
              <Add />
            </article>
          )}
          {d.items.map((b) => (
            <Card key={b.id} b={b} />
          ))}
          {Array.from(
            {
              length: Math.max(
                0,
                Math.min(Math.ceil(d.total / 30), Math.floor(pages)) - 1,
              ),
            },
            (_, i) => (
              <Chunk
                key={i}
                i={i + 1}
                url={url}
                render={(b) => <Card key={b.id} b={b} />}
              />
            ),
          )}
          {pages * 30 < d.total && (
            <a className="primary" href={link(selected, pages + 1)}>
              続きを表示
            </a>
          )}
        </>
      )}
    </>
  );
}
function Add() {
  return (
    <a className="primary" href={"/books/new" + originParam}>
      ＋ 本を控える
    </a>
  );
}
function Editor({
  initial,
  today,
  child = false,
}: {
  initial?: Book;
  today: string;
  child?: boolean;
}) {
  // 再取得で入力中の版を差し替えると競合を検出できなくなる。
  const [row, set] = useState<Row>(
    initial || {
      wanted_on: today,
      purchase_status: from.split("?")[0] === "/shelf" ? "owned" : "wish",
      reading_status: "unread",
      current_page: 0,
    },
  );
  const { busy, save, error } = useSave();
  function field(k: string) {
    const numeric = ["total_pages", "current_page", "page_no"].includes(k),
      date =
        k.endsWith("_on") || ["purchase_start", "purchase_due"].includes(k);
    function update(v: string) {
      const changes: Row = { [k]: numeric && v ? Number(v) : v || null };
      if (k === "reading_status")
        changes.finished_on = v === "finished" ? today : null;
      set({ ...row, ...changes });
    }
    const props = {
      value: String(row[k] ?? ""),
      onChange: (e: { target: { value: string } }) => update(e.target.value),
    };
    return (
      <label key={k}>
        {labels[k]}
        {k === "title" ? "（必須）" : ""}
        {k.endsWith("_status") ? (
          <select {...props}>
            {options(k === "purchase_status" ? purchase : reading)}
          </select>
        ) : ["scene", "reason", "synopsis", "review"].includes(k) ? (
          <textarea rows={3} {...props} />
        ) : (
          <input
            type={numeric ? "number" : date ? "date" : "text"}
            autoFocus={fresh && k === "title"}
            {...props}
          />
        )}
      </label>
    );
  }
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save(async () => {
          const target = child
            ? bookPath + "/favorites" + (initial ? "/" + initial.id : "")
            : fresh
              ? "/books"
              : bookPath;
          const result = await api(
            target,
            initial ? "PUT" : "POST",
            values(row, child),
            initial ? Number(row.version) : undefined,
          );
          if (fresh) {
            const u = new URL(from, location.origin);
            u.searchParams.set("added", result.id);
            location.assign(u.href);
          } else if (child) {
            location.hash = "favorites";
            location.reload();
          } else location.assign(bookPath + originParam);
        });
      }}
    >
      {child ? (
        ["page_no", "scene"].map(field)
      ) : (
        <>
          {fields.slice(0, 3).map(field)}
          <div className="pair">{fields.slice(3, 5).map(field)}</div>
          {fields.slice(5, 8).map(field)}
          <details open={editing}>
            <summary>読書記録</summary>
            {field("reading_status")}
            <div className="pair">
              {field("total_pages")}
              {field("current_page")}
            </div>
            {row.reading_status === "finished" ? (
              <>
                <p>総数を指定すると、保存時に既読を総数に合わせます。</p>
                {field("finished_on")}
              </>
            ) : (
              initial?.reading_status === "finished" && (
                <p>読了日を消去します。進捗は保持します。</p>
              )
            )}
            {field("synopsis")}
            {field("review")}
          </details>
        </>
      )}
      <div className={child ? "actions" : "save"}>
        {error}
        <button className="primary" disabled={busy}>
          {busy ? "保存中…" : child && !initial ? "お気に入りを追加" : "保存"}
        </button>
        {!child && (
          <a href={fresh ? from : bookPath + originParam}>キャンセル</a>
        )}
      </div>
    </form>
  );
}
function Remove({ b, child = false }: { b: Book; child?: boolean }) {
  const { busy, save, error } = useSave();
  return (
    <>
      {error}
      <button
        className="danger"
        disabled={busy}
        onClick={() => {
          if (
            confirm(
              child
                ? "このお気に入りを削除しますか？"
                : "「" +
                    b.title +
                    "」とお気に入り" +
                    b.favorite_count +
                    "件を削除しますか？",
            )
          )
            save(async () => {
              await api(
                bookPath + (child ? "/favorites/" + b.id : ""),
                "DELETE",
                undefined,
                b.version,
              );
              if (!child) location.assign(from);
              if (child) location.reload();
            });
        }}
      >
        {child ? "削除" : "本を削除"}
      </button>
    </>
  );
}
function Detail({ b }: { b: Book }) {
  return (
    <>
      <article>
        <Badges b={b} />
        <h1>{b.title}</h1>
        {b.author}
        <section className="reason">
          <strong>読みたいと思った日　{b.wanted_on || "未記入"}</strong>
          <p>{b.reason || "理由は未記入です"}</p>
        </section>
        <a className="primary" href={bookPath + "/edit" + originParam}>
          編集
        </a>
        <dl>
          {fields.slice(3).map((k) => (
            <div key={k}>
              <dt>{labels[k]}</dt>
              <dd>
                {names[String(b[k])] && k.endsWith("_status")
                  ? names[String(b[k])]
                  : (b[k] ?? "—")}
              </dd>
            </div>
          ))}
        </dl>
        <small>
          登録 {b.created_at}
          <br />
          更新 {b.updated_at}
        </small>
      </article>
      <article id="favorites">
        <h2>お気に入り（{b.favorite_count}）</h2>
        <Editor child today={String(b.today)} />
        <Paged
          url={bookPath + "/favorites"}
          render={(f) => (
            <section key={f.id}>
              <p>
                {f.page_no && "p. " + f.page_no + "　"}
                {f.scene}
              </p>
              <details>
                <summary>お気に入りを編集</summary>
                <Editor child initial={f} today={String(b.today)} />
              </details>
              <Remove child b={f} />
            </section>
          )}
        />
      </article>
      <Remove b={b} />
    </>
  );
}
function BookPage() {
  const { data, status } = useLoad<Book>(fresh ? "/books?limit=1" : bookPath);
  return (
    <>
      <a href={from}>← 一覧に戻る</a>
      {status}
      {data &&
        (fresh || editing ? (
          <article>
            <h1>{fresh ? "本を控える" : "本を編集"}</h1>
            {fresh && <p>書名だけで保存できます。</p>}
            <Editor
              initial={fresh ? undefined : data}
              today={String(data.today)}
            />
          </article>
        ) : (
          <Detail b={data} />
        ))}
    </>
  );
}
createRoot(document.getElementById("root")!).render(
  <>
    <header>
      <nav>
        <a className={wishes ? "current" : ""} href="/">
          購入予定
        </a>
        <a className={shelf ? "current" : ""} href="/shelf">
          本棚
        </a>
        <a className={allBooks ? "current" : ""} href="/books">
          すべての本
        </a>
        {!fresh && !editing && <Add />}
      </nav>
    </header>
    <main>{list ? <Index /> : <BookPage />}</main>
  </>,
);
