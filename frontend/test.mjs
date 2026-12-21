import { chromium } from "playwright";
import assert from "node:assert/strict";
const browser = await chromium.launch({
  executablePath: process.env.RP_BROWSER,
});
try {
  for (const width of [360, 1280]) {
    const p = await browser.newPage({ viewport: { width, height: 800 } });
    p.setDefaultTimeout(4000);
    const click = (name) => p.getByText(name, { exact: true }).first().click();
    const label = (name) => p.getByLabel(name).first();
    const fits = async () =>
      assert(
        await p.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      );
    const title = "試験の本" + width;
    await p.goto(process.argv[2]);
    await click("続きを表示".trim());
    await p.locator("article").nth(30).waitFor();
    await click("解除");
    await click("＋ 本を控える");
    await label("書名").fill(title);
    await fits();
    await p.route("**/api/books", (r) => r.abort(), { times: 1 });
    await click("保存");
    await p.getByRole("alert").waitFor();
    assert.equal(await label("書名").inputValue(), title);
    await click("保存");
    await click("追加した本を見る");
    await click("編集");
    await label("読みたい理由").fill("忘れないために%");
    await label("総ページ数").fill("300");
    await label("読書状態").selectOption("finished");
    assert.equal(await label("読了日").inputValue(), "2026-12-17");
    const note = "一行目🌙\n<script>window.bad=1</script>";
    await label("感想").fill(note);
    await label("あらすじ").fill(note);
    await fits();
    await click("保存");
    await p.getByText("300", { exact: true }).first().waitFor();
    await p.reload();
    await p.getByText(title).waitFor();
    assert.equal(
      await p
        .locator("dd")
        .evaluateAll(
          (els, n) => els.filter((e) => e.textContent === n).length,
          note,
        ),
      2,
    );
    assert(!(await p.evaluate(() => window.bad)));
    await fits();
    await label("ページ").fill("7");
    await click("お気に入りを追加");
    await p.getByText("p. 7").waitFor();
    await label("シーン").fill("ふたつめ");
    await click("お気に入りを追加");
    await p.getByText("ふたつめ", { exact: true }).waitFor();
    await click("編集");
    await label("著者").fill("入力中");
    const other = await browser.newPage();
    await other.goto(p.url());
    await other.getByLabel("著者").fill("先に更新");
    await other.getByText("保存", { exact: true }).click();
    await other.getByText("先に更新", { exact: false }).first().waitFor();
    await other.close();
    await p.evaluate(() => window.dispatchEvent(new Event("refresh")));
    await p.waitForLoadState("networkidle");
    await click("保存");
    await p.getByText(/他の画面で変更/).waitFor();
    assert.equal(await label("著者").inputValue(), "入力中");
    await p.goto(process.argv[2]);
    await label("検索").fill("忘れないために%");
    await click("検索");
    await p.getByText(title).waitFor();
    await fits();
    const nav = (name) =>
      p.locator("nav").getByText(name, { exact: true }).click();
    await nav("本棚");
    await p.getByText("本はありません").waitFor();
    await nav("すべての本");
    await p.getByText(title, { exact: true }).waitFor();
    await fits();
    await p
      .locator("article")
      .filter({ hasText: title })
      .getByText("購入済みにする")
      .click();
    await p
      .locator("article")
      .filter({ hasText: title })
      .getByText("購入済み", { exact: true })
      .waitFor();
    await nav("本棚");
    await p.getByText(title, { exact: true }).waitFor();
    assert.equal(await p.locator("article").count(), 1);
    await click("＋ 本を控える");
    assert.equal(await label("購入状態").inputValue(), "owned");
    await click("キャンセル");
    await click(title);
    await click("編集");
    await label("購入状態").selectOption("skip");
    await click("保存");
    await p.locator(".tags").getByText("購入対象外", { exact: true }).waitFor();
    await click("← 一覧に戻る");
    await p.getByText("本はありません").waitFor();
    await nav("すべての本");
    await p.getByText(title, { exact: true }).waitFor();
    for (const path of ["/books", "/"]) {
      await p.goto(process.argv[2] + path);
      for (const term of ["該当しない書名", ""]) {
        await label("検索").fill(term);
        const response = p.waitForResponse(
          (r) => new URL(r.url()).pathname === "/api/books",
        );
        await click("検索");
        const result = await response;
        assert.equal(result.status(), 200, result.url());
        if (term) {
          await p.getByText("0 冊", { exact: true }).waitFor();
          await p
            .getByText(path === "/" ? "予定はありません" : "本はありません")
            .waitFor();
        } else {
          await p.locator("article h2 a").first().waitFor();
        }
      }
    }
    await p.close();
    console.log(width, "px OK");
  }
} finally {
  await browser.close();
}
