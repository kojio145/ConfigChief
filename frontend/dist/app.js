"use strict";

// ConfigChief: the page. It draws what the tool gives (internal/ui) and
// passes on what the user asks for. Every text reaches the page as a text
// node: nothing here builds HTML from a string.

(function () {
  const ROWS = 500; // rows of a list drawn at once
  const LINES = 3000; // lines of a file drawn at once

  const SRC = { old: "旧コンフィグ", new: "新コンフィグ", book: "パラメータブック" };

  const st = {
    version: "",
    cas: null, // the open case
    recent: [],
    page: "cases",
    error: "",
    jump: "", // the id of what the next drawing scrolls to
    home: null,
    create: { name: "", kind: "migration" },
    imp: { source: "old", views: {}, tab: {}, lines: {}, pick: {}, onlyBad: false },
    jdg: newJdg(),
    folds: {}, // the folded rows of buttons that are open (spec 14.18.8)
    map: { view: null, tab: "open", pin: "", book: null, redo: null, link: null, dform: null }, // link: the panel that ties the ports (spec 14.20); pin: the part the next visit opens (spec 14.17.2); redo: making the proposals of 新旧対照表（ポート） again (spec 14.11.4)
    cmp: { tool: "values", a: "old", b: "new", view: null, tab: 0 }, // tool: the tab of the compare page that is drawn (spec 14.48.4)
    diff: { a: "", b: "", view: null, shown: LINES, mode: "line", stamps: true, secrets: true, layout: "stack", cur: -1 },
    tree: newTree(),
    sites: { source: "book", view: null, tab: 1 },
    res: newRes(),
    cc: newCc(), // the check of new configurations (spec 14.35)
    mig: newMig(),
    cus: newCus(),
    fil: newFil(),
    xtra: newXtra(), // the extra configurations (spec 14.11.3)
    logs: newLogs(),
    exp: { mask: "show", view: null },
    nb: { from: "", to: "", said: [] },
    dlt: { side: "old", devices: [], view: null, run: null, sel: "" },
    edit: { list: null, want: null, msg: "", prefs: {}, find: { open: false, replace: false, q: "", r: "", cs: false, whole: false, scope: "sheet", onlySel: false, range: null, said: "", all: 0, focus: false } }, // as newEdit() makes it
    filters: {},
    srch: newSrch(),
    upd: { found: null, busy: "", error: "", path: "" },
    readOnly: "", // why the open case is only read (spec 14.8.3)
    cx: { noSecrets: false, seal: true, pw: "", pw2: "", view: null }, // the case written out (spec 14.9)
    cks: null, // the settings of the checks: { list, set, q, only, msg } (spec 14.11.5)
    caseNote: "", // what the home tells once of a case read back
    zoom: 100,
    added: null, // what adding files told: { source, text } (spec 14.10.1)
    next: null, // the one thing to do next (spec 14.10.4)
    nextFor: null, // the home view the next step was asked for
    hint: "", // the id of the control the next step points at
    nextSeq: 0, // the asking of the next step that is the newest
    xl: null, // the Excel files whose columns are picked: { source, queue, book, picked, err } (spec 14.16.4)
    rn: null, // the new name of the case being typed: { name } (spec 14.16.3)
  };

  // newSrch is the search over the files of a case with nothing to show
  // (spec 14.8.8).
  function newSrch() {
    return { q: "", regex: false, cs: false, misses: false, scopes: null, out: "", view: null, file: null, fq: "", fhits: [], fcur: -1 };
  }

  // newXtra is the screen of the extra configurations with nothing open
  // (spec 14.11.3).
  function newXtra() {
    return { places: null, name: "", text: "", saved: "", isNew: false, kind: "device", target: "", from: null, msg: "", notes: [] };
  }

  // newJdg is the screen of the unhandled lines with nothing to show. changed
  // tells the sides that were judged after their last import.
  function newJdg() {
    return { source: "old", views: {}, sel: {}, changed: {}, only: true, scope: "all", picked: {}, verdict: "manual", reason: "", by: null, carry: {}, q: "", memo: false, many: { verdict: "not_needed", reason: "" } };
  }

  // newMig is what the lists of a comparison and of the mapping keep about
  // the findings of a migration: the finding that is picked and the approval
  // that is being written.
  function newMig() {
    return { sel: "", scope: "", reason: "", by: null, msg: "" };
  }

  // newCus is the screen of the lists of the customer with nothing to show:
  // the comparison (view, the list that is shown) and the column mappings
  // (maps, the one that is being written).
  function newCus() {
    return { tab: "compare", view: null, vtab: 1, maps: null, edit: null, create: null, msg: "" };
  }

  // newTree is the comparison of every device with nothing to show.
  function newTree() {
    return { a: "old", b: "new", dirs: { a: "", b: "" }, stamps: true, secrets: true, view: null, one: null, shown: LINES };
  }

  // newLogs is the page of the logs with nothing to show.
  function newLogs() {
    return { tab: "load", views: {}, vtab: {} };
  }

  // newRes is the result screen with nothing to show.
  function newRes() {
    return { view: null, tab: "devices", ctab: 0, device: "", sev: "", state: "", sel: "", onlyBad: false, scope: "", reason: "", by: null,
      many: {}, manyReason: "", // the findings picked to approve together (spec 14.10.8)
      conf: null, confHost: "", confPick: null, // the configuration shown (spec 14.10.5)
      lastTried: false }; // the result of the newest output was asked for (spec 14.10.6)
  }

  const $ = (id) => document.getElementById(id);
  const api = () => window.go.main.App;
  // What went wrong, as the tool tells it; what it says for the command
  // line is not for the screen (spec 14.30.6).
  const errText = (e) => (typeof e === "string" ? e : (e && e.message) || String(e)).replace(/（コマンドライン[^（）]*）/g, "");
  const cls = (...names) => names.filter(Boolean).join(" ");

  // h makes an element. Children that are strings become text nodes.
  function h(tag, props, ...kids) {
    const el = document.createElement(tag);
    if (props) {
      for (const k in props) {
        const v = props[k];
        if (v === false || v == null) continue;
        if (k === "class") el.className = v;
        else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
        else if (k === "disabled" || k === "checked" || k === "value" || k === "hidden") el[k] = v;
        else el.setAttribute(k, v === true ? "" : v);
      }
    }
    add(el, kids);
    return el;
  }

  function add(el, kids) {
    for (const k of kids) {
      if (k == null || k === false) continue;
      if (Array.isArray(k)) add(el, k);
      else el.appendChild(k instanceof Node ? k : document.createTextNode(String(k)));
    }
  }

  const button = (label, onclick, props) => h("button", Object.assign({ type: "button", onclick }, props), label);

  function select(options, value, onchange) {
    const el = h("select", { onchange: (e) => onchange(e.target.value) }, options.map((o) => h("option", { value: o[0] }, o[1])));
    el.value = value;
    return el;
  }

  // seg is a row of buttons of which one is on.
  function seg(options, value, onpick) {
    return h("span", { class: "seg" }, options.map((o) => button(o[1], () => onpick(o[0]), { class: o[0] === value ? "on" : null })));
  }

  function boxes(kind, list) {
    return list && list.length ? h("div", { class: "box " + kind }, list.join("\n")) : null;
  }

  // The numbers of a result a person has to look at when they are not 0:
  // red for what is wrong, yellow for what a person decides (spec 14.30.5).
  const COUNT_BAD = /未承認のエラー|未判定|M-402|最後まで作れなかった|生成していない|取り込めなかった|読めなかったファイル|比べなかった|作らなかった/;
  const COUNT_WARN = /未承認の警告|保留|弾かれた|食い違い|機器のメッセージ|外れ値|読めなかった値/;
  const zero = (value) => /^0(\D|$)/.test(String(value));
  // countLabel is the label of a number as the screen tells it: the ids of
  // the checks stay in the reports (spec 14.30.6).
  const countLabel = (label) => label.replace(/（[A-Z]-\d+(?:[・〜、][A-Z]-\d+)*）/g, "");
  const countKind = (p) => (zero(p.value) ? "" : COUNT_BAD.test(p.label) ? "bad" : COUNT_WARN.test(p.label) ? "warn" : "");

  // counts lists every number of a result, a line each: it waits in a fold
  // under the sentence of the result (spec 14.30.5).
  function counts(list) {
    return h("div", { class: "counts" }, list.map((p) => {
      const kind = countKind(p);
      return h("div", { class: cls("count", kind, zero(p.value) && "zero"), "data-label": p.label },
        h("div", { class: "l" }, countLabel(p.label)), h("div", { class: "n" }, p.value));
    }));
  }

  // sumLine tells the numbers of a result in one sentence: the first `head`
  // numbers (what was looked at) and, of the rest, those that are not 0;
  // only the numbers to look at are coloured. none is told when all the
  // rest are 0 (spec 14.30.5).
  function sumLine(list, head, none, id) {
    const part = (p) => {
      const kind = countKind(p);
      return h("b", { class: kind ? "warn-n " + kind : null }, `${countLabel(p.label)} ${p.value}`);
    };
    const join = (ps) => ps.flatMap((p, i) => (i ? ["・", part(p)] : [part(p)]));
    const first = list.slice(0, head), rest = list.slice(head).filter((p) => !zero(p.value));
    const out = [];
    if (first.length) out.push(join(first), "。");
    if (rest.length) out.push(join(rest), "。");
    else if (none) out.push(none);
    return h("p", { class: "import-sum", id: id || null }, out);
  }

  // The notes of a report on how to read it or how it compared: on the
  // screen they wait in the fold of the numbers (spec 14.30.5). Any other
  // note tells what is missing from the result or what a person has to do.
  const HOWTO_NOTE = /^(置いた端末ログから|ログがどの機器のものか|コマンドの文面は|置いたログから設定全体|パックが書けない値|外部一覧は、|パラメータブックは、「機器」列|違いは、資料のチェック|項目は「行|機器の欄は|「[^」]+」は、いちばん多い値|コンフィグを字下げのブロック|「順序」は|比べなかった行（A と B|セルは、パラメータブックの|秘密の値は、控えに|秘密の列の値は|秘密の列に入った値は|文面はそのまま出ています|メーカーパックが読めなかった行を|伏せ方|旧との違いは|旧コンフィグのホスト名と IF 名は|書き換えの区分のうち|実施していないチェックが|指摘の根拠にある秘密の値)/;

  // screenText takes out of a text of the tool what is for the command
  // line (spec 14.30.6): the screen has buttons for it.
  function screenText(text) {
    return String(text || "").replace(/（コマンドライン[^（）]*(?:（[^（）]*）[^（）]*)*）/g, "").replace(/(^|。)[^。]*コマンドライン[^。]*。/g, "$1");
  }

  // sumPart is the top of a result (spec 14.30.5): the numbers in one
  // sentence, then one line for each note a person has to see, then every
  // number and the notes on how to read the result, folded.
  function sumPart(id, list, notes, head, none) {
    const all = (notes || []).map(screenText).filter(Boolean);
    const how = all.filter((x) => HOWTO_NOTE.test(x)), real = all.filter((x) => !HOWTO_NOTE.test(x));
    const [line, fold] = sumFold(id, list, head, none, how);
    return [line, real.map((x) => h("div", { class: "box warn one" }, x)), fold];
  }

  // sumFold is the result of a step as every screen tells it (spec 14.30.5):
  // one sentence, then every number and the notes on how to read the result
  // folded under it. notes are texts or elements.
  function sumFold(id, list, head, none, notes) {
    const key = id + "-more";
    return [sumLine(list, head, none, id),
      h("details", { class: "fold-menu", id: key, open: !!st.folds[key], ontoggle: (e) => { st.folds[key] = e.target.open; } },
        h("summary", null, "数の内訳・レポートの注意"),
        counts(list),
        notes && notes.length ? h("div", { class: "dim small" }, notes.map((x) => (typeof x === "string" ? h("p", null, x) : x))) : null)];
  }

  // ---- what lies over the page ----

  let busy = false;
  let busyLabel = ""; // the step that runs
  let busyTimer = 0;
  // pressed is true while the handler of a click or of a key runs: what is
  // asked for then is asked for by a person.
  let pressed = false;
  for (const type of ["click", "keydown"]) {
    document.addEventListener(type, () => {
      pressed = true;
      setTimeout(() => { pressed = false; }, 0);
    }, true);
  }
  let busyUnit = "ファイル"; // what the running step counts
  let afterDraw = []; // what the next drawing does once the page is in place

  function showBusy(label, canStop) {
    $("busy-label").textContent = label;
    $("busy-text").textContent = "";
    $("busy-bar").style.width = "0";
    $("busy-stop").hidden = !canStop;
    $("busy-stop").disabled = false;
    $("busy").dataset.running = "1";
    // A step that is over at once does not flash the dialog. Until the
    // dialog is there, a sheet that is not seen lies over the page: nothing
    // behind it is pressed (spec 14.31.1).
    $("busy-shield").hidden = false;
    busyTimer = setTimeout(() => { $("busy").hidden = false; $("busy-shield").hidden = true; busyFocus(); }, 200);
  }

  function hideBusy() {
    clearTimeout(busyTimer);
    $("busy-shield").hidden = true;
    delete $("busy").dataset.running;
    const had = $("busy").contains(document.activeElement);
    $("busy").hidden = true;
    // The focus goes back to where it was before the window took it.
    const b = busyBack;
    busyBack = null;
    if (had && b && b.isConnected && !modals.length) b.focus({ preventScroll: true });
  }

  // busyFocus puts the focus into the window of a running step, so that the
  // keys do not reach the page behind it (spec 14.30.3). The button that
  // stops the step is reached with Tab: Enter held a little too long does
  // not stop what was just started.
  let busyBack = null;
  function busyFocus() {
    if (modals.length || $("busy").hidden) return;
    if (!$("busy").contains(document.activeElement)) busyBack = document.activeElement;
    const box = $("busy").querySelector(".dialog");
    box.tabIndex = -1;
    box.focus({ preventScroll: true });
  }

  function onProgress(p) {
    if (!busy || !p) return;
    // A step that does not know how many there are tells the file alone.
    $("busy-text").textContent = p.total ? `${p.done} / ${p.total} ${busyUnit}: ${p.file}` : p.file;
    $("busy-bar").style.width = p.total ? `${Math.round((p.done / p.total) * 100)}%` : "0";
  }

  // QUIET is what the work of a step gives back when it did nothing (the
  // window that picks a file was closed, the user said no): the step does
  // not tell that it is over.
  const QUIET = Symbol("quiet");

  // run does one step: the page waits for it, and what goes wrong is shown.
  // unit is what its progress counts (files, if it is not given).
  async function run(label, fn, canStop, unit) {
    if (busy) {
      // A press while another step runs is not dropped without a word
      // (spec 14.30.6). The same button pressed twice, and what the page
      // asks for by itself, are dropped as before.
      if (pressed && label !== busyLabel) {
        const el = toast("処理中です。終わってから、もう一度押してください");
        if (el) el.dataset.asked = label; // what was asked for, for a test to read
      }
      return;
    }
    busy = true;
    busyLabel = label;
    busyUnit = unit || "ファイル";
    st.error = "";
    st.errorAt = "";
    st.stopped = "";
    showBusy(label, canStop);
    const began = Date.now();
    let failed = false;
    try {
      for (;;) {
        try {
          const said = await fn();
          // A step the user waited for tells it is over (spec 14.8.10),
          // unless it did nothing (the user closed its window).
          if (said !== QUIET && Date.now() - began >= TOAST_AFTER) toast(doneText(label));
        } catch (e) {
          const text = errText(e);
          // Excel holds the book: wait for it to let go, then do it again
          // (spec 14.10.7).
          if (text.includes(EXCEL_OPEN) && st.cas && (await waitBook(label, canStop))) continue;
          // Stopped by the user: no error. It is told in grey, in one place
          // (spec 14.30.5).
          if (/^止めました/.test(text)) {
            st.stopped = text;
            break;
          }
          st.error = text;
          failed = true;
        }
        break;
      }
    } finally {
      busy = false;
      hideBusy();
      render();
      if (failed) tellError(st.error);
      if (st.cas) askNext();
    }
  }

  // ---- waiting for Excel to let the book go (spec 14.10.7) ----

  const EXCEL_OPEN = "を Excel で開いているので、書けません";
  let bookWait = null; // { stop } while the page waits

  // waitBook shows that the step waits for Excel, and tells true when the
  // book can be written (the step is then done again), false when the user
  // stopped waiting.
  async function waitBook(label, canStop) {
    clearTimeout(busyTimer);
    $("busy-label").textContent = "Excel でパラメータブックを閉じると、続けます";
    $("busy-text").textContent = `パラメータブックを Excel で開いているので、「${label}」の途中で待っています（まだ何も書いていません）。Excel で保存して閉じると、続きを行います。`;
    $("busy-bar").style.width = "0";
    $("busy-stop").textContent = "キャンセル";
    $("busy-stop").hidden = false;
    $("busy-stop").disabled = false;
    $("busy").hidden = false;
    busyFocus();
    bookWait = { stop: false };
    const w = bookWait;
    try {
      for (;;) {
        await new Promise((r) => setTimeout(r, 1000));
        if (w.stop) return false;
        let ok = false;
        try {
          ok = await api().BookWritable();
        } catch (e) {
          return false;
        }
        if (ok) {
          showBusy(label, canStop);
          $("busy").hidden = false;
          busyFocus();
          return true;
        }
      }
    } finally {
      bookWait = null;
      $("busy-stop").textContent = "止める";
    }
  }

  // ---- adding files to input/ (spec 14.10.1) ----

  const ADD_WHERE = { old: "旧コンフィグ", new: "新コンフィグ", logs: "検証機のログ", customer: "外部一覧" };

  // dropZone is a place files and folders can be dropped on, with the
  // button that chooses them. inCard: the place is inside a card (the box
  // of the Excel columns is then drawn under the title of the screen).
  function dropZone(source, inCard) {
    const said = st.added && st.added.source === source ? st.added.text : "";
    const zone = h("div", { class: "drop", "data-drop": source, style: "--wails-drop-target: drop", id: "drop-" + source },
      h("div", { class: "row" },
        h("span", { class: "dim" }, "ここにファイルかフォルダを落とすと、案件に写します。", tip(`案件フォルダの input/${source} に写します。元のファイルはそのままです。`)),
        button("ファイルを足す", () => pickAdd(source), { id: "add-" + source })),
      said ? h("div", { class: "box info small" }, button("閉じる", () => { st.added = null; render(); }, { class: "link close" }), said) : null);
    // The columns of an Excel file dropped here are picked right under the
    // place it was dropped on (spec 14.31.1).
    return !inCard && st.xl && st.xl.source === source && !xlDrawn++ ? [zone, excelCard()] : zone;
  }
  let xlDrawn = 0; // the box of the Excel columns is on the screen being drawn

  async function pickAdd(source) {
    let paths = null;
    try {
      paths = await api().PickFiles(`${ADD_WHERE[source]}のファイルを選ぶ（案件に写します）`);
    } catch (e) {
      toast(errText(e), "err");
      return;
    }
    if (paths && paths.length) await addFiles(source, paths);
  }

  // addFiles copies the files; a name that is there with another content is
  // written over only when the user says so.
  async function addFiles(source, paths) {
    const label = `${ADD_WHERE[source]}のファイルを写しています`;
    let v = null;
    await run(label, async () => { v = await api().AddFiles(source, paths, false); });
    if (!v) return;
    const c = await clashes(source, v, label, () => api().AddFiles(source, paths, true));
    // Excel files are not copied: their columns are picked (spec 14.16.4).
    if (v.excel && v.excel.length) {
      if (st.xl && st.xl.source === source) {
        // Dropped while the columns of another are picked: they wait in the
        // line, and nothing that was picked is lost (spec 14.30.2).
        for (const p of v.excel) if (!st.xl.queue.includes(p)) st.xl.queue.push(p);
      } else {
        st.xl = { source, queue: v.excel.slice(), book: null, picked: {}, err: "", wrote: 0, seq: 0 };
        xlLoad("", 0);
      }
    }
    await told(source, c.said, v.copied + c.wrote);
  }

  // clashes asks whether the files of the same name with another content are
  // written over, and tells what was done and how many files it wrote.
  async function clashes(source, v, label, again) {
    let said = v.message, wrote = 0;
    if (v.clash.length) {
      const list = v.clash.slice(0, 10).join("\n") + (v.clash.length > 10 ? `\nほか ${v.clash.length - 10}` : "");
      const yes = await ask("同じ名前のファイルを上書きする", `同じ名前で中身の違うファイルが ${v.clash.length} 個あります。\n${list}\n\n元のファイルは、控えを残します。上書きしますか。`, "上書きする", true);
      if (yes) {
        let w = null;
        await run(label, async () => { w = await again(); });
        if (w) {
          said = (said ? said + "\n" : "") + `${w.copied} ファイルを上書きしました（元のファイルは控えを残しました）`;
          wrote = w.copied;
        }
      } else {
        said = (said ? said + "\n" : "") + `同じ名前で中身の違う ${v.clash.length} ファイルは、写していません`;
      }
    }
    return { said, wrote };
  }

  // told shows what adding files did, and counts the steps again. Files that
  // were written are imported right away, on the screen of the import (spec
  // 14.19.3); while Excel files wait for their columns, the import waits for
  // them.
  async function told(source, said, wrote) {
    if (st.xl && st.xl.source === source) {
      st.xl.wrote += wrote || 0;
      wrote = 0;
    }
    // On the screen of the check of new configurations the files stay where
    // they are looked at: they are not imported (spec 14.35.1).
    if (wrote > 0 && (source === "old" || source === "new") && st.page !== "ccheck") {
      if (said) toast(said.split("\n")[0]);
      st.added = null;
      st.imp.source = source;
      goTo("import");
      return;
    }
    st.added = { source, text: said };
    try {
      st.home = await api().Home();
      // The lists that offer the files to choose from are read anew.
      if (st.fil.view) st.fil.view = await api().Fill();
      if (source === "customer" && st.cus.maps) st.cus.maps = await api().Mappings();
      if (st.page === "ccheck") ccStart(await api().ConfigCheckStart());
      st.dlt.view = null;
    } catch (e) {
      // the screens are drawn again the next time
    }
    if (said) toast(said.split("\n")[0]);
    render();
    loadNext();
  }

  // ---- configurations kept in Excel, one device a column (spec 14.16.4) ----

  async function xlLoad(sheet, header) {
    const x = st.xl;
    if (!x || !x.queue.length) return;
    // An answer that comes after a newer asking, or after the box was
    // closed, is dropped.
    const seq = x.seq = (x.seq || 0) + 1;
    let book = null, err = "";
    try {
      book = await api().ExcelBook(x.queue[0], sheet || "", header || 0);
    } catch (e) {
      err = errText(e);
    }
    if (st.xl !== x || x.seq !== seq) return;
    if (book && !book.columns) book.columns = []; // a sheet with nothing on it
    x.book = book;
    x.err = err;
    x.picked = {};
    render();
  }

  // xlNext goes on to the next Excel file, or closes the box.
  function xlNext() {
    const x = st.xl;
    if (!x) return;
    x.queue.shift();
    if (!x.queue.length) {
      st.xl = null;
      // Files put before the Excel ones are imported now; on the screen of
      // the check of new configurations they stay there (spec 14.35.6).
      if (x.wrote > 0 && st.page !== "ccheck") {
        st.imp.source = x.source;
        goTo("import");
        return;
      }
      render();
      return;
    }
    xlLoad("", 0);
  }

  async function xlPut() {
    const x = st.xl, b = x && x.book;
    if (!b) return;
    const cols = b.columns.filter((c) => x.picked[c.col]).map((c) => c.col);
    if (!cols.length) return;
    const label = "Excel の列からコンフィグを作っています";
    let v = null;
    await run(label, async () => { v = await api().AddExcel(x.source, b.path, b.sheet, b.header, cols, false); });
    if (!v) return;
    const c = await clashes(x.source, v, label, () => api().AddExcel(x.source, b.path, b.sheet, b.header, cols, true));
    const source = x.source;
    const wrote = x.wrote + v.copied + c.wrote;
    x.wrote = 0;
    xlNext();
    await told(source, c.said, wrote);
  }

  function excelCard() {
    const x = st.xl, b = x.book;
    const n = b ? b.columns.filter((c) => x.picked[c.col]).length : 0;
    const pickAll = (on) => { b.columns.forEach((c) => { if (on && c.lines > 0) x.picked[c.col] = true; else delete x.picked[c.col]; }); render(); };
    const fileName = b ? b.file : x.queue[0].split(/[\\/]/).pop();
    return h("div", { class: "card excel-pick", id: "excel-pick" },
      h("h2", null, `Excel の列からコンフィグを読み込む（${ADD_WHERE[x.source]}）`),
      lead("1 列を 1 台のコンフィグとして、選んだ列ごとにコンフィグのファイルを作って読み込みます。見出しの下のセルを、上から 1 セル 1 行でそのまま写します（字下げもそのまま）。メモの行も写すので、取り込んだ後に「読めなかった行」で「メモらしい行だけ」に絞り、まとめて「要らない」を付けてください。ホスト名はコンフィグの hostname の行から取り、なければファイル名になります。", "dim"),
      h("div", { class: "row" }, h("b", null, fileName),
        x.queue.length > 1 ? h("span", { class: "dim" }, `（このあと Excel があと ${x.queue.length - 1} 個）`) : null),
      boxes("error", x.err ? [x.err] : []),
      b ? [
        h("div", { class: "form-grid" },
          h("label", null, "シート", Object.assign(select(b.sheets.map((s) => [s, s]), b.sheet, (s) => xlLoad(s, 0)), { id: "excel-sheet" })),
          h("label", null, "見出しの行", h("input", { type: "number", min: "1", id: "excel-header", value: b.header > 0 ? b.header : "", disabled: b.header < 0, onchange: (e) => xlLoad(b.sheet, Number(e.target.value) || 0) }))),
        // A sheet without a row of headings: the configuration starts at
        // row 1 (header -1; spec 14.16.4). Taken off, the row is guessed again.
        h("div", { class: "row" }, h("label", { class: "check" }, h("input", { type: "checkbox", id: "excel-nohead", checked: b.header < 0, onchange: (e) => xlLoad(b.sheet, e.target.checked ? -1 : 0) }), " 見出しの行なし（1 行目からコンフィグ）")),
        b.rows ? lead(b.header < 0
          ? `シート「${b.sheet}」は ${b.rows} 行です。値のある列が並びます。1 行目からコンフィグとして写します。`
          : `シート「${b.sheet}」は ${b.rows} 行です。見出しの行の、値のある列が並びます。見出しの行が違うときは、数を変えてください。`, "dim small") : null,
        b.columns.length ? h("div", { class: "table-wrap" }, h("table", null,
          h("thead", null, h("tr", null, h("th", null, ""), h("th", null, "列"), h("th", null, "見出し"), h("th", null, "行数"), h("th", null, "初めの行"), h("th", null, "作るファイル"))),
          h("tbody", null, b.columns.map((c) => h("tr", null,
            h("td", null, h("input", { type: "checkbox", "data-col": c.col, checked: !!x.picked[c.col], disabled: c.lines === 0,
              onchange: (e) => { if (e.target.checked) x.picked[c.col] = true; else delete x.picked[c.col]; render(); } })),
            h("td", null, c.letter),
            h("td", null, c.header || h("span", { class: "dim" }, "（空）")),
            h("td", null, String(c.lines)),
            h("td", { class: "sample-lines" }, c.sample.join("\n")),
            h("td", { class: "path" }, c.name)))))) // An empty sheet is told as one: there is no header row to change (spec 14.31.1).
          : h("div", { class: "box info", id: "excel-empty" }, b.rows ? (b.header < 0 ? "値のある列がありません。" : "見出しの行の下に、値のある列がありません。見出しの行を変えてください。") : "このシートは空です。ほかのシートを選んでください。"),
      ] : null,
      h("div", { class: "row" },
        b ? button("すべて選ぶ", () => pickAll(true)) : null,
        b ? button("すべて外す", () => pickAll(false)) : null,
        b ? button(`選んだ ${n} 列のコンフィグを読み込む`, xlPut, { class: "primary", id: "excel-put", disabled: n === 0 }) : null,
        button(x.queue.length > 1 ? "このファイルを飛ばす" : "キャンセル", xlNext, { id: "excel-skip" })));
  }

  // onFileDrop takes files dropped on a place that takes them.
  function onFileDrop(x, y, paths) {
    const el = document.elementFromPoint(x, y);
    const zone = el && el.closest("[data-drop]");
    if (!zone || !paths || !paths.length || busy || !st.cas) return;
    addFiles(zone.dataset.drop, paths);
  }

  // ---- the windows laid over the page and their keys (spec 14.30.3) ----
  //
  // A window that asks takes the focus when it opens (its main button; the
  // button that gives up when what is asked cannot be undone). Enter presses
  // the button that has the focus, Esc gives up, Tab stays in the window,
  // and no key reaches the page behind. The focus goes back to where it was
  // when the window closes.
  const modals = []; // the windows that are open, the newest last: { ov, cancel, back }

  function modalItems(ov) {
    return [...ov.querySelectorAll("button, input, select, textarea, [tabindex]")].filter((x) => !x.disabled && x.tabIndex >= 0 && x.getClientRects().length);
  }

  function modalOpen(ov, first, cancel) {
    modals.push({ ov, cancel, back: document.activeElement });
    const to = first || modalItems(ov)[0] || ov;
    if (to === ov) ov.tabIndex = -1;
    to.focus({ preventScroll: true });
  }

  function modalClose(ov) {
    const i = modals.findIndex((m) => m.ov === ov);
    if (i < 0) return;
    const [m] = modals.splice(i, 1);
    // A window opened over this one hands the focus back in its place.
    if (i < modals.length) { modals[i].back = m.back; return; }
    const b = m.back;
    const to = b && b.isConnected ? b : b && b.id ? $(b.id) : null;
    if (to && to !== document.body && typeof to.focus === "function") to.focus({ preventScroll: true });
    else if (modals.length) {
      const items = modalItems(modals[modals.length - 1].ov);
      if (items.length) items[0].focus({ preventScroll: true });
    }
  }

  // modalNow is the window the keys belong to: the newest one that asks, or
  // the window of a running step.
  function modalNow() {
    if (modals.length) return modals[modals.length - 1];
    // A step that runs takes the keys from its start, before its window
    // is seen (spec 14.31.1).
    return $("busy") && (!$("busy").hidden || $("busy").dataset.running) ? { ov: $("busy"), cancel: null } : null;
  }

  function modalKey(e) {
    const m = modalNow();
    if (!m) return;
    const inside = e.target instanceof Node && m.ov.contains(e.target);
    if (e.key === "Tab") {
      e.preventDefault();
      e.stopImmediatePropagation();
      const items = modalItems(m.ov);
      if (!items.length) return;
      const i = items.indexOf(document.activeElement);
      const to = i < 0 ? (e.shiftKey ? items.length - 1 : 0) : (i + (e.shiftKey ? -1 : 1) + items.length) % items.length;
      items[to].focus();
      return;
    }
    if (e.key === "Escape" && !e.isComposing && e.keyCode !== 229) {
      e.preventDefault();
      e.stopImmediatePropagation();
      if (m.cancel) m.cancel();
      return;
    }
    if (inside) return; // the window's own keys
    e.preventDefault();
    e.stopImmediatePropagation();
    const items = modalItems(m.ov);
    if (items.length) items[0].focus({ preventScroll: true });
  }
  // On the window, before the listeners of the document: they do not hear
  // the keys a window over the page took.
  window.addEventListener("keydown", modalKey, true);

  // ask asks yes or no. danger: what is asked cannot be undone, so the
  // focus starts on the button that gives up. A second asking waits for the
  // first to be answered (one window at a time).
  let askLine = Promise.resolve();
  function ask(title, text, yes, danger) {
    const mine = askLine.then(() => askNow(title, text, yes, danger));
    askLine = mine.catch(() => {});
    return mine;
  }

  function askNow(title, text, yes, danger) {
    return new Promise((resolve) => {
      const ov = $("ask");
      $("ask-title").textContent = title;
      $("ask-text").textContent = text;
      $("ask-yes").textContent = yes;
      ov.hidden = false;
      const done = (answer) => {
        ov.hidden = true;
        $("ask-yes").onclick = null;
        $("ask-no").onclick = null;
        modalClose(ov);
        resolve(answer);
      };
      $("ask-yes").onclick = () => done(true);
      $("ask-no").onclick = () => done(false);
      modalOpen(ov, danger ? $("ask-no") : $("ask-yes"), () => done(false));
    });
  }

  // fail tells what went wrong: in the red box at the top of the screen,
  // or in a toast when the screen is scrolled away from the box, so that it
  // is seen once wherever the screen is (spec 14.30.2, 14.30.6). near, if
  // given, is the id of the field the mistake is in: the text is put beside
  // it as well, and the field takes the focus.
  function fail(text, near) {
    st.error = text;
    st.errorAt = near || "";
    render();
    tellError(text);
    const el = near && $(near);
    if (el) el.focus();
    // The mistake told under its field is in sight, not below the edge of
    // the screen (spec 14.31.1).
    const told = el && $("field-err");
    if (told) told.scrollIntoView({ block: "nearest" });
  }

  function show(rel) {
    api().Show(rel).catch((e) => fail(errText(e)));
  }

  // ---- toasts, tips and the zoom (spec 14.8.6, 14.8.10) ----

  const TOAST_AFTER = 2500; // a step that took this long (ms) tells it is over

  // toastBox is where the toasts are shown; #said beside it keeps what was
  // told for a screen reader.
  function toastBox() {
    let box = $("toasts");
    if (!box) {
      box = h("div", { id: "toasts" });
      document.body.appendChild(box);
      if (window.ResizeObserver) new ResizeObserver(toastRoom).observe(box);
      document.body.appendChild(h("div", { id: "said", class: "sr-only", "aria-live": "polite" }));
    }
    return box;
  }

  // toastRoom keeps the toasts off the page (spec 14.31.1): while one is
  // shown, the page ends above it (its lower edge moves up by the height of
  // the toasts), so that a toast lies over no table and no button. The page
  // itself does not move; what was at its lower edge is scrolled to.
  function toastRoom() {
    const box = $("toasts"), main = $("main");
    if (!main) return;
    const room = box && box.children.length ? box.offsetHeight + 8 + "px" : "";
    if (main.style.marginBottom === room) return;
    main.style.marginBottom = room;
    if (typeof gFit === "function" && G) gFit();
  }

  // keepSaid keeps a text that was told in #said, the last six of them.
  function keepSaid(text) {
    toastBox();
    const log = $("said");
    log.appendChild(h("div", null, text));
    while (log.children.length > 6) log.firstChild.remove();
  }

  // toast shows a short message at the bottom, in the middle, under the
  // page (toastRoom): an error for 9 s, any other for 4 s and longer for a long
  // text. Two at a time, and a text that is shown already is not shown
  // twice (spec 14.30.5). detail, if given, is the lines that 詳しく opens
  // (spec 14.30.6): a toast that was opened stays until it is pressed.
  function toast(text, kind, detail) {
    text = String(text == null ? "" : text).trim();
    if (!text) return;
    const box = toastBox();
    detail = (detail || []).filter(Boolean);
    keepSaid(detail.length ? text + "\n" + detail.join("\n") : text);
    for (const old of [...box.children]) if (old.dataset.text === text) old.remove();
    const el = h("div", { class: cls("toast", kind === "err" && "err"), title: "押すと消えます", "data-text": text }, text);
    const timer = setTimeout(() => el.remove(), kind === "err" ? 9000 : Math.min(9000, 4000 + text.length * 40));
    if (detail.length) {
      const more = h("div", { class: "toast-more", hidden: true }, detail.join("\n"));
      el.append(" ", button("詳しく", (e) => {
        e.stopPropagation();
        clearTimeout(timer);
        more.hidden = !more.hidden;
      }, { class: "link toast-open" }), more);
    }
    el.addEventListener("click", () => el.remove());
    box.appendChild(el);
    while (box.children.length > 2) box.firstChild.remove();
    return el;
  }

  // errorSeen tells whether the red box at the top of the screen is in
  // sight: what went wrong is then told there alone (spec 14.30.6).
  function errorSeen() {
    const b = document.querySelector("#main > .box.error");
    if (!b) return false;
    const r = b.getBoundingClientRect(), m = $("main").getBoundingClientRect();
    return r.bottom > m.top + 4 && r.top < m.bottom;
  }

  // tellError tells what went wrong once: the red box when it is in sight,
  // a toast when the screen is scrolled away from it. Called after the
  // screen is drawn.
  function tellError(text) {
    if (!text) return;
    if (errorSeen()) keepSaid(text);
    else toast(text, "err");
  }

  // tell says what a step did once, as a toast, and forgets it: it does not
  // stay in a box over the result (spec 14.30.5). o[key] is the text,
  // o.detail the lines that 詳しく opens.
  function tell(o, key) {
    key = key || "msg";
    const text = o && o[key];
    if (text) {
      const detail = key === "msg" ? o.detail : null;
      o[key] = "";
      if (detail) o.detail = null;
      toast(screenText(text), "", detail);
    }
    return null;
  }

  // doneText turns the label of a step ("生成しています") into what it did.
  function doneText(label) {
    if (/ています$/.test(label)) return label.replace(/ています$/, "ました");
    return "終わりました（" + label + "）";
  }

  // tip is the ⓘ that shows a longer explanation when the mouse is on it.
  const tip = (text) => h("span", { class: "tip", tabindex: "0", "data-tip": text }, "ⓘ");
  // lead is a paragraph of an explanation: its first sentence on the screen,
  // the rest in ⓘ (spec 14.27.3; PalaTerm's hintI).
  function lead(text, klass) {
    const i = text.indexOf("。");
    if (i < 0 || i === text.length - 1) return h("p", { class: klass }, text);
    return h("p", { class: klass }, text.slice(0, i + 1), " ", tip(text.slice(i + 1).trim()));
  }

  // menu is a button that opens a short list of buttons; a click on one of
  // them closes it (spec 14.12.5).
  function menu(label, id, items) {
    const d = h("details", { class: "menu", id }, h("summary", null, label + " ▾"), h("div", { class: "menu-items" }, items));
    d.addEventListener("click", (e) => { if (e.target.closest("button")) d.open = false; });
    return d;
  }

  const ZOOMS = [70, 80, 90, 100, 110, 120, 130, 140, 150];

  function applyZoom(z) {
    st.zoom = z;
    document.body.style.zoom = z === 100 ? "" : String(z / 100);
  }

  // The page is zoomed as a whole (the zoom of the body). What the browser
  // measures (the box of an element, the place of the mouse, the size of the
  // window) is in the pixels of the window; what a style takes (left, top,
  // width) and what an element tells of itself (offsetWidth, scrollTop) are
  // in the pixels of the page. zf is the factor between them; zBox is the
  // box of an element and zLen a length of the window, in the pixels of the
  // page (spec 14.30.3).
  const zf = () => (st.zoom || 100) / 100;
  const zLen = (v) => v / zf();
  function zBox(el) {
    const r = el.getBoundingClientRect(), z = zf();
    return { left: r.left / z, top: r.top / z, right: r.right / z, bottom: r.bottom / z, width: r.width / z, height: r.height / z };
  }

  // zoomBy changes the zoom of the page by steps (0 = back to 100 %) and
  // keeps it in the settings.
  function zoomBy(step) {
    let i = ZOOMS.indexOf(st.zoom);
    if (i < 0) i = 3;
    const z = step === 0 ? 100 : ZOOMS[Math.max(0, Math.min(ZOOMS.length - 1, i + step))];
    applyZoom(z);
    toast(`画面の拡大率 ${z}%`);
    api().SetZoom(z).catch(() => {});
    if (typeof gFit === "function" && G) gFit();
  }

  function zoomKey(e) {
    if (!(e.ctrlKey || e.metaKey) || e.altKey) return;
    const plus = e.key === "+" || e.key === "=" || e.key === ";" || e.code === "NumpadAdd";
    const minus = e.key === "-" || e.code === "NumpadSubtract";
    // While the table of the book has the focus, Ctrl+- deletes rows and
    // Ctrl+Shift++ puts rows in (spec 14.30.3): the zoom is then Ctrl+wheel
    // and Ctrl+0.
    if ((plus || minus) && st.page === "edit" && G && e.target instanceof Element && e.target.closest("#g-wrap") && !e.target.closest(".g-editor")) return;
    if (plus) zoomBy(1);
    else if (minus) zoomBy(-1);
    else if (e.key === "0" || e.code === "Numpad0") zoomBy(0);
    else return;
    e.preventDefault();
    e.stopPropagation();
  }

  function zoomWheel(e) {
    if (!e.ctrlKey) return;
    e.preventDefault();
    zoomBy(e.deltaY < 0 ? 1 : -1);
  }

  // ---- the frame ----

  function setState(s) {
    st.version = s.version;
    // An error told for the case that was open before is not about this one.
    if ((st.cas && st.cas.dir) !== (s.case && s.case.dir)) document.querySelectorAll("#toasts .toast.err").forEach((x) => x.remove());
    st.cas = s.case;
    st.recent = s.recent;
    st.readOnly = s.readOnly || "";
    if (s.zoom) applyZoom(s.zoom);
    // The name of the case in the title of the window (spec 14.12.5).
    try {
      api().SetTitle(s.case ? s.case.name : "").catch(() => {});
    } catch (e) {
      // no window to tell
    }
  }

  // forgetViews drops what was drawn for the case that was open before.
  function forgetViews() {
    st.next = null; // the next step, the files told and the pointer are of that case
    st.steps = null;
    st.outs = null;
    st.dlt = { side: "old", devices: [], view: null, run: null, sel: "" };
    st.nextFor = null;
    st.added = null;
    st.hint = "";
    st.imp = { source: "old", views: {}, tab: {}, lines: {}, pick: {}, onlyBad: false };
    st.jdg = newJdg();
    st.map = { view: null, tab: "open", pin: "", book: null, redo: null, link: null, dform: null, back: "" };
    st.xtra = newXtra();
    st.cks = null;
    st.cmp = { tool: "values", a: "old", b: "new", view: null, tab: 0 };
    st.tree = newTree();
    st.sites = { source: "book", view: null, tab: 1 };
    st.res = newRes();
    st.cc = newCc();
    st.cus = newCus();
    st.fil = newFil();
    st.logs = newLogs();
    st.exp = { mask: "show", view: null };
    st.nb = { from: "", to: "", said: [] };
    st.edit = newEdit();
    G = null;
    st.filters = {};
    st.srch = newSrch();
    st.caseNote = "";
    st.mig = newMig();
    st.cx = { noSecrets: false, seal: true, pw: "", pw2: "", view: null };
    // What was being picked or typed for that case, the folds that were
    // open and the rows a Shift+click starts from are not of the next case
    // (spec 14.30.2).
    st.xl = null;
    st.rn = null;
    st.folds = {};
    st.errorAt = "";
    for (const k of Object.keys(rangeFrom)) delete rangeFrom[k];
    for (const k of Object.keys(rangeData)) delete rangeData[k];
  }

  // ---- what is not saved, before the case goes (spec 14.30.2) ----

  // unsaved lists what the screens hold that is in no file yet. The draft
  // of the table editor is not among them: it is kept in the case.
  function unsaved() {
    const out = [];
    if (!st.cas) return out;
    const x = st.xtra;
    if (x.name && x.text !== x.saved) out.push(`追加コンフィグ ${x.name} の書きかけ`);
    const lk = st.map.link;
    if (lk && lk.ifs && linkPendN(lk)) out.push(`新旧対照表（ポート）で選んで、保存していない ${linkPendN(lk)} 行`);
    const md = st.map.dform;
    if (md && md.sheet && Object.keys(md.pend).length) out.push(`新旧対照表（機器）に書いて、保存していない ${Object.keys(md.pend).length} 台`);
    const n = checksChanged();
    if (n) out.push(`チェックの設定の、保存していない変更 ${n} 個`);
    const fl = st.fil;
    if (fl && (fl.sel || fl.text.trim()) && fl.text !== fl.saved) out.push(`ひな形 ${fl.sel || "（新しいひな形）"} の書きかけ`);
    return out;
  }

  function checksChanged() {
    const k = st.cks;
    return k ? k.list.checks.filter((c) => (k.set[c.id] || "") !== (c.now || "")).length : 0;
  }

  // leaveCase asks once, with everything that is not saved, before the open
  // case is closed or another one takes its place. It tells whether to go on.
  async function leaveCase(yes) {
    const list = unsaved();
    if (!list.length) return true;
    return ask("保存していないもの", `保存していないものがあります。\n${list.map((x) => "・" + x).join("\n")}\n\nこのまま進むと消えます。進みますか。`, yes || "保存せずに進む", true);
  }

  async function opened(home) {
    forgetViews();
    st.place = null; // the list of the place is read again
    st.home = home;
    setState((await api().Start()).state);
    st.page = "home";
  }

  // go shows a page. The table of the book keeps what is being typed, and
  // its draft, before it goes out of sight.
  function go(page) {
    if (st.page === "edit" && G) {
      gLeave().then(() => goTo(page));
      return;
    }
    goTo(page);
  }

  function goTo(page) {
    // An approval is for the one finding again on another screen (spec 14.30.2).
    if (st.page !== page) {
      st.res.scope = "";
      st.mig.scope = "";
    }
    // The pointer of the next step stays only on the screen it points into.
    if (st.hint && !(st.next && page === st.next.page)) st.hint = "";
    // What the home told once goes when the home is left (spec 14.12.2).
    if (st.page === "home" && page !== "home") st.nb.said = [];
    if (st.page === "deliver" && page !== "deliver") {
      st.exp.sampleMsg = "";
      st.exp.done = null;
      st.exp.plan = null;
    }
    if (page === "edit") {
      st.edit.back = ""; // opened from the menu: the save stays here
      st.edit.finding = null;
      openEdit(null);
      return;
    }
    if (st.page === "edit") st.edit.back = "";
    // The way back from 新旧対照表 to the check is for one visit.
    if (page !== "mapping" && page !== "edit") st.map.back = "";
    if (page === "home") {
      st.nb.devices = null;
      run("案件を読んでいます", async () => {
        st.home = await api().Home();
        st.page = "home";
      });
      return;
    }
    if (st.page !== page) {
      // The lists of the mapping, the comparison, the lists and the logs
      // share st.mig: what one told is not about the next (spec 14.10).
      st.mig.msg = "";
      st.mig.sel = "";
      st.mig.reason = "";
      st.mig.many = {};
    }
    // The table of the ports is read again when the screen is come back to
    // (the book may have been changed elsewhere), unless it holds picks.
    if (page === "mapping" && st.page !== "mapping" && st.map.link && !linkPendN(st.map.link)) st.map.link = null;
    if (page === "mapping" && st.page !== "mapping") {
      // The part with something left is opened, unless the way here chose
      // one (spec 14.17.2).
      if (st.map.pin) st.map.tab = st.map.pin;
      else st.map.tab = mapTabNow();
      st.map.pin = "";
    }
    const was = st.page;
    st.page = page;
    st.error = "";
    if (page === "mapping" && !st.map.view) {
      loadMapping();
      return;
    }
    if (page === "customer" && st.cus.tab === "maps" && !st.cus.maps) {
      loadMaps();
      return;
    }
    if (page === "fill" && !st.fil.view) {
      loadFill();
      return;
    }
    if (page === "extra" && !st.xtra.places) {
      loadExtra();
      return;
    }
    if (page === "judge" && !st.jdg.views[st.jdg.source]) {
      loadJudge();
      return;
    }
    if (page === "search" && !st.srch.view) {
      loadSearch();
      return;
    }
    if (page === "outputs") {
      loadOutputs();
      return;
    }
    // The files of input/new and the bases are counted each time the screen
    // is come to (spec 14.35.1).
    if (page === "ccheck") {
      loadCc();
      return;
    }
    // The devices of the delta are read each time the screen is come to:
    // the files may have changed since (spec 14.30.2).
    if (page === "delta" && (was !== "delta" || !st.dlt.view)) {
      loadDelta();
      return;
    }
    // The screens of the generation and the delivery tell of the book and
    // the last generation: the home is read anew (spec 14.25.3).
    if ((page === "result" || page === "deliver") && st.cas) {
      run("案件を読んでいます", async () => { st.home = await api().Home(); });
      return;
    }
    render();
    if (page === "import") importIfStale();
  }

  function drawNav() {
    const nav = $("nav");
    nav.textContent = "";
    const ns = navSteps();
    // The state of the steps of each screen is drawn from data-badge, so
    // that the name of the button stays its text (spec 14.16.5).
    const item = (page, label, needsCase) => {
      const b = navBadge(page, ns);
      return button(label, () => go(page), { class: cls(st.page === page && "on", b && b.cls), disabled: needsCase && !st.cas,
        "data-badge": b ? b.word : null, "data-page": page });
    };
    // The menu in the order of the steps of the case, the rest folded
    // (spec 14.14.2); a heading is not a button.
    const group = (title, ...items) => h("div", { class: "nav-group" }, h("div", { class: "nav-group-title" }, title), items);
    const migration = !st.cas || st.cas.kind !== "新規";
    const I = {
      home: ["ホーム", true], import: ["取り込み", true], mapping: ["新旧対照表", true], judge: ["読めなかった行", true],
      edit: ["表の編集", true], result: ["結果", true], logs: ["検証機のログ", true],
      extra: ["追加コンフィグ", true], fill: ["ひな形から作る", true], delta: ["差分の投入", true], customer: ["外部一覧", true],
      compare: ["比較", false], search: ["検索", true], outputs: ["出力", true], ccheck: ["コンフィグチェック", true],
    };
    // The big steps of the case, numbered, in their order (spec 14.25.2). A
    // migration opens the table from the home, the mapping and the findings:
    // the menu has it no more (spec 14.19.7). A new build writes its book there.
    // 任意 is told by the row of the steps on the home; the menu keeps one line.
    const steps = [item("home", "ホーム", true)].concat(flow().map((f) => item(f.page, `${f.no}. ${f.label}`, true)));
    const rest = (migration ? [] : ["import", "mapping", "judge"]).concat(["extra", "fill", "delta", "customer", "ccheck", "compare", "search", "outputs"]);
    const items = (ids) => ids.map((id) => item(id, I[id][0], I[id][1]));
    const fold = h("details", { class: "nav-group nav-others", id: "nav-others", open: rest.includes(st.page) || navOthersOpen() },
      h("summary", { class: "nav-group-title" }, "そのほか"), items(rest));
    fold.addEventListener("toggle", () => { if (!rest.includes(st.page)) navOthersOpen(fold.open); });
    add(nav, [
      h("div", { class: "brand" }, "ConfigChief",
        // The version under the name, as PalaTerm has it (spec 14.19.2).
        button("v" + st.version, () => go("about"), { class: "side-ver", id: "side-ver", title: "バージョン情報を開く" })),
      group("案件",
        item("cases", "案件一覧", false),
        h("div", { class: "nav-label" }, "開いている案件"),
        h("div", { class: "nav-case", id: "nav-case" }, st.cas ? st.cas.name : "（開いていません）"),
        // The label waits for the step: no heading over nothing (spec 14.48).
        st.cas && navNow(ns) ? [h("div", { class: "nav-label" }, "今の工程"), navNow(ns)] : null),
      group("工程", steps),
      fold,
      group("管理",
        item("about", "バージョン情報", false)),
    ]);
  }

  // navSteps gathers the steps of the open case by the screen they are done
  // on, and which one is next (spec 14.16.5).
  function navSteps() {
    const p = st.steps;
    if (!st.cas || !p || !p.steps || !p.steps.length) return null;
    const next = p.next || {};
    const i = p.steps.findIndex((x) => next.page && x.page === next.page && x.act === next.act && (x.state === "todo" || x.state === "optional"));
    const by = {};
    p.steps.forEach((x) => { (by[x.page] = by[x.page] || []).push(x); });
    return { p, i, by };
  }

  // navBadge is the state of the steps of one screen of the menu: next, what
  // is left, or done.
  function navBadge(page, ns) {
    const list = ns && ns.by[page];
    if (!list) return null;
    const nx = ns.i >= 0 ? ns.p.steps[ns.i] : null;
    // Three badges (spec 14.30.5): 次 in blue, what is left in yellow, 済み
    // in green.
    if (nx && nx.page === page) return { word: "次", cls: "nb-next" };
    const todo = list.find((x) => x.state === "todo");
    if (todo) return { word: !todo.note ? "残り" : /^\d/.test(todo.note) ? "残り " + todo.note : todo.note, cls: "nb-todo" };
    if (list.some((x) => x.state === "counting")) return { word: "…", cls: "nb-wait" };
    const must = list.filter((x) => x.state !== "optional");
    if (must.length && must.every((x) => x.state === "done")) return { word: "済み", cls: "nb-done" };
    return null;
  }

  // navNow tells under the name of the case which step the case is at.
  function navNow(ns) {
    if (!ns) return null;
    const n = ns.p.steps.length;
    if (ns.i >= 0) {
      const x = ns.p.steps[ns.i];
      const f = flowOf(x.page);
      return button(`${stepNo(x.id)}. ${x.label}${x.note ? `（${x.note}）` : ""}`, () => goStep(x.page, x.act),
        { class: "nav-now", id: "nav-now", title: `工程 ${f ? f.no : "?"} / ${flow().length}（押すと、その場所を開きます）` });
    }
    const t = ns.p.next && ns.p.next.text;
    return t ? h("div", { class: "nav-now", id: "nav-now", title: t }, t) : null;
  }

  // navOthersOpen tells (or keeps, given a value) whether そのほか of the
  // menu is open: a choice of this PC (spec 14.14.2).
  function navOthersOpen(v) {
    try {
      if (v === undefined) return localStorage.getItem("cc.nav.others") === "1";
      localStorage.setItem("cc.nav.others", v ? "1" : "0");
    } catch (e) {
      // the choice is not kept
    }
    return !!v;
  }

  function render() {
    // The balloon of a finding lies over the page (spec 14.52): it goes with
    // the table, and is put again when the table is drawn.
    const fxb = $("fx-balloon");
    if (fxb) fxb.remove();
    drawNav();
    const main = $("main");
    const top = main.scrollTop;
    const same = main.dataset.page === st.page;
    // What is being typed keeps the focus and its selection when the screen
    // is drawn again under it, and a button that was pressed keeps the focus
    // (spec 14.30.2). The table editor looks after its own focus.
    const act = document.activeElement;
    const keep = same && st.page !== "edit" && act && act.id && main.contains(act) && /^(INPUT|TEXTAREA|SELECT|BUTTON)$/.test(act.tagName)
      ? { id: act.id, at: selOf(act) } : null;
    if (!st.error) st.errorAt = "";
    main.textContent = "";
    main.dataset.page = st.page;
    if (st.readOnly && st.cas) {
      main.appendChild(h("div", { class: "box warn", id: "read-only" }, st.readOnly));
    }
    if (st.error) {
      main.appendChild(h("div", { class: "box error" }, button("閉じる", () => { st.error = ""; render(); }, { class: "link close" }), st.error));
    } else if (st.stopped) {
      main.appendChild(h("div", { class: "box stop", id: "stopped" }, button("閉じる", () => { st.stopped = ""; render(); }, { class: "link close" }), st.stopped));
    }
    // The next step on every screen of the steps (spec 14.16.1).
    if (st.cas && !NO_NEXT_LINE.has(st.page)) {
      main.appendChild(nextLine());
      if (!same) askNext();
    }
    xlDrawn = 0;
    const pages = { cases: casesPage, home: homePage, import: importPage, judge: judgePage, extra: extraPage, mapping: mappingPage, edit: editPage, customer: customerPage, fill: fillPage, result: resultPage, logs: logsPage, verify: logsPage, deliver: deliverPage, search: searchPage, compare: comparePage, about: aboutPage, outputs: outputsPage, delta: deltaPage, ccheck: ccheckPage };
    afterDraw = [];
    if (st.cas && st.page !== "home") add(main, [pageStep(st.page)]);
    add(main, [pages[st.page]()]);
    // The box of the Excel columns on a screen without the place its file
    // was dropped on: under the title, not over it (spec 14.31.1).
    if (st.cas && st.xl && !xlDrawn) {
      const h1 = main.querySelector(":scope > h1");
      if (h1) h1.insertAdjacentElement("afterend", excelCard());
      else main.appendChild(excelCard());
    }
    main.scrollTop = same ? top : 0;
    const to = st.jump && $(st.jump);
    st.jump = "";
    if (to) to.scrollIntoView();
    for (const fn of afterDraw) fn();
    afterDraw = [];
    // A mistake in what was typed is told beside its field too.
    const bad = st.error && st.errorAt && $(st.errorAt);
    if (bad) bad.insertAdjacentElement("afterend", h("span", { class: "field-err", id: "field-err" }, st.error));
    if (keep) {
      const el = $(keep.id);
      if (el && !el.disabled && document.activeElement !== el && !modalNow()) {
        el.focus({ preventScroll: true });
        if (keep.at) { try { el.setSelectionRange(keep.at[0], keep.at[1], keep.at[2]); } catch (e) { /* not a text box */ } }
      }
    }
    // The control the next step points at (spec 14.10.4).
    const hint = st.hint && $(st.hint);
    if (hint) {
      hint.classList.add("hint");
      hint.scrollIntoView({ block: "nearest" });
    }
    nextHere();
  }

  // selOf is the selection of a text box (null for what has none).
  function selOf(el) {
    try {
      return el.selectionStart == null ? null : [el.selectionStart, el.selectionEnd, el.selectionDirection];
    } catch (e) {
      return null;
    }
  }

  // ---- Shift+click on the boxes of a list (spec 14.28.4; PalaTerm's
  // wireShiftRange) ----

  // rangePick sets the row of a box that was clicked, and with Shift the
  // rows between it and the row clicked last in the same list, to the state
  // the clicked box has now. The last row is kept by its id, not its place:
  // after a sort or a filter the range is the rows between the two as they
  // stand now (a last row out of sight is no start). ids are the rows as
  // drawn; set(id, on) sets one row (it may skip the rows it cannot set).
  const rangeFrom = {};
  const rangeData = {}; // the rows a list had when its last row was clicked
  function rangePick(e, list, ids, id, on, set) {
    const from = rangeFrom[list];
    rangeFrom[list] = id;
    const i = ids.indexOf(id), j = from == null ? -1 : ids.indexOf(from);
    if (!e || !e.shiftKey || i < 0 || j < 0 || i === j) { set(id, on); return 1; }
    const part = ids.slice(Math.min(i, j), Math.max(i, j) + 1);
    for (const x of part) set(x, on);
    return part.length;
  }
  // A Shift+click on a box does not select the text around it.
  document.addEventListener("mousedown", (e) => {
    if (e.shiftKey && e.target && (e.target.type === "checkbox" || e.target.closest("td.pickbox"))) e.preventDefault();
  }, true);

  // ---- the widths of the columns of any table (spec 14.28.2) ----

  // The tables drawn by hand get a handle on the right edge of each heading:
  // a drag changes the width of the column, a double click puts it back.
  // The table editor and the lists (tableView) have their own. The widths
  // are kept until the tool is closed, by the table's id (or its place on
  // the screen) and the column.
  const colWidths = {};
  function colKey(table) {
    if (table.id) return table.id;
    const all = [...document.querySelectorAll("#main table")];
    return (st.page || "") + "#" + all.indexOf(table);
  }
  // A table whose widths were changed is laid out fixed: every column has
  // the width it had when the first one was dragged (or the width dragged
  // to), the text of a narrow cell is cut with "…" instead of being broken
  // into a tall column, and the table scrolls sideways (spec 14.28.2,
  // 14.29). store holds the widths by the place of the heading; a double
  // click on a handle puts the whole table back as it was.
  function colApply(table, store) {
    const ths = [...table.querySelectorAll(":scope > thead > tr > th")];
    if (!store || store.n !== ths.length) {
      table.classList.remove("rz-on");
      table.style.tableLayout = table.style.width = "";
      return false;
    }
    let sum = 0;
    ths.forEach((th, i) => {
      const w = store.w[i] || 40;
      th.style.width = w + "px";
      th.style.minWidth = th.style.maxWidth = "";
      sum += w;
    });
    table.style.tableLayout = "fixed";
    table.style.width = sum + "px";
    table.classList.add("rz-on");
    return true;
  }
  function colReset(table, store) {
    if (store) { store.n = 0; store.w = {}; }
    for (const th of table.querySelectorAll(":scope > thead > tr > th")) th.style.width = th.style.minWidth = th.style.maxWidth = "";
    table.classList.remove("rz-on");
    table.style.tableLayout = table.style.width = "";
  }
  // colHandle is the handle on the right edge of a heading.
  function colHandle(th, store) {
    const rz = h("span", { class: "rz", title: "ドラッグで幅を変えます（ダブルクリックで表の幅を元に戻す）" });
    rz.addEventListener("click", (e) => e.stopPropagation());
    rz.addEventListener("mousedown", (e) => {
      e.preventDefault();
      e.stopPropagation();
      const table = th.closest("table");
      const ths = [...table.querySelectorAll(":scope > thead > tr > th")];
      const z = zf();
      if (store.n !== ths.length) {
        store.n = ths.length;
        store.w = {};
        ths.forEach((x, i) => { store.w[i] = Math.round(zBox(x).width); });
      }
      const i = ths.indexOf(th), x0 = e.clientX, w0 = store.w[i];
      colApply(table, store);
      const move = (m) => {
        store.w[i] = Math.max(32, Math.round(w0 + (m.clientX - x0) / z));
        colApply(table, store);
      };
      const up = () => { document.removeEventListener("mousemove", move); document.removeEventListener("mouseup", up); };
      document.addEventListener("mousemove", move);
      document.addEventListener("mouseup", up);
    });
    rz.addEventListener("dblclick", (e) => {
      e.stopPropagation();
      colReset(th.closest("table"), store);
    });
    return rz;
  }
  function colHandles(root) {
    if (!root) return;
    for (const table of root.querySelectorAll("table")) {
      // The table editor and the lists have their own handles.
      if (table.classList.contains("grid") || table.querySelector(":scope > thead .rz, :scope > thead .g-rz")) continue;
      const ths = table.querySelectorAll(":scope > thead > tr > th");
      if (!ths.length) continue;
      const key = colKey(table);
      const store = colWidths[key] || (colWidths[key] = { n: 0, w: {} });
      ths.forEach((th) => {
        th.classList.add("rz-th");
        if (getComputedStyle(th).position === "static") th.style.position = "relative";
        th.appendChild(colHandle(th, store));
      });
      colApply(table, store);
    }
  }
  // Any table put on the screen, by render or by a part drawn again alone.
  let colTimer = 0;
  new MutationObserver(() => {
    if (colTimer) return;
    colTimer = requestAnimationFrame(() => { colTimer = 0; colHandles($("main")); });
  }).observe(document.getElementById("main") || document.body, { childList: true, subtree: true });

  // ---- lists ----

  // tableView draws a list with a filter over all its rows. opts: id (where
  // the filter is kept), onPick(i, tr), selected (the row that is picked),
  // checks (a box in front of each row: can(i), on(i), set(i, on), and
  // changed() after the boxes changed; id(i), if given, is what tells a row
  // from the others whatever its place; spec 14.10.8), noFilter (the screen
  // has its own filter over the list: this one is not shown; spec 14.30.2).
  // The look of the columns (spec 14.30.5): a column of numbers is set to
  // the right by itself, a 0 dimmed. opts.clip are the headings of the
  // columns cut to one line (the whole text in the tip), opts.files those
  // of paths (the name of the file is shown, the path in the tip),
  // opts.hide those not shown at first (列の表示 brings them), opts.cell(c,
  // i, text) gives what a cell shows instead of its text, checks.why(i)
  // tells why a row cannot be picked.
  function tableView(t, opts) {
    opts = opts || {};
    const key = opts.id || t.name;
    let selected = opts.selected;
    const fs = st.filters[key] || (st.filters[key] = { text: "", shown: ROWS, sort: { ci: -1, dir: 1 }, widths: { n: 0, w: {} } });
    if (!fs.sort) fs.sort = { ci: -1, dir: 1 };
    if (!fs.widths || fs.widths.w == null) fs.widths = { n: 0, w: {} };
    if (!t.rows.length) return h("div", { class: "table-wrap" }, h("div", { class: "empty" }, opts.empty || "まだありません"));
    const code = new Set(t.code || []);
    const at = (names) => new Set((names || []).map((x) => t.header.indexOf(x)).filter((c) => c >= 0));
    const clip = at(opts.clip), files = at(opts.files);
    const clipFirst = Math.min(...clip);
    const hideable = at(opts.hide);
    if (!fs.hidden) fs.hidden = new Set(opts.hide || []);
    const NUM = /^-?\d[\d,]*(\.\d+)?\s?%?$/;
    const nums = new Set();
    const whole = new Set(t.whole || []); // the columns that are not broken into lines
    // The columns empty in every row are not drawn, and a column of long
    // texts keeps a width it is read in (spec 14.12.4).
    const cellText = (x) => (x == null ? "" : String(x));
    const empty = new Set(), wide = new Set();
    t.header.forEach((_, c) => {
      let longest = 0, any = false;
      for (const row of t.rows) {
        const x = cellText(row[c]);
        if (x !== "") any = true;
        if (x.length > longest) longest = x.length;
        if (any && longest > 24) break;
      }
      if (!any && !fs.showEmpty) empty.add(c);
      if (longest > 24) wide.add(c);
      if (any && !code.has(c) && t.rows.every((row) => cellText(row[c]) === "" || NUM.test(cellText(row[c])))) nums.add(c);
      // A column of paths of files shows the names of the files.
      else if (any && !code.has(c) && /ファイル|ログ|コンフィグ|レポート/.test(t.header[c]) && t.rows.every((row) => cellText(row[c]) === "" || /^[^\s]+[\/][^\/]+\.[A-Za-z][A-Za-z0-9]{1,5}$/.test(cellText(row[c])))) files.add(c);
    });
    const cols = t.header.map((_, c) => c).filter((c) => !empty.has(c) && !(hideable.has(c) && fs.hidden.has(t.header[c])));
    // cellOf draws one cell.
    const cellOf = (c, i) => {
      const x = cellText(t.rows[i][c]);
      const own = opts.cell ? opts.cell(c, i, x) : undefined;
      if (own !== undefined) return h("td", { class: "whole" }, own);
      if (nums.has(c)) return h("td", { class: cls("num", /^0+(\.0+)?\s?%?$/.test(x) && "zero") }, x);
      if (files.has(c)) return h("td", { class: "whole", "data-tip": x.includes("/") || x.includes("\\") ? x : null }, x.split(/[\/]/).pop());
      if (clip.has(c)) return h("td", { class: cls("clip", c !== clipFirst && "clip2"), "data-tip": x.length > 12 ? x : null }, x);
      return h("td", { class: cls(code.has(c) && "code", whole.has(c) && "whole", wide.has(c) && "wide", !wide.has(c) && (code.has(c) ? "short-code" : "short")) || null }, x);
    };
    const body = h("tbody");
    const note = h("span", { class: "dim small" });
    const more = button("さらに表示", () => { fs.shown += ROWS; fill(); });
    const ck = opts.checks;
    // The start of a Shift+click is a row of these rows: other rows under
    // the same name have no start yet (spec 14.30.2).
    const idOf = (i) => (ck && ck.id ? ck.id(i) : i);
    if (ck && !ck.id && rangeData[key] !== t.rows) delete rangeFrom[key];
    rangeData[key] = t.rows;
    let shownRows = []; // the rows drawn, for the box of the heading
    const allBox = ck ? h("input", { type: "checkbox", title: "見えている行をすべて選ぶ・外す" }) : null;
    if (allBox) {
      allBox.addEventListener("click", (e) => e.stopPropagation());
      allBox.addEventListener("change", () => {
        shownRows.filter((i) => ck.can(i)).forEach((i) => ck.set(i, allBox.checked));
        fill();
        ck.changed();
      });
    }

    function fill() {
      const words = opts.noFilter ? [] : fs.text.toLowerCase().split(/\s+/).filter(Boolean);
      const hit = [];
      t.rows.forEach((row, i) => {
        if (words.length) {
          const all = row.join("\n").toLowerCase();
          if (!words.every((w) => all.includes(w))) return;
        }
        hit.push(i);
      });
      if (fs.sort.ci >= 0) {
        const c = fs.sort.ci;
        hit.sort((x, y) => fs.sort.dir * listSorter.compare(String(t.rows[x][c] == null ? "" : t.rows[x][c]), String(t.rows[y][c] == null ? "" : t.rows[y][c])) || x - y);
      }
      body.textContent = "";
      for (const i of hit.slice(0, fs.shown)) {
        const mark = (t.marks && t.marks[i]) || "";
        const tr = h("tr", { class: cls(mark && "mark-" + mark, opts.onPick && "pick", selected === i && "sel") });
        if (ck) {
          const box = h("input", { type: "checkbox", checked: ck.on(i), disabled: !ck.can(i), class: "pick-one" });
          // Shift+click picks the rows between (spec 14.28.4).
          const pickTo = (e) => {
            const at = new Map(shownRows.map((j) => [idOf(j), j]));
            const n = rangePick(e, key, [...at.keys()], idOf(i), box.checked, (id, on) => { const j = at.get(id); if (ck.can(j)) ck.set(j, on); });
            if (n > 1) fill();
            ck.changed();
          };
          box.addEventListener("click", (e) => { e.stopPropagation(); pickTo(e); });
          const td = h("td", { class: "pickbox", "data-tip": box.disabled && ck.why ? ck.why(i) || null : null }, box);
          td.addEventListener("click", (e) => { e.stopPropagation(); if (!box.disabled) { box.checked = !box.checked; pickTo(e); } });
          tr.appendChild(td);
        }
        // A column of short values is not broken into a tall one (spec 14.29).
        for (const c of cols) tr.appendChild(cellOf(c, i));
        if (opts.onPick) tr.addEventListener("click", () => { selected = i; opts.onPick(i, tr); });
        body.appendChild(tr);
      }
      const drawn = Math.min(hit.length, fs.shown);
      shownRows = hit.slice(0, fs.shown);
      if (allBox) {
        const can = shownRows.filter((i) => ck.can(i));
        allBox.checked = can.length > 0 && can.every((i) => ck.on(i));
      }
      note.textContent = hit.length === t.rows.length && drawn === hit.length
        ? `${t.rows.length} 行`
        : `${t.rows.length} 行のうち ${hit.length} 行が当てはまり、${drawn} 行を出しています`;
      more.hidden = hit.length <= fs.shown;
    }

    const filter = h("input", { type: "text", value: fs.text, placeholder: "絞り込み（空白で区切ると、すべてを含む行）", oninput: (e) => { fs.text = e.target.value; fs.shown = ROWS; fill(); } });
    fill();
    // The headings sort (ascending, descending, as given) and their right
    // edges are dragged to widen a column; a double click puts it back.
    const heads = cols.map((c) => {
      const x = t.header[c];
      const mark = fs.sort.ci === c ? (fs.sort.dir > 0 ? " ↑" : " ↓") : "";
      const about = (opts.tips && opts.tips[x]) || HEAD_TIPS[x] || "";
      const th = h("th", { class: cls("sortable", nums.has(c) && "num", clip.has(c) && "clip"), "data-tip": (about ? about + "\n" : "") + "押すと並べ替えます（昇順 → 降順 → 元の順）" }, x, h("span", { class: "sort-mark" }, mark));
      th.addEventListener("click", (e) => {
        if (e.target.classList.contains("rz")) return;
        if (fs.sort.ci !== c) fs.sort = { ci: c, dir: 1 };
        else if (fs.sort.dir > 0) fs.sort.dir = -1;
        else fs.sort = { ci: -1, dir: 1 };
        heads.forEach((th2, k) => { th2.querySelector(".sort-mark").textContent = fs.sort.ci === cols[k] ? (fs.sort.dir > 0 ? " ↑" : " ↓") : ""; });
        fill();
      });
      const rz = colHandle(th, fs.widths);
      th.appendChild(rz);
      return th;
    });
    const listTable = h("table", { class: "listed" }, h("thead", null, h("tr", null, allBox ? h("th", { class: "pickbox" }, allBox) : null, heads)), body);
    colApply(listTable, fs.widths);
    const emptyNote = fs.showEmpty ? button("空の列を隠す", () => { fs.showEmpty = false; render(); }, { class: "link small" })
      : empty.size ? button(`空の列 ${empty.size} 個を隠しています（出す）`, () => { fs.showEmpty = true; render(); }, { class: "link small", title: [...empty].map((c) => t.header[c]).join("、") }) : null;
    // The columns that are not shown at first (spec 14.30.5).
    const colsMenu = hideable.size ? menu("列の表示", "cols-" + key.replace(/[^A-Za-z0-9]+/g, "-"), [...hideable].map((c) => h("label", { class: "check" },
      h("input", { type: "checkbox", checked: !fs.hidden.has(t.header[c]), "data-col": t.header[c], onchange: (e) => {
        if (e.target.checked) fs.hidden.delete(t.header[c]); else fs.hidden.add(t.header[c]);
        colReset(listTable, fs.widths);
        render();
      } }), " " + t.header[c]))) : null;
    return h("div", null,
      t.lead && screenText(t.lead) ? lead(countLabel(screenText(t.lead)), "dim small") : null,
      h("div", { class: "row list-tools" }, opts.noFilter ? null : filter, note, more, colsMenu, emptyNote),
      h("div", { class: "table-wrap" }, listTable));
  }

  const listSorter = new Intl.Collator("ja", { numeric: true });

  // fileCell is a cell of a path in a table drawn by hand: the name of the
  // file, the whole path in the tip (spec 14.30.5).
  const fileCell = (p) => h("td", { class: "whole", "data-tip": /[\\/]/.test(p || "") ? p : null }, String(p || "").split(/[\\/]/).pop());

  // ---- 案件 ----

  function casesPage() {
    const c = st.create;
    // The place of the cases (spec 14.15.1): projects next to the exe, or
    // the one chosen instead.
    if (!st.place && !st.placeLoading) {
      st.placeLoading = true;
      api().Place().then((v) => { st.place = v; st.placeLoading = false; if (st.page === "cases") render(); })
        .catch((e) => { st.placeLoading = false; fail(errText(e)); });
    }
    const pl = st.place;
    const sep = pl && pl.dir.includes("/") && !pl.dir.includes("\\") ? "/" : "\\";
    const where = (name) => pl ? pl.dir + sep + (name.trim() || "（案件名）") : "";
    const create = async () => (await leaveCase()) && run("案件を作っています", async () => {
      if (c.from) {
        const parts = (st.caseParts || []).filter((p) => (c.parts && p.id in c.parts ? c.parts[p.id] : p.default)).map((p) => p.id);
        const made = await api().CreateFrom(c.name, c.kind, c.from, parts);
        await opened(made.home);
        st.caseNote = made.said;
      } else {
        await opened(await api().Create(c.name, c.kind));
      }
      st.create = { name: "", kind: "migration" };
    });
    // The settings of a case before (spec 14.12.8).
    if (!st.caseParts) {
      st.caseParts = [];
      api().CaseParts().then((list) => { st.caseParts = list || []; if (st.page === "cases") render(); }).catch(() => {});
    }
    const pickFrom = async () => {
      try {
        const dir = await api().PickFolder("設定を写す元の案件フォルダ");
        if (dir) c.from = dir;
      } catch (e) {
        fail(errText(e));
        return;
      }
      render();
    };
    // The cases of the place by their names; those outside it with their folders.
    const fromChoices = [["", "写さない（空の案件）"]]
      .concat((pl ? pl.cases : []).filter((r) => !r.err).map((r) => [r.dir, r.name]))
      .concat(st.recent.filter((r) => !r.missing).map((r) => [r.dir, `${r.name || "（名前なし）"}（${r.dir}）`]));
    if (c.from && !fromChoices.some((x) => x[0] === c.from)) fromChoices.push([c.from, c.from]);
    // The sample case (spec 14.12.7, 14.15.3).
    const sample = async () => (await leaveCase()) && run("見本の案件を作っています", async () => {
      const made = await api().SampleCase();
      await opened(made.home);
      st.caseNote = made.said;
    });
    const open = async (dir) => (await leaveCase()) && run("案件を開いています", async () => opened(await api().Open(dir)));
    const openPicked = async () => {
      let dir = "";
      try {
        dir = await api().PickFolder("開く案件フォルダ");
      } catch (e) {
        fail(errText(e));
      }
      if (dir) open(dir);
    };
    const forget = (dir) => run("一覧を直しています", async () => setState(await api().Forget(dir)));
    const pickPlace = () => run("置き場所を変えています", async () => {
      const v = await api().PickPlace();
      if (!v) return QUIET; // the window was closed: nothing changed
      st.place = v;
    });
    const resetPlace = () => run("置き場所を戻しています", async () => { st.place = await api().ResetPlace(); });
    const showPlace = () => run("置き場所を開いています", async () => { await api().ShowPlace(); });
    const typed = (e) => {
      c.name = e.target.value;
      const w = document.getElementById("create-where");
      if (w) w.textContent = where(c.name);
      const b = document.getElementById("create-go");
      if (b) b.disabled = !c.name.trim();
    };
    const createCard = h("div", { class: "card", id: "create-card" },
      h("h2", null, "新しい案件を作る"),
      h("div", { class: "row" }, h("span", null, "案件名"),
        h("input", { type: "text", id: "create-name", value: c.name, placeholder: "例: 拠点ルータ更改", oninput: typed,
          onkeydown: (e) => { if (e.key === "Enter" && !e.isComposing && c.name.trim()) create(); } }),
        button("案件を作る", create, { class: st.cas ? null : "primary", id: "create-go", disabled: !c.name.trim() })),
      h("div", { class: "row" }, h("span", null, "種類"),
        seg([["migration", "更改（旧コンフィグから作る）"], ["new", "新規"]], c.kind, (k) => { c.kind = k; render(); }),
        tip("更改: 今の機器のコンフィグ（旧コンフィグ）を読んで、新しい機器のコンフィグを作ります。\n新規: 旧コンフィグなしで、空のパラメータブックに値を書いて作ります。")),
      h("p", { class: "dim small" }, "作るフォルダ: ", h("span", { class: "path", id: "create-where" }, where(c.name))),
      h("details", { class: "fold-menu", id: "create-more", open: !!c.from || !!st.folds["create-more"], ontoggle: (e) => { if (!c.from) st.folds["create-more"] = e.target.open; } },
        h("summary", null, "前の案件から設定を写す（しなくてよい）"),
        h("div", { class: "row" }, h("span", null, "写す元の案件"),
          Object.assign(select(fromChoices, c.from || "", (x) => { c.from = x; render(); }), { id: "create-from" }),
          button("フォルダを選ぶ", pickFrom),
          tip("前の案件の、納品用シートのひな形・案件のルール・チェックの設定・追加コンフィグ・列の割り当て・ひな形と変数ルール・パックを、新しい案件に写します。コンフィグ・パラメータブック・出力は写しません。元の案件は変えません。")),
        c.from ? h("div", { class: "row create-parts" }, (st.caseParts || []).map((p) => h("label", null,
          h("input", { type: "checkbox", "data-part": p.id, checked: c.parts && p.id in c.parts ? c.parts[p.id] : p.default, onchange: (e) => { c.parts = c.parts || {}; c.parts[p.id] = e.target.checked; } }), " " + p.word))) : null));

    // The step the open case is at: the others are not counted for the list.
    const ns = navSteps();
    const nowStep = ns && ns.i >= 0 ? `${stepNo(ns.p.steps[ns.i].id)}. ${ns.p.steps[ns.i].label}` : "";
    const same = (a, b) => String(a).replace(/\\/g, "/").toLowerCase() === String(b).replace(/\\/g, "/").toLowerCase();
    const isOpen = (r) => !!st.cas && same(st.cas.dir, r.dir);
    const hasCases = !!(pl && pl.cases.length);
    // One blue button on a screen (spec 14.48): 開く is blue only while it is
    // the one thing to press (one case, none open).
    const onlyCase = !st.cas && hasCases && pl.cases.length === 1;
    return [
      h("h1", null, "案件一覧"),
      lead("案件 1 つが 1 つのフォルダです。コンフィグ・パラメータブック・レポートを、その中にまとめて置きます。", "dim"),
      // With cases, the list comes first (spec 14.30.5).
      hasCases ? null : createCard,
      h("div", { class: "card", id: "place-card" },
        h("h2", null, "案件の一覧"),
        pl ? h("p", { class: "dim small" }, "置き場所: ", h("span", { class: "path", id: "place-dir" }, pl.dir), pl.default ? "（ConfigChief.exe の隣）" : "") : null,
        pl && pl.shared ? h("div", { class: "box warn" }, `置き場所が共有の場所です（${pl.shared}）。案件は手元のフォルダで持つ決まりです。同期や、ほかの人の保存とぶつかることがあります。`) : null,
        pl && pl.err ? h("div", { class: "box warn one", id: "place-err" }, pl.err) : null,
        pl && pl.cases.length ? h("div", { class: "table-wrap" }, h("table", { id: "place-cases" },
          h("thead", null, h("tr", null, ["案件", "種類", "今の工程", "最後に保存した日", ""].map((x) => h("th", null, x)))),
          h("tbody", null, pl.cases.map((r) => h("tr", { class: isOpen(r) ? "sel" : null, "data-tip": r.dir.split(/[\\/]/).pop() !== r.name ? "フォルダ: " + r.dir.split(/[\\/]/).pop() : null },
            h("td", null, r.name, r.err ? h("div", { class: "dim" }, r.err) : null),
            h("td", { class: "whole" }, r.kind || ""),
            // A case that is not open: the step kept when its steps were last
            // told (r.step; spec 14.31.7). Nothing is counted for the list.
            h("td", { class: "whole" }, (isOpen(r) && nowStep) || r.step || ""),
            h("td", { class: "whole" }, r.wrote || ""),
            h("td", { class: "whole" }, isOpen(r) ? h("span", { class: "tag taken", id: "case-open" }, "開いています") : button("開く", () => open(r.dir), { class: onlyCase ? "primary" : null, disabled: !!r.err, title: "この案件を開きます" })))))))
          : h("p", { class: "dim" }, pl ? "まだ案件がありません。上の「新しい案件を作る」か、下の「見本の案件を作る」で作ります。" : "読んでいます…"),
        h("div", { class: "row" },
          button("置き場所をエクスプローラで開く", showPlace),
          button("ほかの案件フォルダを選んで開く", openPicked)),
        h("details", { class: "others", id: "place-more" }, h("summary", null, "置き場所を変える"),
          lead("ふだんは ConfigChief.exe の隣の projects に作ります。ほかの場所に集めたいときだけ変えます（この PC に覚えます）。", "dim small"),
          h("div", { class: "row" },
            button("置き場所を変える", pickPlace, { id: "place-pick" }),
            pl && !pl.default ? button("ConfigChief.exe の隣に戻す", resetPlace, { id: "place-reset" }) : null))),
      hasCases ? createCard : null,
      st.recent.length ? h("div", { class: "card" },
        h("h2", null, "最近開いた、置き場所の外の案件"),
        h("div", { class: "table-wrap" }, h("table", null,
          h("thead", null, h("tr", null, h("th", null, "案件"), h("th", null, "フォルダ"), h("th", null, ""))),
          h("tbody", null, st.recent.map((r) => h("tr", null,
            h("td", null, r.name || "（名前なし）"),
            h("td", { class: "path" }, r.dir, r.missing ? h("div", { class: "dim" }, "案件フォルダが見つかりません（動かしたか、消したフォルダです。「一覧から外す」で消せます）") : null, r.err ? h("div", { class: "dim" }, r.err) : null),
            h("td", null, h("div", { class: "row" },
              button("開く", () => open(r.dir), { disabled: r.missing || !!r.err, title: "この案件を開きます" }),
              button("一覧から外す", () => forget(r.dir)))))))))) : null,
      // Without frames: two buttons (spec 14.25.3).
      h("div", { class: "row", id: "cases-more" },
        button("見本の案件を作る", sample, { id: "sample-case" }),
        tip("初めて使うときや、人に使い方を見せるときに。置き場所の sample に、架空の旧コンフィグ（Cisco の拠点ルータ 2 台）を置いた更改の案件を作ります。「次にやること」に沿って、取り込みから納品物まで一通り試せます。現場のデータは使いません。"),
        button("案件ファイル（.ccase）を読み込む", readCase, { id: "cx-read" }),
        tip("人から受け取った案件ファイルを、案件の置き場所に新しいフォルダを作って広げ、そのまま開きます。")),
    ];
  }

  // checksPart sets, for the case, how heavy each check is or stops it: it
  // writes checks.severity and checks.disable of project.yaml (spec 14.11.5).
  function openChecks() {
    run("チェックの一覧を読んでいます", async () => {
      const list = await api().CheckSettings();
      const set = {};
      for (const c of list.checks) set[c.id] = c.now;
      st.cks = { list, set, q: "", only: false, msg: "" };
      st.jump = "checks-card";
    });
  }

  function checksPart() {
    const k = st.cks;
    const SEV = { error: "エラー", warning: "警告", info: "情報" };
    if (!k) return null;
    const changed = k.list.checks.filter((c) => (k.set[c.id] || "") !== (c.now || ""));
    const shown = k.list.checks.filter((c) => !k.only || k.set[c.id]);
    const count = h("span", { class: "dim" });
    // The text filter hides rows in place: the field keeps the focus.
    const narrow = () => {
      const q = k.q.trim().toLowerCase();
      let n = 0;
      for (const tr of body.children) {
        const hit = !q || tr.dataset.text.includes(q);
        tr.hidden = !hit;
        if (hit) n++;
      }
      count.textContent = `${k.list.checks.length} 個のうち ${n} 個を出しています`;
    };
    // Saved, the box closes: the result under it is in sight again, and
    // what was saved is told once (spec 14.31.1).
    const save = () => run("チェックの設定を保存しています", async () => {
      const msg = await api().SaveCheckSettings(k.set);
      if (k.saved) k.saved(); // the screen that opened the box is told (spec 14.37.2)
      if (st.cks === k) st.cks = null;
      toast(screenText(msg));
    });
    const choices = (c) => [["", `既定のまま（${SEV[c.default] || c.default}）`], ["error", "エラー"], ["warning", "警告"], ["info", "情報"]].concat(c.stays ? [] : [["off", "止める"]]);
    const body = h("tbody", null, shown.map((c) => {
      const tr = h("tr", { class: k.set[c.id] ? "marked" : null },
        h("td", null, c.id), h("td", null, c.title), h("td", null, SEV[c.default] || c.default),
        h("td", null, (() => { const el = select(choices(c), k.set[c.id] || "", (x) => { k.set[c.id] = x; render(); }); el.dataset.check = c.id; return el; })()));
      tr.dataset.text = (c.id + " " + c.title).toLowerCase();
      return tr;
    }));
    narrow();
    return h("div", { class: "card", id: "checks-card" },
      h("h2", null, "チェックの設定（この案件だけ）"),
      h("p", { class: "dim" }, "重大度を変えた・止めたチェックは、次のチェックから効きます。 ",
        tip("値の誤りがある機器を生成しないためのチェック（V-101〜V-107・V-109）は止められません。\n書くのは、案件の設定のうち、チェックの重大度と止めるチェックの設定だけです（ほかの設定とコメントは変えません）。書く前の案件の設定は控えを取ります。この版にないチェックの設定は、消さずに残します。")),
      tell(k),
      k.list.unknown.length ? boxes("warn", [`この版にないチェックの設定（そのまま残します）: ${k.list.unknown.join("、")}`]) : null,
      h("div", { class: "row" },
        h("input", { type: "text", placeholder: "ID・名前で絞り込む", value: k.q, id: "checks-q", oninput: (e) => { k.q = e.target.value; narrow(); } }),
        h("label", null, h("input", { type: "checkbox", checked: k.only, onchange: (e) => { k.only = e.target.checked; render(); } }), " 既定と違うものだけ"),
        count),
      h("div", { class: "table-wrap checks-set" }, h("table", null,
        h("thead", null, h("tr", null, h("th", null, "ID"), h("th", null, "名前"), h("th", null, "既定"), h("th", null, "この案件"))),
        body)),
      h("div", { class: "row" },
        button(changed.length ? `保存（${changed.length} 個）` : "保存", save, { class: "primary", disabled: !changed.length, id: "checks-save" }),
        button("元に戻す", () => { for (const c of k.list.checks) k.set[c.id] = c.now; render(); }, { disabled: !changed.length }),
        button("閉じる", async () => {
          if (changed.length && !(await ask("チェックの設定を閉じる", `保存していない変更が ${changed.length} 個あります。閉じると消えます。閉じますか。`, "保存せずに閉じる", true))) return;
          st.cks = null;
          render();
        }, { id: "checks-close" })));
  }

  // readCase reads a file of a case (.ccase) and opens it (spec 14.9).
async function readCase() {
    let f = null;
    if (!(await leaveCase())) return;
    try {
      f = await api().CasePick();
    } catch (e) {
      fail(errText(e));
      return;
    }
    if (!f) return;
    // A wrong password is asked for again, for the same file.
    let pw = "", wrong = false;
    for (;;) {
      if (f.sealed) {
        pw = await askText("パスワード", wrong
          ? "パスワードが違います（または、ファイルが壊れています）。もう一度入れてください。"
          : "このファイルはパスワードで暗号化されています。書き出した人から聞いたパスワードを入れてください。", "", "読み込む", true);
        if (pw == null) return;
      }
      wrong = false;
      await run("案件を読み込んでいます", async () => {
        let got = null;
        try {
          got = await api().CaseImport(f.path, pw);
        } catch (e) {
          if (!f.sealed || !errText(e).includes("パスワードが違う")) throw e;
          wrong = true;
          return QUIET;
        }
        if (!got) return QUIET; // the dialog was closed
        await opened(got.home);
        st.caseNote = `案件「${got.name}」を ${got.dir} に広げて開きました（${got.files} ファイル。${got.written.slice(0, 16).replace("T", " ")} に ConfigChief ${got.version} で書き出したもの）。`
          + (got.noSecrets ? "秘密の値を外した案件です。パラメータブックの **** を本当の値に書き換えてください（直すまで、チェックで、伏せたままの値があると知らせます）。" : "");
      });
      if (!wrong) return;
    }
  }

  // exportCard writes the open case out to one file (spec 14.9; PalaTerm's
  // 一式書き出し). On the home, behind one button (spec 14.25.3).
  function exportCard() {
    const x = st.cx;
    if (!x.open) return h("div", { class: "row" }, button("案件を書き出す（人に渡す）", () => { x.open = true; render(); }, { id: "cx-open" }));
    const write = async () => {
      if (x.seal) {
        if (x.pw.length < 8) { fail("パスワードは 8 文字以上にしてください", "cx-pw"); return; }
        if (x.pw !== x.pw2) { fail("2 つの欄のパスワードが違います。同じものを入れてください", "cx-pw2"); return; }
      }
      if (!x.seal && !(await ask("暗号化せずに書き出す", "パスワードで暗号化しないと、受け取った人でなくても中身を読めます。暗号化せずに書き出しますか。", "暗号化せずに書き出す", true))) return;
      run("案件を書き出しています", async () => {
        const v = await api().CaseExport(x.noSecrets, x.seal ? x.pw : "");
        if (!v || !v.path) return QUIET; // the dialog was closed
        x.view = v;
        x.pw = x.pw2 = "";
        toast("書き出しました: " + v.path);
      });
    };
    const v = x.view;
    return h("div", { class: "card", id: "cx-card" },
      h("h2", null, "案件を書き出す"),
      h("p", { class: "dim" }, "人に渡すときは、ここで 1 つのファイル（.ccase）に書き出します。 ",
        tip("フォルダごとコピーしてもかまいません。受け取った人は「案件一覧」の「案件ファイル（.ccase）を読み込む」で、手元のフォルダに案件として広げます。\n入れないもの:作ったコンフィグとレポート（out）、ブックの控え、使用中の印。受け取った人が作り直します。パスワードは覚えません。忘れると読めません。")),
      h("div", { class: "row" },
        h("label", null, h("input", { type: "checkbox", checked: x.seal, onchange: (e) => { x.seal = e.target.checked; render(); } }), " パスワードで暗号化する（おすすめ）"),
        h("label", null, h("input", { type: "checkbox", checked: x.noSecrets, onchange: (e) => { x.noSecrets = e.target.checked; } }), " 秘密の値（パスワード・鍵）を外す"),
        tip("外すと、パラメータブックの秘密の列と、取り込めたコンフィグ・ログの中の秘密の値を **** にします。取り込めなかった行（読めなかった行）と、Excel の一覧の中は伏せられません。書き出した後に一覧が出るので、渡す前に中身を見てください。")),
      // Each field under its name; a mistake is told right under its field
      // (spec 14.31.1).
      x.seal ? h("div", { class: "form-grid", id: "cx-pws" },
        h("label", null, "パスワード（8 文字以上）", h("input", { type: "password", id: "cx-pw", value: x.pw, autocomplete: "new-password", oninput: (e) => { x.pw = e.target.value; } })),
        h("label", null, "パスワード（確かめのためにもう一度）", h("input", { type: "password", id: "cx-pw2", value: x.pw2, autocomplete: "new-password", oninput: (e) => { x.pw2 = e.target.value; } }))) : null,
      h("div", { class: "row" }, button("書き出す", write, { class: "primary", id: "cx-write" }), button("閉じる", () => { x.open = false; x.view = null; render(); })),
      v ? h("div", { class: "box info", id: "cx-done" },
        `${v.path} に書き出しました（${v.files} ファイル・${(v.size / 1048576).toFixed(1)} MB・${v.encrypted ? "パスワードで暗号化" : "暗号化なし"}）。`
        + (v.noSecrets ? `\n秘密の値を外しました: 値 ${v.values} 個、テキストの ${v.masked} か所（${v.maskedFiles.length} ファイル）。` : "")
        + (v.notes.length ? "\n" + v.notes.join("\n") : "")
        + "\nこのファイルを渡します。受け取った人は、案件一覧の「案件ファイル（.ccase）を読み込む」で開きます。" + (v.encrypted ? "パスワードは、ファイルとは別の手段で伝えてください。" : "")) : null,
      v && v.left.length ? h("div", { class: "box warn" }, "伏せられなかったもの（渡す前に中身を見てください）:\n" + v.left.join("\n")) : null);
  }

  // ---- ホーム ----

  function homePage() {
    const m = st.home;
    if (!m) return [h("h1", null, "ホーム"), h("p", { class: "dim" }, "案件を開いていません。「案件一覧」で案件を開くか、新しく作ってください。"),
      h("div", { class: "row" }, button("案件一覧へ", () => go("cases"), { class: "primary", id: "home-to-cases" }))];
    const toImport = (source) => { st.imp.source = source; go("import"); };
    const close = async () => (await leaveCase("保存せずに閉じる")) && run("案件を閉じています", async () => {
      setState(await api().Close());
      forgetViews();
      st.home = null;
      st.page = "cases";
    });
    // The copies of a device.
    const nb = st.nb;
    const cloneDevice = () => run("機器を複製しています", async () => {
      nb.said = await api().CloneDevice(nb.from, nb.to);
      nb.to = "";
      st.home = await api().Home();
    });
    const input = (source, n) => h("div", { class: "card" },
      h("h2", null, SRC[source]),
      h("p", null, n ? `${n} ファイルあります。` : "まだファイルがありません。コンフィグ（テキスト、端末ログでも可）を下の枠に落とすか、「ファイルを足す」で選んでください。"),
      dropZone(source, true),
      h("div", { class: "row" },
        button(`${SRC[source]}のフォルダを開く`, () => show("input/" + source)),
        button("取り込みへ", () => toImport(source), { disabled: !n, id: "to-import-" + source })));

    // The cards in the order of the work of the case; what a case may not
    // need is folded under そのほか (spec 14.12.2).
    const migration = m.case.kind !== "新規";
    const bookCard = !m.hasBook
      ? h("p", { class: "dim", id: "no-book" }, "パラメータブックはまだありません。", migration ? "旧コンフィグを取り込むと作られます。" : "「空のブックを作る」で作ります。")
      : h("div", { class: "card" },
        h("h2", null, "パラメータブック"),
        h("p", null, `最後に保存した時刻: ${m.bookTime}`, tip(`ファイルは ${m.case.book} です。値は、画面の表（「表で編集」）でも、Excel でも直せます。`)),
        h("div", { class: "row" },
          button("表で編集", () => openEdit(null), { id: "edit-book" }),
          button("ブックを Excel で開く", () => show(m.case.book)),
          migration ? button("新旧対照表を見る", () => go("mapping")) : null));
    const cloneCard = h("div", { class: "card", id: "clone-card" },
      h("h2", null, "機器の複製"),
      h("p", { class: "dim small" }, "パラメータブックの 1 台分の行を、新しいホスト名で複製します。値は元のままなので、アドレスなど機器ごとに違う値は、複製の後に直します。"),
      m.hasBook ? h("div", { class: "row", id: "clone-row" },
        h("span", null, "元の機器 "),
        h("input", { type: "text", id: "clone-from", value: nb.from, list: "clone-devices", placeholder: "元のホスト名（一覧から選べます）", oninput: (e) => { nb.from = e.target.value; } }),
        h("datalist", { id: "clone-devices" }, (nb.devices || []).map((d) => h("option", { value: d }))),
        h("span", null, " → "),
        h("input", { type: "text", id: "clone-to", value: nb.to, placeholder: "新しいホスト名（カンマで区切って複数）", oninput: (e) => { nb.to = e.target.value; } }),
        button("複製する", cloneDevice, { id: "clone-go" })) : h("p", { class: "dim" }, "パラメータブックができてから使えます。"),
      nb.said.length ? h("div", { id: "newbuild-result" }, nb.said.map((x) => h("p", null, x))) : null);
    if (m.hasBook && !nb.devices && !nb.loading) {
      nb.loading = true;
      api().BookDevices().then((list) => { nb.devices = list || []; nb.loading = false; if (st.page === "home" && !busy) render(); }).catch(() => { nb.devices = []; nb.loading = false; });
    }
    const compareCard = h("div", { class: "card" },
      h("h2", null, "比較"),
      h("p", null, "旧コンフィグ・新コンフィグ・パラメータブックのうち 2 つを選んで、設定の違いを比べます。"),
      h("div", { class: "row" }, button("比較へ", () => openCompare("values"))));
    const reportCard = h("div", { class: "card" },
      h("h2", null, "レポート"),
      h("p", null, m.lastOut ? `いちばん新しい出力: ${m.lastOut}` : "まだ出力はありません。"),
      h("div", { class: "row" },
        button("出力フォルダを開く", () => show(m.lastOut), { disabled: !m.lastOut }),
        button("出力の一覧", () => go("outputs"))));
    const packCard = h("div", { class: "card" },
      h("h2", null, "使えるメーカーパック"),
      h("p", null, m.packs.length ? m.packs.map((p) => p.title ? `${p.title}（${p.id} ${p.version}）` : `${p.id} ${p.version}`).join("、") : "ありません。"));
    const main = [bookCard, exportCard()];
    const others = (migration ? [input("new", m.new)] : [input("old", m.old), input("new", m.new)]).concat([cloneCard, compareCard, reportCard, packCard]);
    const fold = h("details", { class: "others", id: "home-others", open: othersOpen() || nb.said.length > 0 }, h("summary", null, "そのほか（" + (migration ? "新コンフィグ・機器の複製・比較・レポート・パック" : "旧コンフィグ・新コンフィグ・機器の複製・比較・レポート・パック") + "）"), others);
    fold.addEventListener("toggle", () => othersOpen(fold.open));

    const rn = st.rn;
    const rename = async () => {
      if (!(await leaveCase())) return;
      let home = null;
      await run("案件名を変えています", async () => { home = await api().RenameCase(rn.name); });
      if (!home) return;
      st.rn = null;
      await opened(home);
      st.caseNote = `案件名を「${home.case.name}」に変えました（フォルダ: ${home.case.dir}）`;
      render();
    };
    return [
      rn
        ? h("div", { class: "row rename", id: "rename" },
          h("input", { type: "text", id: "rename-name", value: rn.name, oninput: (e) => { rn.name = e.target.value; },
            onkeydown: (e) => { if (e.key === "Enter") rename(); if (e.key === "Escape") { st.rn = null; render(); } } }),
          button("変える", rename, { class: "primary", id: "rename-go" }),
          button("キャンセル", () => { st.rn = null; render(); }),
          h("span", { class: "dim small" }, "案件フォルダの名前も一緒に変わります。"))
        : h("div", { class: "row case-title" }, h("h1", null, m.case.name),
          st.readOnly ? null : button("名前を変える", () => { st.rn = { name: m.case.name }; render(); }, { id: "rename-open" })),
      h("p", null, `種類: ${m.case.kind}`),
      stepsBox(),
      nextBox(),
      lead("左のメニューの「工程」を、上から順に進めます。いま何をするかは、いちばん上の「次にやること」に出ます。", "dim small"),
      // The name of the folder; its whole path is in the tip (spec 14.31.1).
      h("div", { class: "row" }, h("span", { class: "path", id: "case-dir", "data-tip": m.case.dir }, "フォルダ: " + String(m.case.dir || "").split(/[\\/]/).filter(Boolean).pop()), button("案件フォルダを開く", () => show(""))),
      m.shared ? h("div", { class: "box warn", id: "shared-note" }, m.shared) : null,
      st.caseNote ? h("div", { class: "box info" }, button("閉じる", () => { st.caseNote = ""; render(); }, { class: "link close" }), st.caseNote) : null,
      boxes("warn", m.problems),
      draftNote(),
      main,
      fold,
      h("div", { class: "row" }, button("案件を閉じる", close)),
    ];
  }

  // othersOpen tells (or keeps, given a value) whether そのほか of the home
  // is open: a choice of this PC (spec 14.12.2).
  function othersOpen(v) {
    try {
      if (v === undefined) return localStorage.getItem("cc.home.others") === "1";
      localStorage.setItem("cc.home.others", v ? "1" : "0");
    } catch (e) {
      // the choice is not kept
    }
    return !!v;
  }

  // ---- 納品物 (spec 14.25.3) ----

  function deliverPage() {
    const m = st.home;
    if (!m) return [h("h1", null, "納品物"), h("p", { class: "dim" }, "案件を開いてください。")];
    const exp = st.exp;
    const doExport = (what) => run(what === "sheet" ? "納品用シートを出しています" : "相手に渡すパラメータ表を出しています", async () => {
      exp.view = await api().Export(what, exp.mask === "mask");
      st.home = await api().Home();
    });
    const deliverCard = h("div", { class: "card" },
      h("p", null, "いちばん新しい生成のコンフィグ・レポートと、納品用シートを、1 つのフォルダ（と zip）にまとめます。",
        tip("入るのは、いちばん新しい生成のコンフィグ・チェック結果表と、パラメータブックから作る納品用シート・相手に渡すパラメータ表です。シートや表だけを出すこともできます（チェックはしません）。")),
      h("div", { class: "row" },
        h("span", null, "納品用シート・パラメータ表の秘密の値: "),
        select([["show", "そのまま書く"], ["mask", "*** に伏せる"]], exp.mask, (v) => { exp.mask = v; }),
        tip("パスワードや鍵の列の値を、納品用シートと相手に渡すパラメータ表にどう書くかです。コンフィグのファイルには、選び方によらず、値がそのまま入ります。")),
      h("div", { class: "row" },
        button("納品一式を作る", openDelivery, { class: isNext("make-delivery") ? "primary" : null, disabled: !m.hasBook, id: "make-delivery" }),
        m.hasBook ? null : h("span", { class: "dim small", id: "deliver-no-book" }, "パラメータブックがまだありません。ブックを作って「生成とチェック」を済ませると、作れます。")),
      deliveryPart(),
      // The rest is folded under one line (spec 14.18.8).
      h("details", { class: "fold-menu", id: "deliver-more", open: !!st.folds["deliver-more"], ontoggle: (e) => { st.folds["deliver-more"] = e.target.open; } }, h("summary", null, "シート・表だけを出す・ファイル名・ひな形"),
        h("div", { class: "row" },
          button("納品用シートを出す", () => doExport("sheet"), { disabled: !m.hasBook }),
          button("相手に渡すパラメータ表を出す", () => doExport("peer"), { disabled: !m.hasBook }),
          button("ひな形のフォルダを開く", () => show("templates"))),
      h("div", { class: "row" },
        h("span", null, "納品一式のファイル名: "),
        Object.assign(select([["ja", "日本語（納品_<案件名>・チェック結果表.xlsx …）"], ["en", "英語（delivery_<案件名>・check_results.xlsx …）"]], m.deliveryNames || "ja",
          (v) => run("ファイル名の言葉を変えています", async () => { st.home = await api().SetDeliveryNames(v); })), { id: "delivery-names" }),
        tip("お客さまに渡すフォルダとファイルの名前です。この案件だけに効きます（案件の設定に残します）。ファイルの中の文は変わりません。")),
      h("div", { class: "row" },
        h("span", null, "ひな形の見本: "),
        select([["sheets", "1 ブックで機器ごとのシート"], ["files", "機器ごとに 1 ファイル"], ["list", "全機器を 1 枚の一覧"]], exp.sample || "sheets", (v) => { exp.sample = v; }),
        button("ひな形の見本を作る", () => run("ひな形の見本を作っています", async () => {
          const rel = await api().MakeSample(exp.sample || "sheets");
          exp.sampleMsg = `${rel} を作りました。ひな形のフォルダにあるひな形は、すべて使います（ひな形 1 つにつき、納品用シートが 1 つ出ます）。見本を直して使うか、要らなければ消してください。書き方は使い方の「納品用シートのひな形」にあります。`;
          exp.sampleFile = rel;
        }), { id: "make-sample" }),
        tip("見出し・罫線・色の付いたひな形を templates フォルダに作ります。機器の基本・インタフェース・スタティック経路の欄があり、そのまま「納品用シートを出す」で出せます。自社の書式に合わせて直して使います。改版履歴の欄は {{#rows revisions}} で書けます（使い方の「改版履歴」）"))),
      exp.sampleMsg ? h("div", { class: "box info", id: "sample-msg" }, exp.sampleMsg,
        h("div", { class: "row" }, button("見本を開く", () => show(exp.sampleFile)), button("ひな形のフォルダを開く", () => show("templates")))) : null,
      exp.view ? h("div", { id: "export-result" },
        h("p", null, exp.view.summary),
        boxes("warn", exp.view.notes),
        boxes("warn", exp.view.problems),
        h("div", { class: "row" },
          exp.view.files.map((f, i, all) => {
            // The button tells what opens the file; the name is in the tip.
            const word = (x) => (/\.html?$/i.test(x) ? "ブラウザで開く" : /\.xls[xm]?$/i.test(x) ? "Excel で開く" : "開く");
            const same = all.filter((x) => word(x) === word(f));
            const name = f.slice(f.lastIndexOf("/") + 1);
            return button(word(f) + (same.length > 1 ? `（${same.indexOf(f) + 1}）` : ""), () => show(f), { title: name, "data-tip": name, "data-file": name });
          }),
          exp.view.dir ? button("出力フォルダを開く", () => show(exp.view.dir)) : null)) : null);
    return [h("h1", null, "納品物"), deliverCard];
  }

  // ---- 納品一式 (spec 13.6, 13.7) ----

  function openDelivery() {
    const exp = st.exp;
    run("納品一式の準備をしています", async () => {
      const p = await api().DeliveryPlan();
      exp.plan = p;
      exp.done = null;
      exp.rev = { on: p.revisions.length > 0, version: p.nextVersion, summary: p.summary, by: p.by || "" };
      st.jump = "delivery";
    });
  }

  function deliveryPart() {
    const exp = st.exp;
    const p = exp.plan;
    if (exp.done) {
      const d = exp.done;
      return h("div", { class: "box info", id: "delivery-done" }, button("閉じる", () => { exp.done = null; render(); }, { class: "link close" }), d.summary,
        d.notes.length ? "\n" + d.notes.join("\n") : "",
        h("div", { class: "row" }, button("納品一式のフォルダを開く", () => show(d.dir)), button("zip のあるフォルダを開く", () => show(d.dir.slice(0, d.dir.lastIndexOf("/"))))));
    }
    if (!p) return null;
    if (!p.ready) {
      return h("div", { class: "box warn", id: "delivery" }, button("閉じる", () => { exp.plan = null; render(); }, { class: "link close" }), "納品一式は、まだ作れません: " + p.why);
    }
    const r = exp.rev;
    const left = p.known ? p.errors + p.warnings : 0;
    const make = async () => {
      if (r.on && !r.version.trim()) { fail("改版履歴に残すときは、版を書いてください", "rev-version"); return; }
      if (left > 0 && !(await ask("未承認の指摘を残して作る", `未承認の指摘が ${left} 件あります（エラー ${p.errors}・警告 ${p.warnings}）。作ると、未承認の指摘が残っていることを書いたファイルを入れます。それでも納品一式を作りますか。`, "それでも作る"))) return;
      run("納品一式を作っています", async () => {
        exp.done = await api().MakeDelivery(exp.mask === "mask", left > 0, r.on ? r.version.trim() : "", r.on ? r.summary : "", r.on ? r.by : "");
        exp.plan = null;
        st.home = await api().Home();
        st.jump = "delivery-done";
      });
    };
    return h("div", { class: "card", id: "delivery" },
      h("h3", null, "納品一式を作る"),
      h("p", { id: "delivery-plan" }, `もとにする生成: ${p.when}（機器 ${p.devices || p.configs} 台・コンフィグ ${p.configs} 台）。`),
      p.left ? h("div", { class: "box warn one", id: "delivery-left" }, p.left + "が残っています。このまま作ると、残っていることを書いた印のファイルが納品一式に入ります。")
        : p.known && left ? h("div", { class: "box warn one", id: "delivery-left" }, `未承認の指摘が ${left} 件あります（エラー ${p.errors}・警告 ${p.warnings}）。このまま作ると、残っていることを書いた印のファイルが納品一式に入ります。`)
          : p.known ? h("p", { class: "dim small" }, "未承認の指摘はありません。") : null,
      p.bookNotes && !(p.left || "").includes("注意") ? h("div", { class: "box warn one", id: "delivery-notes" }, `パラメータブックの注意 ${p.bookNotes} 件`) : null,
      h("div", { class: "row" },
        h("label", null, h("input", { type: "checkbox", id: "rev-on", checked: r.on, onchange: (e) => { r.on = e.target.checked; render(); } }), " 改版履歴に残す"),
        tip("改版履歴（版・日付・変更内容・作った人）を案件に残し、納品用シートのひな形に {{#rows revisions}} や {{ revision.version }} を書いたときに出します。使わない案件では外したままにします。")),
      r.on ? [
        h("div", { class: "row" }, h("span", null, "版"), h("input", { type: "text", id: "rev-version", value: r.version, oninput: (e) => { r.version = e.target.value; } }),
          h("span", null, "作った人"), h("input", { type: "text", id: "rev-by", value: r.by, oninput: (e) => { r.by = e.target.value; } })),
        h("div", { class: "row" }, h("span", null, "変更内容"), h("input", { type: "text", id: "rev-summary", class: "wide-input", value: r.summary, oninput: (e) => { r.summary = e.target.value; } })),
        p.revisions.length ? h("p", { class: "dim small" }, "これまでの版: " + p.revisions.map((x) => `${x.version}（${x.date}）`).join("、")) : null,
      ] : null,
      h("div", { class: "row" },
        button("この内容で作る", make, { class: "primary", id: "delivery-go" }),
        button("キャンセル", () => { exp.plan = null; render(); })));
  }

  // ---- 取り込み ----

  // importRun imports a side and shows what it gave on the screen of the
  // import.
  function importRun(s) {
    const im = st.imp;
    return run(`${SRC[s]}を取り込んでいます`, async () => {
      im.views[s] = await api().Import(s);
      delete im.lines[s];
      im.tab[s] = "files";
      // The files may have changed: the unhandled lines are read anew.
      delete st.jdg.views[s];
      delete st.jdg.changed[s];
      imported();
    }, true);
  }

  // imported drops what the screens read before an import: the mapping, the
  // table of the devices, the table of the ports and the devices of the
  // extra configurations are read anew when their screens are come to (spec
  // 14.30.2). What is written there and not saved stays.
  function imported() {
    const mp = st.map;
    mp.view = null;
    if (mp.dform && !Object.keys(mp.dform.pend).length) mp.dform = null;
    if (mp.link && !linkPendN(mp.link)) mp.link = null;
    mp.linkErr = "";
    st.xtra.places = null;
    st.dlt.view = null;
  }

  // importIfStale imports the side of the screen of the import when its
  // files changed since the last import (spec 14.19.3): nobody has to press
  // the button for files that were just put.
  async function importIfStale() {
    if (busy || !st.cas || st.page !== "import") return;
    const s = st.imp.source;
    let stale = false;
    try {
      stale = await api().ImportStale(s);
    } catch (e) {
      return; // the button is still there
    }
    if (stale && st.page === "import" && st.imp.source === s) await importRun(s);
  }

  function importPage() {
    const im = st.imp;
    const s = im.source;
    const v = im.views[s];
    const doImport = () => importRun(s);
    const toJudge = () => { st.jdg.source = s; go("judge"); };
    const out = [
      h("h1", null, "取り込み"),
      h("div", { class: "row" },
        seg([["old", "旧コンフィグ"], ["new", "新コンフィグ"]], s, (x) => { im.source = x; render(); importIfStale(); }),
        // Blue when it is the next thing to do, or when nothing was imported
        // and no next step is told (one blue button a screen; spec 14.48).
        button(v ? "取り込み直す" : "取り込む", doImport, { class: isNext("import-run") || (!v && !st.next) ? "primary" : null, id: "import-run",
          title: v ? "置いてあるファイルを読み直して、結果を出し直します" : "置いてあるファイルを読んで、結果を出します" }),
        button(`${SRC[s]}のフォルダを開く`, () => show("input/" + s))),
      dropZone(s),
      h("p", { class: "dim" }, s === "old"
        ? ["旧コンフィグを読んで、パラメータブックを作ります。", tip("取り込みレポートを書き、パラメータブックの新旧対照表（機器）・新旧対照表（ポート）に、足りない行を足します。画面では、秘密の列の値をいつも伏せて出します。")]
        : ["手で書いた新コンフィグがあるときだけ使います。", tip("読んだ結果は、旧コンフィグやパラメータブックとの比較、新旧対照表（ポート）の新 IF 名の案、「新コンフィグからパラメータブックを作る」に使えます。取り込みレポートを書きます。画面では、秘密の列の値をいつも伏せて出します。")]),
    ];
    if (!v) {
      // Nothing imported yet: what to do to see a result (spec 14.48).
      const n = st.home ? (s === "old" ? st.home.old : st.home.new) : null;
      out.push(h("p", { class: "dim", id: "import-empty" }, n === 0
        ? `${SRC[s]}のファイルがまだありません。上の枠にコンフィグ（テキスト。端末ログでも可）を落とすか、「ファイルを足す」で選んでください。`
        : `まだ取り込みの結果を出していません。「取り込む」を押すと、置いてある${SRC[s]}を読んで、結果をここに出します。`));
      return out;
    }

    out.push(
      h("h2", null, v.title),
      (v.messages || []).map((x) => h("p", { class: "dim small import-msg" }, x)),
      st.jdg.changed[s] ? h("div", { class: "box warn", id: "judged-since" }, "この取り込みの後に、読めなかった行の判定を変えました。下の数と取り込みレポートは、取り込み直すと新しくなります。") : null,
      importSummary(v),
      boxes("warn", v.notes.filter((x) => !REPORT_NOTE.test(x))),
      h("div", { class: "row" },
        // In a migration, the mapping comes next (spec 14.18.6, 14.26.3); the
        // lines not read are judged after it.
        s === "old" && (!st.cas || st.cas.kind !== "新規") ? button(goLabel("mapping"), () => goStep("mapping", ""), { id: "import-next" }) : null,
        button("レポートを Excel で開く", () => show(v.report.xlsx)),
        button("レポートをブラウザで開く", () => show(v.report.html)),
        v.files.some((f) => f.unknown) ? button("読めなかった行に判定を付ける", toJudge) : null,
        s === "new" ? button("新コンフィグからパラメータブックを作る", () => makeBook("new", false)) : null),
      st.map.book && st.map.book.from === "new" && s === "new" ? bookResult(st.map.book) : null,
      needPacks(s, v), needFiles(s, v));

    // Only the files and their lines stay here (spec 14.26.4): the lines
    // not read and the mapping have their own screens. Folded unless a file
    // was not imported or a file's lines are open.
    const lv = im.lines[s];
    const notes = v.tables.map((t, i) => [t, i]).filter(([t]) => t.name === "注意" && t.rows.length);
    let tab = im.tab[s] || "files";
    if (tab === "lines" && !lv) tab = "files";
    if (tab.startsWith("t") && !notes.some(([, i]) => "t" + i === tab)) tab = "files";
    const tabs = [["files", `ファイル（${v.files.length}）`]];
    notes.forEach(([t, i]) => tabs.push(["t" + i, `${t.name}（${t.rows.length}）`]));
    if (lv) tabs.push(["lines", `行: ${lv.view.path}`]);
    let body = null;
    if (tab === "files") body = filesTable(s, v);
    else if (tab === "lines") body = linesView(s, lv);
    else body = tableView(v.tables[Number(tab.slice(1))], { id: `import/${s}/notes` });
    const key = "import-files-" + s;
    const forced = !!lv || v.files.some((f) => !f.imported);
    const open = forced || !!st.folds[key];
    // Opened by the tool (a file was not imported, the lines of a file are
    // shown): only what a person opened is remembered (spec 14.30.2).
    out.push(h("details", { class: "fold-menu", id: "import-files", open, ontoggle: (e) => { if (!forced) st.folds[key] = e.target.open; } },
      h("summary", null, `取り込んだファイルと行を見る（${v.files.length} ファイル）`),
      h("div", { class: "row", id: "tabs" }, seg(tabs, tab, (x) => { im.tab[s] = x; render(); })),
      body));
    return out;
  }

  // The notes of a report on how to read it: on the screen they wait in the
  // fold of the numbers (spec 14.26.2).
  const REPORT_NOTE = /^(書き換えの区分のうち|秘密の列に入った値は)/;

  // importSummary is the outcome of an import in one sentence; every number
  // and the notes of the report are folded under it (spec 14.26.1).
  function importSummary(v) {
    const n = (label) => {
      const p = v.counts.find((x) => x.label === label);
      return p ? Number(String(p.value).replace(/[^0-9]/g, "")) || 0 : 0;
    };
    const has = (label) => v.counts.some((x) => x.label === label);
    const ignored = v.counts.filter((x) => x.label.startsWith("無視")).reduce((a, x) => a + (Number(String(x.value).replace(/[^0-9]/g, "")) || 0), 0);
    const warnN = (text, value) => h("b", { class: value ? "warn-n" : null }, text);
    const bad = n("取り込めなかったファイル");
    const unknown = n("読めなかった行");
    const open = n("うち未判定（M-401）"), hold = n("うち保留（M-401）");
    const line = h("p", { class: "import-sum", id: "import-sum" },
      `${n("ファイル")} ファイルを取り込みました`,
      bad ? ["（", warnN(`取り込めなかったファイル ${bad}`, bad), "）"] : "",
      `。全 ${n("全行")} 行のうち、取り込み済み ${n("取り込み済み")} 行・無視 ${ignored} 行・読めなかった行 ${unknown} 行`,
      has("うち未判定（M-401）") ? ["（", warnN(`未判定 ${open}`, open), "・", warnN(`保留 ${hold}`, hold), "）"] : "",
      "。");
    const reportNotes = v.notes.filter((x) => REPORT_NOTE.test(x));
    return [line, h("details", { class: "fold-menu", id: "import-more", open: !!st.folds["import-more"], ontoggle: (e) => { st.folds["import-more"] = e.target.open; } },
      h("summary", null, "数の内訳・レポートの注意"),
      counts(v.counts),
      reportNotes.length ? h("div", { class: "dim small" }, reportNotes.map((x) => h("p", null, x))) : null)];
  }

  // needPacks lists the files whose vendor a person has to choose.
  function needPacks(s, v) {
    const list = v.files.filter((f) => f.needsPack);
    if (!list.length) return null;
    const im = st.imp;
    return h("div", { class: "box warn" },
      h("div", null, "メーカーを自動で決められないファイルがあります。ファイルごとにメーカーパックを選んで「このパックで読む」を押してください（選んだ結果は案件に残ります）。"),
      list.map((f) => {
        const key = s + "/" + f.path;
        const first = f.candidates.length ? f.candidates[0].pack : v.packs.length ? v.packs[0].id : "";
        if (!im.pick[key]) im.pick[key] = first;
        const choose = () => run(`${f.path} を読み直しています`, async () => {
          im.views[s] = await api().ChoosePack(s, f.path, im.pick[key]);
          delete im.lines[s];
          imported();
        }, true);
        return h("div", { class: "row" },
          h("span", { class: "path" }, f.path),
          h("span", { class: "dim small" }, f.candidates.some((c) => c.score > 0) ? "近いパック: " + f.candidates.filter((c) => c.score > 0).map((c) => c.pack).join("、") : ""),
          select(v.packs.map((p) => [p.id, p.title ? `${p.title}（${p.id} ${p.version}）` : `${p.id} ${p.version}`]), im.pick[key], (x) => { im.pick[key] = x; }),
          button("このパックで読む", choose));
      }));
  }

  // needFiles lists the host names that two or more files have: a person
  // chooses the file to take (and can choose again later).
  function needFiles(s, v) {
    const groups = new Map();
    for (const f of v.files) {
      if (!f.same || f.same.length < 2) continue;
      if (!groups.has(f.device)) groups.set(f.device, { device: f.device, files: f.same, open: false, used: "" });
      const g = groups.get(f.device);
      if (f.needsFile) g.open = true;
      if (f.imported) g.used = f.path;
    }
    if (!groups.size) return null;
    const im = st.imp;
    const list = [...groups.values()];
    const open = list.some((g) => g.open);
    return h("div", { class: open ? "box warn" : "box" },
      h("div", null, open
        ? "同じホスト名のファイルが 2 つ以上あります。どれを取り込むか選んでください（選ぶまで、そのホスト名はどれも取り込みません。選んだ結果は案件に残ります）。"
        : "同じホスト名のファイルがあります。取り込むファイルは選んであります（選び直せます）。"),
      list.map((g) => {
        const key = s + "/use/" + g.device;
        if (!im.pick[key] || !g.files.includes(im.pick[key])) im.pick[key] = g.used || g.files[0];
        const choose = () => run(`${g.device} のファイルを選んでいます`, async () => {
          im.views[s] = await api().ChooseFile(s, im.pick[key]);
          delete im.lines[s];
          imported();
        }, true);
        return h("div", { class: "row" },
          h("span", { class: "path" }, g.device),
          select(g.files.map((p) => [p, p + (p === g.used ? "（今これを取り込んでいます）" : "")]), im.pick[key], (x) => { im.pick[key] = x; }),
          button("このファイルを取り込む", choose));
      }));
  }

  function filesTable(s, v) {
    const im = st.imp;
    const files = im.onlyBad ? v.files.filter((f) => f.mark) : v.files;
    // What a person looks at first; the rest comes with 列の表示 (spec
    // 14.30.5). 使った出力 is the command of a terminal log whose output was
    // taken (empty for a file that is a configuration: the column is then
    // not drawn).
    const header = ["ファイル", "機器", "注意", "読めなかった行", "うち未判定・保留", "取り込み率", "パック", "ログから読んだ出力", "全行", "取り込み済み", "無視", "コメント・空行"];
    if (s === "old") header.push("新ホスト名");
    const t = { name: "ファイル", lead: "", header, code: [], whole: [1, 6], marks: files.map((f) => f.mark), rows: files.map((f) => {
      const pack = f.pack ? `${f.pack} ${f.version}${f.chosen ? "（人が選んだ）" : ""}` : "";
      const told = f.err ? [f.err] : f.left ? [f.left] : f.warnings.concat(f.notes);
      const row = [f.path, f.device, told.join(" / ")];
      if (f.imported) row.push(String(f.unknown), String(f.open), f.ratio, pack, f.logCommand || "", String(f.total), String(f.taken), String(f.ignored), String(f.blank));
      else row.push("", "", "", pack, "", "", "", "", "");
      if (s === "old") row.push(f.newHost);
      return row;
    }) };
    const pick = (i) => {
      const f = files[i];
      if (!f.imported) {
        fail(f.left ? `${f.path}: ${f.left}` : `${f.path} は取り込めていません: ${f.err}`);
        return;
      }
      run(`${f.path} の行を読んでいます`, async () => {
        im.lines[s] = { view: await api().Lines(s, f.path), only: false, shown: LINES, sel: -1 };
        im.tab[s] = "lines";
        st.jump = "tabs"; // the lines need the height of the window
      });
    };
    return h("div", null,
      h("div", { class: "row" },
        h("label", null, h("input", { type: "checkbox", checked: im.onlyBad, onchange: (e) => { im.onlyBad = e.target.checked; render(); } }), " 注意がある機器だけ"),
        h("span", { class: "dim small" }, "表の行を押すと、そのファイルの 1 行ずつの扱い（取り込み済み・無視・読めなかった）を見られます。")),
      tableView(t, { id: `import/${s}/files/${im.onlyBad}`, onPick: pick, files: ["ファイル"], clip: ["注意"],
        hide: ["全行", "取り込み済み", "無視", "コメント・空行", "新ホスト名"] }));
  }

  // linesView draws the lines of a file: grey for an ignored line, red for
  // an unhandled one (yellow once it is judged), and what a line became
  // beside it.
  function linesView(s, lv) {
    const v = lv.view;
    const list = h("div", { class: "lines-list" });
    const side = h("div", { class: "lines-side" });
    const note = h("span", { class: "dim small" });
    const more = button("さらに表示", () => { lv.shown += LINES; fill(); });
    const unknown = v.lines.filter((l) => l.state === "unknown").length;
    const open = v.lines.filter((l) => l.open).length;

    function detail(l) {
      side.textContent = "";
      if (!l) {
        side.appendChild(h("p", { class: "dim" }, "左の行を押すと、その行がどう扱われたか（パラメータブックのどこに入ったか・なぜ読めなかったか）を出します。"));
        return;
      }
      add(side, [h("dl", null,
        h("dt", null, "行番号"), h("dd", null, String(l.no)),
        h("dt", null, "状態"), h("dd", null, h("span", { class: "tag " + l.state }, l.word)),
        l.judged ? [h("dt", null, "判定"), h("dd", null,
          h("span", { class: cls("tag", l.open ? "unknown" : "judged") }, l.judged), " ",
          button("このまとまりを見る", () => openJudge(s, l.group), { class: "link" }))] : null,
        l.reason ? [h("dt", null, "理由"), h("dd", null, l.reason)] : null,
        l.made.length ? [h("dt", null, "パラメータブックに入った先と値"), // 「機器 / ホスト名 = rt-a01」: where and the value on one line (spec 14.31.1).
          l.made.map((m) => h("dd", { class: "made" }, m.where, m.value ? [" = ", h("span", { class: "code" }, m.value)] : null))] : null,
        h("dt", null, "行の内容"), h("dd", { class: "code" }, l.text)),
        // The id of the pack's rule is for the one who fixes the pack: folded
        // away, the line is told by where it went (spec 14.47).
        l.rule ? h("details", { class: "others", id: "line-rule" }, h("summary", null, "パックを直す人へ"),
          h("p", { class: "small" }, "この行に当たったパックの規則: ", h("span", { class: "code" }, l.rule))) : null]);
    }

    function fill() {
      const hit = lv.only ? v.lines.filter((l) => l.state === "unknown") : v.lines;
      list.textContent = "";
      for (const l of hit.slice(0, lv.shown)) {
        const row = h("div", { class: cls("line", l.state, l.state === "unknown" && !l.open && "judged", lv.sel === l.no && "sel") },
          h("span", { class: "no" }, String(l.no)), h("span", { class: "tx" }, l.text));
        row.addEventListener("click", () => {
          const old = list.querySelector(".line.sel");
          if (old) old.classList.remove("sel");
          row.classList.add("sel");
          lv.sel = l.no;
          detail(l);
        });
        list.appendChild(row);
      }
      if (!hit.length) list.appendChild(h("div", { class: "empty" }, lv.only ? "読めなかった行はありません" : "行がありません"));
      // The line that was picked is not among the lines shown any more: the
      // side does not go on telling of a line that is not seen (spec 14.31.1).
      if (lv.sel >= 0 && !hit.slice(0, lv.shown).some((l) => l.no === lv.sel)) {
        lv.sel = -1;
        detail(null);
      }
      note.textContent = hit.length > lv.shown ? `${hit.length} 行のうち ${lv.shown} 行を出しています` : `${hit.length} 行`;
      more.hidden = hit.length <= lv.shown;
    }

    fill();
    detail(v.lines.find((l) => l.no === lv.sel));
    return h("div", null,
      h("div", { class: "row" },
        h("span", null, `${v.path}（機器 ${v.device || "不明"}）　読めなかった行 ${unknown} 行（うち未判定・保留 ${open} 行）`),
        h("label", null, h("input", { type: "checkbox", checked: lv.only, onchange: (e) => { lv.only = e.target.checked; lv.shown = LINES; fill(); } }), " 読めなかった行だけ"),
        note, more),
      h("div", { class: "lines" }, list, side));
  }

  // ---- 読めなかった行 ----

  const VERDICTS = [["manual", "追加コンフィグで書く"], ["not_needed", "要らない"], ["hold", "保留"]];

  function loadJudge() {
    const s = st.jdg.source;
    run(`${SRC[s]}を読んでいます`, async () => {
      showJudge(s, await api().Unhandled(s));
    }, true);
  }

  // showJudge takes the judgments of a side and keeps what was picked, if it
  // is still there.
  function showJudge(s, v) {
    const jd = st.jdg;
    jd.views[s] = v;
    if (jd.by == null || !jd.by.trim()) jd.by = v.by;
    if (!v.groups.some((g) => g.id === jd.sel[s])) jd.sel[s] = "";
  }

  // openJudge shows the group an unhandled line is in.
  function openJudge(s, group) {
    const jd = st.jdg;
    run(`${SRC[s]}を読んでいます`, async () => {
      const v = await api().Unhandled(s);
      jd.source = s;
      showJudge(s, v);
      if (v.groups.some((g) => g.id === group)) {
        if (jd.sel[s] !== group) pickGroup(s, group);
        jd.only = false;
      }
      st.page = "judge";
    }, true);
  }

  // pickGroup picks a group: what was filled in for the one before goes.
  function pickGroup(s, id) {
    const jd = st.jdg;
    jd.sel[s] = id;
    jd.scope = "all";
    jd.picked = {};
    jd.reason = "";
  }

  // carryPart is the report of the unhandled lines that may leave the site:
  // the values and the names hidden.
  function carryPart(jd, s) {
    const c = jd.carry[s];
    const go = () => run("持ち出し用レポートを作っています", async () => {
      jd.carry[s] = await api().CarryOut(s);
      st.jump = "carry-result";
    }, true);
    const out = [h("div", { class: "row" },
      button("持ち出し用レポートを出す", go, { id: "carry-run" }),
      h("span", { class: "dim small" }, "メーカーパックを直す人に渡すためのものです。値と名前を伏せた文面だけを書きます（案件・機器・ファイルの名前は入りません）。"))];
    if (!c) return out;
    out.push(h("div", { id: "carry-result" },
      h("p", { class: "import-sum", id: "carry-sum" }, c.summary),
      (c.notes || []).filter((x) => !HOWTO_NOTE.test(x)).map((x) => h("div", { class: "box warn one" }, x)),
      h("div", { class: "row" },
        button("レポートを Excel で開く", () => show(c.report.xlsx)),
        button("レポートをブラウザで開く", () => show(c.report.html)),
        (c.notes || []).some((x) => HOWTO_NOTE.test(x)) ? tip((c.notes || []).filter((x) => HOWTO_NOTE.test(x)).join("\n")) : null),
      c.hidden.rows.length ? [
        h("h3", null, `名前として伏せた語（${c.hidden.rows.length}）`),
        lead("この一覧は現場の語です。レポートには書いていません（人に渡さないでください）。コマンドの語が伏せられていたら、案件フォルダの project.yaml の export.keep_words（伏せない語）に足して、もう一度「持ち出し用レポートを出す」を押します。", "dim small"),
        tableView(c.hidden, { id: "carry/hidden/" + s }),
      ] : null));
    return out;
  }

  function judgePage() {
    const jd = st.jdg;
    const s = jd.source;
    const v = jd.views[s];
    const out = [
      h("h1", null, "読めなかった行"),
      h("div", { class: "row" },
        seg([["old", "旧コンフィグ"], ["new", "新コンフィグ"]], s, (x) => {
          jd.source = x;
          if (jd.views[x]) render();
          else loadJudge();
        }),
        button(v ? "読み直す" : "読み込む", loadJudge, { class: v ? null : "primary", title: "置いてあるコンフィグから、読めなかった行を数え直します" }),
        // Few lines over the table (spec 14.31.1): the sentence beside the
        // buttons, no second title, the hint of the boxes in a tip.
        h("span", { class: "dim" }, "パックが読めなかった行を、似た行ごとにまとめて出しています。表の行を押して、判定を付けます。",
        tip("どの規則にも当たらなかった行を、数字・アドレスなどを印に置き換えた文面ごとにまとめています。まとまりごとに「追加コンフィグで書く」「要らない」「保留」のどれかを付けます。判定は案件に残り、同じまとまりの行には、次の取り込みでも当たります。\n読めなかった行は、どの値が秘密かをツールが見分けられないため、文面をそのまま出します。"))),
    ];
    if (!v) return out;

    // Narrowed by words and by memo lines (spec 14.19.8): what is left can
    // be judged at once.
    const q = (jd.q || "").trim().toLowerCase();
    // The group being shown goes too when the filter leaves it out (spec
    // 14.46.3): the narrowed list holds only what the filter asks for.
    const list = v.groups.filter((g) => (!jd.only || g.open)
      && (!q || (g.shape + "\n" + g.path + "\n" + g.example.text).toLowerCase().includes(q))
      && (!jd.memo || memoLike(g)));
    // A row without a judgment is white with a tag: red is for errors
    // (spec 14.30.5).
    const t = {
      name: "まとまり", lead: "", code: [1, 2], whole: [3, 4, 5], marks: list.map(() => ""),
      header: ["判定", "読めなかった行（似た行のまとまり）", "親の行", "台数", "行数", "ID"],
      rows: list.map((g) => [g.verdict, g.shape, g.path, String(g.devices.length), g.below ? `${g.heads}（下に ${g.below}）` : String(g.heads), g.id]),
    };
    const verdictCell = (c, i, x) => (c === 0 ? h("span", { class: cls("tag", list[i].open ? "todo" : "taken") }, x) : undefined);
    const pane = findingPane("judge", () => { jd.sel[s] = ""; render(); });
    const detail = (g) => pane.show(g ? judgeDetail(s, g) : null);
    const pick = (i, tr) => {
      const old = tr.parentNode.querySelector("tr.sel");
      if (old) old.classList.remove("sel");
      tr.classList.add("sel");
      if (jd.sel[s] !== list[i].id) pickGroup(s, list[i].id);
      detail(list[i]);
    };
    const sel = list.findIndex((g) => g.id === jd.sel[s]);
    if (sel < 0) jd.sel[s] = "";
    detail(list[sel]);
    // Groups picked with the boxes and judged together (spec 14.23.5).
    const P = (jd.pickIds = jd.pickIds || {})[s] = (jd.pickIds[s] || {});
    for (const k of Object.keys(P)) if (!list.some((g) => g.id === k)) delete P[k];
    const bar = h("div", { class: "approve judge-pick-bar", id: "judge-pick-bar" });
    const m = jd.many;
    const drawBar = () => {
      const ids = Object.keys(P);
      bar.textContent = "";
      bar.hidden = !ids.length;
      if (!ids.length) return;
      const lines = list.filter((g) => P[g.id]).reduce((n, g) => n + g.heads + g.below, 0);
      add(bar, [
        h("div", { class: "row" },
          h("b", null, `${ids.length} 個（${lines} 行）を選んでいます`),
          seg(VERDICTS, m.verdict, (x) => { m.verdict = x; drawBar(); }),
          h("input", { type: "text", id: "judge-pick-reason", value: m.reason, placeholder: "理由（書かなくてもよい）", oninput: (e) => { m.reason = e.target.value; } }),
          button(`選んだ ${ids.length} 個に付ける`, () => run("判定をまとめて付けています", async () => {
            showJudge(s, await api().JudgeMany(s, ids, m.verdict, m.reason, jd.by || ""));
            jd.pickIds[s] = {};
            if (st.imp.views[s]) jd.changed[s] = true;
            delete st.imp.lines[s];
            if (st.imp.tab[s] === "lines") st.imp.tab[s] = "files";
          }, true), { class: "primary", id: "judge-pick-go" }),
          button("選択を外す", () => { jd.pickIds[s] = {}; render(); }, { class: "link" })),
        h("p", { class: "dim small" }, "全機器に付けます。機器を指定した判定は、そのまま残ります。")]);
    };
    drawBar();
    const checks = { can: () => true, id: (i) => list[i].id, on: (i) => !!P[list[i].id], set: (i, on) => { if (on) P[list[i].id] = true; else delete P[list[i].id]; }, changed: drawBar };
    afterDraw.push(() => {
      const tr = document.querySelector("#judge tr.sel");
      const wrap = tr && tr.closest(".table-wrap");
      if (wrap) wrap.scrollTop = Math.max(0, tr.offsetTop - wrap.clientHeight / 2);
    });
    out.push(
      tell(v, "message"),
      sumPart("judge-sum", v.counts, v.notes, 1, "未判定の行はありません。"),
      h("div", { class: "row" },
        h("label", null, h("input", { type: "checkbox", checked: jd.only, onchange: (e) => { jd.only = e.target.checked; render(); } }), " 未判定と保留だけ"),
        h("label", null, h("input", { type: "checkbox", id: "judge-memo", checked: jd.memo, onchange: (e) => { jd.memo = e.target.checked; render(); } }), " メモらしい行だけ"),
        tip("日本語などの文字（※・■・【 などの印も）を含む行と、# で始まる行・==== や ---- のような区切りの行です。Excel のコンフィグに混ざったメモの行は、ここで絞ってまとめて「要らない」にできます。"),
        h("input", { type: "search", id: "judge-q", placeholder: "文字で絞る（行・親の行・例）", value: jd.q || "", oninput: (e) => { if (e.isComposing) return; jd.q = e.target.value; render(); },
          oncompositionend: (e) => { jd.q = e.target.value; render(); } }),
        h("span", { class: "dim small", id: "judge-shown" }, v.groups.length
          ? `まとまり ${v.groups.length} 個のうち ${list.length} 個を出しています（未判定・保留 ${v.groups.filter((g) => g.open).length} 個）`
          : "読めなかった行はありません。"),
        list.length ? h("span", { class: "tip", tabindex: "0", id: "judge-pick-hint", "data-tip": "左の □ で選ぶと、まとめて判定を付けられます。" }, "ⓘ") : null),
      list.length ? bar : null,
      pane.wrap(tableView(t, { id: `judge/${s}/${jd.only}`, onPick: pick, selected: sel, checks, noFilter: true, hide: ["ID"], cell: verdictCell, empty: v.groups.length ? "絞り込みに当てはまるまとまりはありません（上のチェックや文字の絞り込みを外すと出ます）" : "読めなかった行はありません" })),
      list.length > 1 ? judgeManyBox(s, list) : null,
      // For the people who mend the packs, under the work (spec 14.18.8).
      h("details", { class: "fold-menu", id: "carry-fold", open: !!(st.folds["carry-fold"] || jd.carry[s]), ontoggle: (e) => { if (!jd.carry[s]) st.folds["carry-fold"] = e.target.open; } },
        h("summary", null, "メーカーパックを直す人に渡すレポート（持ち出し用）"), carryPart(jd, s)));
    return out;
  }

  // memoLike tells a group whose lines look like notes rather than settings:
  // letters other than ASCII, or a mark that opens a note (spec 14.19.8).
  function memoLike(g) {
    const t = (g.example && g.example.text ? g.example.text : g.shape).trim();
    return /[^\x00-\x7f]/.test(g.shape + "\n" + t) || /^#/.test(t) || /^[=*\-_~]{3,}/.test(t);
  }

  // judgeManyBox judges every group the list shows (spec 14.19.8).
  function judgeManyBox(s, list) {
    const jd = st.jdg, m = jd.many;
    const lines = list.reduce((n, g) => n + g.heads + g.below, 0);
    const go = async () => {
      const word = VERDICTS.find((x) => x[0] === m.verdict)[1];
      if (!(await ask("判定をまとめて付ける", `表示しているまとまり ${list.length} 個（${lines} 行）の全機器に「${word}」を付けます。機器を指定した判定は、そのまま残ります。付けますか。`, "付ける"))) return;
      await run("判定をまとめて付けています", async () => {
        showJudge(s, await api().JudgeMany(s, list.map((g) => g.id), m.verdict, m.reason, jd.by || ""));
        if (st.imp.views[s]) jd.changed[s] = true;
        delete st.imp.lines[s];
        if (st.imp.tab[s] === "lines") st.imp.tab[s] = "files";
      }, true);
    };
    const btn = button(`表示している ${list.length} 個にまとめて付ける`, go, { class: "primary", id: "judge-many" });
    return h("details", { class: "fold-menu", id: "judge-many-fold", open: !!st.folds["judge-many-fold"], ontoggle: (e) => { st.folds["judge-many-fold"] = e.target.open; } },
      h("summary", null, `表示しているまとまり ${list.length} 個（${lines} 行）に、まとめて判定を付ける`),
      h("div", { class: "approve judge-form judge-many" },
        h("p", { class: "dim small" }, "上の「未判定と保留だけ」「メモらしい行だけ」と文字で絞ってから付けます。全機器に付けます。"),
        h("div", { class: "field" }, h("span", null, "判定"), seg(VERDICTS, m.verdict, (x) => { m.verdict = x; render(); })),
        h("div", { class: "field" }, h("span", null, "理由"),
          h("input", { type: "text", id: "judge-many-reason", value: m.reason, placeholder: "書かなくてもよい（例: Excel のメモの行）", oninput: (e) => { m.reason = e.target.value; } })),
        h("div", { class: "row" }, btn)));
  }

  function judgeDetail(s, g) {
    const jd = st.jdg;
    const lineText = (l) => `${l.no}: ${l.text}` + (l.below ? `　（下に ${l.below} 行）` : "");
    const example = [g.example.text].concat(g.exampleText);
    if (g.exampleMore) example.push(`…（ほか ${g.exampleMore} 行）`);
    const name = (d) => d.device || `（ホスト名なし: ${d.file}）`;
    const out = [h("dl", null,
      h("dt", null, "読めなかった行（似た行のまとまり）"), h("dd", { class: "code" }, g.shape),
      g.path ? [h("dt", null, "親の行（この行が入っている設定。外側から）"), h("dd", { class: "code" }, g.path)] : null,
      h("dt", null, "読んだメーカーパック"), h("dd", null, g.pack),
      h("dt", null, "判定"), h("dd", null, h("span", { class: cls("tag", g.open ? "unknown" : "judged") }, g.verdict)),
      g.reason ? [h("dt", null, "判定の理由"), h("dd", null, g.reason)] : null,
      g.by ? [h("dt", null, "判定した人"), h("dd", null, g.by)] : null,
      h("dt", null, `例（${g.exampleFile} の ${g.example.no} 行目から）`), h("dd", { class: "code" }, example.join("\n")))];
    // The lines of each device come last: there may be many of them.
    const perDevice = h("div", { class: "approve" },
      h("h2", null, `機器ごとの行（${g.devices.length} 台、${g.heads} 行${g.below ? `、その下に ${g.below} 行` : ""}）`),
      g.devices.map((d) => h("div", { class: "judge-dev" },
        h("div", null, h("b", null, name(d)), " ",
          h("span", { class: cls("tag", d.verdict && d.verdict !== "hold" ? "judged" : "unknown") }, d.word),
          d.verdict ? h("span", { class: "dim small" }, ` ${d.own ? "この機器への判定、" : ""}${d.by}、${when(d.at)}${d.reason ? "、理由: " + d.reason : ""}`) : null),
        h("div", { class: "code" }, d.heads.map(lineText).join("\n") + (d.more ? `\n…（ほか ${d.more} 行）` : "")),
        d.device ? h("div", { class: "row" }, button("この行で追加コンフィグの下書きを作る", () => draftExtra(s, g.id, d.device), { class: "small", "data-extra": d.device }),
          tip("この機器のこのまとまりの行（下の行もすべて）を、この機器の追加コンフィグの末尾に足した下書きを開きます。保存すると、この機器のこの行に「追加コンフィグで書く」を付けます")) : null)));

    const some = jd.scope === "some";
    const hosts = g.devices.filter((d) => d.device && jd.picked[d.device]).map((d) => d.device);
    const devices = some ? hosts.join(",") : "*";
    const put = button("判定を付ける", () => judgeGroup(s, g.id, devices, jd.verdict), { class: "primary" });
    const clear = button("判定を取り消す", async () => {
      const whose = some ? hosts.join("、") + " の" : "全機器への";
      if (await ask("判定を取り消す", `このまとまりの、${whose}判定を取り消しますか。`, "取り消す")) judgeGroup(s, g.id, devices, "none");
    });
    const check = () => {
      const nobody = some && !hosts.length;
      put.disabled = nobody;
      clear.disabled = nobody || !g.devices.some((d) => d.verdict);
    };
    check();
    out.push(h("div", { class: "approve judge-form" },
      h("h2", null, "判定を付ける"),
      lead("追加コンフィグで書く: 追加コンフィグに人が書きます。要らない: 新しい機器には要りません。保留: まだ決めません（未判定と同じく、残りに数えます）。", "dim small"),
      h("div", { class: "field" }, h("span", null, "範囲"),
        select([["all", "このまとまりの全機器"], ["some", "選んだ機器だけ"]], jd.scope, (x) => { jd.scope = x; render(); })),
      some ? h("div", { class: "judge-pick" }, g.devices.map((d) => h("label", null,
        h("input", { type: "checkbox", checked: !!jd.picked[d.device], disabled: !d.device, onclick: (e) => {
          rangePick(e, "judge-pick", g.devices.filter((y) => y.device).map((y) => y.device), d.device, e.target.checked, (x, on) => { jd.picked[x] = on; });
          render();
        } }),
        " " + name(d)))) : null,
      h("div", { class: "field" }, h("span", null, "判定"), seg(VERDICTS, jd.verdict, (x) => { jd.verdict = x; render(); })),
      h("div", { class: "field" }, h("span", null, "理由"),
        h("input", { type: "text", id: "judge-reason", value: jd.reason, placeholder: "書かなくてもよい", oninput: (e) => { jd.reason = e.target.value; } })),
      h("div", { class: "row" }, put, clear)));
    out.push(perDevice);
    // The id of the group is for the command line and for the one who
    // fixes the pack: folded away (spec 14.47).
    out.push(h("details", { class: "others", id: "judge-id" }, h("summary", null, "コマンドラインで判定を付ける人・パックを直す人へ"),
      h("p", { class: "small" }, "このまとまりの ID: ", h("span", { class: "code" }, g.id))));
    return out;
  }

  function judgeGroup(s, id, devices, verdict) {
    const jd = st.jdg;
    run(verdict === "none" ? "判定を取り消しています" : "判定を付けています", async () => {
      showJudge(s, await api().Judge(s, id, devices, verdict, jd.reason, jd.by || ""));
      jd.reason = "";
      // The import that is shown is older than the judgments now.
      if (st.imp.views[s]) jd.changed[s] = true;
      delete st.imp.lines[s];
      if (st.imp.tab[s] === "lines") st.imp.tab[s] = "files";
    }, true);
  }

  // ---- 追加コンフィグ ----

  function loadExtra() {
    run("追加コンフィグを読んでいます", async () => {
      st.xtra.places = await api().ExtraPlaces();
      st.page = "extra";
    }, true);
  }

  // xtraLeave asks before the text that is not saved goes.
  async function xtraLeave() {
    const x = st.xtra;
    if (!x.name || x.text === x.saved) return true;
    return ask("保存せずに閉じる", `${x.name} の保存していない変更は消えます。閉じますか。`, "保存せずに閉じる", true);
  }

  async function openExtra(name, isNew) {
    if (!(await xtraLeave())) return;
    const x = st.xtra;
    await run("追加コンフィグを読んでいます", async () => {
      const text = isNew ? "" : await api().ReadExtra(name);
      Object.assign(x, { name, text, saved: text, isNew: !!isNew, from: null, msg: "", notes: [] });
    });
  }

  // draftExtra opens the extra configuration of a device with the unhandled
  // lines of a group added at its end; nothing is written until it is saved.
  async function draftExtra(source, group, device) {
    if (!(await xtraLeave())) return;
    await run("追加コンフィグの下書きを作っています", async () => {
      const d = await api().DraftExtra(source, group, device);
      const x = st.xtra;
      x.places = await api().ExtraPlaces();
      const there = x.places.files.some((f) => f.name === d.name);
      Object.assign(x, { name: d.name, text: d.text, saved: there ? await api().ReadExtra(d.name) : "", isNew: !there,
        from: { source, group, device, by: st.jdg.by || "" }, notes: [],
        msg: `読めなかった行 ${d.lines} 行を、${d.name} の末尾に足しました（まだ保存していません）。メーカーの書き方に合っているかを見て、直してから保存してください。` });
      st.page = "extra";
    });
  }

  const POS_LINE = /^\{#\s*position:\s*(after|before)\s+(\S+)\s*#\}\s*$/;

  function extraPage() {
    const x = st.xtra;
    const pl = x.places;
    const out = [
      h("h1", null, "追加コンフィグ"),
      h("p", { class: "dim" }, "パックが書けない設定をここに書くと、生成したコンフィグに差し込みます。 ",
        tip("全機器・グループ・機器ごとに 1 ファイルです（案件フォルダの extra に置きます）。パラメータブックの値は {{ device.hostname }} のように書けます。\nファイル名の決まり:_all.j2（全機器）・@グループ名.j2（そのグループ）・ホスト名.j2（その機器）。当てる先を選べば、名前はツールが決めます。保存する前の中身は控えを取ります。")),
      h("div", { class: "row" }, button("読み直す", loadExtra), button("追加コンフィグのフォルダを開く", () => show("extra"))),
    ];
    if (!pl) return out;
    const kinds = [["device", "機器"], ["group", "グループ"], ["all", "全機器"]];
    const targets = x.kind === "device" ? pl.devices : x.kind === "group" ? pl.groups : [];
    if (x.kind !== "all" && !targets.includes(x.target)) x.target = targets[0] || "";
    const kindWord = { all: "全機器", group: "グループ", device: "機器" };
    const create = async () => {
      let name = "";
      try {
        name = await api().ExtraName(x.kind, x.target);
      } catch (e) {
        fail(errText(e));
        return;
      }
      openExtra(name, !pl.files.some((f) => f.name === name));
    };
    out.push(h("div", { class: "card" },
      h("h2", null, `ファイル（${pl.files.length}）`),
      pl.files.length ? h("div", { class: "table-wrap" }, h("table", null,
        h("thead", null, h("tr", null, h("th", null, "ファイル"), h("th", null, "当てる先"), h("th", null, ""))),
        h("tbody", null, pl.files.map((f) => h("tr", { class: f.name === x.name ? "sel" : null },
          h("td", { class: "code" }, f.name),
          h("td", null, `${kindWord[f.kind]}${f.target ? " " + f.target : ""}`, f.applies ? null : h("span", { class: "dim small" }, "（ブックのどの機器にも当たりません）")),
          h("td", null, button("開く", () => openExtra(f.name, false), { "data-open": f.name })))))))
        : h("p", { class: "dim" }, "追加コンフィグは、まだありません。下で当てる先を選んで「作る・開く」を押すと、書き始められます。"),
      h("div", { class: "row" },
        h("span", null, "当てる先を選んで作る（既にあれば開く）: "),
        select(kinds, x.kind, (v) => { x.kind = v; x.target = ""; render(); }),
        x.kind === "all" ? null : targets.length ? select(targets.map((t) => [t, t]), x.target, (v) => { x.target = v; })
          : h("span", { class: "dim" }, x.kind === "group" ? "（ブックの機器にグループがありません）" : "（ブックに機器がありません）"),
        button("作る・開く", create, { disabled: x.kind !== "all" && !x.target, id: "extra-new" }))));
    if (!x.name) return out;

    const lines = x.text.split("\n");
    const m = POS_LINE.exec(lines[0] || "");
    const pos = m ? `${m[1]}:${m[2]}` : "";
    const posOpts = [["", "コンフィグの末尾の手前（ふつうはこれ）"]];
    for (const id of pl.positions) posOpts.push([`after:${id}`, `${id} の後`], [`before:${id}`, `${id} の前`]);
    if (pos && !posOpts.some((o) => o[0] === pos)) posOpts.push([pos, `${m[2]} の${m[1] === "after" ? "後" : "前"}（どのパックにもありません）`]);
    const setPos = (v) => {
      // The text as it is now: typing does not draw the page again.
      const now = x.text.split("\n");
      const rest = POS_LINE.test(now[0] || "") ? now.slice(1) : now;
      x.text = (v ? [`{# position: ${v.replace(":", " ")} #}`].concat(rest) : rest).join("\n");
      render();
    };
    const save = () => run("追加コンフィグを保存しています", async () => {
      const r = await api().SaveExtra(x.name, x.text, x.from);
      x.saved = x.text;
      x.isNew = false;
      x.msg = r.message;
      x.notes = r.notes || [];
      if (x.from) {
        x.backTo = x.from.source; // a way back to the lines not read (spec 14.18.7)
        x.from = null;
        st.jdg.views = {}; // the judgments changed: read again when the screen opens
      }
      x.places = await api().ExtraPlaces();
    });
    const del = async () => {
      if (!(await ask("追加コンフィグを消す", `${x.name} を消します（控えを残すので、戻せます）。生成に使わなくなります。消しますか。`, "消す", true))) return;
      run("追加コンフィグを消しています", async () => {
        x.msg = await api().DeleteExtra(x.name);
        Object.assign(x, { name: "", text: "", saved: "", from: null, notes: [] });
        x.places = await api().ExtraPlaces();
      });
    };
    const dirty = h("span", { class: "dim small" }, "（保存していない変更があります）");
    dirty.hidden = x.text === x.saved;
    const ta = h("textarea", { class: "fill-text", spellcheck: "false", rows: "24", value: x.text, id: "extra-text",
      oninput: (e) => { x.text = e.target.value; dirty.hidden = x.text === x.saved; } });
    out.push(h("div", { class: "card", id: "extra-edit" },
      h("h2", null, x.name, x.isNew ? h("span", { class: "dim small" }, "（新しいファイル）") : null, " ", dirty),
      tell(x),
      x.backTo ? h("div", { class: "row" }, button("読めなかった行へ戻る", () => { st.jdg.source = x.backTo; x.backTo = ""; go("judge"); }, { class: "primary", id: "extra-back" })) : null,
      boxes("warn", x.notes),
      h("div", { class: "row" }, h("span", null, "差し込む位置: "), select(posOpts, pos, setPos),
        tip("生成したコンフィグのどこに差し込むかを選びます。選択肢の名前（system・interfaces・routing など）は、生成したコンフィグの並びの区切りです。選ぶと、ファイルの 1 行目に差し込む位置を書きます。迷ったら、そのままでかまいません")),
      ta,
      h("div", { class: "row" },
        button("保存", save, { class: "primary", id: "extra-save" }),
        x.isNew ? null : button("このファイルを消す", del, { id: "extra-delete" }),
        button("閉じる", async () => { if (await xtraLeave()) { Object.assign(x, { name: "", text: "", saved: "", from: null, msg: "", notes: [] }); render(); } }))));
    if (!x.name) return out;
    return out;
  }

  // ---- 新旧対照表 ----

  function loadMapping() {
    run("旧コンフィグとパラメータブックを読んでいます", async () => {
      st.mig.msg = "";
      st.map.view = await api().Mapping();
    }, true);
  }

  // proposeIfs makes the proposals of 新旧対照表（ポート） without a second import
  // (spec 14.10.2).
  function proposeIfs() {
    run("新旧対照表（ポート）の案を作っています", async () => {
      st.mig.msg = await api().ProposeIfs();
      st.map.view = await api().Mapping();
      if (st.map.link && !linkPendN(st.map.link)) st.map.link = null;
      st.map.tab = "ifs";
    }, true);
  }

  // openRedo shows the card that makes the proposals of 新旧対照表（ポート） again for
  // the new host names picked (spec 14.11.4).
  function openRedo(hosts) {
    const picked = {};
    for (const x of hosts) picked[x] = true;
    st.map.redo = { picked, view: null };
    st.map.tab = "ifs";
    st.map.pin = "ifs";
    if (st.page !== "mapping") go("mapping");
    else render();
  }

  function redoCard(v) {
    const rd = st.map.redo;
    const hosts = v.hosts || [];
    const chosen = () => hosts.filter((x) => rd.picked[x]);
    const look = (write) => run(write ? "新旧対照表（ポート）の案を作り直しています" : "作り直した案を作っています", async () => {
      const r = await api().RedoIfs(chosen(), write);
      if (write) {
        st.mig.msg = r.message;
        st.map.redo = null;
        st.map.view = await api().Mapping();
      if (st.map.link && !linkPendN(st.map.link)) st.map.link = null;
      } else rd.view = r;
    }, true);
    const all = hosts.length > 0 && hosts.every((x) => rd.picked[x]);
    const rv = rd.view;
    return h("div", { class: "card", id: "redo" },
      h("h2", null, "新旧対照表（ポート）の案を作り直す"),
      lead("選んだ機器の新旧対照表（ポート）の案を、今の新機種から作り直します。新 IF 名を、今の「新機種」・新コンフィグから決め直します。入れ替えるのは、根拠の入っている行（ツールの案のまま）と、新 IF 名が空の行です。根拠が空で新 IF 名のある行（人が書いた名前と -）は変えません。新しい案のない行は、新 IF 名と根拠を空にします。"),
      lead("Excel で新 IF 名を直したときは、根拠も空にしておくと、作り直しで上書きされません（画面の表で直したときは、保存で根拠を空にします）。下の一覧で、書く前に確かめられます。", "dim small"),
      h("div", { class: "row redo-hosts" },
        h("label", null, h("input", { type: "checkbox", checked: all, onchange: (e) => { for (const x of hosts) rd.picked[x] = e.target.checked; rd.view = null; render(); } }), " すべて"),
        hosts.map((x) => h("label", null, h("input", { type: "checkbox", checked: !!rd.picked[x], "data-host": x, onchange: (e) => { rd.picked[x] = e.target.checked; rd.view = null; render(); } }), " " + x))),
      h("div", { class: "row" },
        button("前と後を見る", () => look(false), { class: rv ? null : "primary", disabled: !chosen().length, id: "redo-look" }),
        button("作り直す", async () => {
          if (!(await ask("新旧対照表（ポート）の案を作り直す", `新旧対照表（ポート）の ${rv.rows.length} 行の新 IF 名と根拠を書き換えます（書く前に、今のブックの控えを取ります）。作り直しますか。`, "作り直す"))) return;
          look(true);
        }, { class: rv ? "primary" : null, disabled: !rv || !rv.rows.length, id: "redo-write" }),
        button("キャンセル", () => { st.map.redo = null; render(); })),
      rv ? h("div", { id: "redo-result" },
        h("p", null, rv.message),
        rv.rows.length ? tableView({ name: "作り直す行", header: ["新ホスト名", "旧 IF 名", "今の新 IF 名", "今の根拠", "作り直した新 IF", "作り直した根拠"],
          rows: rv.rows.map((r) => [r.newHost, r.oldIf, r.was || "（空）", r.wasBasis, r.now || "（空）", r.basis]) }, { id: "redo/rows" }) : null) : null);
  }

  // ---- 旧 IF ごとに新 IF を選ぶ (spec 14.20, 14.23) ----
  //
  // st.map.link holds the panel: ifs and devs are the sheets 新旧対照表（ポート）
  // and 新旧対照表（機器） as the book has them, pend the new interface names
  // picked here (sheet row → name) that are not saved yet.

  // nowBare tells whether the old interface of a row has no settings (or is
  // shut down only): a value the tool gives for the row (spec 14.30.7), not
  // the sentence of the sheet.
  function nowBare(facts, r) {
    const f = facts && facts.rows && facts.rows[r.row];
    return !!(f && f.bare);
  }

  // linkLoad reads the sheets of the table of the ports without the window
  // of a step (spec 14.23.1): the table is read when the part is shown, and
  // the buttons of the screen stay to be pressed meanwhile.
  async function linkLoad() {
    const mp = st.map;
    if (mp.linkWait) return;
    mp.linkWait = true;
    const lk = mp.link || { host: "", sel: 0, pend: {}, addp: {}, copy: null, typed: "" };
    lk.addp = lk.addp || {};
    try {
      lk.ifs = await api().EditSheet("@ifs");
      lk.devs = await api().EditSheet("@devices");
      lk.err = "";
      // What the pack and the old configurations tell, as values (spec 14.30.7).
      // When they cannot be read, the table still works: what is missing is told.
      try {
        lk.facts = await api().LinkFacts();
        lk.factsErr = "";
      } catch (e) {
        lk.facts = null;
        lk.factsErr = errText(e);
      }
    } catch (e) {
      lk.err = errText(e);
    }
    mp.linkWait = false;
    if (!lk.ifs) { mp.linkErr = lk.err; if (st.page === "mapping" && !busy) render(); return; }
    mp.linkErr = "";
    mp.link = lk;
    const hosts = linkHosts(lk);
    if (!hosts.includes(lk.host)) lk.host = hosts.find((x) => linkLeft(lk, x) > 0) || hosts[0] || "";
    linkPickFirst(lk);
    if (st.page === "mapping" && !busy) render();
  }


  function linkCols(v) {
    const k = (key) => v.columns.findIndex((c) => c.key === key);
    return { host: k("new_host"), oldHost: k("old_host"), old: k("old_if"), now: k("now"), neu: k("new_if"), basis: k("basis"), add: k("add_ports") };
  }

  // linkRows are the rows of 新旧対照表（ポート） of a new host, in the order of the sheet.
  function linkRows(lk, host) {
    const c = linkCols(lk.ifs);
    return lk.ifs.rows.filter((r) => r.row && (r.cells[c.host] || "").trim() === host);
  }

  function linkHosts(lk) {
    const c = linkCols(lk.ifs), seen = {}, out = [];
    for (const r of lk.ifs.rows) {
      const x = (r.cells[c.host] || "").trim();
      if (x && !seen[x]) { seen[x] = true; out.push(x); }
    }
    return out;
  }

  // linkVal is the new interface name of a row with what was picked here.
  function linkVal(lk, r) {
    if (r.row in lk.pend) return lk.pend[r.row];
    return (r.cells[linkCols(lk.ifs).neu] || "").trim();
  }

  function linkLeft(lk, host) {
    return linkRows(lk, host).filter((r) => !linkVal(lk, r)).length;
  }

  function linkPickFirst(lk) {
    const rows = linkRows(lk, lk.host);
    if (rows.some((r) => r.row === lk.sel)) return;
    const empty = rows.find((r) => !linkVal(lk, r));
    lk.sel = empty ? empty.row : rows.length ? rows[0].row : 0;
  }

  // linkSet puts a name into a row; "" empties it.
  function linkSet(lk, r, name) {
    const base = (r.cells[linkCols(lk.ifs).neu] || "").trim();
    if (name === base) delete lk.pend[r.row];
    else lk.pend[r.row] = name;
  }

  // linkNext moves the pick to the next row without a new name: below it
  // first, then from the top.
  function linkNext(lk) {
    const rows = linkRows(lk, lk.host);
    const i = rows.findIndex((r) => r.row === lk.sel);
    const after = rows.slice(i + 1).concat(rows.slice(0, i + 1));
    const next = after.find((r) => !linkVal(lk, r));
    if (next) lk.sel = next.row;
  }

  // linkTie gives the picked old interface the name; one that had it is
  // emptied (spec 14.20.1).
  function linkTie(name) {
    const lk = st.map.link;
    name = (name || "").trim();
    const rows = linkRows(lk, lk.host);
    const r = rows.find((x) => x.row === lk.sel);
    if (!r || !name) return;
    let moved = "";
    if (name !== "-") {
      const c = linkCols(lk.ifs);
      for (const o of rows) {
        if (o !== r && linkVal(lk, o) === name) {
          linkSet(lk, o, "");
          moved = (o.cells[c.old] || "").trim();
        }
      }
    }
    // A port picked for an old interface leaves the VLAN it was put into.
    for (const o of rows) { const a = linkAdds(lk, o); if (a.includes(name)) linkSetAdds(lk, o, a.filter((x) => x !== name)); }
    linkSet(lk, r, name);
    lk.msg = moved ? `${name} を旧 ${moved} から付け替えました（旧 ${moved} は未決に戻りました）` : "";
    linkNext(lk);
    render();
  }

  function linkClear() {
    const lk = st.map.link;
    const r = linkRows(lk, lk.host).find((x) => x.row === lk.sel);
    if (!r) return;
    linkSet(lk, r, "");
    lk.msg = "";
    render();
  }

  function linkDropBare() {
    const lk = st.map.link, c = linkCols(lk.ifs);
    let n = 0;
    for (const r of linkRows(lk, lk.host)) {
      if (linkVal(lk, r) || !nowBare(lk.facts, r)) continue;
      linkSet(lk, r, "-");
      n++;
    }
    lk.msg = n ? `設定のない旧 IF ${n} 行に - を入れました（保存すると書きます）` : "設定のない旧 IF で、未決の行はありませんでした";
    linkNext(lk);
    render();
  }

  // linkDevice gives the new vendor and model of a new host.
  function linkDevice(lk, host) {
    const v = lk.devs;
    if (!v) return { vendor: "", model: "" };
    const k = (key) => v.columns.findIndex((c) => c.key === key);
    const h = k("new_host"), ve = k("new_vendor"), m = k("new_model");
    const r = v.rows.find((x) => (x.cells[h] || "").trim() === host);
    return r ? { vendor: (r.cells[ve] || "").trim(), model: (r.cells[m] || "").trim() } : { vendor: "", model: "" };
  }

  // linkShapes are the devices the names of a host can be copied to (spec
  // 14.20.2): the same new model, with some old interface names alike.
  function linkShapes(lk) {
    const c = linkCols(lk.ifs);
    const src = linkDevice(lk, lk.host);
    const mine = new Set(linkRows(lk, lk.host).map((r) => (r.cells[c.old] || "").trim()));
    const out = [];
    for (const x of linkHosts(lk)) {
      if (x === lk.host) continue;
      const d = linkDevice(lk, x);
      if (d.model !== src.model || (!src.model && d.vendor !== src.vendor)) continue;
      const olds = linkRows(lk, x).map((r) => (r.cells[c.old] || "").trim());
      const hit = olds.filter((o) => mine.has(o)).length;
      if (!hit) continue;
      const same = hit === olds.length && new Set(olds).size === mine.size;
      out.push({ host: x, hit, all: olds.length, same });
    }
    return out;
  }

  function linkCopyOpen() {
    const lk = st.map.link;
    const picked = {};
    for (const s of linkShapes(lk)) picked[s.host] = s.same;
    lk.copy = { picked };
    render();
  }

  function linkCopy() {
    const lk = st.map.link, c = linkCols(lk.ifs);
    const names = {};
    for (const r of linkRows(lk, lk.host)) {
      const v = linkVal(lk, r);
      if (v) names[(r.cells[c.old] || "").trim()] = v;
    }
    let hosts = 0, n = 0, kept = 0;
    for (const x of Object.keys(lk.copy.picked).filter((y) => lk.copy.picked[y])) {
      let any = false;
      for (const r of linkRows(lk, x)) {
        const v = names[(r.cells[c.old] || "").trim()];
        if (!v) continue;
        const base = (r.cells[c.neu] || "").trim(), basis = (r.cells[c.basis] || "").trim();
        // A name a person wrote stays: in the book (no basis), or here.
        if (r.row in lk.pend || (base && !basis)) {
          if (linkVal(lk, r) !== v) kept++;
          continue;
        }
        if (base === v) continue;
        linkSet(lk, r, v);
        n++;
        any = true;
      }
      if (any) hosts++;
    }
    lk.copy = null;
    lk.msg = (n ? `${hosts} 台の ${n} 行に、${lk.host} の新 IF 名を写しました（保存すると書きます）` : "写す行はありませんでした")
      + (kept ? `。人が書いた新 IF 名の ${kept} 行は変えていません` : "");
    render();
  }

  // linkPendN is the number of rows changed here and not saved.
  function linkPendN(lk) {
    return new Set(Object.keys(lk.pend).concat(Object.keys(lk.addp || {}))).size;
  }

  async function linkSave() {
    const lk = st.map.link, c = linkCols(lk.ifs);
    const changed = [];
    for (const r of lk.ifs.rows) {
      const name = r.row in lk.pend, add = r.row in lk.addp;
      if (!name && !add) continue;
      const old = {}, neu = {};
      if (name) { old.new_if = r.cells[c.neu] || ""; neu.new_if = lk.pend[r.row]; }
      if (add) { old.add_ports = c.add >= 0 ? r.cells[c.add] || "" : ""; neu.add_ports = lk.addp[r.row]; }
      changed.push({ row: r.row, key: { new_host: (r.cells[c.host] || "").trim(), old_if: (r.cells[c.old] || "").trim() }, old, new: neu });
    }
    if (!changed.length) {
      lk.msg = "保存する変更はありません";
      render();
      return;
    }
    if (!(await draftGuard("@ifs", "新旧対照表（ポート）"))) return;
    // The save writes at once (spec 14.22.3).
    let put = false;
    await run("新旧対照表（ポート）を保存しています", async () => {
      await api().EditDraft({ sheet: "@ifs", changed, added: [], deleted: [], columns: [] });
      put = true;
    });
    if (!put) return;
    const res = await saveBook("新旧対照表（ポート）を保存しています");
    if (!res) {
      // Not written: what was tied here stays in the draft of the table.
      st.map.link = null;
      if (st.home) st.home.draft = changed.length;
      render();
      return;
    }
    lk.pend = {};
    lk.addp = {};
    const was = lk.host;
    await run("新旧対照表を読み直しています", async () => {
      lk.ifs = await api().EditSheet("@ifs");
      lk.devs = await api().EditSheet("@devices");
      st.map.view = await api().Mapping();
      if (st.home) st.home = await api().Home();
    });
    // A device that is done goes on to the next with something left (spec
    // 14.22.8).
    lk.leftMsg = linkLeft(lk, was);
    const next = linkLeft(lk, was) ? "" : linkHosts(lk).find((x) => x !== was && linkLeft(lk, x) > 0);
    if (next) {
      lk.host = next;
      lk.sel = 0;
      lk.copy = null;
      linkPickFirst(lk);
      lk.msg = `保存しました（${changed.length} 行）。${was} は済みです。次の機器 ${next} へ進みました`;
    } else {
      lk.msg = `保存しました（${changed.length} 行）` + (linkHosts(lk).every((x) => !linkLeft(lk, x)) ? "。すべての機器が済みです" : "");
    }
    render();
    loadNext();
  }

  // draftGuard asks before a save from the mapping screen takes the place
  // of a draft the table editor holds for the same sheet (spec 14.30.2). It
  // tells whether to go on.
  async function draftGuard(sheet, name) {
    let n = 0;
    try {
      const l = await api().EditSheets();
      const e = (l.sheets || []).find((x) => x.id === sheet);
      n = e ? e.draft : 0;
    } catch (e) {
      return true; // the save itself tells what is wrong
    }
    if (!n) return true;
    return ask("下書きを消して保存する", `表の編集に、${name}の保存していない下書きが ${n} 件あります。ここで保存すると、その下書きは消えて、ここで選んだものだけを書きます。保存しますか。`, "下書きを消して保存", true);
  }

  // linkThrow throws away what was picked and not saved.
  async function linkThrow() {
    const lk = st.map.link;
    const n = linkPendN(lk);
    if (n && !(await ask("選んだものを捨てる", `保存していない ${n} 行を捨てますか。`, "捨てる", true))) return;
    lk.pend = {};
    lk.addp = {};
    lk.msg = "";
    render();
  }

  // The VLAN an old interface is the interface of, and the VLAN an old access
  // port is in (spec 14.22.5, 14.22.6): the values the tool gives for the row
  // (spec 14.30.7), not the sentence of the sheet.
  function nowVlanIf(lk, r) {
    const f = lk.facts && lk.facts.rows && lk.facts.rows[r.row];
    return (f && f.vlan) || "";
  }

  function nowAccess(lk, r) {
    const f = lk.facts && lk.facts.rows && lk.facts.rows[r.row];
    return (f && f.access) || "";
  }

  // linkAdds are the ports written into 足すポート of a row (with what was
  // picked here).
  function linkAdds(lk, r) {
    const c = linkCols(lk.ifs);
    const v = r.row in lk.addp ? lk.addp[r.row] : c.add >= 0 ? r.cells[c.add] || "" : "";
    return v.split(",").map((x) => x.trim()).filter(Boolean);
  }

  function linkSetAdds(lk, r, list) {
    const c = linkCols(lk.ifs);
    const base = c.add >= 0 ? (r.cells[c.add] || "").split(",").map((x) => x.trim()).filter(Boolean).join(",") : "";
    const v = list.join(",");
    if (v === base) delete lk.addp[r.row];
    else lk.addp[r.row] = v;
  }

  // linkVlanBox shows, for an old interface of a VLAN, the old access ports of
  // the VLAN and the ports of the new switch to add to its group (spec
  // 14.22.6).
  // linkVlanBox tells, under the row of an old interface of a VLAN, its old
  // access ports and the ports picked for them (spec 14.22.6).
  function linkVlanBox(lk, sel, rows) {
    const c = linkCols(lk.ifs);
    const vlan = nowVlanIf(lk, sel);
    if (!vlan) return null;
    const to = linkVal(lk, sel);
    const access = rows.filter((r) => nowAccess(lk, r) === vlan);
    const adds = linkAdds(lk, sel);
    const list = access.map((r) => {
      const v = linkVal(lk, r);
      return `旧 ${(r.cells[c.old] || "").trim()} → ${v === "-" ? "-（持っていかない）" : v || "（未決）"}`;
    }).concat(adds.map((p) => `${p}（下の「まだ使っていない物理ポート」で入れたもの）`));
    return h("div", { class: "dim small link-vlan", id: "link-vlan-" + sel.row },
      `VLAN ${vlan} の物理ポート${to && to !== "-" ? `（新 IF ${to}）` : ""}: `,
      list.length ? list.join("、") : "まだありません（旧のアクセスポートの行か、下の「まだ使っていない物理ポート」で選びます）");
  }

  // linkFreePorts lists the ports of the built-in switch of the new device
  // that no old interface is picked for, each with a ▼ of the VLANs it can
  // go into (spec 14.24): what was "足すポート" seen from the port.
  function linkFreePorts(lk, rows, choices, holder) {
    const c = linkCols(lk.ifs);
    // The ports of the built-in switch are those the model of the pack names so.
    const swOf = (lk.facts && lk.facts.switchPorts && lk.facts.switchPorts[lk.host]) || [];
    const vlanIfEx = (lk.facts && lk.facts.vlanIf && lk.facts.vlanIf[lk.host]) || "";
    const sw = choices.filter((x) => swOf.includes(x) && !holder[x]);
    if (!sw.length) return null;
    // The old interfaces of a VLAN given a new one: the VLANs to go into.
    const vlans = rows.filter((r) => {
      const v = linkVal(lk, r);
      return nowVlanIf(lk, r) && v && v !== "-";
    });
    const inOf = {};
    for (const r of vlans) for (const p of linkAdds(lk, r)) inOf[p] = r;
    const body = sw.map((p) => {
      const cur = inOf[p];
      const el = h("select", { id: "link-free-" + p.replace(/[^A-Za-z0-9]/g, "_"), "data-port": p, class: "link-sel" },
        h("option", { value: "" }, "使わない"),
        vlans.map((r) => h("option", { value: String(r.row) }, `VLAN ${nowVlanIf(lk, r)} に入れる（${linkVal(lk, r)}・旧 ${(r.cells[c.old] || "").trim()}）`)));
      el.value = cur ? String(cur.row) : "";
      el.addEventListener("change", () => {
        for (const r of vlans) {
          const list = linkAdds(lk, r);
          if (list.includes(p)) linkSetAdds(lk, r, list.filter((x) => x !== p));
        }
        const to = vlans.find((r) => String(r.row) === el.value);
        if (to) linkSetAdds(lk, to, linkAdds(lk, to).concat([p]));
        lk.msg = to ? `${p} を VLAN ${nowVlanIf(lk, to)} に入れます（保存すると書きます）` : `${p} は使いません`;
        render();
      });
      return h("tr", { "data-port": p, class: cur ? "pend" : null },
        h("td", { class: "mono" }, p),
        h("td", null, el),
        h("td", { class: "small" }, cur ? "使う" : "使わない"));
    });
    return h("div", { id: "link-free" },
      h("h3", null, "新しい機器の、まだ使っていない物理ポート"),
      h("p", { class: "dim small" }, vlans.length
        ? ["旧機器にないポートを VLAN に入れるときは、▼ で VLAN を選びます。", tip("選んだ VLAN のアクセスポートになります。使わないポートは「使わない」のままにします。")]
        : `VLAN の IF の行で、新しい機器の VLAN の IF${vlanIfEx ? `（${vlanIfEx} など）` : ""}を選ぶと、ここで VLAN を選べるようになります。`),
      h("div", { class: "link-wrap" }, h("table", { class: "link-table", id: "link-free-table" },
        h("thead", null, h("tr", null,
          h("th", { "data-tip": "新しい機器の内蔵スイッチのポートのうち、どの旧 IF にも選ばれていないもの" }, "物理ポート"),
          h("th", { "data-tip": "このポートを入れる VLAN。旧機器にないポートを、その VLAN のアクセスポートとして足します" }, "入れる VLAN"),
          h("th", null, "状態"))),
        h("tbody", null, body))));
  }


  // linkCard is the table where a new interface is picked for each old
  // interface of one device (spec 14.23.1).
  function linkCard() {
    const lk = st.map.link, c = linkCols(lk.ifs);
    const hosts = linkHosts(lk);
    if (!hosts.length) {
      return h("div", { class: "card", id: "link" }, h("h2", null, "旧 IF ごとに新 IF を選ぶ"),
        h("p", null, `新旧対照表（ポート）に行がありません。先に「${partLabel("devices")}」で新ホスト名を書いて保存してください。`));
    }
    const rows = linkRows(lk, lk.host);
    const col = lk.ifs.columns[c.neu] || {};
    const choices = ((col.choiceSets && col.choiceSets[lk.host]) || []).filter((x) => x !== "-");
    for (const r of rows) {
      const v = linkVal(lk, r);
      if (v && v !== "-" && !choices.includes(v)) choices.push(v);
    }
    const holder = {};
    for (const r of rows) {
      const v = linkVal(lk, r);
      if (v && v !== "-") (holder[v] = holder[v] || []).push((r.cells[c.old] || "").trim());
    }
    const pendN = linkPendN(lk);
    const nextHost = hosts.find((x) => x !== lk.host && linkLeft(lk, x) > 0);
    const dev = linkDevice(lk, lk.host);
    const shapes = lk.copy ? linkShapes(lk) : [];
    const left = linkLeft(lk, lk.host);
    const pickHost = (x) => { lk.host = x; lk.sel = 0; lk.copy = null; lk.msg = ""; lk.leftMsg = 0; linkPickFirst(lk); render(); };
    // The ▼ of one old interface.
    const pick = (r) => {
      const v = linkVal(lk, r), mine = (r.cells[c.old] || "").trim();
      const opt = (value, label) => h("option", { value }, label);
      const free = choices.filter((x) => !holder[x]);
      const used = choices.filter((x) => holder[x] && !(holder[x].length === 1 && holder[x][0] === mine));
      const el = h("select", { id: "link-sel-" + r.row, "data-old": mine, class: cls("link-sel", !v && "todo") },
        opt("", "（未決）まだ決めていない"),
        opt("-", "-（持っていかない）"),
        v && v !== "-" ? opt(v, v + (col.choiceNotes && col.choiceNotes[v] ? "  " + col.choiceNotes[v] : "")) : null,
        free.filter((x) => x !== v).length ? h("optgroup", { label: "空いている IF" }, free.filter((x) => x !== v).map((x) => opt(x, x + (col.choiceNotes && col.choiceNotes[x] ? "  " + col.choiceNotes[x] : "")))) : null,
        used.filter((x) => x !== v).length ? h("optgroup", { label: "ほかの旧 IF が使用中（選ぶと付け替え）" }, used.filter((x) => x !== v).map((x) => opt(x, `${x}  ← 旧 ${holder[x].join(", ")}`))) : null,
        opt("?type", "一覧にない名前を打つ…"));
      el.value = v;
      el.addEventListener("change", async () => {
        let name = el.value;
        if (name === "?type") {
          name = await askText("新 IF の名前", `旧 ${mine} にする新しい IF の名前を打ってください（一覧にない名前）。`, v && v !== "-" ? v : "", "決める");
          if (name == null || !name.trim()) { render(); return; }
          name = name.trim();
        }
        lk.sel = r.row;
        if (!name) { linkClear(); return; }
        linkTie(name);
      });
      return el;
    };
    const state = (r) => {
      const v = linkVal(lk, r);
      const word = !v ? "未決" : v === "-" ? "持っていかない" : "済み";
      return h("td", { class: cls("small", "link-st", !v && "todo") }, word + (r.row in lk.pend || r.row in lk.addp ? "（保存前）" : ""));
    };
    const body = [];
    for (const r of rows) {
      const now = (r.cells[c.now] || "").trim();
      body.push(h("tr", { id: "link-row-" + r.row, class: cls(r.row in lk.pend && "pend", nowBare(lk.facts, r) && "bare"), "data-old": (r.cells[c.old] || "").trim() },
        h("td", { class: "mono" }, (r.cells[c.old] || "").trim()),
        h("td", { class: "small link-now" }, now),
        h("td", null, pick(r)),
        state(r)));
      const vb = nowVlanIf(lk, r) ? linkVlanBox(lk, r, rows) : null;
      if (vb) body.push(h("tr", { class: "link-vlan-row" }, h("td", null), h("td", { colspan: 3 }, vb)));
    }
    const tipOf = { "旧 IF": "旧機器の IF の名前", "旧 IF の設定": "旧コンフィグでの、その IF の設定（説明・アドレス・VLAN・スイッチポート・使っている設定）。どの新 IF にするかの手がかりです", "新 IF": "新しい機器のどの IF にするか。▼ で選びます。（未決）= まだ決めていない、- = 新しい機器に持っていかない", "状態": "未決・済み・持っていかない。（保存前）は、まだパラメータブックに書いていない行です" };
    return h("div", { class: "card", id: "link" },
      h("h2", null, "旧 IF ごとに新 IF を選ぶ"),
      h("p", null, "旧機器の IF ごとに、新しい機器のどの IF にするかを ▼ で選んで「保存」します。", tip("保存すると、残りのある次の機器へ進みます。")),
      h("div", { class: "row" },
        h("span", null, "機器: "),
        Object.assign(select(hosts.map((x) => { const n = linkLeft(lk, x); return [x, `${x}（${n ? "未決 " + n : "済み"}）`]; }), lk.host, pickHost), { id: "link-host" }),
        nextHost ? button(`次の機器へ（${nextHost}）`, () => pickHost(nextHost), { id: "link-next-host" }) : null,
        h("span", { class: "dim small" }, (dev.model ? `新機種: ${dev.model}` : "新機種が空です（▼ には、この機器に書かれている名前だけが出ます）") + `・未決 ${left} 行`)),
      lk.msg ? h("div", { class: "box info", id: "link-msg" }, lk.msg) : null,
      lk.factsErr ? h("div", { class: "box warn one", id: "link-facts-err" }, `旧コンフィグの VLAN とポートの手がかりを読めませんでした（${lk.factsErr}）。VLAN の物理ポートの案は出ません。`) : null,
      lk.leftMsg && left ? h("div", { class: "box warn", id: "link-left" },
        `未決が ${left} 行残っています。使わない IF は「-（持っていかない）」を選んでください。未決のまま進めると、その IF は旧の名前のまま新しい機器に入ります。`,
        h("div", { class: "row" }, button(`残りの ${left} 行をすべて「-」にする`, () => {
          for (const r of rows) if (!linkVal(lk, r)) linkSet(lk, r, "-");
          lk.leftMsg = 0;
          lk.msg = `未決の ${left} 行を「-（持っていかない）」にしました（保存すると書きます）`;
          render();
        }, { id: "link-left-drop" }))) : null,
      h("div", { class: "link-wrap" }, h("table", { class: "link-table", id: "link-table" },
        h("thead", null, h("tr", null, ["旧 IF", "旧 IF の設定", "新 IF", "状態"].map((x) => h("th", { "data-tip": tipOf[x] }, x)))),
        h("tbody", null, body))),
      linkFreePorts(lk, rows, choices, holder),
      h("div", { class: "row" },
        button(pendN ? `保存（${pendN} 行）` : "保存", linkSave, { class: "primary", disabled: !pendN, id: "link-save" }),
        tip("パラメータブックにすぐ書きます。この機器が済んでいれば、残りのある次の機器へ進みます"),
        pendN ? button("選んだものを捨てる", linkThrow, { id: "link-throw" }) : null,
        h("span", { class: "dim small" }, pendN ? "選んだ所は、保存するまでパラメータブックに書きません（機器を替えても残ります）" : "")),
      h("details", { class: "fold-menu", id: "link-more", open: !!lk.copy || !!st.folds["link-more"], ontoggle: (e) => { if (!lk.copy) st.folds["link-more"] = e.target.open; } },
        h("summary", null, "まとめて（設定のない旧 IF を - にする・同じ形の機器へ写す）"),
        h("div", { class: "row" },
          button("設定のない旧 IF を「-」にする", linkDropBare, { id: "link-bare" }),
          tip("この機器の、設定のない旧 IF と止めてあるだけの旧 IF で、未決の行を - にします"),
          button("この機器の選び方を同じ形の機器へ写す", linkCopyOpen, { id: "link-copy-open", disabled: !!lk.copy }),
          tip("新機種が同じで旧 IF 名が重なる機器の、同じ旧 IF 名の行に、同じ新 IF を入れます（人が書いた名前は変えません）")),
        lk.copy ? h("div", { class: "box", id: "link-copy" },
          lead(`${lk.host} の新 IF を、同じ旧 IF 名の行に写します（新機種が同じ機器だけ）。空の行と、ツールの案のままの行に入れます。人が書いた新 IF 名は変えません。`),
          shapes.length ? h("div", { class: "row redo-hosts" }, shapes.map((x) => h("label", null,
            h("input", { type: "checkbox", checked: !!lk.copy.picked[x.host], "data-host": x.host, onclick: (e) => {
              rangePick(e, "link-copy", shapes.map((y) => y.host), x.host, e.target.checked, (y, on) => { lk.copy.picked[y] = on; });
              render();
            } }),
            ` ${x.host}（${x.same ? "同じ形" : `重なる旧 IF ${x.hit} / ${x.all}`}）`))) : h("p", { class: "dim" }, "写せる機器がありません（新機種が同じで、旧 IF 名が重なる機器がありません）。"),
          h("div", { class: "row" },
            button("写す", linkCopy, { class: "primary", disabled: !shapes.some((x) => lk.copy.picked[x.host]), id: "link-copy-go" }),
            button("キャンセル", () => { lk.copy = null; render(); }))) : null));
  }


  // loadNext asks for the steps of the case and the next thing to do (spec
  // 14.10.4, 14.12.1). The home is drawn first; the answer comes after it,
  // at once without counting the unhandled lines, then with them.
  async function loadNext() {
    clearTimeout(nextTimer); // an asking that waited is this one
    if (!st.cas) return;
    st.nextFor = st.home;
    // An answer that comes after the case changed, or after a newer asking,
    // is dropped.
    const dir = st.cas.dir, seq = ++st.nextSeq;
    const gone = () => !st.cas || st.cas.dir !== dir || st.nextSeq !== seq;
    const ask = async (quick) => {
      try {
        return await api().Steps(quick);
      } catch (e) {
        return null;
      }
    };
    // A pointer left from the step before does not stay on the button of
    // a step that is done: the band's button is the one of the step it
    // tells (spec 14.48).
    const put = (p) => {
      const was = st.next, now = p ? p.next : null;
      if (st.hint && was && now && (was.page !== now.page || was.act !== now.act)) st.hint = "";
      st.steps = p;
      st.next = now;
    };
    let p = await ask(true);
    if (gone()) return;
    put(p);
    drawNext();
    if (p && p.steps.some((x) => x.state === "counting")) {
      p = await ask(false);
      if (gone()) return;
      put(p);
      drawNext();
    }
  }

  // askNext asks for the next step a little later, once for asks that come
  // together (a step that ends and the screen it goes to), so that the
  // screen's own calls go first (spec 14.16.1).
  let nextTimer = 0;
  function askNext(ms) {
    clearTimeout(nextTimer);
    nextTimer = setTimeout(loadNext, ms == null ? 300 : ms);
  }

  // drawNext shows the next step that was told: the home is drawn again,
  // another screen has only its line put in place (what is being typed in
  // the table stays; spec 14.16.1).
  function drawNext() {
    if (busy) return;
    if (st.page === "home") {
      render();
      return;
    }
    drawNav();
    const old = $("next-line");
    if (old) old.replaceWith(nextLine());
    nextHere();
  }

  // PAGE_WORDS are the names of the screens, as the menu has them.
  const PAGE_WORDS = {
    home: "ホーム", import: "取り込み", mapping: "新旧対照表", judge: "読めなかった行", edit: "表の編集", result: "生成とチェック", logs: "検証機のログ",
    deliver: "納品物", verify: "投入後の確認",
    extra: "追加コンフィグ", fill: "ひな形から作る", delta: "差分の投入", customer: "外部一覧", ccheck: "コンフィグチェック", compare: "比較", search: "検索", outputs: "出力", cases: "案件一覧",
  };

  // The screens that show no line of the next step. The check of new
  // configurations is a tool of its own with its own main button: the band
  // of the steps of the case would pull a person away from it (spec 14.36.1).
  const NO_NEXT_LINE = new Set(["cases", "about", "ccheck"]);

  // The screens of the steps of the flow: there the band is the big one.
  // On every other screen (the table, the tools of 「そのほか」, the outputs)
  // the band is one thin line, the sentence and the button side by side, so
  // that the title of the screen stays near the top (spec 14.48.4 item 6).
  const BIG_NEXT = new Set(["home", "import", "mapping", "judge", "result", "logs", "deliver", "verify"]);

  // nextLine is the band of the next step at the top of a screen (spec
  // 14.25.4): what it is, the sentence, and the button under it on the left.
  // To another screen the button goes there; on the screen of the step the
  // button is put in by nextHere once the screen is drawn.
  function nextLine() {
    const n = st.next;
    if (!n) return h("div", { id: "next-line", hidden: true });
    const steps = (st.steps && st.steps.steps) || [];
    const s = n.page ? steps.find((x) => x.page === n.page && x.act === n.act) : null;
    const no = s && stepNo(s.id);
    const here = !!n.page && n.page === st.page;
    // One main button, always (spec 14.30.5): to the screen of the step,
    // or, on that screen, what nextHere puts in.
    let act = null;
    if (n.page && !here) {
      // In the table the band tells of the findings (mend the values or
      // approve): its button is named for that, not for going on to the
      // next step (spec 14.31.1).
      const see = st.page === "edit" && n.act === "findings";
      act = button(see ? HERE_GO.findings[0] : goLabel(n.page), () => goStep(n.page, n.act),
        { class: "primary big", id: "next-go", title: see ? "「生成とチェック」の指摘の一覧へ移ります" : "その画面へ移って、押すボタンに枠を付けます" });
    } else if (here) {
      act = h("span", { id: "next-here-slot" });
    }
    const slim = !BIG_NEXT.has(st.page);
    return h("div", { class: "next next-line" + (slim ? " slim" : ""), id: "next-line" },
      h("div", { class: "next-head" }, "次にやること" + (no ? `（工程 ${no}. ${s.label}）` : "")),
      // In one line a long sentence is cut at the end: the whole of it
      // shows when the pointer rests on it.
      h("div", { class: "next-text", title: slim ? n.text : null }, n.text),
      act ? h("div", { class: "next-act" }, act) : null);
  }

  // goLabel is the name of the button that goes on to a big step, the same
  // everywhere (spec 14.30.5): 「2. 新旧対照表へ進む ▶」.
  function goLabel(page) {
    const f = flowOf(page);
    return `${f ? `${f.no}. ${f.label}` : PAGE_WORDS[page] || "次の工程"}へ進む ▶`;
  }

  // isNext tells whether the next step is done with this control of this
  // screen: only that one is the blue button of the screen (spec 14.30.5).
  function isNext(...acts) {
    const n = st.next;
    return !!n && n.page === st.page && acts.includes(n.act);
  }

  // nextHere fills the button of the band when the next step is on this
  // screen: the control is marked, and the band's button does the same as
  // it (a button), or goes to it (a place to write). Called after drawing.
  function nextHere() {
    const slot = $("next-here-slot");
    const n = st.next;
    if (!slot || !n) return;
    const id = st.hint && $(st.hint) ? st.hint : hintOf(n.page, n.act);
    const el = id && $(id);
    if (!el) {
      // The place of the step is not on the screen as it is drawn now
      // (another part of it, another tab): the button brings it.
      const own = HERE_GO[n.act || n.page];
      slot.replaceWith(button(own ? own[0] : "その場所を開く", () => { if (own && own[1]) own[1](); else goStep(n.page, n.act); },
        { class: "primary big", id: "next-here", title: "することのある場所を出します" }));
      return;
    }
    el.classList.add("hint");
    // The button of the step is the blue one of the screen, also when the
    // step was told after the screen was drawn.
    if (el.tagName === "BUTTON" && !el.classList.contains("link")) el.classList.add("primary");
    const b = el.tagName === "BUTTON"
      ? button(el.textContent.trim(), () => { const e = $(id); if (e) e.click(); }, { class: "primary big", id: "next-here", disabled: el.disabled, title: "枠の付いたボタンを押したのと同じです" })
      : button(HERE_WRITE[id] ? HERE_WRITE[id][0] : "書く所へ ↓", () => {
        const e = $(id);
        if (!e) return;
        // The first place still to write in the table, not the filter over
        // it (spec 14.27.1).
        const list = [...e.querySelectorAll(HERE_WRITE[id] ? HERE_WRITE[id][1] : "input:not([type=checkbox]):not([type=search]), select, textarea")].filter((x) => !x.disabled);
        const f = list.find((x) => !x.value) || list[0];
        if (f) {
          f.scrollIntoView({ block: "center" });
          f.focus({ preventScroll: true });
        } else {
          e.scrollIntoView({ block: "start" });
        }
      }, { class: "primary big", id: "next-here", title: "枠の付いた所まで動きます" });
    // From the ports, the book can be written at once (spec 14.28.3).
    if (id === "link") {
      slot.replaceWith(h("span", { class: "row next-acts" }, b,
        button("パラメータブックに書く", linkWriteBook, { id: "next-write-book", title: "新旧対照表で決めた名前で、パラメータブックに書きます" })));
      return;
    }
    slot.replaceWith(b);
  }

  // linkWriteBook writes the book from the band of 新旧対照表（ポート） (spec
  // 14.28.3): picks not saved are saved first, and when nothing was picked
  // or rows are left undecided, it asks first.
  async function linkWriteBook() {
    const lk = st.map.link;
    if (!lk) return;
    const pendN = linkPendN(lk);
    const no = [{ id: "no", label: "キャンセル" }];
    if (pendN) {
      const a = await dialog("保存して書く", h("p", null, `新旧対照表（ポート）で選んで、まだ保存していない行が ${pendN} 行あります。保存してから、パラメータブックに書きますか。`),
        no.concat([{ id: "yes", label: "保存して書く", cls: "primary" }]));
      if (a !== "yes") return;
      await linkSave();
      if (!st.map.link || linkPendN(st.map.link)) return;
    }
    {
      // After a save too: what is left undecided is asked about (spec 14.30.2).
      const lk = st.map.link, c = linkCols(lk.ifs);
      const rows = lk.ifs.rows.filter((r) => r.row && (r.cells[c.host] || "").trim());
      // Picked by a person: a name with no basis of the tool, or ports added.
      const picked = pendN > 0 || rows.some((r) => ((r.cells[c.neu] || "").trim() && !(c.basis >= 0 && (r.cells[c.basis] || "").trim())) || (c.add >= 0 && (r.cells[c.add] || "").trim()));
      const left = rows.filter((r) => !linkVal(lk, r)).length;
      const leftText = left ? `未決の ${left} 行は、旧の名前のまま新しい機器に入ります。` : "";
      if (!picked) {
        const a = await dialog("ツールの案のまま書く", h("p", null, `新旧対照表（ポート）で、まだ何も選んでいません。このまま書くと、ツールの案のまま書きます。${leftText}このまま書きますか。`),
          no.concat([{ id: "yes", label: "このまま書く", cls: "primary" }]));
        if (a !== "yes") return;
      } else if (left) {
        const a = await dialog("未決の行を残して書く", h("p", null, `新 IF が未決の旧 IF が ${left} 行あります。${leftText}使わない IF は「-（持っていかない）」を選んでください。このまま書きますか。`),
          no.concat([{ id: "yes", label: "このまま書く", cls: "primary" }]));
        if (a !== "yes") return;
      }
    }
    st.map.tab = "open";
    st.hint = "";
    makeBook("old", false);
  }

  // HERE_WRITE names what is written at a place of a step, and the fields
  // to go to there (spec 14.27.1).
  const HERE_WRITE = {
    "dev-form": ["新ホスト名を書く ↓", "#dev-table input.dev-host"],
    link: ["新 IF を選ぶ ↓", "#link-table select.link-sel"],
  };

  // HERE_GO names the button of the band for a step whose place is not one
  // control of its screen: what it is called and what it does (the screen
  // of the step is shown at its place when there is nothing more to do).
  const HERE_GO = {
    findings: ["指摘を見る", () => { st.res.tab = "findings"; st.res.state = "todo"; st.jump = "tabs"; render(); }],
    "edit-first": ["「機器」のシートを開く", null],
    "edit-devices": ["新旧対照表（機器）を開く", null],
    "edit-ifs": ["新旧対照表（ポート）を開く", null],
    "propose-ifs": ["新旧対照表（ポート）を開く", null],
    "redo-ifs": ["新旧対照表（ポート）を開く", null],
    "make-book": ["「パラメータブックに書く」を開く", null],
    judge: ["未判定の行を開く", () => {
      const jd = st.jdg;
      jd.source = "old";
      const v = jd.views.old;
      if (!v) { loadJudge(); return; }
      jd.only = true;
      const g = v.groups.find((x) => x.open);
      if (g && jd.sel.old !== g.id) pickGroup("old", g.id);
      st.jump = "judge";
      render();
    }],
  };

  // hintOf is the id of the control a step is done with on its screen.
  function hintOf(page, act) {
    if (act === "verify" || act === "logs-run") return "logs-run";
    if (act === "findings" || act === "edit-first" || !act) return "";
    // The ports are picked in the table first (spec 14.23.1), the devices
    // written in part 1 itself (spec 14.21.1).
    if (act === "edit-ifs") return "link";
    if (act === "edit-devices") return "dev-form";
    return act || "";
  }

  // stepTarget makes the screen of a step show the place of its operation
  // (the tab, the side) and points at its button (spec 14.18.6). The
  // 「移る」 and 「ここ」 of the next step both use it.
  function stepTarget(page, act) {
    st.hint = hintOf(page, act);
    if (page === "mapping" && mapTabOf(act)) {
      st.map.tab = st.map.pin = mapTabOf(act);
      if (st.page === "mapping") st.map.pin = "";
    }
    if (page === "import") st.imp.source = "old";
    if (page === "judge") st.jdg.source = "old";
    if (page === "result" && act === "findings") {
      st.res.tab = "findings";
      st.res.state = "todo";
      st.res.want = "findings";
    }
  }

  // goStep goes to the screen of a step, and points at its button.
  function goStep(page, act) {
    stepTarget(page, act);
    if (page === "home") {
      // From another screen the home is gone to; on the home it is drawn again.
      if (st.page === "home") render();
      else go("home");
      return;
    }
    if (page === "edit" && act === "edit-first") { st.edit.back = ""; openEdit({ sheet: "devices" }); return; }
    go(page);
  }

  const STEP_WORDS = { done: "済み", todo: "残りあり", wait: "まだ", optional: "任意", counting: "数えています…" };

  // stepsBox is the row of the big steps of the case on the home (spec
  // 14.12.1, 14.25.1): each with what is left in it.
  function stepsBox() {
    const p = st.steps;
    if (!p || !p.steps || !p.steps.length) return null;
    const by = {};
    for (const x of p.steps) by[x.id] = x;
    const next = p.next || {};
    return h("div", { class: "steps", id: "steps" }, flow().map((f) => {
      const list = f.steps.map((id) => by[id]).filter(Boolean);
      const todo = list.find((x) => x.state === "todo");
      const must = list.filter((x) => x.state !== "optional");
      const state = todo ? "todo"
        : list.some((x) => x.state === "counting") ? "counting"
          : list.some((x) => x.state === "done") && must.every((x) => x.state === "done") ? "done"
            : f.optional ? "optional" : "wait";
      const to = todo || list.find((x) => x.state !== "done") || list[0] || {};
      return h("button", { type: "button", onclick: () => goStep(f.page, to.act),
        class: cls("step", state, next.page === f.page && "next"), "data-step": f.page, title: to.text || f.label },
      h("span", null, flowName(f)),
      h("span", { class: "st" }, todo && todo.note ? todo.note : STEP_WORDS[state] || ""));
    }));
  }

  // nextBox asks for the next step when the home was read anew; the band
  // itself is drawn over every screen (spec 14.25.4).
  function nextBox() {
    if (st.nextFor !== st.home) {
      st.nextFor = st.home;
      // Through the one timer: the step that brought the home asks too, and
      // the two are one asking (spec 14.30.2).
      askNext(0);
    }
    return null;
  }

  function makeBook(from, replace) {
    run("パラメータブックに書いています", async () => {
      st.map.book = await api().MakeBook(from, replace);
      if (st.map.view) st.map.view = await api().Mapping();
    }, true);
  }

  function bookResult(b) {
    const [head, ...rest] = b.messages;
    // On to the first step after the book with something left (spec 14.23.4).
    const goNext = () => {
      st.map.book = null;
      const steps = (st.steps && st.steps.steps) || [];
      const i = steps.findIndex((x) => x.id === "book");
      const n = steps.slice(i + 1).find((x) => x.state === "todo" || x.state === "counting") || steps.slice(i + 1).find((x) => x.state !== "done");
      if (n && n.page !== "home") goStep(n.page, n.act);
      else { if (n) stepTarget(n.page, n.act); go("home"); }
    };
    const steps = (st.steps && st.steps.steps) || [];
    const at = steps.findIndex((x) => x.id === "book");
    const to = steps.slice(at + 1).find((x) => x.state === "todo" || x.state === "counting") || steps.slice(at + 1).find((x) => x.state !== "done");
    return h("div", { id: "book-result" },
      h("div", { class: "gen-sum good", id: "book-done" },
        h("p", { class: "import-sum" }, (head || "パラメータブックに書きました") + "。"),
        h("div", { class: "row" },
          button(to && to.page !== "mapping" ? goLabel(to.page) : "次の工程へ進む ▶", goNext, { id: "book-next" }))),
      boxes("warn", b.problems),
      rest.length ? h("details", { class: "fold-menu", id: "book-detail" }, h("summary", null, "書いた行の数（シートごと）"), h("ul", { class: "small" }, rest.map((x) => h("li", null, x)))) : null);
  }

  // The three parts of the mapping screen, in the order of the work (spec
  // 14.17.1), and the steps of the case they do (spec 14.12.1).
  const MAP_PARTS = [
    { tab: "devices", step: "devices", label: "新旧対照表（機器）" },
    { tab: "ifs", step: "ifs", label: "新旧対照表（ポート）" },
    { tab: "open", step: "book", label: "パラメータブックに書く" },
  ];

  // stepNo is the number of a step of the case as the row of the steps shows
  // it ("" when the case has no such step).
  function stepNo(id) {
    for (const f of flow()) {
      const i = f.steps.indexOf(id);
      if (i >= 0) return f.steps.length > 1 ? `${f.no}-${i + 1}` : String(f.no);
    }
    return "";
  }

  // flow is the big steps of the case, a screen each, in their order (spec
  // 14.25.1): the menu, the row of the steps of the home and the numbers in
  // the texts all count by it. steps are the ids of the steps of the tool
  // (internal/ops/progress.go) done on that screen.
  function flow() {
    const migration = !st.cas || st.cas.kind !== "新規";
    const head = migration ? [
      { page: "import", label: "取り込み", steps: ["old", "import"] },
      { page: "mapping", label: "新旧対照表", steps: ["devices", "ifs", "book"] },
      { page: "judge", label: "読めなかった行", steps: ["judge"] },
    ] : [{ page: "edit", label: "表の編集", steps: ["newbook", "first"] }]; // named as its screen is (spec 14.31.1)
    return head.concat([
      { page: "result", label: "生成とチェック", steps: ["generate", "findings"] },
      { page: "logs", label: "検証機のログ", steps: ["logs"], optional: true },
      { page: "deliver", label: "納品物", steps: ["deliver"] },
      { page: "verify", label: "投入後の確認", steps: ["verify"], optional: true },
    ]).map((x, i) => Object.assign({ no: i + 1 }, x));
  }

  function flowOf(page) {
    return flow().find((x) => x.page === page) || null;
  }

  // flowName is the name of a big step with its number: 「2. 新旧対照表」.
  function flowName(f) {
    return `${f.no}. ${f.label}${f.optional ? "（任意）" : ""}`;
  }

  // pageStep is the small line over the title of a screen of the steps:
  // which of the big steps it is (spec 14.25.1).
  function pageStep(page) {
    const f = st.cas && flowOf(page);
    return f ? h("div", { class: "page-step", id: "page-step" }, `工程 ${f.no} / ${flow().length}`) : null;
  }

  // partLabel is the name of a part of the mapping screen with the number of
  // its step (spec 14.22.11): the same as the row of the steps.
  function partLabel(tab) {
    const part = MAP_PARTS.find((x) => x.tab === tab);
    if (!part) return "";
    const n = stepNo(part.step);
    return (n ? n + ". " : "") + part.label;
  }

  // mapTabOf is the part of the mapping screen an operation is on.
  function mapTabOf(act) {
    return { "edit-devices": "devices", "edit-ifs": "ifs", "propose-ifs": "ifs", "redo-ifs": "ifs", "make-book": "open" }[act] || "";
  }

  // mapTabNow is the part the mapping screen opens at: the first of its
  // steps with something left, else the last (spec 14.17.2).
  function mapTabNow() {
    const steps = (st.steps && st.steps.steps) || [];
    for (const part of MAP_PARTS) {
      const x = steps.find((y) => y.id === part.step);
      if (x && x.state === "todo") return part.tab;
    }
    return "open";
  }

  function mapParts() {
    const mp = st.map;
    const steps = (st.steps && st.steps.steps) || [];
    return h("div", { class: "steps map-parts", id: "map-parts" }, MAP_PARTS.map((part) => {
      const x = steps.find((y) => y.id === part.step) || {};
      const word = x.state === "todo" && x.note ? x.note : STEP_WORDS[x.state] || "";
      return h("button", { type: "button", onclick: () => { mp.tab = part.tab; st.hint = ""; render(); },
        class: cls("step", x.state, mp.tab === part.tab && "on"), "data-part": part.tab, id: "map-part-" + part.tab },
      h("span", null, partLabel(part.tab)), h("span", { class: "st" }, word));
    }));
  }

  // ---- 新旧対照表（機器）をその場で書く (spec 14.21) ----

  function newDev() {
    return { sheet: null, for: null, pend: {}, pick: {}, only: "all", q: "", from: "", to: "", pre: "", post: "", bv: "", bm: "", msg: "", loading: false, err: "" };
  }

  // devLoad reads 新旧対照表（機器） with its choices; what was written here and
  // not saved stays.
  async function devLoad() {
    const mp = st.map;
    const md = mp.dform || newDev();
    mp.dform = md;
    md.loading = true;
    md.for = mp.view;
    try {
      md.sheet = await api().EditSheet("@devices");
      md.err = "";
    } catch (e) {
      md.err = errText(e);
    }
    md.loading = false;
    if (st.page === "mapping" && mp.tab === "devices" && !busy) render();
  }

  function devCol(md, k) {
    return md.sheet.columns.findIndex((c) => c.key === k);
  }

  function devBase(md, r, k) {
    const i = devCol(md, k);
    return i < 0 ? "" : (r.cells[i] || "").trim();
  }

  function devVal(md, r, k) {
    const p = md.pend[r.row];
    return p && k in p ? p[k] : devBase(md, r, k);
  }

  function devSet(md, r, k, v) {
    v = (v || "").trim();
    const p = md.pend[r.row] || {};
    if (v === devBase(md, r, k)) delete p[k];
    else p[k] = v;
    if (Object.keys(p).length) md.pend[r.row] = p;
    else delete md.pend[r.row];
  }

  function devRows(md) {
    return md.sheet.rows.filter((r) => r.row && devBase(md, r, "old_host"));
  }

  // devState: "todo" (no new host yet), "out" (not carried over: - , or
  // empty with a note, spec 14.18.1), "model" (no new model yet), "done".
  function devState(md, r) {
    const host = devVal(md, r, "new_host");
    if (host === "-") return "out";
    if (!host) return devBase(md, r, "note") ? "out" : "todo";
    return devVal(md, r, "new_model") ? "done" : "model";
  }

  const DEV_STATE = { todo: "未決", out: "持っていかない", model: "新機種が空", done: "済み" };

  function devShown(md) {
    const q = md.q.trim().toLowerCase();
    return devRows(md).filter((r) => (md.only !== "todo" || devState(md, r) === "todo" || devState(md, r) === "model")
      && (!q || devBase(md, r, "old_host").toLowerCase().includes(q) || devVal(md, r, "new_host").toLowerCase().includes(q)));
  }

  function devVendorCol(md) {
    return md.sheet.columns[devCol(md, "new_vendor")] || { choices: [] };
  }

  function devModelCol(md) {
    return md.sheet.columns[devCol(md, "new_model")] || { choices: [] };
  }

  function devVendorName(md, v) {
    const n = (devVendorCol(md).choiceNotes || {})[v];
    return v && n ? `${n}（${v}）` : v;
  }

  function devVendorOpts(md, now) {
    const list = (devVendorCol(md).choices || []).slice();
    if (now && !list.includes(now)) list.push(now);
    return [["", "（選ぶ）"]].concat(list.map((v) => [v, devVendorName(md, v)]));
  }

  function devModelOpts(md, vendor, now) {
    const col = devModelCol(md), forOf = col.choiceFor || {}, notes = col.choiceNotes || {};
    let list = col.choices || [];
    if (vendor) {
      const some = list.filter((m) => forOf[m] === vendor);
      if (some.length) list = some;
    }
    list = list.slice();
    if (now && !list.includes(now)) list.push(now);
    // The note of a model starts with the id of its pack: the vendor is in
    // the column beside it, so only the words of the model are shown.
    const words = (m) => (notes[m] || "").replace(new RegExp("^" + (forOf[m] || "").replace(/[^A-Za-z0-9_]/g, "") + "(・|$)"), "");
    return [["", "（選ぶ）"]].concat(list.map((m) => [m, words(m) ? `${m}  ${words(m)}` : m]));
  }

  // devPutModel puts a model, and the vendor it goes with (spec 14.18.2).
  function devPutModel(md, r, m) {
    devSet(md, r, "new_model", m);
    const to = m && (devModelCol(md).choiceFor || {})[m];
    if (to) devSet(md, r, "new_vendor", to);
  }

  // devPutVendor puts a vendor; a model of another vendor goes.
  function devPutVendor(md, r, v) {
    devSet(md, r, "new_vendor", v);
    const m = devVal(md, r, "new_model"), to = m && (devModelCol(md).choiceFor || {})[m];
    if (v && to && to !== v) devSet(md, r, "new_model", "");
  }

  // devMatch takes a pasted vendor as its ID or its name.
  function devMatchVendor(md, text) {
    const col = devVendorCol(md), t = text.trim().toLowerCase();
    if (!t) return "";
    for (const v of col.choices || []) {
      const n = ((col.choiceNotes || {})[v] || "").toLowerCase();
      if (v.toLowerCase() === t || (n && (n === t || devVendorName(md, v).toLowerCase() === t))) return v;
    }
    return text.trim();
  }

  // devDraw draws the form again where it is, keeping the place of the cursor.
  function devDraw() {
    const el = $("dev-form");
    if (!el) { render(); return; }
    const a = document.activeElement;
    const id = a && el.contains(a) ? a.id : "";
    const at = id && a.tagName === "INPUT" && a.type === "text" ? [a.selectionStart, a.selectionEnd] : null;
    const scroll = $("dev-scroll") ? $("dev-scroll").scrollTop : 0;
    el.replaceWith(devForm());
    if ($("dev-scroll")) $("dev-scroll").scrollTop = scroll;
    const b = id && $(id);
    if (b) {
      b.focus({ preventScroll: true });
      if (at) { try { b.setSelectionRange(at[0], at[1]); } catch (e) { /* not a text box */ } }
    }
  }

  // devMove goes to the new host name of the row above or below (spec 14.21.1).
  // rows are the rows as they were shown when the key was pressed: the row
  // just written may have left the list (only the undecided are shown), and
  // the next one is still the one that stood under it (spec 14.30.2).
  function devMove(md, r, by, rows) {
    rows = rows || devShown(md);
    let i = rows.findIndex((x) => x.row === r.row);
    if (i < 0) return;
    for (;;) {
      i += by;
      if (i < 0 || i >= rows.length) return;
      const b = $("dev-host-" + rows[i].row);
      if (b && !b.disabled) {
        b.focus();
        b.select();
        return;
      }
    }
  }

  // devSoft tells a typed name without drawing the form again: a button
  // pressed right after typing keeps its click.
  function devSoft(md, r) {
    const tr = $("dev-row-" + r.row);
    if (tr) {
      tr.classList.toggle("pend", r.row in md.pend);
      const s = devState(md, r);
      tr.className = tr.className.replace(/dev-(todo|out|model|done)/, "dev-" + s);
      const td = tr.lastElementChild;
      if (td) { td.textContent = DEV_STATE[s]; td.className = cls("small", "dev-st-" + s); }
    }
    const n = Object.keys(md.pend).length, b = $("dev-save"), t = $("dev-throw");
    if (b) { b.textContent = n ? `保存（${n} 台）` : "保存"; b.disabled = !n; }
    if (t) t.disabled = !n;
  }

  function devKey(e, md, r) {
    if (e.isComposing || e.keyCode === 229) return;
    if (e.key === "Enter" || e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      // The rows as the table shows them: what was typed is told at once
      // (oninput), so the row may be done already and yet on the screen.
      const drawn = new Set([...document.querySelectorAll("#dev-table tbody tr")].map((x) => x.id));
      const rows = devRows(md).filter((x) => drawn.has("dev-row-" + x.row));
      devSet(md, r, "new_host", e.target.value);
      devDraw();
      devMove(md, r, e.key === "ArrowUp" ? -1 : 1, rows);
    }
  }

  // devPaste puts lines copied from a column of Excel into this row and the
  // rows under it; a second and third column are the vendor and the model
  // (spec 14.21.1).
  function devPaste(e, md, r) {
    const text = (e.clipboardData || window.clipboardData).getData("text") || "";
    const lines = text.replace(/\r\n?/g, "\n").replace(/\n+$/, "").split("\n");
    if (lines.length <= 1 && !lines[0].includes("\t")) return; // one name: as it is typed
    e.preventDefault();
    const rows = devShown(md);
    const at = rows.findIndex((x) => x.row === r.row);
    let n = 0, over = 0;
    lines.forEach((line, i) => {
      const row = rows[at + i];
      if (!row) { if (line.trim()) over++; return; }
      const cells = line.split("\t");
      devSet(md, row, "new_host", cells[0]);
      if (cells.length > 1 && cells[1].trim()) devPutVendor(md, row, devMatchVendor(md, cells[1]));
      if (cells.length > 2 && cells[2].trim()) devPutModel(md, row, cells[2].trim());
      n++;
    });
    md.msg = `貼った ${n} 行を、${devBase(md, r, "old_host")} から下へ入れました（保存すると書きます）` + (over ? `。行が足りず、${over} 行は入れていません` : "");
    devDraw();
  }

  function devPicked(md) {
    return devRows(md).filter((r) => md.pick[r.row]);
  }

  // devRename makes the new host name of a row from its old one (spec 14.21.2).
  function devRename(md, old) {
    let x = old;
    if (md.from) x = x.split(md.from).join(md.to);
    return md.pre + x + md.post;
  }

  function devBulk(fn, said) {
    const md = st.map.dform;
    const rows = devPicked(md);
    if (!rows.length) { md.msg = "先に、左の □ で行を選んでください"; devDraw(); return; }
    for (const r of rows) fn(md, r);
    md.msg = `選んだ ${rows.length} 台${said}（保存すると書きます）`;
    devDraw();
  }

  // devChanged is what part 1 has written, as the rows of a draft.
  function devChanged(md) {
    const changed = [];
    for (const r of devRows(md)) {
      const p = md.pend[r.row];
      if (!p) continue;
      const old = {};
      for (const k in p) old[k] = r.cells[devCol(md, k)] || "";
      changed.push({ row: r.row, key: { old_host: r.cells[devCol(md, "old_host")] }, old, new: Object.assign({}, p) });
    }
    return changed;
  }

  async function devSave() {
    const md = st.map.dform;
    const changed = devChanged(md);
    if (!changed.length) { md.msg = "保存する変更はありません"; devDraw(); return; }
    if (!(await draftGuard("@devices", "新旧対照表（機器）"))) return;
    // The save writes at once (spec 14.22.3).
    let put = false;
    await run("新旧対照表（機器）を保存しています", async () => {
      await api().EditDraft({ sheet: "@devices", changed, added: [], deleted: [], columns: [] });
      put = true;
    });
    if (!put) return;
    const res = await saveBook("新旧対照表（機器）を保存しています");
    if (!res) {
      // Not written: what was written here stays in the draft of the table.
      st.map.dform = null;
      if (st.home) st.home.draft = changed.length;
      render();
      return;
    }
    // On to the ports, with the panel that ties them open (spec 14.21.3).
    const mp = st.map;
    mp.dform = null;
    mp.tab = "ifs";
    mp.redo = null;
    if (res.redo && res.redo.length) {
      const picked = {};
      for (const x of res.redo) picked[x] = true;
      mp.redo = { picked, view: null };
    }
    st.hint = "";
    await run("新旧対照表を読み直しています", async () => {
      mp.view = await api().Mapping();
      if (st.home) st.home = await api().Home();
      st.mig.msg = (res.message || "").replace(/^保存しました(（.*?）)?/, `保存しました（${changed.length} 台）`);
      st.mig.detail = res.detail || null;
    });
    loadNext(); // the steps are counted again at once (spec 14.22.3)
    if (!mp.redo && (mp.view.hosts || []).length) {
      mp.link = null;
      await linkLoad();
    }
  }

  async function devThrow() {
    const md = st.map.dform;
    const n = Object.keys(md.pend).length;
    if (n && !(await ask("書いたものを捨てる", `保存していない ${n} 台の変更を捨てますか。`, "捨てる", true))) return;
    md.pend = {};
    md.msg = "";
    devDraw();
  }

  function devRow(md, r) {
    const old = devBase(md, r, "old_host");
    const host = devVal(md, r, "new_host"), vend = devVal(md, r, "new_vendor"), model = devVal(md, r, "new_model");
    const s = devState(md, r), out = host === "-";
    const dup = host && !out && md.dups[host] > 1;
    const vSel = select(devVendorOpts(md, vend), vend, (v) => { devPutVendor(md, r, v); devDraw(); });
    vSel.id = "dev-vendor-" + r.row;
    vSel.disabled = out;
    const mSel = select(devModelOpts(md, vend, model), model, (m) => { devPutModel(md, r, m); devDraw(); });
    mSel.id = "dev-model-" + r.row;
    mSel.disabled = out;
    return h("tr", { id: "dev-row-" + r.row, class: cls(r.row in md.pend && "pend", "dev-" + s), "data-old": old },
      h("td", null, h("input", { type: "checkbox", checked: !!md.pick[r.row], id: "dev-pick-" + r.row,
        onclick: (e) => {
          rangePick(e, "dev-table", devShown(md).map((x) => x.row), r.row, e.target.checked, (x, on) => { if (on) md.pick[x] = true; else delete md.pick[x]; });
          devDraw();
        } })),
      h("td", { class: "mono" }, old),
      h("td", { class: "dim small", "data-tip": devBase(md, r, "old_vendor") || null }, (devVendorCol(md).choiceNotes || {})[devBase(md, r, "old_vendor")] || devBase(md, r, "old_vendor")),
      h("td", null, h("input", { type: "text", id: "dev-host-" + r.row, class: cls("dev-host", dup && "dup"), value: out ? "" : host, disabled: out,
        placeholder: out ? "持っていかない" : "新ホスト名", title: "Enter・↓ で下の行へ。Excel の列を貼れます",
        oninput: (e) => { devSet(md, r, "new_host", e.target.value); devSoft(md, r); },
        onchange: () => devSoft(md, r), onkeydown: (e) => devKey(e, md, r), onpaste: (e) => devPaste(e, md, r) })),
      h("td", null, vSel),
      h("td", null, mSel),
      h("td", { class: "center" }, h("input", { type: "checkbox", checked: out, id: "dev-out-" + r.row, title: "持っていかない（新ホスト名を - にします）",
        onchange: (e) => { devSet(md, r, "new_host", e.target.checked ? "-" : ""); devDraw(); } })),
      h("td", { class: cls("small", "dev-st-" + s) }, DEV_STATE[s] + (dup ? "・同じ新ホスト名あり" : "")));
  }

  function devForm() {
    const md = st.map.dform;
    const rows = devRows(md), shown = devShown(md);
    md.dups = {};
    for (const r of rows) {
      const x = devVal(md, r, "new_host");
      if (x && x !== "-") md.dups[x] = (md.dups[x] || 0) + 1;
    }
    const picked = devPicked(md), pendN = Object.keys(md.pend).length;
    const todo = rows.filter((r) => devState(md, r) === "todo").length;
    const olds = [...new Set(rows.map((r) => devBase(md, r, "old_vendor")).filter(Boolean))];
    const allOn = shown.length > 0 && shown.every((r) => md.pick[r.row]);
    const ex = picked.slice(0, 3).map((r) => `${devBase(md, r, "old_host")} → ${devRename(md, devBase(md, r, "old_host"))}`).join("、");
    const bvSel = select(devVendorOpts(md, md.bv), md.bv, (v) => { md.bv = v; const to = (devModelCol(md).choiceFor || {})[md.bm]; if (v && to && to !== v) md.bm = ""; devDraw(); });
    bvSel.id = "dev-bulk-vendor";
    const bmSel = select(devModelOpts(md, md.bv, md.bm), md.bm, (m) => { md.bm = m; const to = (devModelCol(md).choiceFor || {})[m]; if (to) md.bv = to; devDraw(); });
    bmSel.id = "dev-bulk-model";
    const oldSel = select([["", "旧メーカーで選ぶ ▼"]].concat(olds.map((v) => [v, devVendorName(md, v)])), "", (v) => {
      for (const r of rows) if (devBase(md, r, "old_vendor") === v) md.pick[r.row] = true;
      devDraw();
    });
    oldSel.id = "dev-pick-old";
    const txt = (k, ph, id, size) => h("input", { type: "text", id, value: md[k], placeholder: ph, size: size || 8,
      oninput: (e) => { md[k] = e.target.value; const p = $("dev-ren-ex"); if (p) p.textContent = devPicked(md).slice(0, 3).map((r) => `${devBase(md, r, "old_host")} → ${devRename(md, devBase(md, r, "old_host"))}`).join("、"); } });
    return h("div", { id: "dev-form" },
      md.msg ? h("div", { class: "box info", id: "dev-msg" }, button("閉じる", () => { md.msg = ""; devDraw(); }, { class: "link close" }), md.msg) : null,
      h("div", { class: "row dev-filter" },
        seg([["all", `すべて（${rows.length}）`], ["todo", `未決（${rows.filter((r) => ["todo", "model"].includes(devState(md, r))).length}）`]], md.only, (v) => { md.only = v; devDraw(); }),
        h("input", { type: "search", id: "dev-q", value: md.q, placeholder: "ホスト名で絞る", oninput: (e) => { md.q = e.target.value; devDraw(); } }),
        // Picking rows, for writing them together (spec 14.27.2): a group
        // of its own beside the filter, the number at the right end (spec
        // 14.31.1).
        h("span", { class: "dev-pickers" }, h("span", { class: "dim small" }, "まとめて選ぶ:"),
          button("未決を選ぶ", () => { for (const r of rows) if (devState(md, r) === "todo") md.pick[r.row] = true; devDraw(); }, { class: "link", id: "dev-pick-todo", title: "新ホスト名が未決の行の、左の □ に印を付けます" }),
          olds.length > 1 ? oldSel : null),
        h("span", { class: "dim small dev-left" }, todo ? `新ホスト名が未決: ${todo} 台` : "すべての機器の新ホスト名が済みです")),
      h("div", { class: "dev-scroll", id: "dev-scroll" },
        h("table", { class: "dev-table", id: "dev-table" },
          h("thead", null, h("tr", null,
            h("th", { "data-tip": "行を選ぶと、表の下に「選んだ機器に、同じ新メーカー・新機種をまとめて入れる」などの欄が出ます。台数が多いときに使います" },
              h("input", { type: "checkbox", checked: allOn, id: "dev-pick-all",
                onchange: (e) => { for (const r of shown) { if (e.target.checked) md.pick[r.row] = true; else delete md.pick[r.row]; } devDraw(); } })),
            ...["旧ホスト名", "旧メーカー"].map((x) => h("th", { "data-tip": HEAD_TIPS[x] }, x)),
            ...["新ホスト名", "新メーカー", "新機種"].map((x) => h("th", { class: "w", "data-tip": HEAD_TIPS[x] }, x)),
            h("th", { "data-tip": "チェックすると、その旧機器を新しい機器に持っていきません（新ホスト名が - になります）" }, "持っていかない"),
            h("th", { "data-tip": "未決 = 新ホスト名をまだ決めていない。新機種が空 = 新ホスト名はあるが新機種が空（ポートの案が作れません）。済み・持っていかない" }, "状態"))),
          h("tbody", null, shown.length ? shown.map((r) => devRow(md, r)) : h("tr", null, h("td", { colspan: 8, class: "dim" }, rows.length ? "絞り込みに合う機器はありません" : "旧機器がありません。旧コンフィグを取り込むと並びます"))))),
      // Only when rows are picked (spec 14.27.2).
      picked.length ? h("div", { class: "dev-bulk", id: "dev-bulk" },
        h("div", { class: "row" },
          h("b", null, `選んだ ${picked.length} 台に:`),
          h("span", null, "新メーカー"), bvSel, h("span", null, "新機種"), bmSel,
          button("入れる", () => devBulk((m, r) => { if (md.bv) devPutVendor(m, r, md.bv); if (md.bm) devPutModel(m, r, md.bm); }, "に新メーカー・新機種を入れました"),
            { disabled: !md.bv && !md.bm, id: "dev-bulk-put" }),
          button("選択を外す", () => { md.pick = {}; devDraw(); }, { class: "link", id: "dev-pick-none" })),
        h("div", { class: "row" },
          button("新ホスト名を旧ホスト名のままにする", () => devBulk((m, r) => devSet(m, r, "new_host", devBase(m, r, "old_host")), "の新ホスト名を旧ホスト名にしました"), { id: "dev-bulk-same", title: "名前を変えない更改のときに" }),
          button("持っていかない", () => devBulk((m, r) => devSet(m, r, "new_host", "-"), "を持っていかないにしました"), { id: "dev-bulk-out" }),
          button("新ホスト名を空に戻す", () => devBulk((m, r) => devSet(m, r, "new_host", ""), "の新ホスト名を空にしました"), { id: "dev-bulk-clear" })),
        h("details", { class: "fold-menu", id: "dev-ren", open: !!(md.from || md.pre || md.post) || !!st.folds["dev-ren"], ontoggle: (e) => { if (!(md.from || md.pre || md.post)) st.folds["dev-ren"] = e.target.open; } },
          h("summary", null, "名前の付け方で新ホスト名を作る"),
          h("div", { class: "row" },
            h("span", null, "旧ホスト名の"), txt("from", "この文字を", "dev-ren-from"), h("span", null, "→"), txt("to", "この文字に", "dev-ren-to"),
            h("span", null, "前に"), txt("pre", "", "dev-ren-pre", 5), h("span", null, "後ろに"), txt("post", "", "dev-ren-post", 5),
            button("新ホスト名に入れる", () => {
              if (!md.from && !md.pre && !md.post) { md.msg = "付け替える文字か、前・後ろに付ける文字を入れてください"; devDraw(); return; }
              devBulk((m, r) => devSet(m, r, "new_host", devRename(m, devBase(m, r, "old_host"))), "の新ホスト名を、旧ホスト名から付け替えました");
            }, { id: "dev-ren-go" })),
          h("p", { class: "dim small", id: "dev-ren-ex" }, ex))) : null,
      h("div", { class: "row dev-save" },
        button(pendN ? `保存（${pendN} 台）` : "保存", devSave, { class: "primary", disabled: !pendN, id: "dev-save" }),
        button("書いたものを捨てる", devThrow, { id: "dev-throw", disabled: !pendN }),
        tip(`書いた所は色が付きます。保存するまで、パラメータブックは変わりません。保存するとすぐパラメータブックに書き、新旧対照表（ポート）の案を作って「${partLabel("ifs")}」へ進みます`)));
  }

  // devCard is the place in part 1 where 新旧対照表（機器） is written (spec 14.21).
  function devCard() {
    const mp = st.map;
    if (st.home && st.home.draft) {
      return h("div", { class: "box warn", id: "dev-form" }, "表の編集に、保存していない変更があります。ここで書く前に、保存するか、表の編集で続けてください。 ",
        h("div", { class: "row" },
          button("下書きを保存する", saveDraftHere, { class: "primary", id: "dev-draft-save" }),
          button("表で編集", () => openEdit({ sheet: "@devices" }))));
    }
    const md = mp.dform;
    if (!md || (!md.loading && md.for !== mp.view && !Object.keys(md.pend).length)) {
      if (!md || !md.loading) setTimeout(devLoad, 0);
      if (md) md.loading = true;
      else mp.dform = Object.assign(newDev(), { loading: true });
      return h("div", { id: "dev-form", class: "dim" }, "新旧対照表（機器）を読んでいます…");
    }
    if (md.err) return h("div", { class: "box error", id: "dev-form" }, md.err,
      h("div", { class: "row" }, button("もう一度読む", () => { mp.dform = null; render(); }, { id: "dev-retry" })));
    if (!md.sheet) return h("div", { id: "dev-form", class: "dim" }, "新旧対照表（機器）を読んでいます…");
    return devForm();
  }

  // ifsShown is 新旧対照表（ポート） as the part shows it: an empty new name is
  // told from - (spec 14.22.7).
  function ifsShown(t) {
    const ci = t.header.indexOf("新 IF 名");
    if (ci < 0) return t;
    return Object.assign({}, t, { rows: t.rows.map((r) => r.map((x, i) => (i !== ci ? x : !x ? "（未決）" : x === "-" ? "-（持っていかない）" : x))) });
  }

  // devToEdit opens 新旧対照表（機器） in the table editor; what was written in
  // part 1 and not saved goes into the draft of the table first (spec
  // 14.22.4).
  async function devToEdit() {
    const md = st.map.dform;
    const changed = md && md.sheet ? devChanged(md) : [];
    if (changed.length) {
      let ok = false;
      await run("書きかけを表の編集に移しています", async () => {
        await api().EditDraft({ sheet: "@devices", changed, added: [], deleted: [], columns: [] });
        ok = true;
      });
      if (!ok) return;
      st.map.dform = null;
    }
    openEdit({ sheet: "@devices" });
  }

  // linkPart is the table of the ports of part 4, read the first time the
  // part is shown (spec 14.23.1).
  function linkPart(v) {
    const mp = st.map;
    if (!(v.hosts || []).length && !(mp.link && linkHosts(mp.link).length)) return null;
    if (st.home && st.home.draft && !mp.link) {
      return h("div", { class: "box warn", id: "link" }, "表の編集に、保存していない変更があります。ここで選ぶ前に、保存するか、表の編集で続けてください。 ",
        h("div", { class: "row" },
          button("下書きを保存する", saveDraftHere, { class: "primary", id: "link-draft-save" }),
          button("表で編集", () => openEdit({ sheet: "@ifs" }))));
    }
    if (!mp.link) {
      if (mp.linkErr) return h("div", { class: "box error", id: "link-wait" }, mp.linkErr,
        h("div", { class: "row" }, button("もう一度読む", () => { mp.linkErr = ""; render(); }, { id: "link-retry" })));
      if (!mp.linkWait) setTimeout(linkLoad, 0);
      return h("div", { class: "dim", id: "link-wait" }, "新旧対照表（ポート）を読んでいます…");
    }
    return linkCard();
  }

  function mappingPage() {
    const mp = st.map;
    const v = mp.view;
    const out = [
      mp.back === "ccheck" ? h("div", { class: "row" }, button("◀ コンフィグチェックへ戻る", () => go("ccheck"), { class: "primary", id: "map-back-cc" })) : null,
      h("h1", null, "新旧対照表"),
      lead("旧機器と新しい機器の割り当てを、下の段の左から順に決めます。押した段の中に、することとボタンが出ます。", "dim"),
      draftNote(),
    ];
    if (!v) return out;
    if (v.notes && v.notes.length) {
      out.push(h("div", { class: "box warn one row", id: "map-not-imported" },
        h("span", { "data-tip": v.notes.join("\n") }, `取り込めていないファイルが ${v.notes.length} 個あります。`),
        button("1. 取り込みで確かめる", () => { st.imp.source = "old"; go("import"); }, { id: "map-to-import", title: "取り込みの画面で、メーカーパックや取り込むファイルを選びます" })));
    }
    if (!v.hasBook) {
      out.push(h("div", { class: "box info" }, `パラメータブック ${v.book} はまだありません。旧コンフィグを取り込むと作られます。`),
        h("div", { class: "row" }, button(goLabel("import"), () => { st.imp.source = "old"; go("import"); }, { id: "map-go-import" })));
      return out;
    }
    const n = (label) => {
      const x = (v.counts || []).find((p) => p.label === label);
      return x ? +x.value : 0;
    };
    const again = async () => { st.map.view = await api().Mapping(); };
    const reload = button("読み直す", loadMapping, { class: "link", title: "Excel で直した後に、パラメータブックを読み直します" });
    const excel = button("ブックを Excel で開く", () => show(st.cas.book), { title: "書いたら保存して閉じ、「読み直す」を押します" });
    out.push(mapParts(), tell(st.mig), boxes("warn", v.problems));
    if (mp.tab === "devices") {
      const left = n("うち新ホスト名が未決");
      const gone = n("うち持っていかない（新ホスト名が - か、空で備考あり）");
      out.push(h("div", { class: "card", id: "map-devices" },
        h("h2", null, partLabel("devices")),
        h("p", null, "旧機器ごとに、新ホスト名を打ち、新メーカー・新機種を ▼ で選んで「保存」します。",
          tip("新ホスト名の欄で Enter・↓ を押すと下の行へ進みます。Excel の列を写して貼ると、その行から下へまとめて入ります（2 列目・3 列目に新メーカー・新機種があれば、それも入ります）。左の □ で行を選ぶと、選んだ機器にまとめて入れられます。持っていかない機器は「持っていかない」にチェックします（理由は備考に）。")),
        // The table editor in sight, above the table (spec 14.22.4); what the
        // buttons are for is in their ⓘ (spec 14.27.3).
        h("div", { class: "row" },
          button("表で編集", devToEdit, { id: "edit-devices" }),
          tip("備考を書くときや、行を足すときに。ここで書きかけたものは、表の編集に持っていきます"),
          excel, reload,
          tip("Excel で書いたら、保存して閉じてから「読み直す」を押してください")),
        !left || gone ? h("p", { class: "dim small" }, (left ? "" : "すべての機器が済みです。") + (gone ? `持っていかない機器: ${gone} 台` : "")) : null,
        devCard()));
    } else if (mp.tab === "ifs") {
      const left = n("うち新 IF 名が未決");
      const card = h("div", { class: "card", id: "map-ifs" },
        h("h2", null, partLabel("ifs")),
        h("p", null, left ? "新 IF を選びます。" : "すべての旧 IF が済みです。",
          tip("新機種を選んだ機器には、ツールの案が入っています（合っていれば、そのままで大丈夫です）。")),
        h("details", { class: "fold-menu", id: "ifs-help", open: !!st.folds["ifs-help"], ontoggle: (e) => { st.folds["ifs-help"] = e.target.open; } },
          h("summary", null, "選び方のこつ"),
          h("ul", { class: "small" },
            h("li", null, "新しい機器に持っていかない IF は「-（持っていかない）」を選びます。設定のない旧 IF は「まとめて」の「設定のない旧 IF を「-」にする」で一度に - にできます"),
            h("li", null, "使用中の IF を選ぶと、前にその IF を選んでいた旧 IF は（未決）に戻ります"),
            h("li", null, "旧の VLAN の IF に、新しい機器の VLAN の IF を選んだら、その VLAN に入る物理ポートは、旧のアクセスポート（旧 IF の設定に「アクセス VLAN」）の行で新しい物理ポートを選ぶと決まります。旧にないポートは、表の下の「新しい機器の、まだ使っていない物理ポート」で、入れる VLAN を ▼ で選びます"),
            h("li", null, "形が同じ機器が何台もあるときは、1 台を選び終えてから「まとめて」の「この機器の選び方を同じ形の機器へ写す」を押します"))),
        mp.redo ? redoCard(v) : null,
        linkPart(v),
        h("details", { class: "fold-menu", id: "ifs-more", open: !!st.folds["ifs-more"], ontoggle: (e) => { st.folds["ifs-more"] = e.target.open; } },
        h("summary", null, "そのほか（表の編集・案を作る・Excel・全機器の一覧）"),
        h("div", { class: "row" },
          button("表で編集", () => openEdit({ sheet: "@ifs" }), { id: "edit-ifs" }),
          button("案を作る", proposeIfs, { id: "propose-ifs" }),
          tip("旧コンフィグを読み直し、新ホスト名を書いた機器の新旧対照表（ポート）の行を足し、空の新 IF 名を案で埋めます（人が書いた名前と - は変えません）。Excel で新旧対照表（機器）を書いたときに押してください"),
          button("案を作り直す", () => openRedo([]), { disabled: !(v.hosts || []).length, id: "redo-ifs" }),
          tip("後から新機種を書いた・変えた機器の案を、今の機種で作り直します。ツールの案（根拠のある行）だけを入れ替え、人が書いた名前は変えません"),
          excel, reload),
        h("p", { class: "dim small" }, `表の編集で、機器を絞らずに保存すると「${partLabel("open")}」へ進みます。`),
        h("h3", null, "全機器の一覧（読むだけ）"),
        tableView(ifsShown(v.ifs), { id: "mapping/ifs" })));
      out.push(card);
    } else {
      const open = v.open.rows.length;
      // What is left to decide: the findings not approved (spec 14.23.4).
      const left = (v.findings || []).filter((f) => f.state === "open" && f.severity !== "info").length;
      const bookStep = ((st.steps && st.steps.steps) || []).find((x) => x.id === "book") || {};
      const written = mp.book && mp.book.from === "old";
      out.push(h("div", { class: "card", id: "map-open" },
        h("h2", null, "未決のところを確かめる"),
        h("p", null, !open
          ? "未決のところはありません。下の「パラメータブックに書く」へ進みます。"
          : left
            ? [`未決のところが ${left} 件あります。直すか、このままでよければ承認します。`,
              tip(`直すときは「${partLabel("devices")}」か「${partLabel("ifs")}」に戻って直します。このまま進めてよいものは承認します。`)]
            : `未決のところ ${open} 件は、すべて承認済みです。下の「パラメータブックに書く」へ進みます。`),
        open ? migTable(v.open, v.findings, "mapping/open", again, null, true) : null,
        h("div", { class: "row" }, reload)),
      h("div", { class: "card", id: "map-write" },
        h("h2", null, partLabel("open")),
        h("p", null, "旧コンフィグの設定を、新しいホスト名・IF 名に置き換えて、パラメータブックに書きます。",
          tip("パラメータブックの各シート（機器・インタフェース・経路など）に書き込みます。ここから先は、このパラメータブックが新しい機器の設計の元になります。")),
        bookStep.state === "done" && !written ? lead("パラメータブックには、もう書いてあります。旧コンフィグや新旧対照表を直したときは、もう一度押すと、足りない行を足します（すでにある行は変えません）。", "dim small") : null,
        h("div", { class: "row" }, button(written ? "もう一度書く" : "パラメータブックに書く", () => makeBook("old", false),
          { class: isNext("make-book") && !written ? "primary" : null, id: "make-book", title: "書く前に、今のパラメータブックの控えを取ります" })),
        written ? bookResult(mp.book) : null,
        h("details", { class: "fold-menu", id: "write-more", open: !!st.folds["write-more"], ontoggle: (e) => { st.folds["write-more"] = e.target.open; } },
          h("summary", null, "作り直す（手で直した値を消して、書き直す）"),
          h("div", { class: "row" },
            button("作り直して書く", async () => {
              if (!(await ask("パラメータブックを作り直す", "パラメータブックの、新旧対照表のほかのシート（機器・インタフェース・経路など）を空にしてから、旧コンフィグから書き直します。画面の表や Excel で手で直した値は消えます（書く前のパラメータブックの控えは残ります）。新旧対照表のシートは変えません。作り直しますか。", "作り直す", true))) return;
              makeBook("old", true);
            }, { id: "make-book-again" })))));
    }
    return out;
  }

  // ---- 結果 ----

  const NO_DEVICE = "-"; // the findings that belong to no one device

  async function generate(checkOnly) {
    let done = false;
    await run(checkOnly ? "チェックしています" : "コンフィグを生成してチェックしています", async () => {
      const v = checkOnly ? await api().Check() : await api().Generate();
      newResult();
      showResult(v);
      // The card at the top tells the time of the last generation.
      st.home = await api().Home();
      // The findings to fix or approve come first, as the next step is
      // to clear them (spec 14.18.6).
      const todo = st.res.view.findings.some((f) => (f.state === "open" || f.state === "fix") && (f.severity === "error" || f.severity === "warning"));
      st.res.tab = todo ? "findings" : "devices";
      if (todo) st.res.state = "todo";
      st.page = "result";
      done = true;
    }, true, "台");
    if (done && st.res.view) genDone(st.res.view, checkOnly);
  }

  // genSum reads the counts of a result: what was written, what was not,
  // and the findings left to fix or approve (spec 14.28.5).
  function genSum(v) {
    const n = (label) => {
      const p = (v.counts || []).find((x) => x.label === label);
      return p ? Number(String(p.value).replace(/[^0-9]/g, "")) || 0 : 0;
    };
    const has = (label) => (v.counts || []).some((x) => x.label === label);
    const r = {
      checkOnly: has("チェックだけ行った機器"), all: n("機器"), wrote: n("コンフィグを生成した機器"),
      failed: n("コンフィグを最後まで作れなかった機器"), blocked: n("値の誤りで生成していない機器"), skipped: n("今回は対象外の機器"),
      err: n("未承認のエラー"), warn: n("未承認の警告"), approved: n("承認済みの指摘"), infoN: n("情報"),
    };
    r.target = r.all - r.skipped;
    r.todo = r.err + r.warn > 0;
    r.title = r.checkOnly
      ? (r.todo ? "チェックしました（直すか承認する指摘があります）" : "チェックしました（直す指摘はありません）")
      : !r.wrote ? "コンフィグを生成できませんでした"
        : r.wrote < r.target ? "生成できなかった機器があります"
          : r.todo ? "全機器のコンフィグを生成しました（直すか承認する指摘があります）" : "全機器のコンフィグを生成しました";
    return r;
  }

  // genSentence is the result in one sentence (spec 14.28.5), with the
  // numbers to look at marked.
  function genSentence(v, r) {
    const warnN = (text, value, kind) => h("b", { class: value ? "warn-n " + (kind || "bad") : null }, text);
    const out = [];
    if (r.checkOnly) out.push(`${r.all} 台をチェックしました（コンフィグは生成していません）。`);
    else {
      // The number that went well has no colour; red is for the devices not
      // generated, with their names (spec 14.30.5).
      const names = (state) => (v.devices || []).filter((d) => d.host && d.state === state).map((d) => d.host);
      const who = (list) => (list.length ? `（${list.slice(0, 5).join("、")}${list.length > 5 ? " ほか" : ""}）` : "");
      out.push(`${r.target} 台のうち ${r.wrote} 台のコンフィグを生成しました`);
      if (r.wrote && v.dir) out.push(h("span", { class: "dim small", "data-tip": v.dir }, `（出力フォルダ ${String(v.dir).split("/").pop()}）`));
      const not = [];
      if (r.blocked) not.push(warnN(`値の誤りで生成していない機器 ${r.blocked} 台${who(names("blocked"))}`, r.blocked));
      if (r.failed) not.push(warnN(`コンフィグを最後まで作れなかった機器 ${r.failed} 台${who(names("failed"))}`, r.failed));
      if (r.skipped) not.push(`今回は対象外 ${r.skipped} 台`);
      if (not.length) out.push("。", not.flatMap((x, i) => (i ? ["・", x] : [x])));
      out.push("。");
    }
    if (r.todo) out.push("直すか承認する指摘: ", warnN(`エラー ${r.err}`, r.err), "・", warnN(`警告 ${r.warn}`, r.warn, "warn"));
    else out.push("直すか承認する指摘はありません");
    out.push(`（承認済み ${r.approved}・情報 ${r.infoN}）。`);
    return out;
  }

  // genDone tells, in a window, what the generation came to and what to do
  // next (spec 14.28.5).
  async function genDone(v, checkOnly) {
    const r = genSum(v);
    let p = null;
    try {
      p = await api().Steps(true);
    } catch (e) {
      p = null;
    }
    if (p) {
      st.steps = p;
      st.next = p.next;
      drawNext();
    }
    // The right button goes where the band of the next step goes (spec
    // 14.30.5): to the findings of this screen, or on to the next step.
    const n = p && p.next;
    const btns = [{ id: "close", label: "閉じる" }];
    if ((n && n.page === "result" && n.act === "findings") || (!n && (r.todo || r.blocked || r.failed))) btns.push({ id: "findings", label: "指摘を見る", cls: "primary" });
    else if (n && n.page && n.page !== "result") btns.push({ id: "next", label: goLabel(n.page), cls: "primary" });
    const body = h("div", { id: "gen-done" },
      h("p", { class: "import-sum" }, genSentence(v, r)));
    const a = await dialog(r.title, body, btns);
    if (a === "findings") {
      st.res.tab = "findings";
      st.res.state = "todo";
      if (st.page !== "result") go("result");
      else render();
    } else if (a === "next") {
      goStep(n.page, n.act);
    }
  }

  // newResult closes what was open for the result before: the configuration
  // shown is of the generation before (spec 14.30.2), and an approval is
  // for the one finding again.
  function newResult() {
    const rs = st.res;
    rs.conf = null;
    rs.confHost = "";
    rs.scope = "";
  }

  // showResult takes a new result and keeps what was picked, if it is still there.
  function showResult(v) {
    const rs = st.res;
    rs.view = v;
    if (rs.by == null || !rs.by.trim()) rs.by = v.by;
    if (!v.findings.some((f) => f.key === rs.sel)) rs.sel = "";
    if (rs.device && rs.device !== NO_DEVICE && !v.devices.some((d) => d.host === rs.device)) rs.device = "";
  }

  // when gives a time of the tool as the clock of this machine shows it.
  function when(text) {
    const d = new Date(text);
    if (!text || isNaN(d.getTime())) return text || "";
    const two = (n) => String(n).padStart(2, "0");
    return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())} ${two(d.getHours())}:${two(d.getMinutes())}`;
  }

  // genCard is the top of the screen 生成とチェック (spec 14.25.3): the
  // buttons, the time of the last generation and the settings of the checks.
  function genCard() {
    const m = st.home;
    const hasBook = !!(m && m.hasBook);
    return h("div", { class: "card", id: "gen-card" },
      h("p", null, "パラメータブックをチェックして、全機器のコンフィグとレポートを出力フォルダに書きます。",
        tip("作るのは、コンフィグ・チェック結果表・変更一覧（2 回目から）です。値の誤りがある機器のコンフィグは生成しません。\n変えるコマンドだけの投入（設定変更の案件）は、左のメニューの「そのほか」の「差分の投入」で作ります。")),
      h("p", { class: "dim" }, !hasBook ? "パラメータブックがまだありません。" : m.lastGen ? `最後の生成: ${m.lastGen}` : "まだ生成していません。"),
      h("div", { class: "row" },
        button("生成とチェック", () => generate(false), { class: !m || !m.lastGen || isNext("generate") ? "primary" : null, disabled: !hasBook, id: "generate" }),
        button("チェックだけ", () => generate(true), { disabled: !hasBook, id: "check-only" }),
        st.cks ? null : button("チェックの設定", openChecks, { id: "checks-open", title: "チェックごとに重大度を変えたり、止めたりします" })));
  }

  function resultPage() {
    const rs = st.res;
    const v = rs.view;
    const hasBook = !!(st.home && st.home.hasBook);
    if (!v) {
      // After the case was opened again: the newest output is shown (spec
      // 14.10.6).
      if (hasBook && !rs.lastTried && st.cas) {
        rs.lastTried = true;
        setTimeout(loadLastResult, 0);
      }
      return [
        h("h1", null, "生成とチェック"),
        genCard(),
        st.cks ? checksPart() : null,
        h("p", { class: "dim" }, hasBook
          ? "まだ結果がありません。「生成とチェック」か「チェックだけ」を押すと、ここに出ます。"
          : (st.cas && st.cas.kind === "新規" ? "パラメータブックがまだありません。「1. 表の編集」の「空のブックを作る」で作ります。" : "パラメータブックがまだありません。旧コンフィグを取り込むと作られます。")),
      ];
    }
    const todo = v.findings.filter((f) => f.state === "open" || f.state === "fix").length;
    // The tabs in two groups: where a person acts, and what is only to be
    // read (spec 14.32).
    const act = [
      ["findings", `指摘（未承認 ${todo} / 全 ${v.findings.length}）`],
      ["approvals", `承認（${v.approvals.length}）`],
    ];
    const look = [
      ["devices", `機器（${v.devices.length}）`],
      ["checks", `チェック項目（${v.checks.rows.length}）`],
      ["changes", "変更"],
    ];
    if (v.rewrite) look.splice(1, 0, ["rewrite", "書き換え結果"]);
    if (rs.tab === "rewrite" && !v.rewrite) rs.tab = "devices";
    const pickTab = (x) => { rs.tab = x; render(); };
    const out = [
      h("h1", null, "生成とチェック"),
      genCard(),
      st.cks ? checksPart() : null,
      h("h2", null, v.title),
      tell(v, "message"),
      draftNote(),
      ...resultSummary(v),
      v.draft ? h("div", { class: "row", id: "draft-result" },
        button("表の編集へ戻る", () => openEdit(null)),
        h("span", { class: "dim small" }, "直したら、表の編集の「保存してチェック」で保存して、チェックし直します。")) : h("div", { class: "row" },
        button("表で編集", () => openEdit(null), { title: "パラメータブックを、画面の表で編集します" }),
        button("ブックを Excel で開く", () => show(st.cas.book), { title: "パラメータブックを Excel で開きます" }),
        // The reports and the folder are folded: the findings below are the
        // work (spec 14.18.8).
        h("details", { class: "fold-menu", id: "result-files", open: !!st.folds["result-files"], ontoggle: (e) => { st.folds["result-files"] = e.target.open; } }, h("summary", null, "レポート・出力フォルダを開く"),
          h("div", { class: "row" },
            button("チェック結果表を Excel で開く", () => show(v.report.xlsx)),
            button("チェック結果表をブラウザで開く", () => show(v.report.html)),
            v.rewriteReport && v.rewriteReport.xlsx ? button("書き換えレポートを Excel で開く", () => show(v.rewriteReport.xlsx)) : null,
            v.changes.has ? button("変更一覧を Excel で開く", () => show(v.changes.report.xlsx)) : null,
            v.changes.has ? button("変更一覧をブラウザで開く", () => show(v.changes.report.html)) : null,
            button("出力フォルダを開く", () => show(v.dir))))),
    ];
    const draw = { devices: resultDevices, findings: resultFindings, checks: () => tableView(v.checks, { id: "result/checks", hide: ["単位", "指摘の件数"] }), approvals: resultApprovals, changes: resultChanges, rewrite: resultRewrite };
    // The tabs and what they show are in one frame: the tabs change only
    // what is in it (spec 14.32).
    out.push(h("div", { class: "tab-box", id: "tab-box" },
      h("div", { class: "row tab-groups", id: "tabs" },
        h("span", { class: "tab-group" }, h("span", { class: "tab-group-name" }, "対応する"), seg(act, rs.tab, pickTab)),
        h("span", { class: "tab-group" }, h("span", { class: "tab-group-name" }, "見るだけ"), seg(look, rs.tab, pickTab))),
      tabGuide(v, rs.tab),
      draw[rs.tab](v)));
    return out;
  }

  // TAB_GUIDE tells of each tab of the result what it is for (what: one
  // sentence on the screen), what can be done in it (more: in ⓘ), and where
  // to go to change things (spec 14.32; one line since 14.48.4).
  const TAB_GUIDE = {
    findings: { act: true, what: "チェックで見つかった問題です。", more: "意図したものはここで承認できます。値はここでは直りません。", fix: ["edit"] },
    approvals: { act: true, what: "この案件で承認した指摘の一覧です。", more: "ここで承認を取り消せます。承認を付けるのは「指摘」のタブです。", fix: ["findings"] },
    devices: { what: "機器ごとの生成の結果と、作ったコンフィグです。", more: "コンフィグを見る・コピーするだけです。機器を押すと、その機器の指摘を出します。", fix: ["edit"] },
    rewrite: { what: "旧コンフィグの全行が、新でどうなったかの一覧です。", more: "パラメータブックのどこへ入り、新コンフィグの何行目になったかを出します。入れ忘れの読み合わせに使います。ここではコンフィグもパラメータブックも書き換えません。", fix: ["edit", "extra", "judge", "findings"] },
    checks: { what: "今回のチェックの項目と、行わなかった理由です。", more: "", fix: ["checks"] },
    changes: { what: "前の生成から、コンフィグとパラメータブックで変わったところです。", more: "", fix: ["edit"] },
  };

  function tabGuide(v, tab) {
    const g = TAB_GUIDE[tab];
    if (!g) return null;
    const rs = st.res;
    const act = g.act && !v.draft;
    const migration = !(st.cas && st.cas.kind === "新規");
    const to = {
      edit: () => button(tab === "rewrite" ? "値: 表で編集" : "表で編集", () => openEdit(null), { class: "link", id: "guide-edit" }),
      extra: () => button("新のパックが書けない行: 追加コンフィグ", () => go("extra"), { class: "link", id: "guide-extra" }),
      judge: () => (migration ? button("読めなかった行: 判定を付ける", () => { st.jdg.source = "old"; go("judge"); }, { class: "link", id: "guide-judge" }) : null),
      findings: () => button(tab === "rewrite" ? "承認: 指摘を見る" : "指摘を見る", () => { rs.tab = "findings"; render(); }, { class: "link", id: "guide-findings" }),
      checks: () => (st.cks ? null : button("チェックの設定", openChecks, { class: "link", id: "guide-checks" })),
    };
    const fix = g.fix.map((k) => to[k]()).filter(Boolean);
    const more = g.act && v.draft ? "下書きのチェックでは承認できません。保存してチェックした後に承認します。" : g.more;
    // One line: the tag, one sentence, the rest in ⓘ, and where to go to
    // change things (spec 14.48.4).
    return h("div", { class: cls("tab-guide", act ? "act" : "look"), id: "tab-guide" },
      h("span", { class: cls("tag", act ? "tab-act" : "tab-look") }, act ? "ここで操作できる" : "見るだけ"),
      h("span", { class: "tab-what" }, g.what, more ? Object.assign(tip(more), { id: "tab-guide-tip" }) : null),
      fix.length ? h("span", { class: "tab-fix" }, h("span", { class: "dim small" }, "直すときは:"), fix) : null);
  }

  // The notes on how to read the reports: folded with the counts on the
  // screen (spec 14.28.5); the reports keep them.
  const RESULT_NOTE = /^(実施していないチェックが|秘密の列の値は伏せています|指摘の根拠にある秘密の値)/;

  // resultSummary is the result in one sentence, and the counts and the
  // notes on the reports folded under it (spec 14.28.5).
  function resultSummary(v) {
    const r = genSum(v);
    const notes = (v.notes || []).filter((x) => RESULT_NOTE.test(x)).map((x) => {
      const m = /^実施していないチェックが (\d+) 項目あります/.exec(x);
      return m ? `未実施のチェック ${m[1]} 項目は、このメーカーパックや案件では調べない項目です（OK という意味ではありません）。チェック結果表の「チェック項目」に理由を書いています。` : x;
    });
    // One box (spec 14.30.5): the sentence, and under it what a person has
    // to see of this result.
    const real = (v.notice ? [v.notice] : []).concat((v.notes || []).filter((x) => !RESULT_NOTE.test(x))).map(screenText).filter(Boolean);
    return [
      h("div", { class: cls("gen-sum", r.blocked || r.failed || r.err ? "bad" : r.todo || real.length ? "todo" : "good"), id: "gen-sum-box" },
        h("p", { class: "import-sum", id: "gen-sum" }, genSentence(v, r)),
        real.map((x) => h("p", { class: "gen-note" }, h("span", { class: "tag sev-warning" }, "注意"), " ", x))),
      h("details", { class: "fold-menu", id: "result-more", open: !!st.folds["result-more"], ontoggle: (e) => { st.folds["result-more"] = e.target.open; } },
        h("summary", null, "数の内訳・レポートの注意"),
        counts(v.counts),
        h("div", { class: "dim small" }, notes.map((x) => h("p", null, x)),
          h("p", null, "画面では、秘密の列の値をいつも伏せて出します。生成したコンフィグのファイルには、値がそのまま入っています。"))),
    ];
  }

  // loadLastResult shows the result of the newest output of generate or
  // check, with the checks run again (spec 14.10.6).
  function loadLastResult() {
    run("前回の結果を読んでいます", async () => {
      const r = await api().LastResult();
      if (r) {
        showResult(r);
        st.res.tab = st.res.want || "devices";
        st.res.want = "";
      }
    }, true, "台");
  }

  // showConf shows the configuration of a device written to the output
  // folder, to read and copy (spec 14.10.5).
  function showConf(d) {
    const rs = st.res;
    run("コンフィグを読んでいます", async () => {
      rs.conf = await api().ReadFile(d.file);
      rs.confHost = d.label;
      st.jump = "conf-view";
    });
  }

  function confView(v) {
    const rs = st.res;
    const c = rs.conf;
    if (!c) return null;
    const failed = c.rel.includes("/_failed/");
    const copy = () => api().ClipboardSet(c.lines.join("\r\n") + "\r\n")
      .then(() => toast(`${rs.confHost} のコンフィグ（${c.lines.length} 行）をコピーしました`))
      .catch((e) => toast(errText(e), "err"));
    const host = (v.devices.find((d) => d.file === c.rel) || {}).host || "";
    return h("div", { class: "card", id: "conf-view" },
      h("h2", null, `${rs.confHost} のコンフィグ`),
      h("p", { class: "dim small" }, h("span", { "data-tip": c.rel }, c.rel.split("/").pop()), `（${c.lines.length} 行）。ファイルの中身そのままです（秘密の値も入っています）。`
        + (failed ? "コンフィグを最後まで作れなかった機器のファイルです。このまま機器に入れないでください。" : "")
        + (c.cut ? "長いため、先頭の部分だけを出しています（コピーはファイルを開いて行ってください）。" : "")),
      h("div", { class: "row" },
        button("すべてコピー", copy, { id: "conf-copy", disabled: c.cut }),
        host ? button("この機器の指摘を見る", () => { rs.device = host; rs.tab = "findings"; rs.sel = ""; render(); }) : null,
        button("閉じる", () => { rs.conf = null; render(); })),
      h("pre", { class: "conf-text", id: "conf-text" }, c.lines.join("\n")));
  }

  function resultDevices(v) {
    const rs = st.res;
    const list = rs.onlyBad ? v.devices.filter((d) => d.mark) : v.devices;
    const t = {
      name: "機器", lead: "", code: [], whole: [0, 1, 2], marks: list.map((d) => d.mark),
      header: ["機器", "パック", "状態", "エラー", "警告", "承認済み", "情報", "コンフィグ", "理由"],
      rows: list.map((d) => [d.label, d.pack, d.word, String(d.errors), String(d.warnings), String(d.approved), String(d["info"]), d.file, d.why]),
    };
    const pick = (i) => {
      rs.device = list[i].host || NO_DEVICE;
      rs.tab = "findings";
      rs.sel = "";
      render();
    };
    const withFile = v.devices.filter((d) => d.file);
    if (rs.confPick == null || !withFile.some((d) => d.file === rs.confPick)) rs.confPick = withFile.length ? withFile[0].file : "";
    return h("div", null,
      h("div", { class: "row" },
        h("label", null, h("input", { type: "checkbox", checked: rs.onlyBad, onchange: (e) => { rs.onlyBad = e.target.checked; render(); } }), " 指摘がある機器だけ")),
      withFile.length ? h("div", { class: "row", id: "conf-row" },
        h("span", null, "コンフィグを見る:"),
        select(withFile.map((d) => [d.file, d.label]), rs.confPick, (x) => { rs.confPick = x; }),
        button("見る・コピー", () => showConf(withFile.find((d) => d.file === rs.confPick) || withFile[0]), { id: "conf-show" })) :
        h("p", { class: "dim small" }, v.configs ? "生成したコンフィグはありません（値の誤りのある機器は生成しません）。" : "「チェックだけ」ではコンフィグを生成しません。コンフィグを見るには「生成とチェック」を押してください。"),
      confView(v),
      tableView(t, { id: `result/devices/${rs.onlyBad}`, onPick: pick, files: ["コンフィグ"], clip: ["理由"],
        tips: { "エラー": "未承認のエラーの数", "警告": "未承認の警告の数", "理由": "コンフィグを生成しなかった理由" } }));
  }

  // resultRewrite is the tab 書き換え結果: every line of the old configurations
  // with where it went (spec 10.4, 13.4).
  function resultRewrite(v) {
    const rs = st.res;
    const rw = rs.rw || (rs.rw = { device: "", kind: "", view: null, loading: false, for: null });
    const load = () => {
      rw.loading = true;
      rw.for = v;
      rw.err = "";
      api().Rewrite(rw.device, rw.kind).then((x) => { rw.view = x; rw.loading = false; if (st.page === "result" && !busy) render(); })
        .catch((e) => { rw.loading = false; rw.view = null; rw.err = errText(e); if (st.page === "result" && !busy) render(); });
    };
    if (rw.for !== v && !rw.loading) load();
    const x = rw.view;
    if (rw.err && !rw.loading) {
      return h("div", { class: "box error", id: "rewrite-err" }, `書き換えレポートを読めませんでした（${rw.err}）。`,
        h("div", { class: "row" }, button("もう一度読む", () => { load(); render(); }, { id: "rewrite-retry" })));
    }
    if (!x || rw.for !== v) return h("p", { class: "dim" }, "書き換えレポートを読んでいます…");
    if (!x.has) return h("p", { class: "dim" }, "この案件には書き換えレポートがありません（旧コンフィグがあり、「新旧対照表（機器）」に新ホスト名を書いた更改の案件で出ます）。");
    const pick = (field) => (val) => { rw[field] = val; load(); };
    return h("div", null,
      lead("「自動で書き換えた」「無視」以外の行を見てください。旧コンフィグのすべての行を、どれか 1 つの区分に入れ、旧の行 → 行き先（パラメータブックのシートと列）→ 新の行を並べています。", "dim small"),
      h("div", { class: "row", id: "rewrite-kinds" },
        // すべて first: the filter by a kind is taken off with it (spec 14.32).
        button(`すべて（${x.total}）`, () => pick("kind")(""), { class: rw.kind ? null : "on", id: "rewrite-all" }),
        x.kinds.map((k) => button(`${k.word}（${k.count}）`, () => pick("kind")(rw.kind === k.id ? "" : k.id), { class: rw.kind === k.id ? "on" : null })),
        select([["", "すべての旧機器"]].concat(x.devices.map((d) => [d.device, d.device + (d.mark ? "（見る行あり）" : "")])), rw.device, pick("device")),
        x.report && x.report.xlsx ? button("書き換えレポートを Excel で開く", () => show(x.report.xlsx)) : null),
      boxes("info", x.notes),
      x.cut ? h("div", { class: "box warn" }, `${x.matched} 行のうち、先頭の 5,000 行を出しています。区分か機器で絞り込んでください。`) : null,
      tableView(x.table, { id: `result/rewrite/${rw.device}/${rw.kind}` }),
      x.newOnly && x.newOnly.rows.length ? h("details", null, h("summary", null, `新にだけある行（${x.newOnly.rows.length}）`), tableView(x.newOnly, { id: "result/rewrite/new" })) : null);
  }

  // resList are the findings the list shows: those the filters leave.
  function resList(v) {
    const rs = st.res;
    return v.findings.filter((f) => {
      if (rs.device && (rs.device === NO_DEVICE ? f.device !== "" : f.device !== rs.device)) return false;
      if (rs.sev && f.severity !== rs.sev) return false;
      if (rs.state === "todo") return f.state === "open" || f.state === "fix";
      return !rs.state || f.state === rs.state;
    });
  }

  // nextOpen is the key of the finding to go on to after the one with the
  // key given was approved: the next one in the order they stood in (keys)
  // that can still be approved (open tells it of a key), round to the top.
  function nextOpen(keys, key, open) {
    const at = keys.indexOf(key);
    if (at < 0) return "";
    for (let k = 1; k < keys.length; k++) {
      const x = keys[(at + k) % keys.length];
      if (x !== key && open(x)) return x;
    }
    return "";
  }

  function resultFindings(v) {
    const rs = st.res;
    const list = resList(v);
    const set = (name) => (x) => { rs[name] = x; render(); };
    const devices = [["", "すべての機器"]].concat(v.devices.map((d) => [d.host || NO_DEVICE, d.label]));
    // The list has the whole width until a row is picked; the finding then
    // shows on the right (spec 14.30.5).
    const pane = findingPane("findings", () => { rs.sel = ""; render(); });
    const detail = (f) => pane.show(f ? findingDetail(v, f) : null);
    const t = {
      name: "指摘", lead: "", code: [], whole: [1, 4], marks: list.map((f) => f.mark),
      header: FINDING_HEAD,
      rows: list.map((f) => [`${f.word} ${stateOnce(f)}`.trim(), f.device || "（案件全体）", f.message, [f.table, f.row, f.column].filter(Boolean).join(" / "), f.rule]),
    };
    const pick = (i, tr) => {
      const old = tr.parentNode.querySelector("tr.sel");
      if (old) old.classList.remove("sel");
      tr.classList.add("sel");
      if (rs.sel !== list[i].key) {
        rs.reason = "";
        rs.scope = ""; // the scope is for the one finding again (spec 14.30.2)
      }
      rs.sel = list[i].key;
      detail(list[i]);
    };
    const sel = list.findIndex((f) => f.key === rs.sel);
    detail(list[sel]);
    // Findings picked to approve together (spec 14.10.8): only those a
    // person can approve.
    const can = (i) => !v.draft && list[i].state === "open";
    for (const k of Object.keys(rs.many)) if (!v.findings.some((f) => f.key === k && f.state === "open")) delete rs.many[k];
    const bar = h("div", { class: "row", id: "many-bar" });
    const drawBar = () => {
      const n = Object.keys(rs.many).length;
      bar.textContent = "";
      if (!n) {
        add(bar, [h("span", { class: "dim small" }, v.draft ? "行を押すと、右に内容と直し方を出します。下書きのチェックでは承認できません。" : "行を押すと、右に内容と直し方を出します。左の □ で選ぶと、まとめて承認できます。")]);
        return;
      }
      const ok = button(`選んだ ${n} 件を承認する`, approveMany, { class: "primary", id: "many-go" });
      add(bar, [
        h("b", null, `${n} 件を選んでいます`),
        h("input", { type: "text", id: "many-reason", placeholder: "理由（書かなくてもよい）", value: rs.manyReason, oninput: (e) => { rs.manyReason = e.target.value; } }),
        ok,
        button("選択を外す", () => { rs.many = {}; render(); }, { class: "link" })]);
    };
    drawBar();
    const why = (i) => (v.draft ? "下書きのチェックでは承認できません" : cannotApprove(list[i]));
    const checks = { can, why, id: (i) => list[i].key, on: (i) => !!rs.many[list[i].key], set: (i, on) => { if (on) rs.many[list[i].key] = true; else delete rs.many[list[i].key]; }, changed: drawBar };
    // The row that is picked stays in sight when the list is drawn again.
    afterDraw.push(() => {
      const tr = document.querySelector("#findings tr.sel");
      const wrap = tr && tr.closest(".table-wrap");
      if (wrap) wrap.scrollTop = Math.max(0, tr.offsetTop - wrap.clientHeight / 2);
    });
    return h("div", null,
      h("div", { class: "row" },
        select(devices, rs.device, set("device")),
        select([["", "すべての重大度"], ["error", "エラー"], ["warning", "警告"], ["info", "情報"]], rs.sev, set("sev")),
        select([["", "すべての状態"], ["todo", "未承認・要修正"], ["approved", "承認済み"], ["info", "情報"]], rs.state, set("state")),
        rs.device || rs.sev || rs.state ? button("絞り込みを外す", () => { rs.device = ""; rs.sev = ""; rs.state = ""; render(); }, { class: "link" }) : null),
      bar,
      pane.wrap(tableView(t, { id: "result/findings", onPick: pick, selected: sel, checks, clip: ["内容", "場所"], cell: findingCell(list) })));
  }

  // The columns of a list of findings, the same on every screen (spec
  // 14.30.5): how heavy, where, what, and the check last.
  const FINDING_HEAD = ["重大度", "機器", "内容", "場所", "チェック"];

  // findingCell draws the first cell of a row of findings: the tag of the
  // severity, and the state beside it. list[i] is the finding of row i
  // (none for a row without a finding).
  function findingCell(list) {
    return (c, i) => {
      if (c !== 0) return undefined;
      const f = list[i];
      if (!f) return "";
      return [h("span", { class: "tag sev-" + f.severity }, f.word), " ", h("span", { class: cls("small", f.state === "approved" ? "state-done" : "dim") }, stateOnce(f))];
    };
  }

  // cannotApprove tells why a finding has no box to pick it with.
  function cannotApprove(f) {
    if (!f) return "指摘のない行です";
    if (f.state === "approved") return "承認済みです";
    if (f.state === "fix") return "承認できない指摘です。値を直します";
    if (f.severity === "info" || f.state === "info") return "情報は承認が要りません";
    return "";
  }

  // findingPane is a list with the place of what is picked on its right:
  // the list has the whole width until something is shown (spec 14.30.5).
  // show(nodes) shows it (null hides the place), wrap(list) is the whole.
  function findingPane(id, onClose) {
    const side = h("div", { class: "lines-side" });
    const box = h("div", { class: "lines no-side", id });
    return {
      side,
      show(nodes) {
        side.textContent = "";
        box.classList.toggle("no-side", !nodes);
        if (nodes) add(side, [button("閉じる", onClose, { class: "link close side-close", title: "詳細を閉じて、表を広げます" }), nodes]);
      },
      wrap(list) {
        add(box, [h("div", { class: "findings-list" }, list), side]);
        return box;
      },
    };
  }

  // approveMany approves the findings picked, one approval each, with one
  // reason (spec 14.10.8).
  async function approveMany() {
    const rs = st.res;
    const keys = Object.keys(rs.many);
    if (!keys.length) return;
    const errors = rs.view.findings.filter((f) => rs.many[f.key] && f.severity === "error").length;
    if (errors && !(await ask("まとめて承認する", `選んだ ${keys.length} 件に、エラーが ${errors} 件あります。エラーも承認しますか。`, "承認する"))) return;
    run("承認して、チェックをやり直しています", async () => {
      showResult(await api().ApproveMany(keys, rs.manyReason, rs.by || ""));
      // What was approved leaves the picked ones when the list is drawn
      // (it is not open any more); what the approval left out stays picked
      // (spec 14.31.1).
      rs.manyReason = "";
    }, true, "台");
  }

  // atWords names the cell of a finding: "シート!C5", or, when the finding
  // names its column, the sheet, the row and the heading (an empty cell has
  // the place of its row; spec 14.52).
  function atWords(f) {
    const i = f.at.lastIndexOf("!");
    const m = i < 0 ? null : /^[A-Z]+(\d+)$/.exec(f.at.slice(i + 1));
    if (!f.colKey || !f.column || !m) return `セル ${f.at}`;
    return `シート「${f.at.slice(0, i)}」の ${m[1]} 行目、列「${f.column}」`;
  }

  // stateOnce is the state of a finding beside its severity: a finding for
  // information has the same word for both, told once.
  const stateOnce = (f) => (f.stateWord === f.word ? "" : f.stateWord);
  const EVIDENCE_SHOWN = 6; // the lines of evidence of a finding shown at once
  // findingDetail shows a finding and lets it be approved. o, for a finding
  // of a migration: rs (where the approval being written is kept), approve
  // and unapprove.
  function findingDetail(v, f, o) {
    o = o || {};
    const rs = o.rs || st.res;
    const place = [f.table, f.row, f.column].filter(Boolean).join(" / ");
    const out = [h("dl", null,
      h("dt", null, "チェック"), h("dd", null, `${f.rule} ${f.title}（${f.kind}）`),
      h("dt", null, "重大度と状態"), h("dd", null, h("span", { class: "tag sev-" + f.severity }, f.word), " ", stateOnce(f)),
      h("dt", null, "機器"), h("dd", null, f.device || "（案件全体）"),
      place ? [h("dt", null, "場所"), h("dd", null, place)] : null,
      f.at ? [h("dt", null, "パラメータブックのセル"), h("dd", null, atWords(f))] : null,
      h("dt", null, "内容"), h("dd", null, f.message),
      f.fix ? [h("dt", null, "直し方"), h("dd", null, f.fix)] : null,
      // What the cell is put right with, and the old lines the row goes
      // back to (spec 14.52).
      f.hasValue ? [h("dt", null, "直す値の案"), h("dd", null, f.value === "" ? "セルを空にする" : h("span", { class: "code" }, f.value), h("span", { class: "dim small" }, "（表で開くと、セルの横のボタンで入れられます）"))] : null,
      f.oldLines && f.oldLines.length ? [h("dt", null, "元のコンフィグ"), h("dd", null, h("div", { class: "dim small" }, f.oldFile),
        h("pre", { class: "fx-old" }, f.oldLines.map((l) => h("div", { class: l.above ? "dim" : null }, (l.no ? String(l.no).padStart(5) + "  " : "       ") + l.text))))] : null,
      // A long list of evidence (a finding of a device with many pairs)
      // shows its first lines; the rest waits folded (spec 14.31.1).
      f.evidence.length ? [h("dt", null, "根拠"), f.evidence.slice(0, EVIDENCE_SHOWN).map((p) => h("dd", { class: "code" }, `${p.label}: ${p.value}`)),
        f.evidence.length > EVIDENCE_SHOWN ? h("dd", null, h("details", { class: "evidence-more" }, h("summary", null, `ほか ${f.evidence.length - EVIDENCE_SHOWN} 行`),
          f.evidence.slice(EVIDENCE_SHOWN).map((p) => h("div", { class: "code" }, `${p.label}: ${p.value}`)))) : null] : null,
      f.line ? [h("dt", null, `コンフィグの ${f.line} 行目`), h("dd", { class: "code" }, f.text)] : null,
      f.state === "approved" ? [
        h("dt", null, "承認"), h("dd", null, `${f.approval}（${f.by ? f.by + "、" : ""}${when(f.when)}）`),
        h("dt", null, "承認の理由"), h("dd", null, f.reason)] : null)];

    // One way to the cell (spec 14.30.5): a button, under the finding.
    const moved = !o.rs && rs.view && rs.view.draft && rs.view.moved;
    const toCell = f.at && !moved ? button("このセルを表で開く", () => openEditAt(f.at, f.device, f), { class: "open-cell" }) : null;
    if (o.extra) out.push(o.extra(f));
    if (f.state === "approved") {
      out.push(h("div", { class: "row" }, toCell, button("この承認を取り消す", () => (o.unapprove || unapprove)(f.approval))));
    } else if (f.state === "fix") {
      out.push(h("div", { class: "box warn one" }, "この指摘は承認できません。値を直して、もう一度チェックします。"),
        h("div", { class: "row" },
          toCell || button("表で編集", () => openEditFor(f), { class: "open-cell" }),
          button("ブックを Excel で開く", () => show(st.cas.book))));
    } else if (f.state === "open" && !o.rs && rs.view && rs.view.draft) {
      out.push(h("p", { class: "dim small" }, "下書きのチェックでは承認できません。保存してチェックした後に承認します。"),
        h("div", { class: "row" }, toCell, button("表の編集へ戻る", () => openEdit(null))));
    } else if (f.state !== "open") {
      if (toCell) out.push(h("div", { class: "row" }, toCell));
    } else {
      if (toCell) out.push(h("div", { class: "row" }, toCell));
      if (f.rule === "M-406") {
        out.push(h("div", { class: "box warn", id: "m406-note" }, "承認すると、この IF は旧の名前のまま新しい機器に入ります。使わない IF は、承認せずに「-（持っていかない）」にします。"));
      }
      const what = [f.rule, f.table && `シート「${f.table}」`, o.migration && f.column && `列「${f.column}」`].filter(Boolean).join("・");
      const scopes = [["", "この指摘だけ"]];
      if (f.canScope && f.device) scopes.push(["device", `${f.device} の、${what}の指摘すべて`]);
      if (f.canScope) scopes.push(["all", `全機器の、${what}の指摘すべて`]);
      if (!scopes.some((s) => s[0] === rs.scope)) rs.scope = "";
      const ok = button("承認する", () => (o.approve || approve)(f.key), { class: "primary", id: "approve-go" });
      out.push(h("div", { class: "approve" },
        h("h2", null, "承認する ", tip("指摘の内容を確かめて、そのままでよいと判断したときに承認します。承認は案件に残ります。")),
        h("div", { class: "field" }, h("span", null, "範囲"),
          scopes.length > 1
            ? select(scopes, rs.scope, (x) => { rs.scope = x; })
            : h("span", null, "この指摘だけ")),
        h("div", { class: "field" }, h("span", null, "理由"),
          h("input", { type: "text", id: "approve-reason", value: rs.reason, placeholder: "書かなくてもよい", oninput: (e) => { rs.reason = e.target.value; } })),
        h("div", { class: "row" }, ok)));
    }
    return out;
  }

  // migTable draws a list of a comparison or of the mapping. A row is tied
  // to a finding of a migration by the fingerprint in the column 指摘 ID: the
  // row is picked, and the finding is shown and approved beside the list.
  // reload asks for the list again after an approval.
  function migTable(t, items, id, reload, extra, many) {
    const mg = st.mig;
    // The screen the list belongs to, as Go keeps its findings (mapping,
    // compare, customer, logs:load, logs:verify).
    const screen = id.split("/")[0] === "logs" ? "logs:" + id.split("/")[1] : id.split("/")[0];
    const col = t.header.indexOf("指摘 ID");
    // The fingerprint ties a row to its finding; it means nothing to a
    // person, so the list does not show it (the row keeps its place).
    const shown = col < 0 ? t : Object.assign({}, t, {
      header: t.header.filter((_, i) => i !== col),
      rows: t.rows.map((r) => r.filter((_, i) => i !== col)),
      code: (t.code || []).filter((c) => c !== col).map((c) => (c > col ? c - 1 : c)),
    });
    if (col < 0 || !items || !items.length) return tableView(shown, { id, clip: ["内容"], hide: ["直し方"], empty: "この一覧に当たる行はありません" });
    const byKey = new Map(items.map((f) => [f.key, f]));
    // The columns as every list of findings has them (spec 14.30.5): the
    // severity with the state first, the content cut to a line, the place
    // in one column, the check last. How to mend and the approval are told
    // beside the list.
    const hi = (name) => t.header.indexOf(name);
    const drop = new Set([col, hi("状態"), hi("承認"), hi("直し方"), hi("チェック"), hi("内容"), hi("表"), hi("行"), hi("列")].filter((c) => c >= 0));
    const place = [hi("表"), hi("行"), hi("列")].filter((c) => c >= 0);
    const keep = t.header.map((_, c) => c).filter((c) => !drop.has(c));
    const order = [...keep.slice(0, 1).map((c) => [t.header[c], (r) => r[c]]),
      ...(hi("内容") >= 0 ? [["内容", (r) => r[hi("内容")]]] : []),
      ...(place.length ? [["場所", (r) => place.map((c) => r[c]).filter(Boolean).join(" / ")]] : []),
      ...keep.slice(1).map((c) => [t.header[c], (r) => r[c]]),
      ...(hi("チェック") >= 0 ? [["チェック", (r) => r[hi("チェック")]]] : [])];
    const rowFinding = t.rows.map((r) => byKey.get(r[col]));
    const codeNames = new Set((t.code || []).map((c) => t.header[c]));
    const list = {
      name: t.name, lead: t.lead, marks: t.marks, whole: [0],
      header: ["重大度"].concat(order.map((x) => x[0])),
      rows: t.rows.map((r, i) => [rowFinding[i] ? `${rowFinding[i].word} ${stateOnce(rowFinding[i])}`.trim() : ""].concat(order.map((x) => x[1](r)))),
    };
    list.code = list.header.map((x, c) => (codeNames.has(x) ? c : -1)).filter((c) => c >= 0);
    const pane = findingPane("mig-findings", () => { mg.sel = ""; render(); });
    const detail = (f) => pane.show(f
      ? findingDetail(null, f, { rs: mg, migration: true, extra, unapprove: (id) => unapproveMig(id, reload),
        approve: (key) => approveMig(key, reload, nextOpen(t.rows.map((r) => r[col]), key, (k) => { const x = byKey.get(k); return !!x && x.state === "open" && x.severity !== "info"; }), screen) })
      : null);
    const pick = (i, tr) => {
      const key = t.rows[i][col];
      const old = tr.parentNode.querySelector("tr.sel");
      if (old) old.classList.remove("sel");
      tr.classList.add("sel");
      if (mg.sel !== key) {
        mg.reason = "";
        mg.scope = "";
      }
      mg.sel = key;
      detail(byKey.get(key));
    };
    const sel = mg.sel ? t.rows.findIndex((r) => r[col] === mg.sel) : -1;
    detail(sel >= 0 ? byKey.get(mg.sel) : null);
    let checks = null, bar = null;
    if (many) {
      // Picked with the boxes, approved together (spec 14.22.10).
      mg.many = mg.many || {};
      const can = (i) => { const f = byKey.get(t.rows[i][col]); return !!f && f.state === "open" && f.severity !== "info"; };
      for (const k of Object.keys(mg.many)) if (!items.some((f) => f.key === k && f.state === "open")) delete mg.many[k];
      bar = h("div", { class: "row", id: "mig-many-bar" });
      const drawBar = () => {
        const n = Object.keys(mg.many).length;
        const all = t.rows.map((_, i) => i).filter(can);
        bar.textContent = "";
        add(bar, [
          button(n && n === all.length ? "選択を外す" : "承認できるものをすべて選ぶ", () => {
            if (n && n === all.length) mg.many = {};
            else for (const i of all) mg.many[t.rows[i][col]] = true;
            render();
          }, { class: "link", id: "mig-pick-all", disabled: !all.length }),
          n ? [h("b", null, `${n} 件を選んでいます`),
            h("input", { type: "text", id: "mig-many-reason", placeholder: "理由（書かなくてもよい）", value: mg.manyReason || "", oninput: (e) => { mg.manyReason = e.target.value; } }),
            button(`選んだ ${n} 件を承認する`, () => approveMigMany(reload, screen), { class: "primary", id: "mig-many-go" })]
            : h("span", { class: "dim small" }, "行を押すと、右に内容と直し方を出します。左の □ で選ぶと、まとめて承認できます。")]);
      };
      drawBar();
      checks = { can, why: (i) => cannotApprove(byKey.get(t.rows[i][col])), id: (i) => t.rows[i][col], on: (i) => !!mg.many[t.rows[i][col]], set: (i, on) => { if (on) mg.many[t.rows[i][col]] = true; else delete mg.many[t.rows[i][col]]; }, changed: drawBar };
    }
    return h("div", null, bar || (t.lead ? null : h("p", { class: "dim small" }, "指摘のある行を押すと、右に内容と直し方を出します。")),
      pane.wrap(tableView(list, { id, onPick: pick, selected: sel, checks, clip: ["内容", "場所"], cell: findingCell(rowFinding), empty: "この一覧に当たる行はありません" })));
  }

  async function approveMigMany(reload, screen) {
    const mg = st.mig;
    const keys = Object.keys(mg.many || {});
    if (!keys.length) return;
    const empty = (st.map.view && st.map.view.findings || []).filter((f) => mg.many[f.key] && f.rule === "M-406").length;
    if (empty && !(await ask("新 IF 名が未決の行も承認する", `選んだうち ${empty} 件は、新 IF 名が未決の旧 IF です。承認すると、その IF は旧の名前のまま新しい機器に入ります。新しい機器で使わない IF は、承認せずに新旧対照表（ポート）で「-（持っていかない）」にします。そのまま承認しますか。`, "そのまま承認する"))) return;
    run("承認して、一覧を作り直しています", async () => {
      mg.msg = await api().ApproveMigrationMany(screen, keys, mg.manyReason || "", mg.by || "");
      // As on the result: what the approval left out stays picked.
      mg.manyReason = "";
      await reload();
    }, true);
  }

  // next is the finding to go on to once this one is approved.
  function approveMig(key, reload, next, screen) {
    const mg = st.mig;
    run("承認して、一覧を作り直しています", async () => {
      mg.msg = await api().ApproveMigration(screen, key, mg.scope, mg.reason, mg.by || "");
      mg.reason = "";
      mg.scope = "";
      await reload();
      if (next) mg.sel = next;
    }, true);
  }

  async function unapproveMig(id, reload) {
    if (!(await ask("承認を取り消す", "この承認が当たっていた指摘は、未承認に戻ります。取り消しますか。", "取り消す"))) return;
    run("承認を取り消して、一覧を作り直しています", async () => {
      await api().UnapproveMigration(id);
      st.mig.msg = "承認を取り消しました";
      await reload();
    }, true);
  }

  function approve(key) {
    const rs = st.res;
    const keys = rs.view ? resList(rs.view).map((f) => f.key) : [];
    run("承認して、チェックをやり直しています", async () => {
      showResult(await api().Approve(key, rs.scope, rs.reason, rs.by || ""));
      rs.reason = "";
      rs.scope = "";
      // On to the next finding that waits for an approval (spec 14.30.3).
      const open = new Set(rs.view.findings.filter((f) => f.state === "open").map((f) => f.key));
      const next = nextOpen(keys, key, (k) => open.has(k));
      if (next) rs.sel = next;
    }, true, "台");
  }

  async function unapprove(id) {
    if (!(await ask("承認を取り消す", "この承認が当たっていた指摘は、未承認に戻ります。取り消しますか。", "取り消す"))) return;
    run("承認を取り消して、チェックをやり直しています", async () => {
      showResult(await api().Unapprove(id));
    }, true, "台");
  }

  function resultApprovals(v) {
    if (!v.approvals.length) {
      return h("div", { class: "table-wrap" }, h("div", { class: "empty" }, "承認した指摘は、まだありません。「指摘」のタブで行を押すと、右に出る「承認する」で承認できます。"));
    }
    // The ID, who approved and the note come with 列の表示, the same menu
    // the other tables have (spec 14.30.5, 14.31.1).
    const rs = st.res;
    if (!rs.apHidden) rs.apHidden = new Set(AP_HIDE);
    const on = (x) => !rs.apHidden.has(x);
    const header = ["ID", "対象", "チェック", "機器", "理由", "承認者", "今回の件数", "日時", "備考"].filter(on).concat([""]);
    const colsMenu = menu("列の表示", "cols-approvals", AP_HIDE.map((x) => h("label", { class: "check" },
      h("input", { type: "checkbox", checked: on(x), "data-col": x, onchange: (e) => {
        if (e.target.checked) rs.apHidden.delete(x); else rs.apHidden.add(x);
        render();
      } }), " " + x)));
    return h("div", null,
      h("div", { class: "row list-tools" },
        h("span", { class: "dim small" }, `${v.approvals.length} 件`, tip("この案件の承認と、今回それぞれが当たった指摘の件数です。")),
        colsMenu),
      h("div", { class: "table-wrap" }, h("table", { id: "approvals" },
        h("thead", null, h("tr", null, header.map((x) => h("th", { class: x === "今回の件数" ? "num" : null }, x)))),
        h("tbody", null, v.approvals.map((a) => h("tr", { class: a.mark ? "mark-" + a.mark : null, "data-id": a.id, title: a.id },
          on("ID") ? h("td", { class: "whole" }, a.id) : null,
          // The ID of a finding means nothing to a person: it is in the tip.
          /^指摘 [0-9a-f]{8,}$/.test(a.target) ? h("td", { "data-tip": a.target }, "この指摘だけ") : h("td", null, a.target),
          h("td", { class: "whole" }, a.rule), h("td", null, a.devices === "*" ? "全機器" : a.devices),
          h("td", null, a.reason), on("承認者") ? h("td", null, a.by) : null,
          h("td", { class: cls("num", !a.hits && "zero") }, String(a.hits)), h("td", { class: "whole" }, when(a.at)), on("備考") ? h("td", null, a.note) : null,
          h("td", null, button("取り消す", () => unapprove(a.id)))))))));
  }
  // The columns of the approvals that are not shown at first.
  const AP_HIDE = ["ID", "承認者", "備考"];

  function resultChanges(v) {
    const rs = st.res;
    const c = v.changes;
    if (!c.has && c.report && c.report.xlsx) {
      return h("div", null,
        h("p", { class: "dim" }, "変更一覧は、生成したときにだけ画面に出ます。この出力の変更一覧のファイルは開けます。"),
        h("div", { class: "row" },
          button("変更一覧を Excel で開く", () => show(c.report.xlsx)),
          button("変更一覧をブラウザで開く", () => show(c.report.html))));
    }
    if (!c.has) {
      return h("div", { class: "table-wrap" }, h("div", { class: "empty" },
        v.configs ? "比べる相手（前の生成）がないので、変更一覧はありません。2 回目の生成から出ます。" : "変更一覧は、「生成とチェック」のときに出ます（「チェックだけ」では作りません）。"));
    }
    const t = c.tables[rs.ctab] || c.tables[0];
    return h("div", null,
      h("p", { class: "dim" }, `比べた相手: 前の生成（${c.before}）`),
      sumPart("changes-sum", c.counts, c.notes, 0, "前の生成から変わったところはありません。"),
      h("div", { class: "row" }, seg(c.tables.map((x, i) => [i, `${x.name}（${x.rows.length}）`]), c.tables.indexOf(t), (i) => { rs.ctab = i; render(); })),
      t ? tableView(t, { id: "result/changes/" + t.name, empty: `「${t.name}」はありません。` }) : null);
  }

  // ---- 比較 ----

  // ---- 外部一覧 ----

  const OPS = { empty: "が空", notempty: "が空でない", contains: "が次を含む", notcontains: "が次を含まない", equals: "が次と同じ", notequals: "が次と違う" };
  const STEPS = {
    trim: "前後の空白を除く", width: "全角を半角にする", lower: "小文字にする", upper: "大文字にする",
    split: "区切って片方を残す", replace: "文字を置き換える", regex: "正規表現で置き換える", map: "置き換え表",
    cidr: "マスクをプレフィックス長にする",
  };
  const SOURCES = [["column", "一覧の列"], ["template", "組み立て"], ["value", "決まった値"]];

  function loadMaps() {
    run("列の割り当てファイルを読んでいます", async () => {
      st.cus.maps = await api().Mappings();
    });
  }

  function customerPage() {
    const cu = st.cus;
    const pickTab = (x) => {
      cu.tab = x;
      if (x === "maps" && !cu.maps) {
        loadMaps();
        return;
      }
      render();
    };
    return [
      h("h1", null, "外部一覧"),
      h("p", { class: "dim" }, "他のシステムなどが出力した一覧を読んで、パラメータブックと比べます。",
        tip("一覧のどの列をパラメータブックのどの列として読むかは、「列の割り当て」で決めます。")),
      h("div", { class: "row" },
        seg([["compare", "比べる"], ["maps", "列の割り当て"]], cu.tab, pickTab),
        button("一覧のフォルダを開く", () => show("input/customer")),
        button("列の割り当てのフォルダを開く", () => show("mappings"))),
      dropZone("customer"),
      cu.tab === "compare" ? customerCompare() : customerMaps(),
    ];
  }

  // ---- ひな形から作る (spec 9.7, 14.7) ----

  function newFil() {
    return { view: null, tab: "templates", sel: "", name: "", text: "", saved: "", faults: null, msg: "", draft: { file: "", device: "", view: null },
      redit: null, rnew: "", run: { template: "", diff: "", devices: "", view: null, sel: "" } };
  }

  // loadFill reads the templates and the rules again. The text that is
  // open is read again too when nothing was typed into it; when something
  // was, and the file changed meanwhile, it asks which one stays (spec
  // 14.30.2): a save would write the old text over what was mended outside.
  async function loadFill(then) {
    const fl = st.fil;
    let outside = null;
    await run("ひな形を読んでいます", async () => {
      fl.view = await api().Fill();
      const v = fl.view;
      if (fl.sel && !v.templates.some((t) => t.path === fl.sel)) fl.sel = "";
      const now = fl.sel ? v.templates.find((t) => t.path === fl.sel) : null;
      if (now && fl.text === fl.saved) openTemplate(now);
      else if (now && now.text !== fl.saved) outside = now;
      if (!fl.sel && !fl.text && v.templates.length) openTemplate(v.templates[0]);
      if (!fl.run.template && v.templates.length) fl.run.template = v.templates[0].name;
      if (then) await then();
    });
    if (outside && fl.sel === outside.path && (await ask("ひな形を読み直す", `${outside.name} は、開いた後にファイルの中身が変わっています。読み直すと、ここで書きかけた変更は消えます。読み直しますか。`, "書きかけを捨てて読み直す", true))) {
      openTemplate(outside);
      render();
    }
  }

  function openTemplate(t) {
    const fl = st.fil;
    fl.sel = t ? t.path : "";
    fl.name = t ? t.name : "";
    fl.text = t ? t.text : "";
    fl.saved = fl.text;
    fl.faults = t && t.err ? [t.err] : null;
    fl.draft.view = null;
  }

  function fillPage() {
    const fl = st.fil;
    if (!fl.view) return [h("h1", null, "ひな形から作る"), h("p", { class: "dim" }, "読んでいます。")];
    return [
      h("h1", null, "ひな形から作る"),
      lead("変数入りのひな形に、一覧ファイルの値とパラメータブックの値を入れて、機器ごとのコンフィグや投入を作ります。一覧のどの列をどの変数にするかは変数ルールに書きます。", "dim"),
      h("div", { class: "row" },
        // The tabs in the order they are used, numbered: the third is not
        // named as the blue button under it is. The tools that are seldom
        // used wait in a menu (spec 14.31.1).
        seg([["templates", "1. ひな形"], ["rules", "2. 変数ルール"], ["run", "3. 作る"]], fl.tab, (x) => { fl.tab = x; render(); }),
        button("読み直す", () => loadFill(), { class: "link", id: "fill-reload" }),
        menu("フォルダを開く", "fill-folders", [
          button("ひな形のフォルダを開く", () => show("fill")),
          button("変数ルールのフォルダを開く", () => show("vars")),
          button("一覧のフォルダを開く", () => show("input/customer"))])),
      tell(fl),
      fl.tab === "templates" ? fillTemplates() : fl.tab === "rules" ? fillRules() : fillRun(),
    ];
  }

  // insertAt puts text at the caret of the editor (or around the chosen
  // lines, for a part: before and after are whole lines).
  function insertAt(ta, text, before, after) {
    const fl = st.fil;
    const s = ta.selectionStart, e = ta.selectionEnd, v = ta.value;
    if (before) {
      const ls = v.lastIndexOf("\n", s - 1) + 1;
      let le = v.indexOf("\n", Math.max(e - 1, s));
      if (le < 0) le = v.length;
      const mid = v.slice(ls, le);
      ta.value = v.slice(0, ls) + before + "\n" + mid + (mid ? "\n" : "") + after + v.slice(le);
    } else {
      ta.value = v.slice(0, s) + text + v.slice(e);
      ta.selectionStart = ta.selectionEnd = s + text.length;
    }
    fl.text = ta.value;
    ta.focus();
  }

  function fillTemplates() {
    const fl = st.fil;
    const v = fl.view;
    const ta = h("textarea", { class: "fill-text", spellcheck: "false", rows: "26", value: fl.text, oninput: (e) => { fl.text = e.target.value; }, id: "fill-text" });
    const pick = async (path) => {
      if (fl.text !== fl.saved && !(await ask("ひな形を切り替える", "保存していない変更は消えます。切り替えますか。", "切り替える", true))) { render(); return; }
      openTemplate(v.templates.find((t) => t.path === path) || null);
      render();
    };
    const save = () => run("ひな形を保存しています", async () => {
      let name = fl.name;
      if (!fl.sel) {
        name = (fl.name || "").trim();
        if (!name) throw new Error("新しいひな形の名前を入れてください（例: branch）");
      }
      const [rel, fault] = await api().TemplateSave(fl.sel, name, fl.text);
      fl.view = await api().Fill();
      openTemplate(fl.view.templates.find((t) => t.path === rel) || null);
      fl.faults = fault ? [fault] : (await api().TemplateCheck(fl.text));
      fl.msg = `${rel} を保存しました`;
    });
    const check = () => run("ひな形を確かめています", async () => { fl.faults = await api().TemplateCheck(fl.text); });
    const remove = async () => {
      if (!(await ask("ひな形を消す", `${fl.sel} を消します（控えを残すので、戻せます）。消しますか。`, "消す", true))) return;
      run("ひな形を消しています", async () => {
        await api().TemplateDelete(fl.sel);
        fl.msg = `${fl.sel} を消しました（控えを残しました）`;
        openTemplate(null);
        fl.view = await api().Fill();
      });
    };
    const draft = async () => (fl.text === fl.saved || !fl.text.trim()
      || (await ask("案を作る", "上の欄の保存していない変更は、作った案に置き換わって消えます。案を作りますか。", "書きかけを捨てて作る", true))) && run("1 台から案を作っています", async () => {
      const d = fl.draft;
      d.view = await api().FillDraft(d.file, d.device);
      fl.sel = "";
      fl.text = d.view.text;
      fl.saved = "";
      fl.name = fl.name || "";
      fl.faults = null;
    });
    const parts = [
      ["{{#each}}", "{{/each}}", "選んだ行を、一覧の行の数だけ繰り返します（間の変数から一覧を決めます）"],
      ["{{#if 名前}}", "{{/if}}", "選んだ行を、条件に合うときだけ出します（名前を書き換えます）"],
      ["{{#sync}}", "{{/sync}}", "今との差で投入を作るとき、選んだブロックをひな形どおりにそろえます（ひな形にない行を消します）"],
    ];
    const opts = [["", "（新しいひな形）"]].concat(v.templates.map((t) => [t.path, t.name + (t.err ? "（誤りあり）" : "")]));
    const dr = fl.draft;
    if (!dr.file && v.configs.length) dr.file = v.configs[0];
    return [
      h("div", { class: "row" },
        h("span", null, "ひな形"), select(opts, fl.sel, pick),
        fl.sel ? null : [h("span", null, "名前"), h("input", { type: "text", value: fl.name, placeholder: "例: branch", oninput: (e) => { fl.name = e.target.value; }, id: "fill-name" })],
        button("保存", save, { class: "primary", id: "fill-save" }),
        button("誤りを確かめる", check, { id: "fill-check", title: "保存せずに、ひな形の書き方と変数の名前を確かめます" }),
        fl.sel ? button("このひな形を消す", remove, { class: "link" }) : null),
      fl.faults && fl.faults.length ? h("div", { class: "box error" }, "ひな形の誤り:\n" + fl.faults.join("\n")) : fl.faults ? h("div", { class: "box info" }, "誤りはありません。") : null,
      h("div", { class: "row small" },
        h("span", { class: "dim" }, "選んだ行を囲む:"),
        parts.map(([b, a]) => button(b + " … " + a, () => insertAt($("fill-text"), "", b, a))),
        button("{{! メモ}}", () => insertAt($("fill-text"), "{{! }}"), { title: "人のためのメモ。出力しません" }),
        tip(parts.map(([b, , about]) => b + ": " + about).join("\n"))),
      v.names.length
        ? h("details", { class: "fill-names" }, h("summary", null, "変数を入れる（押すとカーソルの位置に入ります）"),
          v.names.map((g) => h("div", { class: "row small" },
            h("span", { class: "dim" }, g.title),
            button(`{{#each ${g.each}}}`, () => insertAt($("fill-text"), "", `{{#each ${g.each}}}`, "{{/each}}"), { class: "link", title: "選んだ行を、この一覧・表の行の数だけ繰り返します" }),
            g.names.map((n) => button(`{{${n}}}`, () => insertAt($("fill-text"), `{{${n}}}`), { class: "link" })))))
        : h("p", { class: "dim small" }, "変数ルールがまだありません。「2. 変数ルール」のタブで作ると、ここに変数のボタンが出ます。"),
      ta,
      h("p", { class: "dim small" }, "{{名前}} と書いた所に、機器ごとの値が入ります。", tip("書き方: {{名前}} 値（空ならその機器は作らない）、{{名前?}} 空ならその行を出さない、{{表.列}} パラメータブックの値、{{#each}}…{{/each}} 一覧の行の数だけ繰り返す、{{#if 名前}}…{{#else}}…{{/if}} 条件（名前=値・!名前も可）、{{#sync}}…{{/sync}} 今との差でそろえる所、{{#sync ip route}} その語の行をそろえる、{{! メモ}}。")),
      h("h3", null, "1 台から案を作る"),
      lead("実機 1 台のコンフィグから、値の所を {{変数}} に置き換えた案を上の欄に入れます。値は、変数ルールの一覧の行と、ブックの「機器」の表から取ります。まだ保存しません。", "dim small"),
      v.configs.length
        ? h("div", { class: "row" },
          h("span", null, "コンフィグ"), select(v.configs.map((f) => [f, f]), dr.file, (x) => { dr.file = x; }),
          h("span", null, "機器"), h("input", { type: "text", value: dr.device, placeholder: "例: rt-a01", oninput: (e) => { dr.device = e.target.value; }, id: "fill-draft-device" }),
          button("案を作る", draft, { id: "fill-draft" }))
        : h("p", { class: "dim small" }, "元にするコンフィグが、まだありません。旧コンフィグ・新コンフィグ・ログのどれかを案件に置くと、ここで選べます。"),
      dr.view ? [
        boxes("info", [`${dr.view.file} の ${dr.view.device} から作りました。` + (dr.view.replaced.length ? "置き換えた変数: " + dr.view.replaced.join("、") : "置き換えた値はありません。")]),
        boxes("warn", dr.view.notes)] : null,
    ];
  }

  function newVarRule(file) {
    return { version: 1, file, sheet: "", sheetIndex: 0, headerRow: 0, dataRow: 0, startCol: "", mergeOnlyFirst: false, exclude: [],
      match: { width: false, space: false, domain: false, dash: false }, device: newField(""), vars: [], also: [], name: "", path: "" };
  }

  // locOf is a variable rule as a column mapping that says where the table
  // is: what the sample of a list takes.
  const locOf = (r) => ({ version: 1, file: r.file, sheet: r.sheet, sheetIndex: Number(r.sheetIndex) || 0, headerRow: Number(r.headerRow) || 0,
    dataRow: Number(r.dataRow) || 0, startCol: r.startCol, mergeOnlyFirst: r.mergeOnlyFirst, names: "new", exclude: [], rows: [], path: "" });

  // emptyOf is what an empty value of a variable does, as the page offers
  // it (PalaTerm's three: not made, the line left out, a fixed value).
  const emptyOf = (x) => x._empty || (x.empty === "line" ? "line" : x.default ? "value" : "stop");

  // varName makes a variable's name of a header (PalaTerm fills the name in
  // from the column chosen first).
  const varName = (hd) => hd.replace(/[^\p{L}\p{N}_-]+/gu, "_").replace(/^[^\p{L}_]+/u, "").replace(/_+$/, "") || "v";

  function cleanField(f) {
    const c = JSON.parse(JSON.stringify(f));
    const src = srcOf(c);
    delete c._src; delete c._try; delete c._tryFrom;
    c.fallback = (c.fallback || []).filter((x) => x);
    if (src !== "column") { c.column = ""; c.fallback = []; }
    if (src !== "template") c.template = "";
    if (src !== "value") c.value = "";
    return c;
  }

  function cleanVarRule(r) {
    const c = JSON.parse(JSON.stringify(r));
    c.headerRow = Number(c.headerRow) || 0;
    c.dataRow = Number(c.dataRow) || 0;
    c.sheetIndex = Number(c.sheetIndex) || 0;
    c.device = cleanField(r.device);
    c.vars = r.vars.map((x) => {
      const e = emptyOf(x);
      const f = Object.assign(cleanField(x), { name: x.name, empty: e === "line" ? "line" : "" });
      if (e !== "value") f.default = "";
      return f;
    });
    c.also = r.also.map((a) => ({ label: a.label || "", device: cleanField(a.device), vars: a.vars.map((x) => Object.assign(cleanField(x), { name: x.name, empty: "" })) }));
    c.exclude = r.exclude.map((x) => ({ column: x._on === "var" ? "" : x.column || "", var: x._on === "var" ? x.var || "" : "", op: x.op, value: x.value || "" }));
    c.match = Object.assign({ width: false, space: false, domain: false, dash: false }, r.match || {});
    return c;
  }

  async function varSample(ed) {
    ed.tryv = null;
    try {
      ed.sample = await api().ListSample(locOf(ed.rule));
      ed.err = "";
      if (!Number(ed.rule.headerRow)) ed.rule.headerRow = ed.sample.headerRow;
      ed.rule.sheet = ed.sample.sheet;
      // The device column: the guess of the host name column.
      if (!ed.rule.device.column) {
        const host = ed.sample.suggest.find((f) => f.to === "hostname" && f.column);
        const names = ed.sample.headers.map((x) => x.name);
        const guess = host ? host.column : names.find((x) => /host|ホスト|機器|device|装置|ルータ|router|switch|スイッチ/i.test(x)) || names[0];
        if (guess) ed.rule.device.column = guess;
      }
    } catch (e) {
      ed.sample = null;
      ed.err = errText(e);
    }
  }

  function fillRules() {
    const fl = st.fil;
    const v = fl.view;
    if (fl.redit) return varEditor();
    const t = {
      name: "変数ルール", header: ["ファイル", "一覧", "ホスト名の列", "変数", "状態"], code: [],
      rows: v.rules.map((x) => {
        const r = x.rule;
        return [x.path, r ? r.file : "", r ? r.device.column || r.device.template || r.device.value : "", r ? r.vars.map((y) => y.name).join("、") : "",
          x.problems.length ? "誤りがあります:\n" + x.problems.join("\n") : "読めます"];
      }),
      marks: v.rules.map((x) => (x.problems.length ? "unknown" : "")),
    };
    const open = (i) => {
      const x = v.rules[i];
      if (!x.rule) { fail(`${x.path} は変数ルールとして読めません。テキストエディタで直してください:\n${x.problems.join("\n")}`); return; }
      run("一覧を読んでいます", async () => {
        const ed = { path: x.path, name: x.name, rule: JSON.parse(JSON.stringify(x.rule)), sample: null, tryv: null, err: "", open: "" };
        await varSample(ed);
        fl.redit = ed;
        fl.msg = "";
      });
    };
    const create = (file) => run("一覧を読んでいます", async () => {
      const ed = { path: "", name: fl.rnew || "", rule: newVarRule(file), sample: null, tryv: null, err: "", open: "" };
      await varSample(ed);
      fl.redit = ed;
      fl.msg = "";
    });
    if (!fl.rfile || !v.lists.includes(fl.rfile)) fl.rfile = v.lists[0] || "";
    return [
      h("h2", null, "変数ルール"),
      lead("「一覧のどの列を、どの変数にするか」を書いたファイルです。一覧の読み方（見出しの行・除外・加工）は外部一覧の列の割り当てと同じです。行を押すと開きます。", "dim"),
      v.rules.length ? tableView(t, { id: "fill/rules", onPick: open }) : h("p", { class: "dim" }, "変数ルールは、まだありません。下の「新しく作る」で、一覧のファイルを選んで作ります。"),
      h("h2", null, "新しく作る"),
      v.lists.length
        ? h("div", { class: "row" },
          h("span", null, "一覧のファイル"), select(v.lists.map((f) => [f, f]), fl.rfile, (x) => { fl.rfile = x; }),
          button("この一覧の変数ルールを作る", () => create(fl.rfile), { class: "primary", id: "var-new" }))
        : lead("一覧のファイルが、まだありません。「一覧のフォルダを開く」で一覧（xlsx・xls・csv）を置いてから、「読み直す」を押してください。", "dim"),
    ];
  }

  function varEditor() {
    const fl = st.fil;
    const ed = fl.redit;
    const r = ed.rule;
    const sm = ed.sample;
    const v = fl.view;
    const headers = sm ? sm.headers.map((x) => x.name) : [];
    const text = (obj, key, props) => h("input", Object.assign({ type: "text", value: obj[key] || "", oninput: (e) => { obj[key] = e.target.value; } }, props));
    const headerSelect = (value, onpick) => {
      const opts = [["", "（選ぶ）"]].concat(headers.map((x) => [x, x]));
      if (value && !headers.includes(value)) opts.push([value, value + "（一覧にありません）"]);
      return select(opts, value || "", onpick);
    };
    const resampleV = () => run("一覧を読んでいます", () => varSample(ed));
    const firstValue = (f) => {
      if (!sm || srcOf(f) !== "column") return "";
      const hd = sm.headers.find((x) => x.name === f.column);
      if (!hd) return "";
      for (let i = Number(r.headerRow) || 0; i < sm.grid.length; i++) {
        const val = (sm.grid[i] || [])[hd.col - 1];
        if (val) return val;
      }
      return "";
    };
    // fieldCells are the cells of a field: where its value comes from, the
    // steps and the default.
    const fieldCells = (f, id, noDefault) => {
      const src = srcOf(f);
      return [
        h("td", null, select(SOURCES, src, (x) => { f._src = x; render(); })),
        h("td", null, src === "column" ? headerSelect(f.column, (x) => { f.column = x; if ("name" in f && !f.name && x) f.name = varName(x); render(); })
          : src === "template" ? text(f, "template", { placeholder: "{見出し}/{見出し}" }) : text(f, "value")),
        h("td", null, h("span", { class: "small" }, f.steps.length ? f.steps.map((s) => STEPS[s.type] || s.type).join(" → ") : "（なし）"), " ",
          button(ed.open === id ? "たたむ" : "直す", () => { ed.open = ed.open === id ? "" : id; render(); }, { class: "link" })),
        noDefault ? null : h("td", null, text(f, "default")),
      ];
    };
    const stepRow = (f, id, n) => (ed.open === id ? h("tr", { class: "steps" }, h("td", { colspan: String(n) }, stepEditor(f, false, firstValue(f)))) : null);
    // What the rule was when it was opened or saved: closing asks only when
    // it was changed since. Taken after the first drawing, which fills in
    // what a rule may leave out.
    const sig = () => JSON.stringify([ed.name, cleanVarRule(r)]);
    if (ed.was == null) afterDraw.push(() => { if (ed.was == null) ed.was = sig(); });
    const close = async () => {
      if (ed.was != null && ed.was !== sig() && !(await ask("変数ルールを閉じる", "保存していない変更は消えます。閉じますか。", "保存せずに閉じる", true))) return;
      fl.redit = null;
      render();
    };
    const tryIt = () => run("試しに読んでいます", async () => { ed.tryv = await api().VarTry(cleanVarRule(r)); st.jump = "var-try"; });
    const save = () => run("変数ルールを保存しています", async () => {
      ed.path = await api().VarSave(ed.path, ed.name, cleanVarRule(r));
      ed.was = sig();
      fl.msg = `${ed.path} を保存しました`;
      fl.view = await api().Fill();
    });
    const remove = async () => {
      if (!(await ask("変数ルールを消す", `${ed.path} を消します（控えを残すので、戻せます）。消しますか。`, "消す", true))) return;
      run("変数ルールを消しています", async () => {
        await api().VarDelete(ed.path);
        fl.msg = `${ed.path} を消しました（控えを残しました）`;
        fl.redit = null;
        fl.view = await api().Fill();
      });
    };
    const EMPTY = [["stop", "その機器は作らない"], ["line", "その行を出さない"], ["value", "決まった値を使う"]];
    if (!r.match) r.match = { width: false, space: false, domain: false, dash: false };
    for (const c of r.exclude) if (!c._on) c._on = c.var ? "var" : "column";
    const out = [
      h("h2", null, ed.path ? `変数ルール ${ed.path}` : "新しい変数ルール（まだ保存していません）"),
      h("div", { class: "row" },
        ed.path ? null : [h("span", null, "名前"), text(ed, "name", { placeholder: "例: sites（{{#each sites}} で呼べます）", id: "var-name" })],
        button("試しに読む", tryIt, { id: "var-try-button" }),
        button("保存", save, { class: "primary", id: "var-save" }),
        button("閉じる", close),
        ed.path ? button("このファイルを消す", remove, { class: "link" }) : null),
      boxes("error", ed.err ? [ed.err] : []),
      h("h3", null, "一覧のどこを読むか"),
      h("div", { class: "form-grid" },
        h("label", null, "一覧のファイル", text(r, "file", { onchange: resampleV })),
        h("label", null, "シート", sm && sm.sheets.length
          ? select(sm.sheets.map((x) => [x, x]), sm.sheet, (x) => { r.sheet = x; r.sheetIndex = 0; r.headerRow = 0; resampleV(); })
          : text(r, "sheet", { onchange: resampleV })),
        h("label", null, "見出しの行", h("input", { type: "number", min: "1", value: r.headerRow || "", onchange: (e) => { r.headerRow = Number(e.target.value) || 0; resampleV(); } })),
        h("label", null, "値の最初の行", h("input", { type: "number", min: "0", value: r.dataRow || "", placeholder: "見出しの次の行", onchange: (e) => { r.dataRow = Number(e.target.value) || 0; resampleV(); } })),
        h("label", null, "表の左端の列", text(r, "startCol", { placeholder: "自動（A、D、AB…）", onchange: resampleV })),
        h("label", null, "結合セル", select([["", "範囲のすべてのセルに値がある"], ["1", "左上のセルだけに値がある"]], r.mergeOnlyFirst ? "1" : "", (x) => { r.mergeOnlyFirst = x === "1"; resampleV(); }))),
    ];
    if (sm) {
      const width = Math.max(1, ...sm.grid.map((row) => row.length));
      const cols = [];
      for (let c = 0; c < width; c++) cols.push(c);
      const letter = (n) => { let s = ""; for (n += 1; n > 0; n = Math.floor((n - 1) / 26)) s = String.fromCharCode(65 + ((n - 1) % 26)) + s; return s; };
      out.push(boxes("warn", sm.err ? [sm.err] : []), boxes("warn", sm.warnings),
        lead(`${sm.file} のシート「${sm.sheet}」の上の ${sm.grid.length} 行です（全 ${sm.rows} 行）。行番号を押すと、その行を見出しの行にします。`, "dim small"),
        h("div", { class: "table-wrap sample" }, h("table", null,
          h("thead", null, h("tr", null, h("th", null, ""), cols.map((c) => h("th", null, letter(c))))),
          h("tbody", null, sm.grid.map((row, i) => h("tr", { class: cls(i + 1 === Number(r.headerRow) && "hdr", i + 1 < Number(r.headerRow) && "above") },
            h("th", { class: "pick", onclick: () => { r.headerRow = i + 1; r.dataRow = 0; resampleV(); } }, String(i + 1)),
            cols.map((c) => h("td", { title: row[c] || null }, row[c] || ""))))))));
    }
    out.push(
      h("h3", null, "読まない行（除外）"),
      lead("どれか 1 つに当てはまる行は使いません（ホスト名のある行なら、その機器の続きの行も使いません）。「一覧の列」は元の値、「変数」は加工した後の値で決めます。", "dim small"),
      r.exclude.map((c, i) => h("div", { class: "row" },
        select([["column", "一覧の列"], ["var", "変数"]], c._on, (x) => { c._on = x; render(); }),
        c._on === "var"
          ? select([["", "（選ぶ）"]].concat(r.vars.map((y) => [y.name, y.name])), c.var || "", (x) => { c.var = x; })
          : headerSelect(c.column, (x) => { c.column = x; }),
        select(v.ops.map((o) => [o, OPS[o] || o]), c.op, (x) => { c.op = x; render(); }),
        c.op === "empty" || c.op === "notempty" ? null : text(c, "value"),
        button("消す", () => { r.exclude.splice(i, 1); render(); }, { class: "link" }))),
      h("div", { class: "row" }, button("条件を足す", () => { r.exclude.push({ column: "", var: "", op: "equals", value: "", _on: "column" }); render(); })));
    const head = (first) => h("thead", null, h("tr", null, [first, "値の元", "値", "加工", "空のときの値"].map((x) => h("th", null, x))));
    out.push(
      h("h3", null, "ホスト名の列"),
      h("p", { class: "dim small" }, "ブックの機器・今のコンフィグのホスト名と突き合わせる列です（前後の空白・全角半角・大文字小文字の違いは見ません）。"),
      h("div", { class: "table-wrap" }, h("table", { class: "fields" }, head(""), h("tbody", null,
        h("tr", null, h("td", null, "★ ホスト名"), fieldCells(r.device, "dev")), stepRow(r.device, "dev", 5)))),
      h("div", { class: "row small" },
        h("span", { class: "dim" }, "ホスト名の照合: 一覧のホスト名とブックのホスト名を比べるとき、次の違いを無視します（大文字・小文字と前後の空白は常に無視します）"),
        [["width", "全角・半角"], ["space", "空白"], ["domain", "ドメイン部（最初の「.」から後ろ）"], ["dash", "「-」と「_」"]].map(([k, l]) =>
          h("label", { class: "check" }, h("input", { type: "checkbox", checked: !!r.match[k], onchange: (e) => { r.match[k] = e.target.checked; } }), " " + l))),
      h("h3", null, "変数"),
      lead("名前は文字か _ で始め、文字・数字・_・- で付けます（列を先に選ぶと、名前は見出しから入ります）。ひな形には {{名前}} と書きます。同じホスト名の行が何行もあると、その機器の 2 行目以降になります。ホスト名のセルが空の行は、上の機器の続きの行です。", "dim small"));
    const vrows = [];
    r.vars.forEach((x, i) => {
      const id = "v" + i;
      vrows.push(h("tr", null,
        h("td", null, text(x, "name", { placeholder: "例: wan_ip" })),
        fieldCells(x, id, true),
        h("td", null, select(EMPTY, emptyOf(x), (y) => { x._empty = y; render(); }), emptyOf(x) === "value" ? text(x, "default", { placeholder: "決まった値" }) : null),
        h("td", null, button("消す", () => { r.vars.splice(i, 1); ed.open = ""; render(); }, { class: "link" }))));
      vrows.push(stepRow(x, id, 6));
    });
    out.push(
      h("div", { class: "table-wrap" }, h("table", { class: "fields" },
        h("thead", null, h("tr", null, ["変数の名前", "値の元", "値", "加工", "値が空のとき", ""].map((x) => h("th", null, x)))),
        h("tbody", null, vrows))),
      h("div", { class: "row" },
        button("変数を足す", () => { r.vars.push(Object.assign(newField(""), { name: "", empty: "" })); render(); }, { id: "var-add" }),
        headers.length ? button("見出しからすべて足す", () => {
          const have = new Set(r.vars.map((x) => x.column));
          for (const hd of headers) {
            if (hd === r.device.column || have.has(hd)) continue;
            r.vars.push(Object.assign(newField(""), { name: varName(hd), column: hd, empty: "" }));
          }
          render();
        }, { title: "一覧の見出しを、そのまま変数にします（名前は後で直せます）" }) : null));
    // The second and later devices of a line.
    out.push(h("h3", null, "同じ行の 2 台目以降（冗長の予備機など）"),
      lead("1 行に 2 台分が載っている一覧は、2 台目を足します。冗長構成のメインとバックアップなどです。2 台目のホスト名の列と、2 台目で列が違う変数だけを選びます。選ばない変数は 1 台目と同じ列の値です。2 台目のホスト名が空の行では 2 台目を作りません。ホスト名がどちらも空の行は、上の 2 台それぞれの続きです。", "dim small"));
    r.also.forEach((a, ai) => {
      const rows = [h("tr", null, h("td", null, `★ ${ai + 2} 台目のホスト名`, h("br"), text(a, "label", { placeholder: "名前（例: バックアップ）" })), fieldCells(a.device, `a${ai}`), h("td", null, ""))];
      rows.push(stepRow(a.device, `a${ai}`, 6));
      a.vars.forEach((x, i) => {
        const id = `a${ai}v${i}`;
        rows.push(h("tr", null,
          h("td", null, select(r.vars.map((y) => [y.name, y.name]), x.name, (y) => { x.name = y; })),
          fieldCells(x, id),
          h("td", null, button("消す", () => { a.vars.splice(i, 1); render(); }, { class: "link" }))));
        rows.push(stepRow(x, id, 6));
      });
      out.push(h("div", { class: "target-card" },
        h("div", { class: "table-wrap" }, h("table", { class: "fields" }, head(""), h("tbody", null, rows))),
        h("div", { class: "row" },
          button("この台の変数を足す", () => { a.vars.push(Object.assign(newField(""), { name: (r.vars[0] || {}).name || "", empty: "" })); render(); }, { disabled: !r.vars.length }),
          button(`${ai + 2} 台目を消す`, () => { r.also.splice(ai, 1); render(); }, { class: "link" }))));
    });
    out.push(h("div", { class: "row" }, button("2 台目以降を足す", () => { r.also.push({ device: newField(""), vars: [] }); render(); })));
    if (ed.tryv) {
      const tv = ed.tryv;
      out.push(h("h3", { id: "var-try" }, "試しに読んだ結果（何も書いていません）"));
      if (tv.faults.length) out.push(h("div", { class: "box error" }, "この変数ルールには誤りがあります:\n" + tv.faults.join("\n")));
      else {
        const more = tv.devices - tv.known;
        out.push(h("p", null, `${tv.file}: ${tv.lines} 行を読み（除外 ${tv.excluded} 行）、機器 ${tv.devices} 台の値になりました。`),
          tv.noBook ? h("p", { class: "dim small" }, "パラメータブックがまだないので、ホスト名をブックと照らし合わせていません。")
            : boxes(more > 0 ? "warn" : "info", [more > 0 ? `ブックにない機器が ${more} 台あります: ${tv.unknown.join("、")}${more > tv.unknown.length ? " ほか" : ""}（ホスト名の照合の設定も見てください）` : `機器 ${tv.known} 台とも、ブックにあります。`]),
          boxes("warn", tv.missing.length ? [`一覧に、見出し「${tv.missing.join("」「")}」がありません。空として読みました。`] : []),
          boxes("warn", tv.warnings),
          h("h4", null, "先頭の行の読み方"),
          h("p", { class: "dim small" }, "一覧の元の値 → 変数の値。続きの行は、上の機器の行になります。"),
          tableView(tv.sample, { id: "fill/try-sample" }),
          h("h4", null, "機器ごとの値"),
          tableView(tv.table, { id: "fill/try" }));
      }
    }
    return out;
  }

  function fillRun() {
    const fl = st.fil;
    const v = fl.view;
    const rn = fl.run;
    if (!v.templates.length) return h("p", { class: "dim" }, "ひな形がまだありません。「1. ひな形」のタブで作ってください。");
    if (!v.templates.some((t) => t.name === rn.template)) rn.template = v.templates[0].name;
    const go = () => run(rn.diff ? "今との差から投入を作っています" : "ひな形に値を入れています", async () => {
      const devs = rn.devices.split(/[,、\s]+/).map((x) => x.trim()).filter(Boolean);
      rn.view = await api().FillRun(rn.template, rn.diff, devs);
      rn.sel = "";
    });
    const out = [
      h("div", { class: "form-grid" },
        h("label", null, "ひな形", select(v.templates.map((t) => [t.name, t.name]), rn.template, (x) => { rn.template = x; })),
        h("label", null, "作るもの", select([["", "全文（新規コンフィグ・変更コマンド）"], ["old", "今との差から投入（今 = 旧コンフィグ）"], ["new", "今との差から投入（今 = 新コンフィグ）"], ["logs", "今との差から投入（今 = 投入後のログ）"]], rn.diff, (x) => { rn.diff = x; render(); })),
        h("label", null, "機器", h("input", { type: "text", value: rn.devices, placeholder: "空 = 全機器。例: rt-a01, rt-a02", oninput: (e) => { rn.devices = e.target.value; }, id: "fill-devices" }))),
      fillDevicePicker(rn),
      rn.diff ? lead("ひな形を「あるべき姿」として、機器ごとの今のコンフィグとの差から投入を作ります。足す行はすべて、消す行（no …）は {{#sync}} の印の所だけです。保存のコマンドは付けません。", "dim small") : null,
      h("div", { class: "row" }, button(rn.diff ? "投入を作る" : "作る", go, { class: rn.view && rn.view.devices.some((x) => x.name === rn.sel && x.text) ? null : "primary", id: "fill-run" })),
    ];
    const rv = rn.view;
    if (!rv) return out;
    const d0 = rv.devices.find((x) => x.name === rn.sel);
    out.push(
      h("h2", null, `結果（ひな形 ${rv.template}）`),
      h("div", { class: "row" },
        h("span", null, `機器 ${rv.devices.length} 台: 作った ${rv.made} 台・作らなかった ${rv.notMade} 台`),
        rv.dir ? button("出力フォルダを開く", () => show(rv.dir)) : null,
        button("レポートをブラウザで開く", () => show(rv.report))),
      boxes("warn", rv.notes));
    const RES = { made: "作った", unchanged: "変更なし", not: "作らなかった" };
    const t = { name: "機器", header: ["機器", "結果", "理由・行数"], code: [],
      rows: rv.devices.map((d) => [d.name, RES[d.result], d.result === "made" ? `${d.lines} 行` + (d.left.length ? `（値が空で出さなかった行 ${d.left.length}）` : "") : d.why]),
      marks: rv.devices.map((d) => (d.result === "not" ? "unknown" : "")) };
    out.push(d0 ? null : h("p", { class: "dim small" }, "機器の行を押すと、作った中身が下に出ます（そこからコピーできます）。"));
    out.push(tableView(t, { id: "fill/run", onPick: (i) => { rn.sel = rv.devices[i].name; st.jump = "fill-one"; render(); }, selected: rv.devices.findIndex((d) => d.name === rn.sel) }));
    const d = rv.devices.find((x) => x.name === rn.sel);
    if (d) {
      out.push(h("h3", { id: "fill-one" }, `${d.name}: ${RES[d.result]}`),
        d.why ? h("div", { class: "box error" }, d.why) : null,
        d.values.length ? h("p", { class: "dim small" }, d.values.join("　")) : null,
        d.text ? h("div", { class: "row" },
          button(rv.diff ? "この機器の投入をすべてコピー" : "この機器の文面をすべてコピー", () => api().ClipboardSet(d.text.split(/\r?\n/).join("\r\n"))
            .then(() => toast(`${d.name} の${rv.diff ? "投入" : "文面"}をコピーしました`)).catch((e) => toast(errText(e), "err")), { class: "primary", id: "fill-copy" })) : null,
        d.text ? h("pre", { class: "fill-out" }, d.text) : null);
      if (rv.diff) {
        const list = (title, items, mark) => (items.length ? [h("h4", null, `${title}（${items.length}）`), h("pre", { class: "fill-out" }, items.map((x) => mark + " " + x).join("\n"))] : null);
        out.push(list("足す行", d.added, "+"), list("消す行", d.removed, "-"), list("残る行（ひな形にないが消していない）", d.kept, "="));
      }
    }
    return out;
  }

  // fillDevicePicker lets the devices be picked from a list: those of the
  // book and those of the last run (spec 14.12.5). The picks go into the
  // field of the devices.
  function fillDevicePicker(rn) {
    const nb = st.nb;
    if (!nb.devices && !nb.loading && st.home && st.home.hasBook) {
      nb.loading = true;
      api().BookDevices().then((list) => { nb.devices = list || []; nb.loading = false; if (st.page === "fill" && !busy) render(); }).catch(() => { nb.devices = []; nb.loading = false; });
    }
    const names = [...new Set([].concat(nb.devices || [], rn.view ? rn.view.devices.map((d) => d.name) : []))];
    if (!names.length) return null;
    const chosen = new Set(rn.devices.split(/[,、\s]+/).map((x) => x.trim()).filter(Boolean));
    const set = (name, on) => {
      if (on) chosen.add(name);
      else chosen.delete(name);
      rn.devices = names.filter((x) => chosen.has(x)).concat([...chosen].filter((x) => !names.includes(x))).join(", ");
      render();
    };
    return h("details", { class: "fill-pick", id: "fill-pick", open: rn.pickOpen || null, ontoggle: (e) => { rn.pickOpen = e.target.open; } },
      h("summary", null, `機器を一覧から選ぶ（${names.length} 台。何も選ばなければ全機器）`),
      h("div", { class: "row" },
        names.map((x) => h("label", null, h("input", { type: "checkbox", checked: chosen.has(x), onchange: (e) => set(x, e.target.checked) }), " " + x)),
        button("選択を外す", () => { rn.devices = ""; render(); }, { class: "link", disabled: !chosen.size })));
  }

  // ---- コンフィグチェック (spec 14.35) ----

  // newCc is the screen of the check of new configurations with nothing to
  // show: start (the files and the bases), view (the result), the filter of
  // the table of signals, the device opened on the right and the findings
  // picked in it to approve together.
  function newCc() {
    return { start: null, bases: {}, usable: {}, view: null, flt: "all", q: "", by: "", n: 4, shut: {}, shown: ROWS, scroll: 0,
      host: "", one: null, picked: {}, reason: "", who: null, line: 0, key: "", lines: LINES, ran: "", pairsChanged: false,
      // spec 14.37: the parts folded by a person (by number), the way the
      // result is shown (dev = a row a device, kind = a row a kind of
      // finding), the kinds opened and picked, the kind the table is
      // narrowed to, and whether the findings of a device show only those
      // not approved.
      draft: null, fold: {}, foldBy: {}, mode: "dev", kopen: {}, kpick: {}, kflt: "", kreason: "", onlyOpen: false };
  }

  // ccFolded tells whether a part (1 or 2) is folded (spec 14.37.3). The
  // parts are folded when a result comes, so that the result comes first,
  // and stay as they are in between (a part does not shut while a person
  // works in it); one a person folded or opened stays as it was left
  // (foldBy). The part where the columns of an Excel file are picked is open.
  function ccFolded(no) {
    const c = st.cc;
    return !!c.fold[no] && !(st.xl && st.xl.source === (no === 1 ? "new" : "old"));
  }

  // ccFoldNow folds the parts 1 and 2 as a result comes, but for those a
  // person set, and keeps part 1 open while it has something to do.
  function ccFoldNow() {
    const c = st.cc, s = c.start;
    for (const no of [1, 2]) if (!c.foldBy[no]) c.fold[no] = true;
    if (s && (!s.newFiles || (s.excel || []).length)) c.fold[1] = false;
  }

  // loadCc counts the files of input/new and input/old and tells which
  // bases can be used, each time the screen is come to and by 「読み直す」
  // (files may have been put there since; spec 14.36.5).
  function loadCc(said) {
    run("ファイルを数えています", async () => {
      ccStart(await api().ConfigCheckStart());
      st.page = "ccheck";
      if (said) toast(said);
    });
  }

  // ccStart takes what the tool counted. The boxes are ticked at first for
  // the bases that can be used (spec 14.35.1), and a base that has just
  // become usable is ticked; a box a person changed keeps its state.
  function ccStart(start) {
    const c = st.cc;
    c.start = start;
    // Something to do in part 1 (no file, an Excel file not read): open.
    if (!start.newFiles || (start.excel || []).length) c.fold[1] = false;
    for (const b of start.bases) {
      if (!(b.name in c.bases) || (b.usable && !c.usable[b.name])) c.bases[b.name] = b.used || b.usable;
      c.usable[b.name] = b.usable;
    }
  }

  // ccNow is what a check would be run with now: the files and the bases.
  function ccNow() {
    const c = st.cc, s = c.start;
    if (!s) return "";
    const bases = s.bases.filter((b) => b.usable && c.bases[b.name]).map((b) => b.name);
    return JSON.stringify([s.newFiles, s.oldFiles, bases]);
  }

  // ccTones puts the colours of the tones into the page as classes tn-*:
  // the tool gives them (ops.ToneColors), the same as the reports use.
  function ccTones(tones) {
    if (!tones) return;
    const key = JSON.stringify(tones);
    let el = $("cc-tones");
    if (el && el.dataset.key === key) return;
    if (!el) {
      el = document.createElement("style");
      el.id = "cc-tones";
      document.head.appendChild(el);
    }
    el.dataset.key = key;
    const hex = (x) => (/^[0-9A-Fa-f]{6}$/.test(x || "") ? "#" + x : "");
    el.textContent = Object.keys(tones).filter((k) => /^[a-z]+$/.test(k)).map((k) =>
      `.tn-${k}{background:${hex(tones[k].fill) || "transparent"};color:${hex(tones[k].ink) || "inherit"}}`).join("\n");
  }

  function ccRun() {
    const c = st.cc;
    const bases = c.start.bases.filter((b) => b.usable && c.bases[b.name]).map((b) => b.name);
    run("新コンフィグをチェックしています", async () => {
      c.view = await api().RunConfigCheck(bases, []);
      c.host = "";
      c.one = null;
      c.picked = {};
      c.shown = ROWS;
      c.scroll = 0;
      c.pairsChanged = false;
      c.kpick = {};
      c.kopen = {};
      c.kflt = "";
      try { ccStart(await api().ConfigCheckStart()); } catch (e) { /* the counts stay as they were */ }
      c.ran = ccNow();
      ccFoldNow();
      // The result is brought to the top of the window (spec 14.37.3).
      st.jump = "cc-part4";
    }, false, "台");
  }

  // ccTemplate writes the template of the table of rules into the case
  // (appendix C 4.5). What the tool says when one is there already is told
  // as it is.
  function ccTemplate() {
    run("ルールの表のひな形を書いています", async () => {
      const rel = await api().WriteRulesTemplate();
      toast(`${rel} にルールの表のひな形を書きました。Excel で書き込んでから、もう一度「チェックする」を押してください`);
    });
  }

  // The screen of the check of new configurations, in four numbered parts
  // (spec 14.36.1): put the files, choose the bases, check, read the result.
  function ccheckPage() {
    const c = st.cc, s = c.start, v = c.view;
    ccTones((v && v.tones) || (s && s.tones));
    const out = [
      h("h1", null, "コンフィグチェック"),
      lead("新コンフィグを、パラメータブックを作らずにまとめて調べ、1 行 1 台の表で合否を出します。上から 1 → 4 の順に進めます。パラメータブック・新旧対照表・取り込みの判定は書き換えません。書くのは出力フォルダのレポートと、承認したときの承認、この画面で選んだ旧と新の組だけです。", "dim"),
    ];
    if (!s) return out;
    out.push(ccPart1(s), ccPart2(s, v), ccPart3(s, v));
    // The settings of the checks, opened from the kinds of findings: a
    // rule is stopped or made heavier here (spec 14.37.2).
    if (st.cks) out.push(checksPart());
    if (v) out.push(ccPart4(v));
    return out;
  }

  // ccHead is the title of a part with its number and its state. The title
  // of a part that folds (1 and 2) is pressed to fold and open it; extra
  // is told beside the state while it is folded.
  function ccHead(no, title, state, tone, folds, extra) {
    const folded = folds && ccFolded(no);
    const el = h("h2", { class: cls("cc-head", folds && "folds"), id: "cc-head" + no, title: folds ? (folded ? "押すと開きます" : "押すと畳みます") : null },
      h("span", { class: "step-no" }, String(no)), h("span", null, title),
      state ? h("span", { class: "cc-state " + (tone || "") }, state) : null,
      folded ? extra : null,
      folds ? h("span", { class: "cc-fold" }, folded ? "▶ 開く" : "▼ 畳む") : null);
    if (folds) el.addEventListener("click", () => { st.cc.fold[no] = !folded; st.cc.foldBy[no] = true; render(); });
    return el;
  }

  // ccExcel opens the box that picks the columns of Excel files that are in
  // input/new already (spec 14.36.2).
  function ccExcel(paths) {
    st.xl = { source: "new", queue: paths.slice(), book: null, picked: {}, err: "", wrote: 0, seq: 0 };
    xlLoad("", 0);
  }

  function ccPart1(s) {
    const n = s.newFiles, xl = s.excel || [];
    const xlName = (p) => p.split(/[\\/]/).pop();
    const head = ccHead(1, "新コンフィグを置く", n ? `${n} ファイル` : "まだありません", n ? "done" : "todo", true);
    if (ccFolded(1)) return h("div", { class: "card cc-part folded", id: "cc-part1" }, head);
    return h("div", { class: "card cc-part", id: "cc-part1" },
      head,
      lead("1 台 1 ファイルで置きます（input/new）。テキストのコンフィグ（端末ログでも可）のほか、1 列 1 台の Excel も置けます。この画面で置いたファイルは、取り込みの画面へ送らず、ここで調べます。メーカーの判定と、同じホスト名のファイルの選び方は、取り込みと同じです。", "dim"),
      h("p", { id: "cc-files" }, h("b", null, `新コンフィグ（input/new）: ${n} ファイル`), n ? "" : "。下の枠に落とすか、「ファイルを足す」で選んでください"),
      dropZone("new", true),
      st.xl && st.xl.source === "new" ? excelCard() : null,
      xl.length && !(st.xl && st.xl.source === "new") ? h("div", { class: "box info", id: "cc-excel" },
        h("div", null, `Excel のファイルが ${xl.length} 個あります（${xl.map(xlName).join("、")}）。チェックでは Excel のまま読みません。列を選ぶと、1 列 1 台のコンフィグ（テキスト）を作ります。`),
        h("div", { class: "row" }, button("列を選んで読む", () => ccExcel(xl), { id: "cc-excel-pick" }))) : null,
      // Read already, and as they were then: told quietly (spec 14.36.2).
      (s.excelDone || []).length ? h("div", { class: "dim small", id: "cc-excel-done" },
        "列を読み込み済みの Excel: ", (s.excelDone || []).map((x, i) => [i ? "、" : "", `${x.name}（${x.columns} 列）`]),
        "。チェックでは Excel のまま読みません。", button("もう一度列を選ぶ", () => ccExcel(s.excelDone.map((x) => x.path)), { class: "link", id: "cc-excel-again" })) : null,
      h("div", { class: "row" }, button("新コンフィグのフォルダを開く", () => show("input/new"))));
  }

  // ccOpenBase is what makes a base usable, done from its row (spec 14.36.3).
  function ccBaseAct(b, s) {
    const bookWay = () => s.migration
      ? button("1. 取り込みへ", () => go("import"), { title: "旧コンフィグを取り込むと、パラメータブックができます" })
      : button("1. 表の編集へ", () => go("edit"), { title: "表の編集で、空のブックを作れます" });
    switch (b.name) {
      case "book":
      case "generated":
        return b.usable ? null : bookWay();
      case "customer":
        return b.usable ? null : button("外部一覧へ", () => go("customer"));
      case "samples":
        return h("span", null, button("見本のフォルダを開く", () => show("samples"), { id: "cc-samples" }),
          tip("1 台分の見本のコンフィグを samples/ に置きます（メーカー・機種・グループごとに分けられます）。見本の行が無い台に指摘が出ます。書き方は説明書 6 章の「見本コンフィグ」にあります。"));
    }
    return null;
  }

  function ccPart2(s, v) {
    const c = st.cc;
    const used = s.bases.filter((b) => b.usable && c.bases[b.name]).length;
    const row = (b) => {
      const box = h("input", { type: "checkbox", id: "cc-base-" + b.name, checked: b.usable && !!c.bases[b.name], disabled: !b.usable,
        onchange: (e) => { c.bases[b.name] = e.target.checked; render(); } });
      return h("div", { class: cls("cc-brow", !b.usable && "dim"), "data-base": b.name },
        h("label", { class: "cc-base" }, box, " ", h("b", null, b.title)),
        h("span", { class: "cc-bhint" }, b.hint),
        h("span", { class: cls("cc-bstate", b.usable ? "ok" : "no") }, b.usable ? "使えます" : b.why),
        ccBaseAct(b, s),
        b.name === "old" ? ccOld(s, v) : null);
    };
    // Folded, the part tells which bases are ticked, and that new devices
    // wait for an old one to be chosen (something to do in it).
    const names = s.bases.filter((b) => b.usable && c.bases[b.name]).map((b) => b.title).join("・");
    const wait = s.pairs && s.pairs.shown ? s.pairs.rows.filter((r) => !r.how && r.howWord === "未決").length : 0;
    const head = ccHead(2, "突き合わせる基準を選ぶ（しなくてよい）", used ? `${used} 個を使う` : "使わない", used ? "done" : "", true,
      [names ? h("span", { class: "dim small cc-fold-note" }, names) : null,
        wait ? h("span", { class: "cc-state todo", id: "cc-alone-n" }, `旧機器が未決の台 ${wait}`) : null]);
    if (ccFolded(2)) return h("div", { class: "card cc-part folded", id: "cc-part2" }, head);
    return h("div", { class: "card cc-part", id: "cc-part2" },
      head,
      lead("選ばなくても、読めない行・値・対向・ルールはいつも見ます。チェックを付けた基準とは、違う所を指摘します。押せない基準は、その行に理由と、使えるようにする操作があります。", "dim"),
      h("div", { id: "cc-bases" }, s.bases.map(row)));
  }

  // ccOld is the old configurations under their base: put them here, and
  // which old device each new one was set beside (spec 14.36.3).
  function ccOld(s, v) {
    const c = st.cc;
    const parts = [
      h("div", { class: "row" }, h("span", { id: "cc-old-files" }, `旧コンフィグ（input/old）: ${s.oldFiles} ファイル`),
        tip("旧と新の組は、新旧対照表（機器）の新ホスト名 → この画面で選んだ組 → 同じホスト名 の順に決めます。パラメータブックが無くても使えます。"),
        button("旧コンフィグのフォルダを開く", () => show("input/old"))),
      dropZone("old", true),
      st.xl && st.xl.source === "old" ? excelCard() : null,
    ];
    if (s.pairs && s.pairs.shown) parts.push(ccPairTable(s));
    else if (s.pairsErr && s.oldFiles && s.newFiles) parts.push(h("div", { class: "box warn one", id: "cc-pairs-err" }, "旧と新の組を出せません: " + s.pairsErr));
    return h("div", { class: "cc-old", id: "cc-old" }, parts);
  }

  // ccPairTable is the pairs of the old and the new devices as the next
  // check sets them, shown as soon as both sides have files (spec 14.40.3):
  // no pair first. A pair of 新旧対照表 is changed there, not here.
  function ccPairTable(s) {
    const c = st.cc, t = s.pairs;
    const open = t.rows.filter((r) => !r.how && r.howWord === "未決");
    const by = {};
    for (const r of t.rows) by[r.howWord] = (by[r.howWord] || 0) + 1;
    const words = ["新旧対照表", "選んだ組", "同じホスト名", "組にしない", "未決"].filter((k) => by[k]).map((k) => `${k} ${by[k]}`).join("・");
    const paired = t.rows.filter((r) => r.how).length;
    const inUse = {};
    for (const r of t.rows) if (r.how && r.how !== "mapping") inUse[r.old] = r.new;
    const book = s.migration && s.hasBook;
    const toMap = () => { st.map.back = "ccheck"; go("mapping"); };
    const sel = (r) => {
      const seen = new Set();
      const o = [["", r.how === "same" ? `${r.old}（同じホスト名）` : "未決（選ばない）"], ["-", "組にしない（旧と比べない）"]];
      for (const x of r.hints || []) { seen.add(x); o.push([x, `${x}（似た名前）`]); }
      if (r.how === "picked" && !seen.has(r.old)) { seen.add(r.old); o.push([r.old, r.old]); }
      for (const x of t.old) {
        if (seen.has(x) || (r.how === "same" && x === r.old)) continue;
        seen.add(x);
        o.push([x, inUse[x] && inUse[x] !== r.new ? `${x}（今は ${inUse[x]} と組）` : x]);
      }
      const val = r.how === "picked" ? r.old : r.howWord === "組にしない" ? "-" : "";
      const el = select(o, val, (x) => ccPair(r.new, x));
      el.disabled = s.readOnly;
      el.dataset.new = r.new;
      return el;
    };
    const rows = (c.pairOpen ? open : t.rows).map((r) => h("tr", { "data-new": r.new, class: cls(r.how === "mapping" && "dim", !r.how && r.howWord === "未決" && "cc-pair-open") },
      h("td", null, r.new),
      h("td", null, r.how === "mapping"
        ? h("span", { title: "新旧対照表（機器）で決まった組です。変えるときは新旧対照表で書きます" }, r.old)
        : sel(r)),
      h("td", null, h("span", { class: cls("cc-pair-how", !r.how && r.howWord === "未決" && "todo") }, r.howWord))));
    return h("div", { class: "cc-pairs", id: "cc-pairs" },
      h("div", { class: "row" },
        h("b", { id: "cc-pairs-sum" }, `旧と新の組: 組にした台 ${paired} / ${t.rows.length} 台`), words ? h("span", { class: "dim small" }, `（${words}）`) : null,
        tip("組は、新旧対照表（機器）の新ホスト名 → この表で選んだ組 → 同じホスト名 の順に決めます。似た名前の旧機器は ▼ の上に案として出ます（自動では入れません）。選んだ組は案件に残り、次の「チェックする」から使います。組にならない台は、旧とは比べません（新しく足す台なら、そのままでかまいません）。")),
      open.length ? h("div", { class: "box warn one", id: "cc-alone" },
        `旧機器が未決の台が ${open.length} 台あります。▼ で旧機器を選ぶか、新しく足す台なら「組にしない」を選びます。`) : null,
      t.oldAlone.length ? h("div", { class: "dim small", id: "cc-old-alone" }, `どの台とも組にしていない旧機器: ${t.oldAlone.slice(0, 10).join("、")}${t.oldAlone.length > 10 ? ` ほか ${t.oldAlone.length - 10} 台` : ""}`) : null,
      h("div", { class: "row" },
        h("label", null, h("input", { type: "checkbox", id: "cc-pair-open", checked: !!c.pairOpen, onchange: (e) => { c.pairOpen = e.target.checked; render(); } }), " 未決だけ"),
        book ? button("新旧対照表で開く", toMap, { id: "cc-to-mapping", title: "灰色の組（新旧対照表で決まった組）を変えるときは、新旧対照表（機器）で書きます。「コンフィグチェックへ戻る」でこの画面へ戻ります" }) : null),
      h("div", { class: "table-wrap" }, h("table", { class: "plain", id: "cc-pair-table" },
        h("thead", null, h("tr", null, h("th", null, "新コンフィグ"), h("th", null, "組にした旧機器"), h("th", null, "決め方"))),
        h("tbody", null, rows.length ? rows : h("tr", null, h("td", { colspan: 3, class: "dim" }, "未決の台はありません"))))));
  }

  function ccPair(host, old) {
    run("旧と新の組を書いています", async () => {
      const said = await api().SetConfigCheckPair(host, old);
      ccStart(await api().ConfigCheckStart());
      st.cc.pairsChanged = true;
      toast(said);
    });
  }

  function ccPart3(s, v) {
    const c = st.cc;
    const stale = v && (c.ran !== ccNow() || c.pairsChanged);
    return h("div", { class: "card cc-part", id: "cc-part3" },
      ccHead(3, "チェックする", v ? (stale ? "やり直すと新しくなります" : "済み") : "まだしていません", v ? (stale ? "todo" : "done") : ""),
      h("div", { class: "row" },
        button("チェックする", ccRun, { class: "primary", id: "cc-run" }),
        button("読み直す", () => loadCc("ファイルと基準を数え直しました"), { id: "cc-reload", title: "エクスプローラでファイルを置いた・消した後や、ほかの画面でブック・新旧対照表を変えた後に押します" }),
        button("ルールの表のひな形を作る", ccTemplate, { id: "cc-template", disabled: s.readOnly, title: "社内の決まりを Excel の表に書くためのひな形を、案件の rules/rules.xlsx に作ります" }),
        button("コンフィグからルールの下書きを作る", () => { c.draft = c.draft ? null : { share: "80", head: "0", devices: "", done: null }; render(); },
          { id: "cc-draft-open", disabled: s.readOnly || !s.newFiles, title: "置いた新コンフィグの大半に共通する行を拾って、ルールの表の下書き（rules/draft.xlsx）を作ります" }),
        tip("「ルールの表のひな形を作る」は、社内の決まりを Excel の表に書くためのひな形を、案件の rules/rules.xlsx に書きます。書いた表は、次のチェックから使います。既にあれば上書きしません。\n「コンフィグからルールの下書きを作る」は、置いた新コンフィグの大半に共通する行から、同じ形の表の下書き（rules/draft.xlsx）を作ります。")),
      c.draft ? ccDraft() : null,
      stale ? h("div", { class: "box warn one", id: "cc-stale" }, "結果の後に、ファイル・基準・旧と新の組・チェックの設定のどれかを変えました。もう一度「チェックする」を押すと、結果が新しくなります。") : null,
      v ? null : h("p", { class: "dim", id: "cc-none" }, "まだ結果がありません。「チェックする」を押すと、下に出ます。"));
  }

  // ccDraft is the box that makes a draft of the table of rules from the
  // new configurations that are there (spec 14.38): the lines most devices
  // of a vendor share become rules, which a person then changes in Excel.
  function ccDraft() {
    const c = st.cc, d = c.draft;
    const make = () => run("コンフィグからルールの下書きを作っています", async () => {
      const hosts = d.devices.split(/[,、\s]+/).map((x) => x.trim()).filter(Boolean);
      d.done = await api().WriteRulesDraft(+d.share, +d.head, hosts);
      c.pairsChanged = true; // the next check uses the rules
    }, false, "台");
    const shareSel = select(["100", "90", "80", "70", "60", "50"].map((x) => [x, x + "% 以上の台にある行"]), d.share, (x) => { d.share = x; });
    shareSel.id = "cc-draft-share";
    // Routers and switches of one vendor share few lines: the devices can
    // be put together by the head of their host names too.
    const headSel = select([["0", "メーカーごと"]].concat([1, 2, 3, 4, 5, 6].map((n) => [String(n), `メーカーと、ホスト名の頭 ${n} 文字ごと`])), d.head, (x) => { d.head = x; });
    headSel.id = "cc-draft-head";
    return h("div", { class: "box info", id: "cc-draft" },
      h("div", null, h("b", null, "コンフィグからルールの下書きを作る"), " ",
        tip("メーカーごとに、置いた新コンフィグの行を数え、選んだ割合以上の台にある行を「含むべき行」のルールにして、rules/draft.xlsx に書きます。\n全台にある行は、後から足す台を見張ります。大半にあって一部に無い行は、次のチェックでその台に指摘が出ます（台の間の食い違いが見つかります）。\nパスワードなどの秘密の値を含む行は拾いません。1 台だけのメーカーは、全部の行を「止めた形」（ID が # で始まる）で書きます。\n既に rules/draft.xlsx があれば上書きしません（名前を変えるか消してから、もう一度押します）。")),
      h("div", { class: "dim small" }, "置いた新コンフィグの大半に共通する行を、社内の決まりの下書きにします。作った表は Excel で開いて、要らない行を消す・重さを変える・行を足す、と自由に直せます。"),
      d.done ? null : h("div", { class: "row" },
        h("label", null, "拾う行 ", shareSel),
        h("label", null, "台のまとまり ", headSel, tip("ルータとスイッチのように、同じメーカーでも役割で設定が違うときは、ホスト名の頭の文字（rt… と sw… など）でまとめると、まとまりごとに共通の行を拾えます。そのルールの対象の機器は「rt*」のようになります。")),
        h("label", null, "元にする台 ", h("input", { type: "text", id: "cc-draft-devices", placeholder: "空なら全台。ホスト名をコンマで", value: d.devices, oninput: (e) => { d.devices = e.target.value; } })),
        button("下書きを作る", make, { id: "cc-draft-make" }),
        button("閉じる", () => { c.draft = null; render(); }, { class: "link" })),
      d.done ? h("div", { id: "cc-draft-done" },
        h("p", null, h("b", null, `${d.done.path} に ${d.done.rules} 行のルールを書きました（${d.done.devices} 台から）。`),
          d.done.stopped ? ` うち ${d.done.stopped} 行は止めた形です。` : "",
          " Excel で開いて直してから、もう一度「チェックする」を押してください（直さなくても、次のチェックから使います）。"),
        (d.done.notes || []).map((x) => h("div", { class: "dim small" }, x)),
        h("div", { class: "row" },
          button("下書きを Excel で開く", () => show(d.done.path), { id: "cc-draft-show" }),
          button("ルールのフォルダを開く", () => show("rules")),
          button("閉じる", () => { c.draft = null; render(); }, { class: "link" }))) : null);
  }

  // ccLegend tells how to read the table of signals (spec 14.36.4). It is
  // open until a person closes it; this PC remembers that.
  function ccLegend(v) {
    let shut = false;
    try { shut = localStorage.getItem("cc-legend") === "shut"; } catch (e) { /* no storage: open */ }
    const d = h("details", { class: "fold-menu cc-legend", id: "cc-legend", open: !shut },
      h("summary", null, "表の見方"),
      h("p", null, "1 行が 1 台です。左の「判定」がその台の結論、右の列はチェックの種類ごとの結果です。並びは 不合格 → 要確認 → 合格 です。機器を押すと、表の代わりにその台が開き、左に指摘、右に色の付いたコンフィグの全文が出ます（「◀ 一覧へ戻る」で表へ）。"),
      h("div", { class: "cc-legend-cols" },
        h("table", { class: "plain" },
          h("thead", null, h("tr", null, h("th", null, "判定"), h("th", null, "条件"))),
          h("tbody", null,
            h("tr", null, h("td", { class: "tn-fail" }, "✕ 不合格"), h("td", null, "未承認のエラーが 1 件以上、またはファイルを取り込めなかった")),
            h("tr", null, h("td", { class: "tn-check" }, "▲ 要確認"), h("td", null, "エラーは無いが、未承認の警告がある")),
            h("tr", null, h("td", { class: "tn-pass" }, "● 合格"), h("td", null, "未承認のエラー・警告が無い（情報・承認済みはあってよい）")))),
        h("table", { class: "plain" },
          h("thead", null, h("tr", null, h("th", null, "セル"), h("th", null, "意味"))),
          h("tbody", null,
            h("tr", null, h("td", { class: "tn-pass cc-s" }, "●"), h("td", null, "見て、指摘なし")),
            h("tr", null, h("td", { class: "tn-fail cc-s" }, "✕2"), h("td", null, "未承認のエラーが 2 件")),
            h("tr", null, h("td", { class: "tn-check cc-s" }, "▲3"), h("td", null, "未承認の警告が 3 件")),
            h("tr", null, h("td", { class: "tn-approved cc-s" }, "✓1"), h("td", null, "指摘はすべて承認済み")),
            h("tr", null, h("td", { class: "tn-none cc-s" }, "―"), h("td", null, "見ていない（基準を選んでいない・対象が無い。セルにマウスを置くと理由）")))),
        h("table", { class: "plain" },
          h("thead", null, h("tr", null, h("th", null, "列"), h("th", null, "見たこと"))),
          h("tbody", null, v.categories.map((k) => h("tr", null, h("td", null, k.title), h("td", null, k.hint)))))));
    d.addEventListener("toggle", () => { try { localStorage.setItem("cc-legend", d.open ? "open" : "shut"); } catch (e) { /* not kept */ } });
    return d;
  }

  function ccPart4(v) {
    const c = st.cc;
    tell(v, "message");
    if (c.who == null || !c.who.trim()) c.who = v.by;
    const pick = (f) => () => { c.flt = f; c.shown = ROWS; render(); };
    const part = (tone, mark, word, n, f) => button(`${mark} ${word} ${n} 台`, pick(f), { class: "link cc-num tn-" + tone, "data-f": f, title: `${word}の台だけを出します` });
    const notes = (v.notes || []).map(screenText).filter(Boolean);
    // A device opened takes the whole width, in place of the table (spec
    // 14.42.1); what is over the table is not shown meanwhile (14.42.2).
    const dev = c.mode !== "kind" && c.one;
    return h("div", { class: "card cc-part", id: "cc-part4" },
      ccHead(4, "結果を見る", `✕ ${v.fail}・▲ ${v.check}・● ${v.pass}`, v.fail || v.notRead ? "bad" : v.check ? "todo" : "done"),
      // One row: the numbers, the two views, the files (spec 14.42.2).
      h("div", { class: cls("gen-sum cc-top", v.fail || v.notRead ? "bad" : v.check ? "todo" : "good"), id: "cc-sum-box" },
        h("p", { class: "import-sum", id: "cc-sum" },
          part("fail", "✕", "不合格", v.fail, "fail"), "・", part("check", "▲", "要確認", v.check, "check"), "・", part("pass", "●", "合格", v.pass, "pass"),
          v.notRead ? h("b", { class: "warn-n bad" }, `（取り込めなかったファイル ${v.notRead}）`) : null),
        // A row a device, or a row a kind of finding (spec 14.37.2).
        h("span", { id: "cc-mode", "data-tip": c.mode === "kind"
          ? "同じ指摘を 1 行にまとめています。全台に出る指摘を、ここでまとめて承認できます。"
          : "同じ指摘が多くの台に出ているときは、「指摘ごと」でまとめて見られます。" },
          seg([["dev", `台ごと（${v.devices.length} 台）`], ["kind", `指摘ごと（${(v.kinds || []).length} 種類）`]], c.mode, (m) => { c.mode = m; render(); })),
        h("span", { class: "cc-files", id: "cc-files-row" },
          button("レポートを Excel で開く", () => show(v.report.xlsx), { class: "small", id: "cc-xlsx", disabled: !v.report.xlsx }),
          button("レポートをブラウザで開く", () => show(v.report.html), { class: "small", id: "cc-html", disabled: !v.report.html }),
          button("出力フォルダを開く", () => show(v.dir), { class: "small", id: "cc-dir", disabled: !v.dir, title: "レポートを書いた出力フォルダを開きます" }))),
      dev ? null : [
        notes.slice(0, 3).map((x) => h("div", { class: "box warn one" }, x)),
        notes.length > 3 ? h("details", { class: "fold-menu", id: "cc-notes" }, h("summary", null, `ほかのお知らせ（${notes.length - 3}）`),
          notes.slice(3).map((x) => h("div", { class: "box warn one" }, x))) : null],
      c.mode === "kind" ? ccKinds(v) : dev ? ccDevice(v) : ccTable(v),
      // How to read the table, under it: the table comes first (spec 14.37.3).
      dev ? null : ccLegend(v));
  }

  // ccKinds is the same finding of many devices as one row (spec 14.37.2):
  // a row is pressed to see its devices, and the kinds picked are approved
  // together, on every device they are on.
  function ccKinds(v) {
    const c = st.cc, K = v.kinds || [];
    const can = (k) => !v.readOnly && k.keys.length > 0;
    for (const key of Object.keys(c.kpick)) if (!K.some((k) => k.key === key && can(k))) delete c.kpick[key];
    const bar = h("div", { class: "row", id: "cc-kmany" });
    const drawBar = () => {
      const picked = K.filter((k) => c.kpick[k.key]);
      const n = picked.reduce((a, k) => a + k.keys.length, 0);
      bar.textContent = "";
      if (!picked.length) {
        add(bar, [h("span", { class: "dim small" }, v.readOnly ? "読むだけの案件では承認できません。" : "左の □ で指摘を選ぶと、その指摘のある全部の台で、理由を書いてまとめて承認できます。")]);
        return;
      }
      add(bar, [
        h("b", null, `${picked.length} 種類（${n} 件）を選んでいます`),
        h("input", { type: "text", id: "cc-kreason", placeholder: "理由（書かなくてもよい）", value: c.kreason, oninput: (e) => { c.kreason = e.target.value; } }),
        h("input", { type: "text", id: "cc-kwho", class: "short", placeholder: "承認者", value: c.who || "", oninput: (e) => { c.who = e.target.value; } }),
        button(`選んだ ${picked.length} 種類（${n} 件）をまとめて承認する`, ccApproveKinds, { class: "primary", id: "cc-kapprove" }),
        button("選択を外す", () => { c.kpick = {}; render(); }, { class: "link" })]);
    };
    drawBar();
    const rows = [];
    for (const k of K) {
      const box = h("input", { type: "checkbox", class: "pick-one", checked: !!c.kpick[k.key], disabled: !can(k) });
      const flip = () => { if (box.checked) c.kpick[k.key] = true; else delete c.kpick[k.key]; drawBar(); };
      box.addEventListener("click", (e) => { e.stopPropagation(); flip(); });
      const td = h("td", { class: "pickbox", "data-tip": box.disabled ? (v.readOnly ? "読むだけの案件では承認できません" : k.open ? "承認できない指摘です。ファイルを直します" : k.approved ? "すべて承認済みです" : "情報です。承認は要りません") : null }, box);
      td.addEventListener("click", (e) => { e.stopPropagation(); if (!box.disabled) { box.checked = !box.checked; flip(); } });
      const open = !!c.kopen[k.key];
      rows.push(h("tr", { class: cls("cc-k", "pick", open && "sel"), "data-key": k.key, "data-rule": k.caseRule || k.rule, onclick: () => { c.kopen[k.key] = !open; render(); } },
        td,
        h("td", { class: "whole tn-" + k.tone }, `${k.sign} ${k.word}`),
        h("td", { class: "whole" }, k.caseRule ? [k.caseRule, h("div", { class: "dim small" }, k.rule)] : k.rule),
        h("td", { "data-tip": k.fix ? "直し方: " + k.fix : null }, (open ? "▼ " : "▶ ") + k.title),
        h("td", { class: "num" }, `${k.devices.length} 台`),
        h("td", { class: "num" }, k.open ? String(k.open) : ""),
        h("td", { class: "num" }, k.approved ? String(k.approved) : "")));
      if (!open) continue;
      // Its devices: one is pressed to open it in the table of devices.
      const few = k.devices.slice(0, 60);
      rows.push(h("tr", { class: "cc-kdev" }, h("td"), h("td", { colspan: "6" },
        h("div", { class: "cc-kdevs" },
          few.map((host) => button(host, () => { c.mode = "dev"; ccOpen(host); }, { class: "link", "data-host": host, title: "この台を開きます" })),
          k.devices.length > few.length ? h("span", { class: "dim small" }, `ほか ${k.devices.length - few.length} 台`) : null),
        h("div", { class: "row" },
          button("この指摘のある台だけを表で見る", () => { c.kflt = k.key; c.mode = "dev"; c.flt = "all"; c.q = ""; c.shown = ROWS; render(); }, { class: "cc-konly", title: "「台ごと」の表を、この指摘のある台だけに絞ります" }),
          k.fix ? h("span", { class: "dim small" }, "直し方: " + k.fix) : null))));
    }
    return h("div", { id: "cc-kinds" },
      bar,
      K.length ? h("div", { class: "table-wrap cc-kwrap" }, h("table", { id: "cc-ktable" },
        h("thead", null, h("tr", null, h("th", { class: "pickbox" }), h("th", null, "重大度"), h("th", null, "ID"), h("th", null, "内容"),
          h("th", { class: "num" }, "台数"), h("th", { class: "num", "data-tip": "未承認のエラー・警告の件数" }, "未承認"), h("th", { class: "num" }, "承認済み"))),
        h("tbody", null, rows))) : h("p", { class: "dim" }, "指摘はありませんでした"),
      h("p", { class: "dim small" }, "まとめて承認すると、今ある台の指摘を 1 件ずつ承認します（後から足した台には効きません）。ルールそのものを止める・重さを変えるときは ",
        st.cks ? "上の「チェックの設定」" : button("チェックの設定", ccChecks, { class: "link", id: "cc-checks" }), " を使います。"));
  }

  // ccChecks opens the settings of the checks on this screen; saved, the
  // result is told to be older than the settings.
  function ccChecks() {
    openChecks();
    const wait = () => {
      if (st.cks) st.cks.saved = () => { st.cc.pairsChanged = true; };
      else if (busy) setTimeout(wait, 100);
    };
    setTimeout(wait, 100);
  }

  async function ccApproveKinds() {
    const c = st.cc, v = c.view;
    const picked = (v.kinds || []).filter((k) => c.kpick[k.key]);
    const keys = [].concat(...picked.map((k) => k.keys));
    if (!keys.length) return;
    const errors = picked.reduce((a, k) => a + k.errors, 0);
    const hosts = new Set([].concat(...picked.map((k) => k.devices)));
    if (!(await ask("まとめて承認する", `選んだ ${picked.length} 種類の指摘を、${hosts.size} 台で ${keys.length} 件承認します。` + (errors ? `エラーが ${errors} 件あります。エラーも承認しますか。` : "よろしいですか。"), "承認する"))) return;
    run("承認して、チェックをやり直しています", async () => {
      await ccAgain(await api().ApproveConfigCheck(keys, c.kreason, c.who || ""));
      c.kreason = "";
      c.kpick = {};
    }, false, "台");
  }

  // ccTable is the table of signals (spec 14.35.6), with the device opened
  // on its right: the filter, the search and the groups redraw the table
  // alone, ROWS rows at a time.
  function ccTable(v) {
    const c = st.cc;
    const cats = v.categories;
    const groups = v.devices.some((r) => r.group);
    if (c.by === "group" && !groups) c.by = "";
    const body = h("tbody");
    const cnt = h("span", { class: "dim small", id: "cc-cnt" });
    const more = button("さらに表示", () => { c.shown += ROWS; fill(); }, { class: "link", id: "cc-more" });
    const nSel = select(Array.from({ length: 16 }, (_, i) => [String(i + 1), String(i + 1)]), String(c.n), (x) => { c.n = +x; fill(); });
    nSel.id = "cc-n";
    const fltSel = select([["all", "全部"], ["check", "要確認以上"], ["fail", "不合格だけ"], ["pass", "合格だけ"]], c.flt, (x) => { c.flt = x; c.shown = ROWS; fill(); });
    fltSel.id = "cc-flt";
    const bySel = select([["", "なし"], ["pack", "メーカー"], ["model", "機種"]].concat(groups ? [["group", "グループ"]] : []).concat([["head", "ホスト名の頭"]]), c.by,
      (x) => { c.by = x; c.shown = ROWS; if (nSel.parentNode) nSel.parentNode.hidden = x !== "head"; fill(); });
    bySel.id = "cc-by";
    const q = h("input", { type: "search", id: "cc-q", value: c.q, placeholder: "ホスト名の一部", oninput: (e) => { c.q = e.target.value; c.shown = ROWS; fill(); } });
    // The kind of finding the table is narrowed to (spec 14.37.2); a kind
    // the result has no more is let go.
    const kind = c.kflt ? (v.kinds || []).find((k) => k.key === c.kflt) : null;
    if (!kind) c.kflt = "";
    const kindHosts = kind ? new Set(kind.devices) : null;
    const shown = (r) => {
      if (kindHosts && !kindHosts.has(r.host)) return false;
      if (c.flt === "fail" && r.verdict !== "fail") return false;
      if (c.flt === "check" && r.verdict === "pass") return false;
      if (c.flt === "pass" && r.verdict !== "pass") return false;
      const s = c.q.trim().toLowerCase();
      return !s || r.host.toLowerCase().includes(s);
    };
    const keyOf = (r) => {
      switch (c.by) {
        case "pack": return r.packTitle || r.pack || "（メーカーなし）";
        case "model": return r.model || "（機種なし）";
        case "group": return r.group || "（グループなし）";
        case "head": return r.host.slice(0, c.n);
      }
      return "";
    };
    const width = 4 + cats.length;
    function fill() {
      nSel.disabled = c.by !== "head";
      body.textContent = "";
      if (v.wholeRow && v.wholeRow.host) body.appendChild(ccRow(v.wholeRow, cats, true));
      let seen = 0, drawn = 0, open = 0;
      const put = (r) => {
        open++;
        if (drawn >= c.shown) return;
        body.appendChild(ccRow(r, cats, false));
        drawn++;
      };
      if (!c.by) {
        for (const r of v.devices) if (shown(r)) { seen++; put(r); }
      } else {
        const by = new Map();
        for (const r of v.devices) {
          const k = keyOf(r);
          if (!by.has(k)) by.set(k, []);
          by.get(k).push(r);
        }
        for (const k of [...by.keys()].sort(listSorter.compare)) {
          const g = by.get(k), vis = g.filter(shown);
          if (!vis.length) continue;
          seen += vis.length;
          if (drawn >= c.shown) { open += vis.length; continue; }
          const gk = c.by + "\u0000" + k;
          const fail = g.filter((r) => r.verdict === "fail").length, chk = g.filter((r) => r.verdict === "check").length;
          const tr = h("tr", { class: "cc-grp", "data-key": k },
            h("th", { colspan: String(width) }, (c.shut[gk] ? "▶ " : "▼ ") + k + `　${g.length} 台（`,
              h("span", { class: "tn-fail" }, `✕ 不合格 ${fail}`), "・", h("span", { class: "tn-check" }, `▲ 要確認 ${chk}`), "）"));
          tr.addEventListener("click", () => { c.shut[gk] = !c.shut[gk]; fill(); });
          body.appendChild(tr);
          if (c.shut[gk]) continue;
          for (const r of vis) put(r);
        }
      }
      cnt.textContent = `${seen} / ${v.devices.length} 台` + (drawn < open ? `（${drawn} 台を出しています）` : "");
      more.hidden = drawn >= open;
      // The order of the devices drawn, for 「前の台」「次の台」 while a
      // device is opened in place of the table.
      c.order = [...body.querySelectorAll("tr[data-host]")].map((r) => r.dataset.host).filter((x) => x !== (v.wholeRow && v.wholeRow.host));
    }
    fill();
    const table = h("table", { class: "cc-sig", id: "cc-sig" },
      h("thead", null, h("tr", null, h("th", null, "機器"), h("th", null, "メーカー"), h("th", null, "機種"),
        h("th", { "data-tip": "その台の結論（未承認のエラーがあれば不合格、警告だけなら要確認）" }, "判定"),
        cats.map((k) => h("th", { class: "cc-s", "data-tip": k.hint + (k.base ? `（基準「${(v.bases.find((b) => b.name === k.base) || {}).title || k.base}」を選んだときだけ）` : "") }, k.title)))),
      body);
    const wrap = h("div", { class: "table-wrap cc-wrap", id: "cc-wrap" }, table);
    wrap.addEventListener("scroll", () => { c.scroll = wrap.scrollTop; });
    afterDraw.push(() => { wrap.scrollTop = c.scroll; });
    return h("div", { class: "cc-pane", id: "cc-pane" },
      h("div", { class: "row list-tools", id: "cc-ctl" },
        h("label", null, "表示 ", fltSel), q,
        h("label", null, "まとめ方 ", bySel), h("label", { hidden: c.by !== "head" }, nSel, " 文字"), cnt, more,
        h("span", { class: "dim small cc-ctl-tip" }, "機器を押すと、その台の指摘とコンフィグの全文を開きます。",
          button("表の見方", () => { const el = $("cc-legend"); if (el) { el.open = true; el.scrollIntoView({ block: "start" }); } }, { class: "link", id: "cc-legend-go", title: "表の下の「表の見方」（判定・記号・列の説明）へ" }))),
      kind ? h("div", { class: "box info one", id: "cc-kflt" }, `絞り込み中: ${kind.caseRule || kind.rule} ${kind.title}（${kind.devices.length} 台） `,
        button("外す", () => { c.kflt = ""; c.shown = ROWS; render(); }, { class: "link" })) : null,
      wrap);
  }

  // ccRow is a row of the table of signals: a device, or （案件全体）.
  function ccRow(r, cats, whole) {
    const c = st.cc;
    const tr = h("tr", { class: cls("pick", whole && "cc-whole", c.host === r.host && "sel"), "data-host": r.host, "data-v": r.verdict },
      h("td", { class: "whole cc-host" }, r.host),
      h("td", { class: "whole" }, r.packTitle || ""),
      h("td", { class: "whole" }, r.model || ""),
      h("td", { class: "whole tn-" + r.verdictTone }, `${r.verdictMark} ${r.verdictWord}`),
      cats.map((k) => ccCell(r.signals[k.id])));
    tr.addEventListener("click", () => ccOpen(r.host));
    return tr;
  }

  // ccCell is a cell of the table of signals. The number of the pieces of
  // information beside a ● is small and pale: the mark is seen first
  // (spec 14.37.3).
  function ccCell(s) {
    if (!s) return h("td", { class: "cc-s" });
    const at = s.text.indexOf(" 情報");
    return h("td", { class: "cc-s tn-" + s.tone, "data-tip": s.title },
      at < 0 ? s.text : [s.text.slice(0, at), h("span", { class: "cc-inf" }, s.text.slice(at))]);
  }

  // ccStep opens the device before or after the one opened, in the order
  // the table shows them (spec 14.37.3).
  function ccStep(by) {
    const hosts = st.cc.order || [];
    const to = hosts[hosts.indexOf(st.cc.host) + by];
    if (hosts.indexOf(st.cc.host) < 0 || !to) {
      toast(by < 0 ? "表のいちばん上の台です" : "表のいちばん下の台です（「さらに表示」があれば、押すと続きが出ます）");
      return;
    }
    ccOpen(to);
  }

  // ccOpen opens a device on the right of the table.
  function ccOpen(host) {
    const c = st.cc;
    run("機器を開いています", async () => {
      c.one = await api().ConfigCheckDevice(host);
      if (c.host !== host) {
        c.picked = {};
        c.line = 0;
        c.key = "";
        c.lines = LINES;
      }
      c.host = host;
      // The device takes the place of the table: its top is brought to the
      // top of the window (spec 14.42.1).
      st.jump = "cc-side";
    }, false, "台");
  }

  // ccAgain shows the result the tool gave back after an approval, and the
  // device opened, read again.
  async function ccAgain(view) {
    const c = st.cc;
    c.view = view;
    c.picked = {};
    c.one = c.host ? await api().ConfigCheckDevice(c.host) : null;
  }

  async function ccApprove() {
    const c = st.cc;
    const keys = Object.keys(c.picked);
    if (!keys.length) return;
    const errors = c.one.findings.filter((f) => c.picked[f.key] && f.severity === "error").length;
    if (errors && !(await ask("まとめて承認する", `選んだ ${keys.length} 件に、エラーが ${errors} 件あります。エラーも承認しますか。`, "承認する"))) return;
    run("承認して、チェックをやり直しています", async () => {
      await ccAgain(await api().ApproveConfigCheck(keys, c.reason, c.who || ""));
      c.reason = "";
    }, false, "台");
  }

  function ccUnapprove(f) {
    run("承認を取り消しています", async () => { await ccAgain(await api().UnapproveConfigCheck(f.approval)); }, false, "台");
  }

  // ccMark marks a line of the text and the findings about it, and brings
  // them into sight, without drawing the screen again.
  function ccMark(no, key) {
    const c = st.cc;
    c.line = no || 0;
    c.key = key || "";
    const side = $("cc-side");
    if (!side) return;
    for (const el of side.querySelectorAll(".sel")) el.classList.remove("sel");
    const ln = no ? $("cc-L" + no) : null;
    if (ln) {
      ln.classList.add("sel");
      // Within the text alone: the page does not move (spec 14.42.1).
      const box = ln.closest(".cc-text");
      if (box) box.scrollTop = Math.max(0, ln.offsetTop - box.clientHeight / 2);
    }
    const keys = key ? [key] : ln ? (ln.dataset.keys || "").split(",").filter(Boolean) : [];
    let first = null;
    // The settings beside the old configuration given by the line.
    for (const tr of side.querySelectorAll("tr.cc-o")) {
      if (no && tr.dataset.line === String(no)) {
        tr.classList.add("sel");
        first = first || tr;
      }
    }
    for (const tr of side.querySelectorAll("tr.cc-f")) {
      if (keys.includes(tr.dataset.key)) {
        tr.classList.add("sel");
        first = first || tr;
      }
    }
    // The finding is brought into sight within its list, the page stays.
    const wrap = first && first.closest(".cc-dev-left");
    if (wrap) {
      const top = first.getBoundingClientRect().top - wrap.getBoundingClientRect().top + wrap.scrollTop;
      if (top < wrap.scrollTop || top > wrap.scrollTop + wrap.clientHeight - 40) wrap.scrollTop = Math.max(0, top - wrap.clientHeight / 3);
    }
  }

  // ccDevice is the device opened, over the whole width in place of the
  // table (spec 14.42.1): a head with the way back, the steps and its
  // cells; under it its findings on the left and its whole text with the
  // colours on the right, each moving within itself.
  function ccDevice(v) {
    const c = st.cc;
    const parts = ccSide(v);
    if (!parts) return null;
    return h("div", { class: "cc-side cc-dev", id: "cc-side" },
      h("div", { class: "cc-dev-head" }, parts.head),
      h("div", { class: "cc-dev-body" },
        h("div", { class: "cc-dev-left", id: "cc-dev-left" }, parts.left),
        h("div", { class: "cc-dev-right" }, parts.right)));
  }

  // ccSide gives the parts of the device opened: its cells, the lines it
  // lacks, its findings (picked to approve) and its whole text.
  function ccSide(v) {
    const c = st.cc, d = c.one;
    if (!d) return null;
    const r = d.row, F = d.findings;
    const byKey = new Map(F.map((f) => [f.key, f]));
    const rank = { fail: 4, check: 3, approved: 2, info: 1 };
    const facts = [r.packTitle && `メーカー ${r.packTitle}`, r.model && `機種 ${r.model}`, r.group && `グループ ${r.group}`, r.file && `ファイル ${r.file}`].filter(Boolean);
    const head = [
      h("div", { class: "row cc-dev-bar" },
        button("◀ 一覧へ戻る", () => { c.host = ""; c.one = null; c.picked = {}; st.jump = "cc-part4"; render(); }, { class: "primary close", id: "cc-close", title: "台の一覧（表）へ戻ります" }),
        h("span", { class: "cc-steps" },
          button("↑ 前の台", () => ccStep(-1), { id: "cc-prev", title: "表で 1 つ上の台を開きます" }),
          button("↓ 次の台", () => ccStep(1), { id: "cc-next", title: "表で 1 つ下の台を開きます" })),
        h("h2", { id: "cc-dev-name" }, r.host, " ", r.verdictTone ? h("span", { class: "tag tn-" + r.verdictTone }, `${r.verdictMark} ${r.verdictWord}`) : null),
        facts.length ? h("span", { class: "dim small" }, facts.join("　")) : null),
      h("div", { class: "table-wrap cc-cells" }, h("table", null,
        h("thead", null, h("tr", null, v.categories.map((k) => h("th", { class: "cc-s" }, k.title)))),
        h("tbody", null, h("tr", null, v.categories.map((k) => ccCell(r.signals[k.id])))))),
    ];
    const out = [];
    if (d.missing.length) {
      // The lines it lacks are folded: the findings tell them too (spec
      // 14.30.5: what explains is folded).
      out.push(h("details", { class: "fold-menu", id: "cc-missing-fold", open: !!st.folds["cc-missing-fold"], ontoggle: (e) => { st.folds["cc-missing-fold"] = e.target.open; } },
        h("summary", null, `無い行（${d.missing.length} 行）`),
        h("div", { class: "table-wrap cc-missing" }, h("table", null,
          h("thead", null, h("tr", null, h("th", null, "指摘"), h("th", { "data-tip": "この行が要ると決めている元（見本・ルールなど）" }, "決めている元"), h("th", { "data-tip": "この行を書く場所（上の階層の行）" }, "入るところ"), h("th", null, "無い行の文面"))),
          h("tbody", null, d.missing.map((m) => {
            const f = byKey.get(m.key);
            return h("tr", { class: f ? "pick" : null, onclick: f ? () => ccMark(0, f.key) : null },
              h("td", { class: "whole " + (f ? "tn-" + f.tone : "") }, f ? `${f.sign} ${f.rule}` : ""),
              h("td", { class: "whole" }, m.from),
              h("td", { class: m.parents.length ? "code" : "whole" }, m.parents.length ? m.parents.join(" › ") : "（いちばん上）"),
              h("td", { class: "code" }, m.text));
          }))))));
    }
    // The findings: picked with the boxes (Shift+click picks the rows
    // between; spec 14.28.4) and approved together with one reason.
    const can = (f) => !v.readOnly && f.state === "open";
    for (const k of Object.keys(c.picked)) if (!F.some((f) => f.key === k && can(f))) delete c.picked[k];
    const bar = h("div", { class: "row", id: "cc-many" });
    const drawBar = () => {
      const n = Object.keys(c.picked).length;
      bar.textContent = "";
      if (!n) {
        add(bar, [h("span", { class: "dim small" }, v.readOnly ? "読むだけの案件では承認できません。" : "左の □ で指摘を選ぶと、理由を書いてまとめて承認できます。")]);
        return;
      }
      add(bar, [
        h("b", null, `${n} 件を選んでいます`),
        h("input", { type: "text", id: "cc-reason", placeholder: "理由（書かなくてもよい）", value: c.reason, oninput: (e) => { c.reason = e.target.value; } }),
        h("input", { type: "text", id: "cc-who", class: "short", placeholder: "承認者", value: c.who || "", oninput: (e) => { c.who = e.target.value; } }),
        button(`選んだ ${n} 件を承認する`, ccApprove, { class: "primary", id: "cc-approve" }),
        button("選択を外す", () => { c.picked = {}; render(); }, { class: "link" })]);
    };
    drawBar();
    // Only those not approved (and those to put right): information and
    // what was approved are hidden (spec 14.37.3).
    const left = F.filter((f) => f.state === "open" || f.state === "fix");
    const list = c.onlyOpen ? left : F;
    const ids = list.filter(can).map((f) => f.key);
    const rows = list.map((f) => {
      const box = h("input", { type: "checkbox", class: "pick-one", checked: !!c.picked[f.key], disabled: !can(f) });
      const pickTo = (e) => {
        const n = rangePick(e, "cc-findings", ids, f.key, box.checked, (k, on) => { if (on) c.picked[k] = true; else delete c.picked[k]; });
        if (n > 1) for (const b of bar.parentNode.querySelectorAll("tr.cc-f")) b.querySelector("input").checked = !!c.picked[b.dataset.key];
        drawBar();
      };
      box.addEventListener("click", (e) => { e.stopPropagation(); pickTo(e); });
      const td = h("td", { class: "pickbox", "data-tip": box.disabled ? cannotApprove(f) || (v.readOnly ? "読むだけの案件では承認できません" : null) : null }, box);
      td.addEventListener("click", (e) => { e.stopPropagation(); if (!box.disabled) { box.checked = !box.checked; pickTo(e); } });
      const state = f.state === "approved"
        ? [h("span", { class: "state-done", "data-tip": `${f.approval}（${f.by ? f.by + "、" : ""}${when(f.when)}）${f.reason ? "\n理由: " + f.reason : ""}` }, "承認済み"), " ",
          v.readOnly ? null : button("取り消す", (e) => { e.stopPropagation(); ccUnapprove(f); }, { class: "link small", "data-key": f.key })]
        : f.stateWord;
      const ev = (f.evidence || []).map((p) => `${p.label}: ${p.value}`).join("\n");
      // Beside the old side: the lines as written (spec 14.45).
      const codes = ccCodes(f.oldLines, f.newLines);
      return h("tr", { class: cls("cc-f", "pick", c.key === f.key && "sel"), "data-key": f.key, onclick: () => ccMark(f.line, f.key) },
        td,
        h("td", { class: "whole cc-sign tn-" + f.tone, "data-tip": f.word }, f.sign),
        h("td", { class: "whole", "data-tip": f.title || null }, f.rule),
        h("td", { class: "num" }, f.line ? String(f.line) : ""),
        h("td", { "data-tip": [f.fix && "直し方: " + f.fix, codes && f.what, ev && "根拠:\n" + ev].filter(Boolean).join("\n") || null }, f.message,
          codes || (f.what ? h("div", { class: "cc-what" }, f.what) : null)),
        h("td", { class: "whole small" }, state));
    });
    // The heading and the bar of the approval stay at the top of the list
    // while it moves (spec 14.45).
    const fTop = [h("h3", { class: "row", id: "cc-f-head" }, h("span", null, `指摘（${F.length} 件。未承認 ${left.length}）`),
      h("label", { class: "small cc-only" }, h("input", { type: "checkbox", id: "cc-only-open", checked: c.onlyOpen, onchange: (e) => { c.onlyOpen = e.target.checked; render(); } }), " 未承認だけ")), bar];
    out.push(
      !F.length ? h("p", { class: "dim small" }, "この台に指摘はありませんでした")
      : !list.length ? h("p", { class: "dim small", id: "cc-none-open" }, "未承認の指摘はありません（情報と承認済みだけです）")
      : h("div", { class: "table-wrap cc-findings" }, h("table", { id: "cc-findings" },
        h("thead", null, h("tr", null, h("th", { class: "pickbox" }), h("th", { "data-tip": "重大度（✕ エラー・▲ 警告・ⓘ 情報）" }, "重大度"), h("th", null, "ID"), h("th", { class: "num" }, "行"), h("th", null, "内容"), h("th", null, "承認"))),
        h("tbody", null, rows))));
    const right = [];
    if (d.lines.length) {
      const list = h("div", { class: "lines-list cc-text", id: "cc-text" });
      for (const l of d.lines.slice(0, c.lines)) {
        let top = null;
        for (const k of l.findings) {
          const f = byKey.get(k);
          if (f && (!top || (rank[f.tone] || 0) > (rank[top.tone] || 0))) top = f;
        }
        const tone = l.tone || (l.state === "unknown" ? "unread" : l.state === "judged" ? "judged" : "");
        let why = "";
        let oldWord = "";
        if (top) why = `${top.sign} ${top.rule} ${top.short || top.message}` + (l.findings.length > 1 ? `（ほか ${l.findings.length - 1} 件）` : "");
        else if (l.state === "unknown") why = "読めなかった行";
        else if (l.state === "judged") why = "判定済み";
        else if (l.old) oldWord = OLD_WORD[l.old] || ""; // beside the old one (spec 14.42.4)
        list.appendChild(h("div", { class: cls("line", "cc-line", tone && "tn-" + tone, l.state === "ignored" && "ignored", c.line === l.no && "sel"),
          id: "cc-L" + l.no, "data-keys": l.findings.join(","), onclick: () => ccMark(l.no, "") },
          h("span", { class: "no" }, String(l.no)), h("span", { class: "tx" }, l.text),
          why ? h("span", { class: "cc-why", "data-tip": why.length > 30 ? why : null }, why)
          : oldWord ? h("span", { class: "cc-why cc-oldw old-" + l.old }, oldWord) : null));
      }
      if (d.lines.length > c.lines) list.appendChild(button(`さらに表示（${d.lines.length - c.lines} 行）`, () => { c.lines += LINES; render(); }, { class: "link" }));
      right.push(h("h3", { "data-tip": "指摘のある行に色を付け、右に短く理由を出しています。行を押すと、左のその行の指摘に印が付きます。薄い赤は読めなかった行、灰色は判定済みの行です。行はドラッグで選んでコピーできます（行の番号と右の理由はコピーに入りません）。" },
        `コンフィグの全文（${d.lines.length} 行）`, h("span", { class: "dim small" }, "　行を押すと左の指摘に印")),
        ccFindBar(d), list);
      if ((c.find || "").trim()) afterDraw.push(() => ccHits(d, false));
    }
    if (c.line || c.key) afterDraw.push(() => ccMark(c.line, c.key));
    // The findings, or the settings beside the old configuration of the
    // pair (spec 14.42.4).
    if (!d.old) return { head, left: [h("div", { class: "cc-ltop" }, fTop), ...out], right };
    const n = (s) => d.old.filter((x) => x.state === s).length;
    const tabs = h("div", { class: "row cc-ltabs" },
      seg([["f", `指摘（${F.length}）`], ["old", `旧との対応（${d.old.length}）`]], c.side === "old" ? "old" : "f", (x) => { c.side = x; render(); }),
      h("span", { class: "dim small" }, `引き継げた ${n("same") + n("changed")}（値も同じ ${n("same")}・値が違う ${n("changed")}）・引き継げていない ${n("missing")}・新しく足した ${n("added")}`));
    if (c.side === "old") {
      const o = ccOldList(d);
      return { head, left: [h("div", { class: "cc-ltop" }, tabs, o.top), o.list], right };
    }
    return { head, left: [h("div", { class: "cc-ltop" }, tabs, fTop), ...out], right };
  }

  // ccCodes shows the lines of the old configuration and of the new one a
  // setting came from, as written, side by side (spec 14.45); null when
  // none is known.
  function ccCodes(oldLines, newLines) {
    oldLines = oldLines || [];
    newLines = newLines || [];
    if (!oldLines.length && !newLines.length) return null;
    const code = (lines, side) => h("div", { class: "cc-code cc-code-" + side },
      h("div", { class: "cc-code-h" }, side === "old" ? "旧コンフィグ" : "新コンフィグ"),
      lines.length
        ? h("pre", null, lines.map((l) => h("span", { class: l.above ? "above" : null, "data-tip": l.no ? `${l.no} 行目` : null }, l.text + "\n")))
        : h("div", { class: "dim small cc-code-none" }, side === "old" ? "（旧に無い）" : "（新に無い）"));
    // The same lines on both sides are shown once.
    const same = oldLines.length === newLines.length && oldLines.every((l, i) => l.text === newLines[i].text);
    if (same) {
      const one = code(newLines, "new");
      one.className = "cc-code cc-code-same";
      one.firstChild.textContent = "旧・新とも同じ";
      return h("div", { class: "cc-codes" }, one);
    }
    return h("div", { class: "cc-codes" }, code(oldLines, "old"), code(newLines, "new"));
  }

  // ccFindBar is the search of the whole text and its copy (spec 14.45).
  function ccFindBar(d) {
    const c = st.cc;
    const q = h("input", { type: "search", id: "cc-find", placeholder: "全文を検索（Enter で次・Shift+Enter で前）", value: c.find || "",
      oninput: (e) => { c.find = e.target.value; c.hitAt = 0; ccHits(d, true); },
      onkeydown: (e) => {
        if (e.key === "Enter") {
          e.preventDefault();
          ccFindStep(d, e.shiftKey ? -1 : 1);
        } else if (e.key === "Escape" && c.find) {
          e.preventDefault();
          c.find = "";
          e.target.value = "";
          ccHits(d, false);
        }
      } });
    return h("div", { class: "row cc-findbar" }, q,
      h("span", { class: "dim small", id: "cc-find-n" }),
      button("↑ 前", () => ccFindStep(d, -1), { id: "cc-find-prev", title: "前に当たった行（Shift+Enter）" }),
      button("↓ 次", () => ccFindStep(d, 1), { id: "cc-find-next", title: "次に当たった行（Enter）" }),
      button("全文をコピー", () => api().ClipboardSet(d.lines.map((l) => l.text).join("\r\n") + "\r\n").then(() => toast(`${d.lines.length} 行をコピーしました`)).catch((e) => toast(errText(e), "err")),
        { id: "cc-copy-all", title: "コンフィグの全文をコピーします（秘密の値は、画面のとおり伏せたままです）" }));
  }

  function ccFindStep(d, by) {
    const c = st.cc;
    const n = ccHitNos(d).length;
    if (!n) return;
    c.hitAt = (((c.hitAt || 0) + by) % n + n) % n;
    ccHits(d, true);
  }

  // ccHitNos gives the lines that hold what is searched, case ignored.
  function ccHitNos(d) {
    const q = (st.cc.find || "").trim().toLowerCase();
    return q ? d.lines.filter((l) => l.text.toLowerCase().includes(q)).map((l) => l.no) : [];
  }

  // ccHits marks the lines that hold what is searched, the word within
  // them, and the one now; go brings that one into sight within the text.
  // A line not drawn yet (after 「さらに表示」) is drawn first.
  function ccHits(d, go) {
    const c = st.cc;
    const q = (c.find || "").trim().toLowerCase();
    const hits = ccHitNos(d);
    if (c.hitAt >= hits.length) c.hitAt = 0;
    const now = hits[c.hitAt || 0];
    if (now) {
      const at = d.lines.findIndex((l) => l.no === now);
      if (at >= c.lines) {
        c.lines = (Math.floor(at / LINES) + 1) * LINES;
        render();
        return;
      }
    }
    const box = $("cc-text");
    if (!box) return;
    const want = new Set(hits);
    for (const el of box.querySelectorAll(".cc-line")) {
      const no = Number(el.id.slice(4));
      const tx = el.querySelector(".tx");
      const was = el.classList.contains("hit");
      el.classList.toggle("hit", want.has(no));
      el.classList.toggle("hit-now", no === now);
      if (!want.has(no) && !was) continue;
      const text = (d.lines[no - 1] && d.lines[no - 1].no === no ? d.lines[no - 1] : d.lines.find((l) => l.no === no) || { text: tx.textContent }).text;
      tx.textContent = "";
      if (!want.has(no)) {
        tx.textContent = text;
        continue;
      }
      const low = text.toLowerCase();
      let i = 0;
      for (let j = low.indexOf(q); j >= 0; j = low.indexOf(q, i)) {
        if (j > i) tx.appendChild(document.createTextNode(text.slice(i, j)));
        tx.appendChild(h("mark", null, text.slice(j, j + q.length)));
        i = j + q.length;
      }
      if (i < text.length) tx.appendChild(document.createTextNode(text.slice(i)));
    }
    const n = $("cc-find-n");
    if (n) n.textContent = q ? (hits.length ? `${(c.hitAt || 0) + 1} / ${hits.length} 行` : "当たる行はありません") : "";
    const el = go && now ? $("cc-L" + now) : null;
    if (el) box.scrollTop = Math.max(0, el.offsetTop - box.clientHeight / 2);
  }

  // Ctrl+F on a device of the check of configurations goes to the search
  // of its whole text.
  function ccFindKey(e) {
    if (st.page !== "ccheck" || !(e.ctrlKey || e.metaKey) || e.altKey || e.key.toLowerCase() !== "f") return;
    const q = $("cc-find");
    if (!q || modalNow()) return;
    e.preventDefault();
    q.focus();
    q.select();
  }

  // The words for a setting beside the old configuration (spec 14.42.4).
  const OLD_WORD = { same: "＝ 旧と同じ", changed: "≠ 旧と値が違う", missing: "✕ 引き継げていない", added: "＋ 旧に無い（新しく足した）" };
  const OLD_RANK = { missing: 0, changed: 1, added: 2, same: 3 };

  // ccOldList is the settings of the device beside those of the old
  // configuration of its pair: what was not carried over, what was with
  // another value, what was added, and what was carried over as it was;
  // each with the lines of the old configuration and of the new one that
  // gave it, as written, side by side (spec 14.42.4, 14.45). It gives the
  // part that stays at the top of the list, and the list.
  function ccOldList(d) {
    const c = st.cc;
    const flt = c.oldFlt || "all";
    const list = d.old.map((x, i) => [x, i]).filter(([x]) => flt === "all" || (flt === "diff" ? x.state !== "same" : x.state === flt))
      .sort((a, b) => OLD_RANK[a[0].state] - OLD_RANK[b[0].state] || a[1] - b[1]).map((x) => x[0]);
    // The values in a line: those that differ as 旧 → 新; all of them when
    // no line of a configuration is known.
    const values = (s, codes) => {
      const parts = [];
      for (const v of s.cells) {
        if (s.state === "changed" && !v.same) parts.push(h("span", { class: "old-diffv" }, h("span", { class: "dim" }, v.column + " "), h("span", { class: "old-v" }, v.old || "（空）"), " → ", h("span", { class: "new-v" }, v.new || "（空）")));
        else if (!codes) parts.push(h("span", null, h("span", { class: "dim" }, v.column + " "), s.state === "missing" ? h("span", { class: "old-v" }, v.old) : s.state === "added" ? h("span", { class: "new-v" }, v.new) : (v.new || v.old)));
      }
      if (!parts.length) return null;
      const out = h("div", { class: "cc-ovals" });
      parts.forEach((p, i) => { if (i) out.appendChild(document.createTextNode("・")); out.appendChild(p); });
      return out;
    };
    const rows = list.map((s) => {
      const codes = ccCodes(s.oldLines, s.newLines);
      return h("tr", { class: cls("cc-o", s.line && "pick", c.line && c.line === s.line && "sel"), "data-line": s.line || null, "data-state": s.state,
        onclick: s.line ? () => ccMark(s.line, "") : null, "data-tip": s.line ? null : "新コンフィグに当たる行がありません" },
        h("td", { class: "whole old-" + s.state }, OLD_WORD[s.state]),
        h("td", null, h("div", null, h("b", null, s.table), s.where ? " " + s.where : ""),
          values(s, codes), codes || (s.cells.length ? null : h("div", { class: "dim small" }, "（行を見分ける列のほかに値はありません）"))),
        h("td", { class: "num" }, s.line ? String(s.line) : ""));
    });
    const top = h("div", { class: "row" },
      h("label", null, "表示 ", (() => {
        const x = select([["all", "全部"], ["diff", "違う・無いだけ"], ["missing", "引き継げていない"], ["changed", "値が違う"], ["added", "新しく足した"], ["same", "旧と同じ"]], flt, (v) => { c.oldFlt = v; render(); });
        x.id = "cc-old-flt";
        return x;
      })()),
      h("span", { class: "dim small" }, "設定ごとに、旧コンフィグの行と新コンフィグの行を並べています。押すと右の全文のその行に印が付きます。"));
    return { top, list: h("div", { id: "cc-old" },
      list.length ? h("div", { class: "table-wrap" }, h("table", { id: "cc-old-table" },
        h("thead", null, h("tr", null, h("th", null, "旧と比べて"), h("th", null, "設定（旧｜新）"), h("th", { class: "num" }, "行"))),
        h("tbody", null, rows))) : h("p", { class: "dim small" }, "この表示に当たる設定はありません。上の「表示」を「全部」にすると、すべて出ます")) };
  }

  // ---- ログ ----

  // logsPage is two screens of the steps (spec 14.25.3): 検証機のログ reads
  // the logs of putting in, 投入後の確認 compares the settings after it.
  function logsPage() {
    const lg = st.logs;
    const what = st.page === "verify" ? "verify" : "load";
    lg.tab = what;
    const v = lg.views[what];
    const mg = st.mig;
    const again = async () => { lg.views[what] = await api().Logs(what); };
    const label = what === "load" ? "ログを調べる" : "ログとパラメータブックを比べる"; // what is looked at is in the name (spec 14.31.1)
    const doing = what === "load" ? "検証機のログを調べています" : "投入後の設定を、パラメータブックと比べています";
    const start = () => run(doing, async () => {
      lg.views[what] = null;
      mg.msg = "";
      mg.sel = "";
      await again();
      lg.vtab[what] = 1;
    }, true, "ログ");
    const out = [
      h("h1", null, what === "load" ? "検証機のログ" : "投入後の確認"),
      h("p", { class: "dim" }, what === "load"
        ? ["検証機に流したときの端末ログを読み、機器に弾かれたコマンドを探します。", tip("ログは 1 台で 1 ファイルにします。しない案件では、飛ばしてかまいません。")]
        : ["投入の後に取った設定全体のログを、パラメータブックと比べます。", tip("設定全体を表示したログ（show running-config など）を、1 台で 1 ファイルにします。しない案件では、飛ばしてかまいません。")]),
      dropZone("logs"),
      h("div", { class: "row" }, button(label, start, { class: !v || isNext("logs-run", "verify") ? "primary" : null, id: "logs-run" }),
        button("ログのフォルダを開く", () => show("input/logs"))),
    ];
    if (!v) return out;
    if (mg.by == null || !mg.by.trim()) mg.by = v.by;
    const i = lg.vtab[what] || 0;
    const t = v.tables[i];
    out.push(
      h("h2", null, v.title),
      tell(mg),
      sumPart("logs-sum", v.counts, v.notes, 2, what === "load" ? "弾かれた行はありません。" : "違いはありません。"),
      h("div", { class: "row" },
        button("レポートを Excel で開く", () => show(v.report.xlsx)),
        button("レポートをブラウザで開く", () => show(v.report.html))),
      h("div", { class: "row" }, seg(v.tables.map((x, n) => [n, `${x.name}（${x.rows.length}）`]), i, (n) => { lg.vtab[what] = n; mg.sel = ""; render(); })),
      t && !t.rows.length ? h("div", { class: "table-wrap" }, h("div", { class: "empty", id: "logs-empty" }, `「${t.name}」に当たるものはありません。`))
        : t ? migTable(t, v.items, "logs/" + what + "/" + t.name, again) : null);
    return out;
  }

  // reflect writes the values of the lists into the book, after asking.
  async function reflect(keys, rule, n, again) {
    const text = `外部一覧の値を、パラメータブックに書きます（${n} 件）。書く前に、今のブックの控えを取ります。反映しますか。`;
    if (!(await ask("パラメータブックに反映する", text, "反映する"))) return;
    run("パラメータブックに反映して、比べ直しています", async () => {
      st.mig.msg = await api().Reflect(keys, rule);
      await again();
    }, true);
  }

  function customerCompare() {
    const cu = st.cus;
    const v = cu.view;
    const again = async () => { cu.view = await api().Customer(); };
    const read = () => run("外部一覧を読んで、パラメータブックと比べています", async () => {
      cu.view = null;
      st.mig.msg = "";
      st.mig.sel = "";
      await again();
      if (cu.vtab >= cu.view.tables.length) cu.vtab = 1;
    }, true);
    const out = [h("div", { class: "row" }, button("読んで比べる", read, { class: "primary", id: "customer-read" }))];
    if (!v) return out;
    const t = v.tables[cu.vtab];
    const mg = st.mig;
    if (mg.by == null || !mg.by.trim()) mg.by = v.by;
    const ruleOf = { "一覧にだけある行": "S-501", "値が違うセル": "S-503" }[t ? t.name : ""];
    const open = ruleOf ? v.items.filter((f) => f.rule === ruleOf && f.state === "open").length : 0;
    const extra = (f) => (f.state === "open" && (f.rule === "S-501" || f.rule === "S-503")
      ? h("div", { class: "approve" },
        h("h2", null, "ブックに反映する ", tip(f.rule === "S-501"
          ? "一覧が正しいとき: この行を、パラメータブックのシートの末尾に足します。"
          : "一覧が正しいとき: パラメータブックのこのセルを、一覧の値に書き換えます（その機器の名前で書いた行のセルだけ）。")),
        h("div", { class: "row" }, button("一覧の値をブックに反映する", () => reflect([f.key], "", 1, again), { id: "reflect-one" })))
      : null);
    out.push(
      h("h2", null, v.title),
      tell(mg),
      sumPart("customer-sum", v.counts, v.notes, 2, "違いはありません。"),
      h("div", { class: "row" },
        button("レポートを Excel で開く", () => show(v.report.xlsx)),
        button("レポートをブラウザで開く", () => show(v.report.html)),
        button("ブックを Excel で開く", () => show(st.cas.book))),
      h("div", { class: "row" }, seg(v.tables.map((x, i) => [i, `${x.name}（${x.rows.length}）`]), cu.vtab, (i) => { cu.vtab = i; render(); })),
      open ? h("div", { class: "row" }, button(`未承認の ${open} 件をすべてブックに反映する`, () => reflect([], ruleOf, open, again), { id: "reflect-all" })) : null,
      t ? migTable(t, v.items, "customer/" + t.name, again, extra) : null);
    return out;
  }

  // ---- 列の割り当て ----

  const tableInfo = (name) => st.cus.maps.tables.find((t) => t.name === name);

  // keyFields gives the fields a target starts with: the key columns of its
  // table. The device comes from the column the first target reads it from.
  function keyFields(table, rule) {
    const t = tableInfo(table);
    let host = null;
    for (const tg of rule.rows) {
      const ti = tableInfo(tg.table);
      const dev = ti && ti.columns.find((c) => c.name === (tg.table === "devices" ? "hostname" : "device"));
      host = host || (dev && tg.columns.find((f) => f.to === dev.name && f.column));
    }
    return t.columns.filter((c) => c.key).map((c) => {
      const f = newField(c.name);
      if (host && (c.name === "device" || c.name === "hostname")) {
        f.column = host.column;
        f.steps = JSON.parse(JSON.stringify(host.steps));
      }
      return f;
    });
  }

  const newField = (to) => ({ to, column: "", fallback: [], template: "", value: "", steps: [], default: "", _src: "column" });

  // srcOf tells where a field takes its value from: what the user chose, or
  // what the rule file says.
  function srcOf(f) {
    if (!f._src) f._src = f.template ? "template" : f.value ? "value" : "column";
    return f._src;
  }

  // cleanRule gives the rule as the tool takes it: of the three sources of a
  // field only the chosen one.
  function cleanRule(r) {
    const c = JSON.parse(JSON.stringify(r));
    c.headerRow = Number(c.headerRow) || 0;
    c.dataRow = Number(c.dataRow) || 0;
    c.sheetIndex = Number(c.sheetIndex) || 0;
    for (const tg of c.rows) {
      for (const f of tg.columns) {
        const src = srcOf(f);
        delete f._src;
        delete f._try;
        delete f._tryFrom;
        f.fallback = (f.fallback || []).filter((x) => x);
        if (src !== "column") { f.column = ""; f.fallback = []; }
        if (src !== "template") f.template = "";
        if (src !== "value") f.value = "";
      }
    }
    return c;
  }

  // sample asks for the top of the list again (the sheet, the header row or
  // the mapping of a secret column changed).
  async function sample(ed) {
    ed.tryv = null;
    try {
      ed.sample = await api().ListSample(cleanRule(ed.rule));
      ed.err = "";
      if (!Number(ed.rule.headerRow)) ed.rule.headerRow = ed.sample.headerRow;
      ed.rule.sheet = ed.sample.sheet;
    } catch (e) {
      ed.sample = null;
      ed.err = errText(e);
    }
  }
  const resample = () => run("一覧を読んでいます", () => sample(st.cus.edit));

  function newMap(file) {
    run("一覧を読んでいます", async () => {
      const rule = { version: 1, file, sheet: "", sheetIndex: 0, headerRow: 0, dataRow: 0, startCol: "", mergeOnlyFirst: false, names: "new", exclude: [], rows: [], path: "" };
      const ed = { path: "", rule, sample: null, tryv: null, err: "", open: "" };
      await sample(ed);
      const sug = (ed.sample && ed.sample.suggest) || [];
      rule.rows.push({ table: "devices", label: "", columns: sug.length ? sug : keyFields("devices", rule) });
      st.cus.edit = ed;
      st.cus.msg = "";
    });
  }

  function openMap(info) {
    run("一覧を読んでいます", async () => {
      const ed = { path: info.path, rule: JSON.parse(JSON.stringify(info.rule)), sample: null, tryv: null, err: "", open: "" };
      await sample(ed);
      st.cus.edit = ed;
      st.cus.msg = "";
    });
  }

  function customerMaps() {
    const cu = st.cus;
    const m = cu.maps;
    if (!m) return h("p", { class: "dim" }, "列の割り当てファイルを読んでいます。");
    if (cu.edit) return mapEditor();
    const t = {
      name: "列の割り当てファイル", header: ["ファイル", "一覧", "シート", "ホスト名", "行き先", "状態"], code: [],
      rows: m.mappings.map((x) => {
        const r = x.rule;
        return [x.path, r ? r.file : "", r ? r.sheet || (r.sheetIndex ? `${r.sheetIndex} 枚目` : "") : "",
          r ? (r.names === "old" ? "今の（旧の）名前" : "新しい名前") : "",
          r ? r.rows.map((tg) => (tableInfo(tg.table) || { title: tg.table }).title + (tg.label ? `（${tg.label}）` : "")).join("、") : "",
          x.problems.length ? "誤りがあります:\n" + x.problems.join("\n") : "読めます"];
      }),
      marks: m.mappings.map((x) => (x.problems.length ? "unknown" : "")),
    };
    const cs = cu.create || (cu.create = { file: m.files[0] || "" });
    if (!m.files.includes(cs.file)) cs.file = m.files[0] || "";
    const dl = cu.del || (cu.del = { path: "" });
    if (!m.mappings.some((x) => x.path === dl.path)) dl.path = m.mappings.length ? m.mappings[0].path : "";
    const removeMap = async () => {
      const path = dl.path;
      if (!(await ask("列の割り当てファイルを消す", `${path} を消します（控えを残すので、戻せます）。消しますか。`, "消す", true))) return;
      run("列の割り当てファイルを消しています", async () => {
        await api().ListDelete(path);
        cu.msg = `${path} を消しました（控えを残しました）`;
        cu.maps = await api().Mappings();
      });
    };
    return [
      tell(cu),
      h("h2", null, "列の割り当てファイル"),
      lead("「一覧のどの見出しが、パラメータブックのどのシートのどの列か」を書いたファイルです。一覧 1 つ（シート 1 枚の表 1 つ）につき 1 つ作ります。行を押すと開きます。誤りがあるファイルが 1 つでもあると「読んで比べる」は始まりません。", "dim"),
      m.mappings.length
        ? tableView(t, { id: "customer/maps", onPick: (i) => {
          if (m.mappings[i].rule) openMap(m.mappings[i]);
          else fail(`${m.mappings[i].path} は、列の割り当てファイルとして読めません。テキストエディタで直してください:\n${m.mappings[i].problems.join("\n")}`);
        } })
        : h("p", { class: "dim" }, "列の割り当てファイルは、まだありません。下の「新しく作る」で、一覧のファイルを選んで作ります。"),
      h("div", { class: "row" }, button("読み直す", loadMaps),
        m.mappings.length ? [
          h("span", { class: "dim" }, "消すファイル"),
          select(m.mappings.map((x) => [x.path, x.path]), dl.path, (x) => { dl.path = x; }),
          button("消す", removeMap, { id: "map-delete-listed" })] : null),
      h("h2", null, "新しく作る"),
      m.files.length
        ? h("div", { class: "row" },
          h("span", null, "一覧のファイル"), select(m.files.map((f) => [f, f]), cs.file, (x) => { cs.file = x; }),
          button("この一覧の列の割り当てを作る", () => newMap(cs.file), { class: "primary", id: "map-new" }))
        : lead("外部一覧のファイルが、まだありません。「一覧のフォルダを開く」で外部一覧（xlsx・xls・csv）を置いてから、「読み直す」を押してください。", "dim"),
    ];
  }

  function mapEditor() {
    const cu = st.cus;
    const ed = cu.edit;
    const r = ed.rule;
    const sm = ed.sample;
    const m = cu.maps;
    const headers = sm ? sm.headers.map((x) => x.name) : [];
    const text = (obj, key, props) => h("input", Object.assign({ type: "text", value: obj[key] || "", oninput: (e) => { obj[key] = e.target.value; } }, props));
    // headerSelect chooses a column of the list; one the list lacks stays.
    const headerSelect = (value, onpick) => {
      const opts = [["", "（選ぶ）"]].concat(headers.map((x) => [x, x]));
      if (value && !headers.includes(value)) opts.push([value, value + "（一覧にありません）"]);
      return select(opts, value || "", onpick);
    };
    // firstValue is the first value the list has for a field: what the
    // steps are tried on. The values of a secret column are not shown.
    const firstValue = (f, secret) => {
      if (!sm || secret || srcOf(f) !== "column") return "";
      const hd = sm.headers.find((x) => x.name === f.column);
      if (!hd) return "";
      for (let i = Number(r.headerRow) || 0; i < sm.grid.length; i++) {
        const v = (sm.grid[i] || [])[hd.col - 1];
        if (v) return v;
      }
      return "";
    };
    // fallbacks are the columns read in turn while the column is empty.
    const fallbacks = (f) => {
      f.fallback = f.fallback || [];
      return [
        f.fallback.map((fb, i) => h("div", { class: "fallback" },
          h("span", { class: "dim small" }, "空のときは →"),
          headerSelect(fb, (x) => { f.fallback[i] = x; }),
          button("消す", () => { f.fallback.splice(i, 1); render(); }, { class: "link" }))),
        f.column && f.fallback.length < 10
          ? button("空のときの別の列を足す", () => { f.fallback.push(""); render(); }, { class: "link small" })
          : null,
      ];
    };
    const remove = async () => {
      if (!(await ask("列の割り当てファイルを消す", `${ed.path} を消します（控えを残すので、戻せます）。保存していない変更も消えます。消しますか。`, "消す", true))) return;
      run("列の割り当てファイルを消しています", async () => {
        await api().ListDelete(ed.path);
        cu.msg = `${ed.path} を消しました（控えを残しました）`;
        cu.edit = null;
        cu.maps = await api().Mappings();
      });
    };
    const sig = () => JSON.stringify(cleanRule(r));
    if (ed.was == null) afterDraw.push(() => { if (ed.was == null) ed.was = sig(); });
    const close = async () => {
      if (ed.was != null && ed.was !== sig() && !(await ask("列の割り当てを閉じる", "保存していない変更は消えます。閉じますか。", "保存せずに閉じる", true))) return;
      cu.edit = null;
      render();
    };
    const tryIt = () => run("試しに読んでいます", async () => { ed.tryv = await api().ListTry(cleanRule(r)); st.jump = "map-try"; });
    const save = () => run("列の割り当てを保存しています", async () => {
      ed.path = await api().ListSave(ed.path, cleanRule(r));
      ed.was = JSON.stringify(cleanRule(r));
      cu.msg = `${ed.path} を保存しました`;
      cu.maps = await api().Mappings();
    });

    const out = [
      tell(cu),
      h("h2", null, ed.path ? `列の割り当て ${ed.path}` : "新しい列の割り当て（まだ保存していません）"),
      h("div", { class: "row" },
        button("試しに読む", tryIt, { id: "map-try-button" }),
        button("保存", save, { class: "primary", id: "map-save" }),
        button("閉じる", close),
        ed.path ? button("このファイルを消す", remove, { class: "link", id: "map-delete" }) : null),
      boxes("error", ed.err ? [ed.err] : []),

      h("h3", null, "一覧のどこを読むか"),
      h("div", { class: "form-grid" },
        h("label", null, "一覧のファイル", text(r, "file", { onchange: resample })),
        h("label", null, "シート", sm && sm.sheets.length
          ? select(sm.sheets.map((x) => [x, x]), sm.sheet, (x) => { r.sheet = x; r.sheetIndex = 0; r.headerRow = 0; resample(); })
          : text(r, "sheet", { onchange: resample })),
        h("label", null, "見出しの行", h("input", { type: "number", min: "1", id: "map-header-row", value: r.headerRow || "", onchange: (e) => { r.headerRow = Number(e.target.value) || 0; resample(); } })),
        h("label", null, "値の最初の行", h("input", { type: "number", min: "0", value: r.dataRow || "", placeholder: "見出しの次の行", onchange: (e) => { r.dataRow = Number(e.target.value) || 0; resample(); } })),
        h("label", null, "表の左端の列", text(r, "startCol", { placeholder: "自動（A、D、AB…）", onchange: resample })),
        h("label", null, "一覧のホスト名・IF 名", select([["new", "新しい機器の名前"], ["old", "今の（旧の）機器の名前"]], r.names || "new", (x) => { r.names = x; })),
        h("label", null, "結合セル", select([["", "範囲のすべてのセルに値がある"], ["1", "左上のセルだけに値がある"]], r.mergeOnlyFirst ? "1" : "", (x) => { r.mergeOnlyFirst = x === "1"; resample(); }))),
    ];

    if (sm) {
      const width = Math.max(1, ...sm.grid.map((row) => row.length));
      const cols = [];
      for (let c = 0; c < width; c++) cols.push(c);
      const letter = (n) => { let s = ""; for (n += 1; n > 0; n = Math.floor((n - 1) / 26)) s = String.fromCharCode(65 + ((n - 1) % 26)) + s; return s; };
      out.push(
        boxes("warn", sm.err ? [sm.err] : []),
        boxes("warn", sm.warnings),
        lead(`${sm.file} のシート「${sm.sheet}」の上の ${sm.grid.length} 行です（全 ${sm.rows} 行）。色の付いた行が見出しです。行番号を押すと、その行を見出しの行にします。`, "dim small"),
        h("div", { class: "table-wrap sample", id: "map-sample" }, h("table", null,
          h("thead", null, h("tr", null, h("th", null, ""), cols.map((c) => h("th", null, letter(c))))),
          h("tbody", null, sm.grid.map((row, i) => h("tr", { class: cls(i + 1 === Number(r.headerRow) && "hdr", i + 1 < Number(r.headerRow) && "above") },
            h("th", { class: "pick", onclick: () => { r.headerRow = i + 1; r.dataRow = 0; resample(); } }, String(i + 1)),
            cols.map((c) => h("td", { title: row[c] || null }, row[c] || "")))))))
      );
    }

    // The conditions that leave lines out.
    out.push(
      h("h3", null, "読まない行（除外）"),
      r.exclude.map((c, i) => h("div", { class: "row" },
        headerSelect(c.column, (x) => { c.column = x; }),
        select(m.ops.map((o) => [o, OPS[o] || o]), c.op, (x) => { c.op = x; render(); }),
        c.op === "empty" || c.op === "notempty" ? null : text(c, "value"),
        button("消す", () => { r.exclude.splice(i, 1); render(); }, { class: "link" }))),
      h("div", { class: "row" }, button("条件を足す", () => { r.exclude.push({ column: "", op: "equals", value: "" }); render(); })));

    // The rows of the design data a line gives.
    out.push(
      h("h3", null, "一覧の 1 行から作る行（行き先）"),
      lead("一覧の 1 行から、パラメータブックの行を作ります。機器の行・WAN 側の IF の行・LAN 側の IF の行…と、いくつでも作れます。★ は行を見分ける列で、必ず要ります（一覧になければ「決まった値」で書きます。例: 「WAN 側 IP」の列しかない一覧の IF 名）。行を見分ける列のほかに、一覧から読めた値がない行は、作りません。", "dim small"));
    r.rows.forEach((tg, ti) => {
      const t = tableInfo(tg.table);
      const used = new Set(tg.columns.map((f) => f.to));
      const rows = [];
      tg.columns.forEach((f, fi) => {
        const c = (t && t.columns.find((x) => x.name === f.to)) || { name: f.to, title: f.to };
        const src = srcOf(f);
        const id = `${ti}/${fi}`;
        const colOpts = (t ? t.columns : []).filter((x) => x.name === f.to || !used.has(x.name))
          .map((x) => [x.name, (x.key ? "★ " : "") + x.title + (x.secret ? "（秘密）" : "")]);
        rows.push(h("tr", null,
          h("td", null, select(colOpts, f.to, (x) => { f.to = x; resample(); })),
          h("td", null, select(SOURCES, src, (x) => { f._src = x; render(); })),
          h("td", null, src === "column"
            ? [headerSelect(f.column, (x) => { f.column = x; if (c.secret) resample(); else render(); }), fallbacks(f)]
            : src === "template"
              ? text(f, "template", { placeholder: "{見出し}/{見出し}" })
              : text(f, "value", { placeholder: c.values && c.values.length ? c.values.join(" | ") : "" })),
          h("td", null,
            h("span", { class: "small" }, f.steps.length ? f.steps.map((s) => STEPS[s.type] || s.type).join(" → ") : "（なし）"), " ",
            button(ed.open === id ? "たたむ" : "直す", () => { ed.open = ed.open === id ? "" : id; render(); }, { class: "link" })),
          h("td", null, text(f, "default")),
          h("td", null, c.key ? null : button("消す", () => { tg.columns.splice(fi, 1); ed.open = ""; render(); }, { class: "link" }))));
        if (ed.open === id) rows.push(h("tr", { class: "steps" }, h("td", { colspan: "6" }, stepEditor(f, !!c.secret, firstValue(f, c.secret)), c.note ? h("p", { class: "dim small" }, `列「${c.title}」（${c.type}）: ${c.note}`) : null)));
      });
      const free = t ? t.columns.filter((x) => !used.has(x.name)) : [];
      out.push(h("div", { class: "target-card" },
        h("div", { class: "row" },
          h("span", null, "行き先のシート"),
          select(m.tables.map((x) => [x.name, x.title]), tg.table, (x) => { tg.table = x; tg.columns = []; tg.columns = keyFields(x, r); ed.open = ""; resample(); }),
          h("span", null, "メモ"), text(tg, "label", { placeholder: "例: WAN 側（見分けるための名前）" }),
          button("この行き先を消す", () => { r.rows.splice(ti, 1); ed.open = ""; render(); }, { class: "link" })),
        h("div", { class: "table-wrap" }, h("table", { class: "fields" },
          h("thead", null, h("tr", null, ["行き先の列", "値の元", "値", "加工", "空のときの値", ""].map((x) => h("th", null, x)))),
          h("tbody", null, rows))),
        h("div", { class: "row" }, button("列を足す", () => { tg.columns.push(newField(free[0].name)); render(); }, { disabled: !free.length }))));
    });
    out.push(h("div", { class: "row" }, button("行き先を足す", () => {
      r.rows.push({ table: "interfaces", label: "", columns: keyFields("interfaces", r) });
      render();
    }, { id: "map-add-target" })));

    if (ed.tryv) out.push(tryView(ed.tryv));
    return out;
  }

  // stepEditor edits the processing of one field.
  function stepEditor(f, secret, first) {
    const m = st.cus.maps || st.fil.view;
    // The value the steps are tried on: the first one of the list, until the
    // column changes or a person types another.
    if (f._try == null || f._tryFrom !== f.column) { f._try = first; f._tryFrom = f.column; }
    const shown = (v) => (v === "" ? "（空）" : secret ? "●".repeat(Math.min(v.length, 12)) : v);
    const text = (obj, key, placeholder) => h("input", { type: "text", value: obj[key] || "", placeholder, oninput: (e) => { obj[key] = e.target.value; } });
    const params = (s) => {
      switch (s.type) {
        case "split":
          return [text(s, "sep", "区切りの文字"),
            select([["first", "最初の区切りで"], ["last", "最後の区切りで"]], s.pos || "first", (x) => { s.pos = x; }),
            select([["right", "右を残す"], ["left", "左を残す"]], s.keep || "right", (x) => { s.keep = x; }),
            select([["", "区切りがなければそのまま"], ["empty", "区切りがなければ空"]], s.miss || "", (x) => { s.miss = x; })];
        case "replace":
          return [text(s, "from", "置き換える文字"), "→", text(s, "to", "置き換えた後（空なら削る）")];
        case "regex":
          return [text(s, "pattern", "正規表現"), "→", text(s, "to", "置き換えた後（$1 が使えます）")];
        case "map":
          return [h("textarea", {
            rows: "4", placeholder: "1 行に 1 つ: 元の値 => 置き換える値",
            oninput: (e) => {
              s.rows = e.target.value.split("\n").filter((l) => l.includes("=>")).map((l) => {
                const i = l.indexOf("=>");
                return { match: "equals", from: l.slice(0, i).trim(), to: l.slice(i + 2).trim() };
              });
            },
          }, (s.rows || []).map((x) => `${x.from} => ${x.to}`).join("\n")),
          select([["keep", "当たらなければそのまま"], ["empty", "当たらなければ空"]], s.miss || "keep", (x) => { s.miss = x; })];
      }
      return [];
    };
    const add = { type: m.steps[0] };
    const box = h("div", { class: "steps-box" },
      h("div", { class: "row" },
        h("span", { class: "dim" }, "試す値"),
        h("input", { type: secret ? "password" : "text", class: "try-value", value: f._try || "", placeholder: "ここに値を打つと、下に 1 段ごとの結果が出ます", oninput: (e) => { f._try = e.target.value; } })),
      f.steps.map((s, i) => h("div", { class: "row" },
        h("span", { class: "dim" }, `${i + 1}.`),
        select(m.steps.map((x) => [x, STEPS[x] || x]), s.type, (x) => { f.steps[i] = { type: x, rows: [] }; render(); }),
        params(s),
        button("消す", () => { f.steps.splice(i, 1); render(); }, { class: "link" }),
        h("span", { class: "after", "data-after": String(i) }))),
      h("div", { class: "row" },
        select(m.steps.map((x) => [x, STEPS[x] || x]), add.type, (x) => { add.type = x; }),
        button("加工を足す", () => { f.steps.push({ type: add.type, rows: [] }); render(); })),
      h("div", { class: "row" }, h("span", { class: "dim" }, "結果"), h("span", { class: "after", "data-result": "1" })),
      lead("上から順に当てます。「→」の後ろが、その段の後の値です。結果が空なら「空のときの値」になります。一覧のすべての行は「試しに読む」で確かめます。", "dim small"));
    // trace asks for the value after each step and writes it in place (a
    // render would take the caret out of the box being typed in).
    let seq = 0;
    const trace = async () => {
      const my = ++seq;
      const v = f._try || "";
      let vals = [];
      try { vals = (await api().ListTrace(v, f.steps)) || []; } catch (e) { vals = []; }
      if (my !== seq) return;
      box.querySelectorAll("[data-after]").forEach((el) => {
        const x = vals[Number(el.getAttribute("data-after"))];
        el.textContent = "→ " + shown(x === undefined ? "" : x);
      });
      box.querySelector("[data-result]").textContent = shown(vals.length ? vals[vals.length - 1] : v);
    };
    box.addEventListener("input", trace);
    box.addEventListener("change", trace);
    trace();
    return box;
  }

  function tryView(v) {
    const out = [h("h3", { id: "map-try" }, "試しに読んだ結果（何も書いていません）")];
    if (v.faults.length) {
      out.push(h("div", { class: "box error" }, "この列の割り当てには誤りがあります。直してから、もう一度押してください:\n" + v.faults.join("\n")));
      return out;
    }
    out.push(
      h("p", null, `${v.file} のシート「${v.sheet}」: ${v.lines} 行（うち除外 ${v.excluded} 行）から、パラメータブックの形の行を ${v.rows} 行作りました。`),
      boxes("warn", v.missing.length ? [`一覧に、見出し「${v.missing.join("」「")}」がありません。その列は空として読みました。`] : []),
      boxes("warn", v.warnings));
    if (v.problems.rows.length) {
      out.push(h("h3", null, `読めなかった値（${v.problems.rows.length}）`), tableView(v.problems, { id: "customer/try/problems" }));
    }
    v.tables.forEach((t, i) => out.push(h("h3", null, t.name), tableView(t, { id: "customer/try/" + i })));
    return out;
  }

  // The tools of the compare page, a tab each (spec 14.48.4): only the
  // chosen one is drawn, so the page has one main button, the one that runs
  // it. What was entered and what came out stay in st.cmp, st.tree, st.sites
  // and st.diff while another tab is open.
  const CMP_TOOLS = [["values", "設定の値の比較"], ["tree", "階層を見た比較（全機器）"], ["sites", "多拠点の一覧"], ["files", "ファイル 2 つの比較"]];

  // cmpTool is the tool the compare page draws. Without a case only two
  // files can be compared.
  function cmpTool() {
    if (!st.cas) return "files";
    return CMP_TOOLS.some((x) => x[0] === st.cmp.tool) ? st.cmp.tool : "values";
  }

  // openCompare goes to the compare page with the tab of one tool open: the
  // way in from another screen.
  function openCompare(tool) {
    st.cmp.tool = tool;
    go("compare");
  }

  function comparePage() {
    const tool = cmpTool();
    const tabs = seg(CMP_TOOLS, tool, (x) => { st.cmp.tool = x; render(); });
    Array.from(tabs.children).forEach((b, i) => {
      b.setAttribute("data-tool", CMP_TOOLS[i][0]);
      if (!st.cas && CMP_TOOLS[i][0] !== "files") b.disabled = true;
    });
    const part = { values: cmpValuesPart, tree: treeAllPart, sites: sitesPart, files: cmpFilesPart }[tool];
    return [
      h("h1", null, "比較"),
      h("div", { class: "row", id: "cmp-tools" }, tabs,
        st.cas ? null : h("span", { class: "dim small" }, "ほかの 3 つは、案件を開くと使えます。")),
      part(),
    ];
  }

  // cmpValuesPart compares two of the old configurations, the new ones and
  // the book as design data.
  function cmpValuesPart() {
    const cp = st.cmp;
    const v = cp.view;
    const sources = [["old", SRC.old], ["new", SRC.new], ["book", SRC.book]];
    const compare = () => run(`${SRC[cp.a]}と${SRC[cp.b]}を比べています`, async () => {
      cp.view = null;
      st.mig.msg = "";
      cp.view = await api().Compare(cp.a, cp.b);
      cp.tab = 0;
    }, true);
    const out = [];
    out.push(
      lead("旧コンフィグ・新コンフィグ・パラメータブックのうち 2 つを、パラメータブックと同じ形の表にして、値を比べます。比較レポートも書きます。コマンドの書き方や順番の違いは、差になりません。", "dim"),
      h("div", { class: "row" },
        // Another pair: what was compared before is not of it (an
        // approval would compare the new pair again; spec 14.30.2).
        h("span", null, "A"), select(sources, cp.a, (x) => { cp.a = x; cp.view = null; st.mig.sel = ""; st.mig.msg = ""; render(); }),
        h("span", null, "B"), select(sources, cp.b, (x) => { cp.b = x; cp.view = null; st.mig.sel = ""; st.mig.msg = ""; render(); }),
        button("比べる", compare, { class: "primary" })));
    if (v) {
      const t = v.tables[cp.tab];
      const mg = st.mig;
      if (mg.by == null || !mg.by.trim()) mg.by = v.by;
      const again = async () => { cp.view = await api().Compare(cp.a, cp.b); };
      out.push(
        h("h2", null, v.title),
        tell(mg),
        sumPart("compare-sum", v.counts, v.notes, 0, "違いはありません。"),
        h("div", { class: "row" },
          button("レポートを Excel で開く", () => show(v.report.xlsx)),
          button("レポートをブラウザで開く", () => show(v.report.html))),
        h("div", { class: "row", id: "compare-tabs" }, seg(v.tables.map((x, i) => [i, `${x.name}（${x.rows.length}）`]), cp.tab, (i) => { cp.tab = i; render(); })),
        t ? migTable(t, v.items, "compare/" + t.name, again) : null);
    }
    return out;
  }

  // cmpFilesPart compares two files picked by hand, line by line or block
  // by block. It needs no case.
  function cmpFilesPart() {
    const df = st.diff;
    const out = [];
    const pick = async (side) => {
      try {
        const path = await api().PickFile(side === "a" ? "比べるファイル A" : "比べるファイル B");
        if (path) {
          df[side] = path;
          df.view = null;
          df.cur = -1;
        }
      } catch (e) {
        fail(errText(e));
        return;
      }
      render();
    };
    const diff = () => run("テキストを比べています", async () => {
      df.view = df.mode === "tree" ? await api().Tree(df.a, df.b, df.stamps, df.secrets) : await api().Diff(df.a, df.b);
      df.shown = LINES;
      df.cur = -1; // the next difference is the first one again
    });
    out.push(
      lead("2 つのファイルを比べます。案件を開いていなくても使えます。「行ごと」はテキストをそのまま、「階層ごと」はコンフィグを interface などのブロックごとに突き合わせて比べます。", "dim"),
      h("p", { class: "dim small" }, "ファイルの文字をそのまま画面に出します（秘密の値も伏せません）。"),
      // The paths are told here, once, from the folder of the case when
      // they are in it (the whole path in the tip; spec 14.31.1).
      h("div", { class: "row" }, h("span", null, "A"), button("ファイルを選ぶ", () => pick("a"), { id: "diff-pick-a" }), h("span", { class: "path", id: "diff-a", "data-tip": df.a && inCase(df.a) !== df.a ? df.a : null }, df.a ? inCase(df.a) : "（まだ選んでいません）")),
      h("div", { class: "row" }, h("span", null, "B"), button("ファイルを選ぶ", () => pick("b"), { id: "diff-pick-b" }), h("span", { class: "path", id: "diff-b", "data-tip": df.b && inCase(df.b) !== df.b ? df.b : null }, df.b ? inCase(df.b) : "（まだ選んでいません）")),
      h("div", { class: "row" },
        seg([["line", "行ごと"], ["tree", "階層ごと"]], df.mode, (m) => { df.mode = m; df.view = null; render(); }),
        df.mode === "tree" ? treeChecks(df) : null,
        button("比べる", diff, { class: "primary", id: "diff-run", disabled: !df.a || !df.b })));
    if (df.view) out.push(df.mode === "tree" ? treeView(df.view, df) : diffView(df));
    return out;
  }

  // inCase is a path as the screen tells it: from the folder of the open
  // case when the file is in it, else as it is.
  function inCase(p) {
    const dir = st.cas && st.cas.dir;
    if (!dir || !p) return p || "";
    const norm = (x) => x.split("\\").join("/").toLowerCase();
    const d = norm(dir).replace(/[/]+$/, "") + "/";
    return norm(p).startsWith(d) ? p.slice(d.length) : p;
  }

  // diffJump moves to the next (1) or the previous (-1) difference of the
  // comparison side by side (F7 / F8 as in PalaTerm's diff window).
  function diffJump(dir) {
    const rows = Array.from(document.querySelectorAll("#diff-side tr.chg"));
    if (!rows.length) return;
    const df = st.diff;
    df.cur = dir > 0 ? Math.min(rows.length - 1, df.cur + 1) : Math.max(0, df.cur - 1);
    rows.forEach((r, i) => r.classList.toggle("cur", i === df.cur));
    rows[df.cur].scrollIntoView({ block: "center" });
  }

  // marked draws a text with the parts in spans ([from, to) in UTF-16
  // units) marked.
  function marked(text, spans) {
    if (!spans || !spans.length) return [text];
    const out = [];
    let at = 0;
    for (const [a, b] of spans) {
      if (a > at) out.push(text.slice(at, a));
      out.push(h("mark", null, text.slice(a, b)));
      at = b;
    }
    if (at < text.length) out.push(text.slice(at));
    return out;
  }

  function diffSide(df) {
    const d = df.view;
    const rows = d.side.slice(0, df.shown).map((r) => r.op === "gap"
      ? h("tr", { class: "gap" }, h("td", { colspan: "4" }, "… " + r.ta + " …"))
      : h("tr", { class: cls(r.op, r.op !== "same" && "chg") },
        h("td", { class: "no" }, r.a ? String(r.a) : ""),
        h("td", { class: "tx a" }, r.a || r.op === "same" ? marked(r.ta, r.sa) : ""),
        h("td", { class: "no" }, r.b ? String(r.b) : ""),
        h("td", { class: "tx b" }, r.b || r.op === "same" ? marked(r.tb, r.sb) : "")));
    return h("div", { class: "diff side" }, h("table", { id: "diff-side" },
      h("thead", null, h("tr", null, h("th", { class: "no" }), h("th", null, "A"), h("th", { class: "no" }), h("th", null, "B"))),
      h("tbody", null, rows)));
  }

  // treeChecks is the two choices of what a structured comparison leaves out.
  function treeChecks(o) {
    return [
      h("label", null, h("input", { type: "checkbox", checked: o.stamps, onchange: (e) => { o.stamps = e.target.checked; } }), " 時刻の行を無視"),
      h("label", null, h("input", { type: "checkbox", checked: o.secrets, onchange: (e) => { o.secrets = e.target.checked; } }), " 証明書・暗号化値を無視"),
    ];
  }

  const SIDES = [["old", "旧コンフィグ"], ["new", "新コンフィグ"], ["logs", "ログ"], ["generated", "ブックから生成したコンフィグ"], ["folder", "フォルダを選ぶ"]];

  // treeAllPart is the structured comparison of every device of two sides.
  function treeAllPart() {
    const tr = st.tree;
    const out = [];
    const side = (k) => (tr[k] === "folder" ? tr.dirs[k] : tr[k]);
    const pickDir = async (k) => {
      try {
        const dir = await api().PickFolder(k === "a" ? "比べるフォルダ A" : "比べるフォルダ B");
        if (dir) {
          tr.dirs[k] = dir;
          tr.view = null;
          tr.one = null;
        }
      } catch (e) {
        fail(errText(e));
        return;
      }
      render();
    };
    const go = () => run("コンフィグを全機器まとめて比べています", async () => {
      tr.view = null;
      tr.one = null;
      tr.view = await api().TreeAll(side("a"), side("b"), tr.stamps, tr.secrets);
    }, true);
    const sideRow = (k, label) => h("div", { class: "row" },
      h("span", null, label), select(SIDES, tr[k], (x) => { tr[k] = x; tr.view = null; tr.one = null; render(); }),
      tr[k] === "folder" ? [button("フォルダを選ぶ", () => pickDir(k)), h("span", { class: "path" }, tr.dirs[k] || "（まだ選んでいません）")] : null);
    out.push(
      lead("2 つの側で同じホスト名の機器を組にして、コンフィグを interface などのブロックごとに突き合わせて比べ、レポートを書きます。同じメーカーどうしの、作業前と作業後・旧と新・生成したものと手で書いたものに使います。", "dim"),
      sideRow("a", "A"), sideRow("b", "B"),
      h("div", { class: "row" }, treeChecks(tr), button("比べる", go, { class: "primary", id: "tree-run", disabled: !side("a") || !side("b") })));
    const v = tr.view;
    if (!v) return out;
    const open = (i) => run("行を出しています", async () => {
      tr.one = await api().TreeOf(i);
      tr.shown = LINES;
      st.jump = "tree-dev";
    });
    out.push(
      h("h3", null, v.title),
      sumPart("tree-sum", v.counts, v.notes, 1, "違いはありません。"),
      h("div", { class: "row" },
        button("レポートを Excel で開く", () => show(v.report.xlsx)),
        button("レポートをブラウザで開く", () => show(v.report.html))),
      h("div", { class: "table-wrap" }, h("table", { id: "tree-devices" },
        h("thead", null, h("tr", null, ["機器", "A のファイル", "B のファイル", "追加", "削除", "変更", "順序", "状態", ""].map((x, n) => h("th", { class: n >= 3 && n <= 6 ? "num" : null,
          "data-tip": { 3: "B にだけある行の数", 4: "A にだけある行の数", 5: "A と B で中身が違う行の数", 6: "中身は同じで、並ぶ順が違う行の数" }[n] || null }, x)))),
        h("tbody", null, v.devices.map((d, i) => h("tr", { class: d.differs ? "mark-warn" : null },
          h("td", { class: "whole" }, d.device), fileCell(d.a), fileCell(d.b),
          d.both ? [d.added, d.removed, d.changed, d.moved].map((n) => h("td", { class: cls("num", !n && "zero") }, String(n))) : h("td", { colspan: "4" }, ""),
          h("td", null, !d.both ? (d.a ? "A にだけあります" : "B にだけあります") : d.differs ? "違いがあります" : "違いはありません", d.notes ? h("div", { class: "dim small" }, d.notes) : null),
          h("td", null, d.both && d.differs ? button("行を見る", () => open(i)) : null)))))));
    if (v.failed.rows.length) out.push(h("h3", null, `比べなかったファイル（${v.failed.rows.length}）`), tableView(v.failed, { id: "tree/failed" }));
    if (tr.one) out.push(h("h3", { id: "tree-dev" }, tr.one.title), treeView(tr.one, tr));
    return out;
  }

  // sitesPart is the list of many sites: the devices of one source side by
  // side.
  function sitesPart() {
    const si = st.sites;
    const out = [];
    const sources = [["book", "パラメータブック"], ["old", "旧コンフィグ"], ["new", "新コンフィグ"], ["logs", "ログ"]];
    const go = () => run("機器を横に並べています", async () => {
      si.view = null;
      si.view = await api().Sites(si.source);
      si.tab = si.view.tables.length > 1 ? 1 : 0;
    }, true);
    out.push(
      lead("1 つの表を機器の横並びで見ます。全機器で同じ値の項目は畳み、いちばん多い値と違う機器だけを出します。外れ値の拠点を見つけるのに使います。", "dim"),
      h("div", { class: "row" },
        h("span", null, "並べるもの"), select(sources, si.source, (x) => { si.source = x; si.view = null; render(); }),
        button("並べる", go, { class: "primary", id: "sites-run" })));
    const v = si.view;
    if (!v) return out;
    const t = v.tables[si.tab];
    out.push(
      // Not the name of the tool once more (it is on the tab): what was laid side by side.
      h("h3", { id: "sites-title" }, `${(sources.find((x) => x[0] === si.source) || ["", ""])[1]}の機器を並べた結果`),
      sumPart("sites-sum", v.counts, v.notes, 1, "機器で違う値の項目はありません。"),
      h("div", { class: "row" },
        button("レポートを Excel で開く", () => show(v.report.xlsx)),
        button("レポートをブラウザで開く", () => show(v.report.html))),
      // A case has many tables: a list to choose from, not a row of buttons.
      h("div", { class: "row", id: "sites-tabs" }, h("span", null, "表示する表"),
        select(v.tables.map((x, i) => [String(i), `${x.name}（${x.rows.length}）`]), String(si.tab), (i) => { si.tab = Number(i); render(); })),
      t ? tableView(t, { id: "sites/" + t.name, empty: "この表に当たる行はありません" }) : null);
    return out;
  }

  // treeView draws two configurations compared block by block: A on the
  // left, B on the right.
  function treeView(d, keep) {
    // The two files picked by hand are named over the button already.
    const head = keep === st.diff ? null : h("div", { class: "dim small" }, `A: ${d.a}　B: ${d.b}`);
    const notes = boxes("warn", d.notes);
    if (d.equal) return h("div", null, head, notes, h("div", { class: "box info" }, "違いはありません。" + d.leftOut + "。"));
    const text = (ps) => ps.map((p) => (p.h ? h("mark", null, p.t) : p.t));
    const mark = (r) => (r.noise ? "" : r.op === "chg" ? (r.moved ? "変更・順序" : "変更") : r.op === "del" ? "A だけ" : r.op === "add" ? "B だけ" : r.moved ? "順序" : "");
    const rows = d.rows.slice(0, keep.shown).map((r) => r.op === "gap"
      ? h("div", { class: "dl gap" }, "… " + r.text + " …")
      : h("div", { class: cls("tl", r.op, r.moved && "moved", r.noise && "noise", r.head && "head") },
        h("span", { class: "no" }, r.a ? String(r.a) : ""),
        h("span", { class: "tx a" }, text(r.ta)),
        h("span", { class: "no" }, r.b ? String(r.b) : ""),
        h("span", { class: "tx b" }, text(r.tb)),
        h("span", { class: "kind" }, mark(r))));
    return h("div", null, head, notes,
      h("div", { class: "row" },
        h("span", null, `A にだけある行 ${d.removed} 行・B にだけある行 ${d.added} 行・変更 ${d.changed} 行・順序の違い ${d.moved} 行`),
        h("span", { class: "dim small" }, d.leftOut),
        d.rows.length > keep.shown ? [h("span", { class: "dim small" }, `${d.rows.length} 行のうち ${keep.shown} 行を出しています`), button("さらに表示", () => { keep.shown += LINES; render(); })] : null),
      h("div", { class: "diff tree" }, rows));
  }

  function diffView(df) {
    const d = df.view;
    if (d.equal) return h("div", { class: "box info" }, "2 つのファイルは同じです。");
    const sign = { same: " ", del: "-", add: "+" };
    const lines = d.lines.slice(0, df.shown).map((l) => l.op === "gap"
      ? h("div", { class: "dl gap" }, "… " + l.text + " …")
      : h("div", { class: "dl " + l.op },
        h("span", { class: "no" }, l.a ? String(l.a) : ""),
        h("span", { class: "no" }, l.b ? String(l.b) : ""),
        h("span", { class: "sign" }, sign[l.op]),
        h("span", { class: "tx" }, l.text)));
    const save = async () => {
      try {
        const p = await api().DiffSave(df.a, df.b);
        if (p) toast(p + " を保存しました");
      } catch (e) {
        toast(errText(e), "err");
      }
    };
    const total = df.layout === "side" ? d.side.length : d.lines.length;
    return h("div", null,
      h("div", { class: "row" },
        h("span", { class: "dim" }, "並べ方"), seg([["stack", "上下"], ["side", "左右"]], df.layout, (m) => { df.layout = m; df.cur = -1; render(); }),
        df.layout === "side" ? [button("前の違い", () => diffJump(-1), { title: "F8" }), button("次の違い", () => diffJump(1), { title: "F7" })] : null,
        button("結果を HTML に保存", save, { title: "左右に並べた差分を、1 つの HTML ファイルに保存します（人に見せるとき用）" }),
        h("span", null, `A にだけある行 ${d.removed} 行、B にだけある行 ${d.added} 行`),
        total > df.shown ? [h("span", { class: "dim small" }, `${total} 行のうち ${df.shown} 行を出しています`), button("さらに表示", () => { df.shown += LINES; render(); })] : null),
      df.layout === "side" ? diffSide(df) : h("div", { class: "diff" }, lines));
  }

  // ---- 表の編集 ----
  //
  // A sheet of the parameter book as a table that is edited the way a sheet
  // of Excel is (spec 14.6; the model is the table of the device list of
  // PalaTerm): select, type, Ctrl+C / Ctrl+V to and from Excel, Ctrl+D, undo,
  // rows put in between, a sort and filters over what is seen, search and
  // replace, the fill handle. Nothing reaches the book until 保存: until then
  // the changes are a draft the tool keeps in the case folder, written after
  // every change. The page knows no table and no column: both come with the
  // sheet.
  //
  // Two numbers name a column: its place among all the columns of the sheet
  // (ci: G.cols, the cells of a row) and its place among the ones that are
  // shown (c: G.vc, the selection, the cells that are drawn). G.vc[c] = ci.

  const G_PAD = 20; // the empty rows under the table, to type or paste into
  const G_ROWS = 1000; // rows of the book drawn at once
  const G_UNDO = 200;
  const G_RH = 58; // the width of the row numbers
  const G_VALUES = 1000; // the values a list to filter by shows
  const G_ARROWS = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] };
  let G = null; // the open table
  let gUid = 0;
  let gDrag = null; // what the mouse drags: { mode: "cell" | "row" | "col" | "fill" | "rz", … }
  const gSorter = new Intl.Collator("ja", { numeric: true });

  // newFind is the bar of search and replace with nothing in it. It outlives
  // the sheet: a search goes on in the next one.
  function newFind() {
    return { open: false, replace: false, q: "", r: "", cs: false, whole: false, scope: "sheet", onlySel: false, range: null, said: "", all: 0, focus: false };
  }

  function newEdit() {
    return { list: null, want: null, msg: "", prefs: {}, find: newFind(), back: "", from: "", forDevice: "" }; // back: the screen a finding opened the table from; from: the screen the table was opened from; forDevice: the device of that finding
  }

  // dialog asks with any content and any buttons; it gives the id of the
  // button that was pressed.
  // The focus starts on the button marked focus, else on the main one; Esc
  // presses the button that gives up (cancel, no, close, or the only one).
  function dialog(title, body, buttons) {
    return new Promise((resolve) => {
      const done = (id) => { ov.remove(); modalClose(ov); resolve(id); };
      const btns = buttons.map((b) => button(b.label, () => done(b.id), { class: b.cls || null, "data-id": b.id }));
      const ov = h("div", { class: "overlay g-dialog" },
        h("div", { class: "dialog wide" },
          h("div", { class: "dialog-title" }, title),
          h("div", { class: "dialog-body" }, body),
          h("div", { class: "dialog-buttons" }, btns)));
      document.body.appendChild(ov);
      const fi = buttons.findIndex((b) => b.focus), pi = buttons.findIndex((b) => /\bprimary\b/.test(b.cls || ""));
      const out = buttons.find((b) => ["cancel", "no", "close"].includes(b.id)) || (buttons.length === 1 ? buttons[0] : null);
      modalOpen(ov, btns[fi >= 0 ? fi : pi >= 0 ? pi : btns.length - 1], out ? () => done(out.id) : null);
    });
  }

  const gDialogOpen = () => !!document.querySelector(".g-dialog") || !$("ask").hidden || !$("busy").hidden;

  // askText asks for one line of text; null = given up.
  function askText(title, text, value, yes, secret) {
    const input = h("input", { type: secret ? "password" : "text", value: value || "", class: "g-ask" });
    const body = h("div", null, h("p", null, text), input);
    const answer = dialog(title, body, [{ id: "cancel", label: "キャンセル" }, { id: "ok", label: yes, cls: "primary" }]);
    input.addEventListener("keydown", (e) => {
      e.stopPropagation();
      if (e.isComposing || e.keyCode === 229) return;
      if (e.key === "Enter") {
        e.preventDefault();
        body.closest(".overlay").querySelector("button.primary").click();
      }
    });
    setTimeout(() => { input.focus(); input.select(); }, 0);
    return answer.then((c) => (c === "ok" ? input.value : null));
  }

  // ---- rows and columns ----

  function gRowOf(r) {
    return {
      uid: ++gUid, row: r.row, sum: r.sum, base: r.base.slice(), cells: r.cells.slice(), formula: new Set(r.formula),
      theirs: Object.assign({}, r.theirs), bad: Object.assign({}, r.bad), gone: r.gone, del: r.deleted, clash: r.clash,
    };
  }

  function gNewRow() {
    return { uid: ++gUid, row: 0, sum: "", base: G.cols.map(() => ""), cells: G.cols.map(() => ""), formula: new Set(), theirs: {}, bad: {}, gone: false, del: false, clash: false };
  }

  // A new row nobody typed into is not saved. (The cells of a column that
  // was taken out do not count: G.live is the columns that are there.)
  const gBlank = (r) => r.row === 0 && G.live.every((i) => r.cells[i] === "");
  const gDirty = (r) => G.live.some((i) => r.cells[i] !== r.base[i]);
  const gColAt = (c) => G.cols[G.vc[c]];
  const gSorted = () => G.sort.ci >= 0;

  function gPad() {
    let n = 0;
    for (let i = G.rows.length - 1; i >= 0 && gBlank(G.rows[i]); i--) n++;
    for (; n < G_PAD; n++) G.rows.push(gNewRow());
  }

  // gLayout works out which columns are there (not taken out) and which are
  // shown (not hidden; the ones that tell the rows apart always are), and
  // where the first of them stand still when the table is scrolled sideways.
  function gLayout() {
    G.live = [];
    G.vc = [];
    G.cols.forEach((c, i) => {
      if (c.dropped) return;
      G.live.push(i);
      if (c.isKey || !G.pref.hidden.has(c.key)) G.vc.push(i);
    });
    G.lefts = [G_RH];
    while (G.lefts.length <= 3 && G.lefts.length <= G.vc.length && gColAt(G.lefts.length - 1).isKey) G.lefts.push(G.lefts[G.lefts.length - 1] + gColWidth(gColAt(G.lefts.length - 1)));
  }

  function gCounts() {
    const c = { rows: 0, cells: 0, added: 0, deleted: 0, moved: 0, bad: 0, clash: 0, cols: 0, unseen: 0 };
    const seen = new Set(G.vc);
    for (const r of G.rows) {
      if (gBlank(r)) continue;
      c.rows++;
      if (r.row === 0) c.added++;
      else if (r.del) {
        c.deleted++;
        if (r.clash) c.clash++;
      } else {
        if (!r.gone && G.moved.has(r.uid)) c.moved++;
        let any = false;
        for (const i of G.live) {
          if (r.cells[i] === r.base[i]) continue;
          c.cells++;
          any = true;
          if (i in r.theirs) {
            c.clash++;
            if (!seen.has(i)) c.unseen++;
          }
        }
        if (r.gone && any) c.clash++;
      }
      if (!r.del) {
        for (const k in r.bad) {
          if (!G.cols[k] || G.cols[k].dropped) continue;
          c.bad++;
          if (!seen.has(+k)) c.unseen++;
        }
      }
    }
    for (const col of G.cols) {
      if (col.added ? !col.dropped : col.dropped || col.was) c.cols++;
    }
    c.all = c.cells + c.added + c.deleted + c.moved + c.cols;
    return c;
  }

  // gMovedRows tells which rows of the book stand at another place than in
  // the book: all but the longest run of rows whose numbers still go up (the
  // fewest rows that have to move to get the order of the table).
  function gMovedRows() {
    const out = new Set(), seq = [];
    let sorted = true;
    for (const r of G.rows) {
      if (r.row === 0 || r.gone) continue;
      if (seq.length && r.row < seq[seq.length - 1].row) sorted = false;
      seq.push(r);
    }
    if (sorted) return out;
    const tails = [], prev = [];
    for (let i = 0; i < seq.length; i++) {
      let lo = 0, hi = tails.length;
      while (lo < hi) {
        const mid = (lo + hi) >> 1;
        if (seq[tails[mid]].row < seq[i].row) lo = mid + 1;
        else hi = mid;
      }
      prev[i] = lo > 0 ? tails[lo - 1] : -1;
      tails[lo] = i;
    }
    const stay = new Set();
    for (let i = tails[tails.length - 1]; i >= 0; i = prev[i]) stay.add(i);
    seq.forEach((r, i) => { if (!stay.has(i)) out.add(r.uid); });
    return out;
  }

  // gPart is the draft of this sheet: what was changed, with the values the
  // cells had when the table read them. A new row above a row of the book
  // is to go in there (before); the ones under the last row go to the end.
  // A row of the book that was moved goes to its place the same way (from).
  function gPart() {
    const p = { sheet: G.id, changed: [], added: [], deleted: [], columns: [] };
    for (const col of G.cols) {
      if (col.added) {
        if (!col.dropped) p.columns.push({ op: "add", title: col.title, to: "" });
      } else if (col.dropped) p.columns.push({ op: "drop", title: col.was || col.title, to: "" });
      else if (col.was) p.columns.push({ op: "rename", title: col.was, to: col.title });
    }
    const keyOf = (r) => {
      const k = {};
      G.cols.forEach((c, i) => { if (c.isKey) k[c.key] = r.base[i]; });
      return k;
    };
    let above = [];
    for (const r of G.rows) {
      if (r.row === 0) {
        if (gBlank(r)) continue;
        const cells = {};
        for (const i of G.live) if (r.cells[i] !== "") cells[G.cols[i].key] = r.cells[i];
        const a = { cells, before: 0, beforeKey: null, from: 0, fromKey: null };
        p.added.push(a);
        above.push(a);
        continue;
      }
      if (G.moved.has(r.uid)) {
        // A row of the book that stands at another place than in the book
        // goes there, like a new row; one that is deleted is deleted.
        if (!r.gone && !r.del) {
          const a = { cells: null, before: 0, beforeKey: null, from: r.row, fromKey: keyOf(r) };
          p.added.push(a);
          above.push(a);
        }
      } else if (!r.gone) {
        for (const a of above) {
          a.before = r.row;
          a.beforeKey = keyOf(r);
        }
        above = [];
      }
      if (r.del) {
        p.deleted.push({ row: r.row, key: keyOf(r), sum: r.sum });
      } else if (gDirty(r)) {
        const o = {}, n = {};
        for (const i of G.live) {
          if (r.cells[i] === r.base[i]) continue;
          o[G.cols[i].key] = r.base[i];
          n[G.cols[i].key] = r.cells[i];
        }
        p.changed.push({ row: r.row, key: keyOf(r), old: o, new: n });
      }
    }
    return p;
  }

  const gPartCount = (p) => p.changed.reduce((m, r) => m + Object.keys(r.new).length, 0) + p.added.length + p.deleted.length + p.columns.length;

  // ---- open, draft, save ----

  async function gLoad(id) {
    const v = await api().EditSheet(id);
    const pref = st.edit.prefs[v.id] || {};
    G = {
      id: v.id, v, cols: v.columns, rows: v.rows.map(gRowOf), live: [], vc: [], lefts: [G_RH],
      pref: { hidden: new Set(pref.hidden || []), widths: Object.assign({}, pref.widths || {}) },
      sel: { ar: 0, ac: 0, fr: 0, fc: 0 }, edit: null, list: null, undo: [], redo: [], show: false,
      filter: "", dev: "", colFilter: {}, hidden: null, sort: { ci: -1, dir: 1 }, rank: null,
      shown: G_ROWS, full: [], view: [], total: 0, moved: new Set(), tds: [], painted: [], clip: null,
      hadDraft: v.draft > 0, saveT: 0, savedAt: null, trouble: "", say: "", busy: false, scroll: [0, 0], tabC: null,
    };
    gLayout();
    gPad();
    gView();
    st.edit.find.range = null;
    st.edit.find.onlySel = false;
    const c = gCounts();
    if (c.all) G.say = `下書きを読み込みました（${c.all} 件）`;
    fxBuild();
  }

  // gLook notes how the table is looked at: the filters, the sort, the
  // rows drawn, the cursor and the scroll. gLookAgain puts it back on the
  // sheet read anew (a save, a reload, a discarded draft; spec 14.30.3).
  // Columns are told by their keys and the row of the cursor by the columns
  // that tell a row from the others, as the places may have moved.
  function gLook() {
    const keyOf = (ci) => (G.cols[ci] ? G.cols[ci].key : null);
    const rowKey = (vr) => {
      const r = G.view[vr] != null ? G.rows[G.view[vr]] : null;
      if (!r || gBlank(r)) return null;
      const k = G.cols.map((c, i) => (c.isKey ? r.cells[i] : null)).filter((x) => x != null);
      return k.length && k.some((x) => x !== "") ? JSON.stringify(k) : null;
    };
    const s = G.sel;
    return {
      id: G.id, filter: G.filter, device: G.dev, show: G.show, shown: G.shown,
      colFilter: Object.keys(G.colFilter).map((k) => [keyOf(+k), G.colFilter[k]]),
      sort: { key: keyOf(G.sort.ci), dir: G.sort.dir },
      sel: { ar: s.ar, fr: s.fr, ac: keyOf(G.vc[s.ac]), fc: keyOf(G.vc[s.fc]), one: s.ar === s.fr, row: rowKey(s.fr) },
      scroll: G.wrap && G.wrap.isConnected ? [G.wrap.scrollLeft, G.wrap.scrollTop] : G.scroll.slice(),
    };
  }

  function gLookAgain(k) {
    if (!k || !G || k.id !== G.id) return;
    const ciOf = (key) => (key == null ? -1 : G.cols.findIndex((c) => c.key === key && !c.dropped));
    G.filter = k.filter;
    G.dev = k.device && G.v.device >= 0 && G.rows.some((r) => r.cells[G.v.device] === k.device) ? k.device : "";
    G.show = k.show;
    G.shown = k.shown;
    G.colFilter = {};
    for (const [key, set] of k.colFilter) {
      const ci = ciOf(key);
      if (ci >= 0) G.colFilter[ci] = set;
    }
    const sc = ciOf(k.sort.key);
    G.sort = sc >= 0 ? { ci: sc, dir: k.sort.dir } : { ci: -1, dir: 1 };
    gRefilter();
    gResort();
    gView();
    const vcOf = (key) => Math.max(0, G.vc.indexOf(ciOf(key)));
    G.sel = { ar: k.sel.ar, ac: vcOf(k.sel.ac), fr: k.sel.fr, fc: vcOf(k.sel.fc) };
    if (k.sel.row) {
      const at = G.view.findIndex((ri) => {
        const r = G.rows[ri];
        return !gBlank(r) && JSON.stringify(G.cols.map((c, i) => (c.isKey ? r.cells[i] : null)).filter((x) => x != null)) === k.sel.row;
      });
      if (at >= 0) {
        if (k.sel.one) G.sel.ar = at;
        else G.sel.ar += at - G.sel.fr;
        G.sel.fr = at;
      }
    }
    gClamp();
    G.scroll = k.scroll;
  }

  // gReveal makes a row (by its place in G.rows) one of the rows that are
  // drawn, drawing more rows if it lies beyond them, and gives its place in
  // the view (-1 = a filter hides it).
  function gReveal(ri) {
    const vr = G.view.indexOf(ri);
    if (vr >= 0) return vr;
    const pos = G.full.indexOf(ri);
    if (pos < 0) return -1;
    let n = 0;
    for (let p = 0; p <= pos; p++) if (G.rows[G.full[p]].row !== 0) n++;
    G.shown = Math.ceil((n + 1) / G_ROWS) * G_ROWS;
    gView();
    return G.view.indexOf(ri);
  }

  // gJump puts the cursor on a cell of the sheet by its place in the book.
  function gJump(row, col) {
    const ci = G.cols.findIndex((c) => c.col === col && !c.dropped);
    const ri = G.rows.findIndex((r) => r.row === row && !r.gone);
    if (ri < 0) {
      G.say = `${row} 行目は、このシートにありません（Excel 側で行が動いたか、消えています）`;
      return;
    }
    // A cell a finding names is shown, whatever was hidden.
    if (ci >= 0 && G.vc.indexOf(ci) < 0) {
      G.pref.hidden.delete(G.cols[ci].key);
      gSavePref();
      gLayout();
    }
    const vr = gReveal(ri), c = Math.max(G.vc.indexOf(ci), 0);
    G.sel = { ar: vr, ac: c, fr: vr, fc: c };
    G.jumped = true;
  }

  // openEdit opens the page of the table: the sheet asked for (by its name in
  // the file or its internal name), or the one that was open, or the first.
  function openEdit(want) {
    gLeave().then(() => openEditNow(want));
  }

  function openEditNow(want) {
    // The screen the table is opened from, to go back to (spec 14.26.5).
    if (st.page !== "edit") {
      st.edit.from = st.page;
      // The device of the finding the table is opened for (the check after
      // the save is narrowed to it); none when it is opened another way.
      st.edit.forDevice = (want && want.device) || "";
      st.res.scope = "";
      st.mig.scope = "";
      st.edit.finding = null;
      st.edit.fx = null;
    }
    // The finding the table is opened for stays over it (spec 14.46.4), and
    // the cells of the findings are marked (spec 14.52).
    if (want && want.finding) {
      st.edit.finding = want.finding;
      fxStart(want.finding);
    }
    st.page = "edit";
    st.error = "";
    run("パラメータブックを読んでいます", async () => {
      const ed = st.edit;
      ed.list = await api().EditSheets();
      ed.prefs = await api().EditPrefs();
      if (st.home) st.home.draft = ed.list.draft;
      if (!ed.list.hasBook || !ed.list.sheets.length) {
        G = null;
        return;
      }
      const id = (want && want.sheet) || (G && G.id) || (ed.list.sheets.find((s) => !s.missing) || ed.list.sheets[0]).id;
      await gLoad(id);
      if (want && want.look) gLookAgain(want.look);
      if (want && want.row) {
        // The column of the finding, when it names one: an empty cell has
        // the place of its row (spec 14.52).
        const byKey = want.finding && want.finding.colKey ? G.cols.find((c) => c.key === want.finding.colKey && !c.dropped && c.col >= 0) : null;
        if (byKey) want.col = byKey.col;
        gJump(want.row, want.col);
        const ci = G.cols.findIndex((c) => c.col === want.col && !c.dropped);
        G.target = { row: want.row, ci };
      } else if (want && want.finding) gNarrowTo(want);
      // A draft kept from before may have put the cells right already: the
      // device of the finding is checked again at once (spec 14.52).
      const fx = st.edit.fx;
      if (fx && want && want.finding && ed.list.draft > 0 && want.finding.device) {
        fx.pending.add(want.finding.device);
        setTimeout(fxRecheck, 0);
      }
    });
  }

  // gNarrowTo shows the rows of a finding that names no cell (spec
  // 14.46.4): its device, the values of its key, the cursor on its column.
  function gNarrowTo(want) {
    const f = want.finding;
    if (want.device && G.v.device >= 0 && G.rows.some((r) => r.cells[G.v.device] === want.device)) G.dev = want.device;
    G.filter = (f.keys || []).filter((k) => !/\s/.test(k)).join(" ");
    gRefilter();
    gView();
    const ci = f.colKey ? G.cols.findIndex((c) => c.key === f.colKey && !c.dropped) : -1;
    const c = Math.max(G.vc.indexOf(ci), 0);
    G.sel = { ar: 0, ac: c, fr: 0, fc: c };
    if (G.view.length === 1 && ci >= 0) G.target = { row: G.rows[G.view[0]].row, ci };
    gClamp();
  }

  // openEditFor opens the table for a finding: at its cell, or at its table
  // narrowed to its row, or the table that was open (spec 14.46.4).
  function openEditFor(f) {
    if (f.at) return openEditAt(f.at, f.device, f);
    if (st.page !== "edit") st.edit.back = st.page;
    const known = f.sheet && st.edit.list ? st.edit.list.sheets.some((x) => x.id === f.sheet && !x.missing) : !!f.sheet;
    openEdit({ sheet: known ? f.sheet : null, device: f.device || "", finding: f });
  }

  // openEditAt opens the table at a cell a finding names ("シート!C5").
  function openEditAt(at, device, finding) {
    // The save goes back to the screen of the finding (spec 14.18.7).
    if (st.page !== "edit") st.edit.back = st.page;
    const i = at.lastIndexOf("!");
    const want = { sheet: i < 0 ? at : at.slice(0, i), row: 0, col: 0, device: device || "", finding: finding || null };
    const m = i < 0 ? null : /^([A-Z]+)(\d+)$/.exec(at.slice(i + 1));
    if (m) {
      want.row = +m[2];
      want.col = [...m[1]].reduce((n, ch) => n * 26 + ch.charCodeAt(0) - 64, 0) - 1;
    }
    openEdit(want);
  }

  function gScheduleSave() {
    clearTimeout(G.saveT);
    const g = G;
    G.saveT = setTimeout(() => gSaveDraft(g), 200);
  }

  // gSaveDraft writes the draft of the sheet. A draft that cannot be written
  // is told in the status line until one is.
  async function gSaveDraft(g) {
    g = g || G;
    if (!g) return;
    clearTimeout(g.saveT);
    g.saveT = 0;
    const part = gPartOf(g);
    const n = part.changed.length + part.added.length + part.deleted.length + part.columns.length;
    if (!n && !g.hadDraft) return;
    try {
      const all = await api().EditDraft(part);
      g.hadDraft = n > 0;
      g.trouble = "";
      g.savedAt = new Date();
      if (st.home) st.home.draft = all;
      if (st.edit.list) {
        st.edit.list.draft = all;
        const e = st.edit.list.sheets.find((x) => x.id === g.id);
        if (e) e.draft = gPartCount(part);
      }
    } catch (e) {
      g.trouble = "下書きを保存できません: " + errText(e);
    }
    if (g === G) gStatus();
  }

  function gPartOf(g) {
    const keep = G;
    G = g;
    try {
      return gPart();
    } finally {
      G = keep;
    }
  }

  // gLeave keeps what is being typed and writes the draft, before the table
  // goes out of sight.
  function gLeave() {
    if (!G) return Promise.resolve();
    gCommitEdit();
    gCloseList();
    gCloseMenus();
    return gSaveDraft(G);
  }

  // gSwitch opens another sheet. then, if given, runs once the sheet is
  // read and before it is drawn.
  async function gSwitch(id, then) {
    await gLeave();
    await run("シートを読んでいます", async () => {
      await gLoad(id);
      if (then) then();
    });
  }

  async function gReload() {
    await gLeave();
    openEdit({ sheet: G ? G.id : "", look: G ? gLook() : null });
  }

  async function gDiscard() {
    if (!G || G.busy) return;
    gCommitEdit();
    const c = gCounts();
    if (!c.all && !G.hadDraft) {
      gSay("捨てる変更はありません");
      return;
    }
    if (!(await ask("下書きを捨てる", `シート「${G.v.name}」の保存していない変更（${c.all} 件）をすべて取り消し、パラメータブックの今の値に戻します。捨てますか。`, "捨てる", true))) return;
    clearTimeout(G.saveT);
    const id = G.id, look = gLook();
    run("下書きを捨てています", async () => {
      const all = await api().EditDiscard(id);
      if (st.home) st.home.draft = all;
      st.edit.list = await api().EditSheets();
      await gLoad(id);
      gLookAgain(look);
      G.say = "下書きを捨てました";
    });
  }

  async function gClose() {
    if (!G) {
      go("home");
      return;
    }
    await gLeave();
    const n = st.edit.list ? st.edit.list.draft : gCounts().all;
    if (n) {
      const c = await dialog("表の編集を終える",
        h("p", null, `保存していない変更が ${n} 件あります。下書きは残しておき、あとで「表の編集」から続けられます。「生成とチェック」などは、保存済みのパラメータブックで動きます。下書きを残して閉じますか。`),
        [{ id: "cancel", label: "キャンセル" }, { id: "discard", label: "下書きを捨てて閉じる" }, { id: "keep", label: "下書きを残して閉じる", cls: "primary" }]);
      if (c !== "keep" && c !== "discard") return;
      if (c === "discard") {
        try {
          await api().EditDiscard("");
        } catch (e) {
          fail(errText(e));
          return;
        }
      }
    }
    const back = st.edit.back || st.edit.from;
    G = null;
    st.edit = newEdit();
    // Back to the screen the table was opened from (spec 14.18.7, 14.26.5).
    go(back && back !== "edit" && back !== "cases" ? back : "home");
  }

  // gSave writes the draft of every sheet into the book. A change that meets
  // one made in Excel since is asked about first.
  async function gSave() {
    if (!G || G.busy) return;
    await gLeave();
    const n = st.edit.list ? st.edit.list.draft : gCounts().all;
    if (!n) {
      gSay("保存する変更はありません");
      return "none";
    }
    // The save writes at once: it stops only where it cannot (spec 14.22.3).
    const id = G.id, look = gLook();
    st.edit.msg = "";
    const res = await saveBook("表の変更を保存しています");
    if (!res) return ""; // what went wrong is shown; the draft stays
    let done = "";
    await run("パラメータブックを読み直しています", async () => {
      st.edit.msg = res.message || "";
      st.edit.detail = res.detail || null;
      st.edit.redo = res.redo && res.redo.length ? res.redo : null;
      st.edit.list = await api().EditSheets();
      if (st.home) st.home = await api().Home();
      await gLoad(id);
      gLookAgain(look);
      done = "saved";
    });
    return done;
  }

  // saveBook writes the draft of the table editor into the book. A change
  // that meets one made in Excel since is asked about in place (spec
  // 14.22.3). It gives what EditSave told, or null when nothing was written.
  async function saveBook(label) {
    const choice = {};
    for (;;) {
      let res = null;
      await run(label, async () => { res = await api().EditSave(choice); });
      if (!res) return null;
      const open = res.conflicts.filter((c) => !(c.id in choice));
      if (!res.saved && open.length) {
        const picked = await gResolve(open);
        if (!picked) return null;
        Object.assign(choice, picked);
        continue;
      }
      if (!res.saved) {
        toast(res.message || "保存する変更はありません");
        return null;
      }
      return res;
    }
  }


  // gSaveCheck saves the draft and runs "check only" at once, then shows
  // the findings left (spec 14.12.3).
  async function gSaveCheck() {
    if (!G || G.busy) return;
    const saved = await gSave();
    if (!saved) return;
    await gCheckNow();
  }

  // gCheckNow runs "check only" and shows the findings left, for the device
  // the table was opened for.
  async function gCheckNow() {
    const from = st.edit.forDevice || "";
    st.edit.back = "";
    const rs = st.res;
    await run("チェックしています", async () => {
      const v = await api().Check();
      newResult();
      showResult(v);
      rs.tab = "findings";
      rs.state = "todo";
      rs.sev = "";
      rs.device = from && rs.view.devices.some((d) => d.host === from) ? from : "";
      G = null;
      st.page = "result";
    }, true, "台");
  }

  // mapSheetNote tells, over a sheet of the mapping in a migration case,
  // which columns to write and where the save goes on to (spec 14.18.3).
  function mapSheetNote() {
    const migration = !st.cas || st.cas.kind !== "新規";
    if (!G || !migration || (G.id !== "@devices" && G.id !== "@ifs")) return null;
    const back = button("新旧対照表へ戻る", () => go("mapping"), { class: "link", id: "g-to-mapping" });
    // One line and its ⓘ: the table below takes the rest of the window
    // (spec 14.28.1).
    return G.id === "@devices"
      ? h("div", { class: "box info row g-map-note", id: "g-map-note" }, "色の付いた見出しの 3 列（新ホスト名・新メーカー・新機種）を書いて「保存」を押します。",
        tip(`▼ の一覧は、列の中の複数のセルを選んでから選ぶと、まとめて入ります。新機種を選ぶと、空の新メーカーも埋まります。新ホスト名が空 = 未決、- = 持っていかない機器です。保存すると、新旧対照表の「${partLabel("ifs")}」へ進みます。`), back)
      : h("div", { class: "box info row g-map-note", id: "g-map-note" }, "色の付いた見出しの「新 IF 名」を書いて「保存」を押します。",
        tip("新 IF 名は ▼（スペースか F4）で、新機種のポートから選べます（ほかの旧 IF に割り当て済みのものには印が出ます。一覧にない名前も打てます）。「旧 IF の設定」を見て、設定のある IF から割り当ててください。\n"
          + "・新 IF 名が空 = 未決。- = 新しい機器に持っていかない\n"
          + "・旧の VLAN の IF を新しい機器の VLAN の IF にしたとき、その VLAN に入れる物理ポートは、旧のアクセスポート（旧 IF の設定に「アクセス VLAN」）を新しい物理ポートに結ぶと決まります。旧にないポートを入れるときは、VLAN の IF の行の「足すポート」に書きます\n"
          + `・上の「すべて（新ホスト名）」で機器を 1 台に絞って保存すると、ここに残って「次の機器へ」が出ます。絞らずに保存すると、新旧対照表の「${partLabel("open")}」へ進みます`),
        button("設定のない旧 IF を「-」にする", gIfsDropBare, { id: "g-ifs-bare", title: "未決で設定のない旧 IF の行に - を入れます（下書き）" }),
        back);
  }

  // The bulk steps of 新旧対照表（ポート） (spec 14.19.9). They change the draft
  // of the table only; the save writes them.
  function gIfsCols() {
    const k = (key) => G.cols.findIndex((x) => x.key === key);
    return { host: k("new_host"), old: k("old_if"), now: k("now"), neu: k("new_if") };
  }

  // gIfsRows are the rows the steps go over: the selected ones when more than
  // one row is selected, else all, in the order of the table.
  function gIfsRows() {
    const g = gRange(), out = [];
    if (g.r1 > g.r0) {
      for (let r = g.r0; r <= g.r1; r++) out.push(gRowAt(r));
    } else {
      // Every row the filters leave (G.full), not only the rows drawn: a
      // long sheet is drawn a part at a time (spec 14.30.2).
      for (const ri of G.full) out.push(G.rows[ri]);
    }
    return out.filter((r) => r && !r.del && !gBlank(r));
  }

  async function gIfsDropBare() {
    const c = gIfsCols();
    if (c.neu < 0 || c.now < 0) return;
    // Which old interfaces have no settings is asked of the tool (spec 14.30.7).
    let facts = null;
    try {
      facts = await api().LinkFacts();
    } catch (e) {
      fail(errText(e));
      return;
    }
    let n = 0;
    gMutate((ops) => {
      for (const r of gIfsRows()) {
        if ((r.cells[c.neu] || "").trim() || !nowBare(facts, r)) continue;
        if (ops.set(r, c.neu, "-")) n++;
      }
    });
    gSay(n ? `設定のない旧 IF ${n} 行に - を入れました（保存すると書きます）` : "設定のない旧 IF で、未決の行はありませんでした");
  }

  // gSaveGo saves the draft. In a migration case, a save made on a sheet of
  // the mapping goes on to the next part of the mapping screen (spec
  // 14.17.3): 新旧対照表（ポート） after 新旧対照表（機器）, 確かめて書く after it.
  async function gSaveGo() {
    const id = G && G.id, dev = G && G.dev;
    const saved = await gSave();
    if (saved !== "saved") return;
    const migration = !st.cas || st.cas.kind !== "新規";
    // One device picked: the table stays, with the next device to go on to
    // (spec 14.22.8).
    if (migration && dev && (id === "@devices" || id === "@ifs")) {
      st.edit.next = gNextDevice(dev);
      render();
      return;
    }
    if (!migration || (id !== "@devices" && id !== "@ifs")) {
      // Opened from a finding: back to it, checked again (spec 14.18.7).
      const back = st.edit.back;
      if (back === "result") await gCheckNow();
      else if (back && back !== "edit") { st.edit.back = ""; go(back); }
      return;
    }
    const msg = st.edit.msg, detail = st.edit.detail;
    const redo = id === "@devices" && st.edit.redo ? st.edit.redo : null;
    G = null;
    st.edit = newEdit();
    const mp = st.map;
    mp.tab = id === "@devices" ? "ifs" : "open";
    mp.redo = null;
    if (redo) {
      const picked = {};
      for (const x of redo) picked[x] = true;
      mp.redo = { picked, view: null };
    }
    st.hint = "";
    st.page = "mapping";
    st.mig = newMig();
    await run("新旧対照表を読み直しています", async () => {
      mp.view = await api().Mapping();
      st.mig.msg = msg;
      st.mig.detail = detail;
    }, true);
  }

  // gNextDevice is the next device of the device list of the table after
  // the one given that has something left: an empty new interface name on
  // 新旧対照表（ポート）, an empty new host name on 新旧対照表（機器）.
  function gNextDevice(after) {
    if (!G || G.v.device < 0) return null;
    const col = G.cols.findIndex((c) => c.key === (G.id === "@ifs" ? "new_if" : "new_host"));
    const left = {}, order = [];
    for (const r of G.rows) {
      if (r.row === 0 || r.del) continue;
      const d = r.cells[G.v.device];
      if (!d) continue;
      if (!(d in left)) { left[d] = 0; order.push(d); }
      if (col >= 0 && !(r.cells[col] || "").trim()) left[d]++;
    }
    order.sort();
    const i = order.indexOf(after);
    const next = order.slice(i + 1).concat(order.slice(0, Math.max(i, 0))).find((d) => left[d] > 0);
    return next ? { host: next, left: left[next] } : { host: "", left: 0 };
  }

  // gGoDevice narrows the table to one device.
  function gGoDevice(dev) {
    st.edit.next = null;
    st.edit.msg = "";
    gCommitEdit();
    G.dev = dev;
    G.shown = G_ROWS;
    gRefilter();
    gView();
    G.sel = { ar: 0, ac: G.sel.fc, fr: 0, fc: G.sel.fc };
    render();
  }

  // gDraftCheck checks the book with the draft put in, without writing it
  // (spec 14.12.3).
  async function gDraftCheck() {
    if (!G || G.busy) return;
    await gLeave();
    const rs = st.res;
    await run("下書きでチェックしています", async () => {
      const v = await api().DraftCheck();
      newResult();
      showResult(v);
      rs.tab = "findings";
      rs.state = "todo";
      rs.device = "";
      G = null;
      st.page = "result";
    }, true, "台");
  }

  // gResolve asks which side stays for each change that meets one made in
  // Excel. It gives id → "mine" | "theirs", or null if the user gave up.
  function gResolve(list) {
    const picks = {};
    const cards = list.map((c) => {
      const what = { cell: "Excel 側で、同じセルが変わっています", gone: "Excel 側で、この行が消えたか、行を見分ける列が変わっています", deleted: "この表で消した行が、Excel 側で変わっています", sheet: "このシートは、もうパラメータブックにありません" }[c.kind];
      const mine = { cell: "この画面の値で上書きする", gone: "この画面の値で行を足す", deleted: "消す" }[c.kind];
      const theirs = { cell: "Excel の値を残す（この編集を捨てる）", gone: "編集を捨てる", deleted: "消さない", sheet: "このシートの編集を捨てる" }[c.kind];
      // Neither is chosen at first (spec 14.30.5): a sheet that is gone has
      // one answer only.
      picks[c.id] = mine ? "" : "theirs";
      const radio = (v, label) => {
        const el = h("input", { type: "radio", name: "gc-" + c.id, checked: picks[c.id] === v, onchange: () => { picks[c.id] = v; check(); } });
        el.dataset.pick = v;
        return h("label", { class: "g-pick" }, el, " " + label);
      };
      return h("div", { class: "card g-conflict" },
        h("div", null, h("b", null, [c.sheet, c.row ? `${c.row} 行目` : "", c.label].filter(Boolean).join(" / ")), " ", h("span", { class: "dim small" }, what)),
        c.kind === "cell" ? h("table", null,
          h("thead", null, h("tr", null, ["列", "開いたときの値", "Excel の今の値", "この画面で書いた値"].map((x) => h("th", null, x)))),
          h("tbody", null, h("tr", null, [c.column, c.old, c.theirs, c.mine].map((x) => h("td", null, x || "（空）"))))) : null,
        c.kind === "gone" && c.mine ? h("p", { class: "small" }, "この画面で直した値: " + c.mine) : null,
        mine ? radio("mine", mine) : null,
        radio("theirs", theirs));
    });
    const all = (v) => () => {
      for (const c of list) if (v === "theirs" || c.kind !== "sheet") picks[c.id] = v;
      body.querySelectorAll("input[type=radio]").forEach((el) => { el.checked = picks[el.name.slice(3)] === el.dataset.pick; });
      check();
    };
    // The save waits until every clash has an answer.
    const check = () => {
      const ok = document.querySelector(".g-dialog button[data-id=ok]");
      if (ok) ok.disabled = list.some((c) => !picks[c.id]);
    };
    setTimeout(check, 0);
    const body = h("div", null,
      lead("表を開いてから、パラメータブックが Excel などで変わりました。どちらを残すかを選んでください（選ぶまで、ブックには何も書きません）。", "dim"),
      list.length > 1 ? h("div", { class: "row" }, button("すべて、この画面の値にする", all("mine"), { class: "link" }), button("すべて、Excel の値を残す", all("theirs"), { class: "link" })) : null,
      h("div", { class: "g-conflicts" }, cards));
    return dialog(`Excel 側の変更とのぶつかり（${list.length} 件）`, body, [{ id: "cancel", label: "キャンセル" }, { id: "ok", label: "選んだ方で保存", cls: "primary" }])
      .then((c) => (c === "ok" ? picks : null));
  }

  // ---- what is shown ----

  // gLabel is what a value shows as: a secret is masked until it is asked for.
  const gLabel = (col, v) => (v && col.secret && !G.show ? "●●●●" : v || "");

  // gShow is how a value shows in the table.
  function gShow(col, v) {
    if (!v) return "";
    if (col.secret) return G.show ? v : "●●●●";
    return v.indexOf("\n") < 0 ? v : v.replace(/\r?\n/g, " ⏎ ");
  }

  // The filters (the words, the device, the values picked for a column) are
  // applied once, as Excel does: a row that is edited or added afterwards
  // stays in sight until the filter changes.
  function gRefilter() {
    const words = G.filter.toLowerCase().split(/\s+/).filter(Boolean);
    const byCol = Object.keys(G.colFilter).map((k) => [+k, G.colFilter[k]]).filter(([ci]) => G.cols[ci] && !G.cols[ci].dropped);
    if (!words.length && !G.dev && !byCol.length) {
      G.hidden = null;
      return;
    }
    G.hidden = new Set();
    for (const r of G.rows) {
      if (r.row === 0) continue;
      let ok = !G.dev || (G.v.device >= 0 && r.cells[G.v.device] === G.dev);
      if (ok && words.length) {
        const all = G.vc.map((i) => gShow(G.cols[i], r.cells[i])).join("\n").toLowerCase();
        ok = words.every((w) => all.includes(w));
      }
      if (ok && byCol.length) ok = byCol.every(([ci, set]) => set.has(gLabel(G.cols[ci], r.cells[ci])));
      if (!ok) G.hidden.add(r.uid);
    }
  }

  const gFiltered = () => !!(G.filter.trim() || G.dev || Object.keys(G.colFilter).length);

  // gResort fixes the order of the rows by the column that is sorted by. As
  // with the filter, a row that is edited afterwards stays where it is, and
  // the rows that are filled in later follow in the order of the table. Only
  // what is seen changes: the rows of the book stay in their order.
  function gResort() {
    G.rank = null;
    if (!gSorted() || !G.cols[G.sort.ci] || G.cols[G.sort.ci].dropped) {
      G.sort = { ci: -1, dir: 1 };
      return;
    }
    const ci = G.sort.ci, col = G.cols[ci], dir = G.sort.dir;
    const order = [];
    G.rows.forEach((r, i) => { if (!gBlank(r)) order.push(i); });
    order.sort((a, b) => dir * gSorter.compare(gLabel(col, G.rows[a].cells[ci]), gLabel(col, G.rows[b].cells[ci])) || a - b);
    G.rank = new Map(order.map((i, n) => [G.rows[i].uid, n]));
  }

  // gView lists the rows that are drawn (by their place in G.rows): the ones
  // the filter leaves, in the order of the sheet or of the sort, the rows of
  // the book up to the number drawn at once. G.full is the same without that
  // limit (a search looks there).
  function gView() {
    G.moved = gMovedRows();
    const idx = [];
    G.rows.forEach((r, i) => { if (r.row === 0 || !G.hidden || !G.hidden.has(r.uid)) idx.push(i); });
    if (G.rank) {
      const big = G.rank.size, at = new Map();
      for (const i of idx) {
        const r = G.rows[i], x = G.rank.get(r.uid);
        at.set(i, gBlank(r) ? Infinity : x !== undefined ? x : big + i);
      }
      idx.sort((a, b) => (at.get(a) === at.get(b) ? a - b : at.get(a) - at.get(b)));
    }
    G.full = idx;
    let last = -1, total = 0;
    idx.forEach((i, p) => {
      if (G.rows[i].row === 0) return;
      last = p;
      total++;
    });
    G.total = total;
    if (total <= G.shown) {
      G.view = idx;
      return;
    }
    // Beyond the limit only the rows under the last row of the book are
    // drawn: the new ones, and the empty ones to type into.
    const out = [];
    let n = 0;
    idx.forEach((i, p) => {
      if (G.rows[i].row !== 0) n++;
      if (n <= G.shown || p > last) out.push(i);
    });
    G.view = out;
  }

  const gRowAt = (vr) => G.rows[G.view[vr]];

  // gKeepSel runs fn, which may change which rows and columns are shown and
  // in what order, and brings the selection along: the cursor follows its
  // row and its column. A range stays one only while it covers the same rows
  // in the same order; otherwise it folds to one cell (after a sort the two
  // ends lie far apart, with rows between them nobody selected).
  function gKeepSel(fn) {
    const s = G.sel;
    const uidAt = (r) => (G.view[r] != null && G.rows[G.view[r]] ? G.rows[G.view[r]].uid : null);
    const ua = uidAt(s.ar), uf = uidAt(s.fr), ka = G.vc[s.ac], kf = G.vc[s.fc];
    const lo = Math.min(s.ar, s.fr), hi = Math.max(s.ar, s.fr);
    const between = G.view.slice(lo, hi + 1).map((i) => G.rows[i].uid);
    fn();
    const at = (uid) => (uid == null ? -1 : G.view.findIndex((i) => G.rows[i].uid === uid));
    const na = at(ua), nf = at(uf);
    const nlo = Math.min(na, nf), nhi = Math.max(na, nf);
    const same = na >= 0 && nf >= 0 && nhi - nlo === hi - lo && G.view.slice(nlo, nhi + 1).every((i, k) => G.rows[i].uid === between[k]);
    if (same) {
      s.ar = na;
      s.fr = nf;
    } else if (na >= 0) s.ar = s.fr = na;
    else if (nf >= 0) s.ar = s.fr = nf;
    else s.fr = s.ar;
    const nac = ka == null ? -1 : G.vc.indexOf(ka), nfc = kf == null ? -1 : G.vc.indexOf(kf);
    if (nac >= 0 && nfc >= 0) {
      s.ac = nac;
      s.fc = nfc;
    } else if (nac >= 0) s.ac = s.fc = nac;
    else if (nfc >= 0) s.ac = s.fc = nfc;
    gClamp();
  }

  // gRedrawAll draws the table anew after the columns, the sort or a filter
  // changed. The frame is made again, its scroll offset is kept.
  function gRedrawAll() {
    gCloseMenus();
    gKeepSel(() => {
      gLayout();
      gRefilter();
      gView();
    });
    render();
  }

  function gColWidth(c) {
    if (G.pref.widths[c.key]) return G.pref.widths[c.key];
    const byType = { ip4: 130, ip6: 220, cidr4: 150, cidr6: 240, net4: 150, net6: 240, bool: 80, int: 90, text: 220 };
    const title = [...c.title].reduce((n, ch) => n + (ch.charCodeAt(0) > 255 ? 14 : 8), 46);
    return Math.min(280, Math.max(byType[c.type] || (c.free ? 160 : 120), title));
  }

  // TYPE_WORDS say the type of a column in words (spec 14.23.2).
  const TYPE_WORDS = {
    string: "文字", text: "文字（複数行も可）", ip: "IP アドレス", int: "整数", bool: "有効か無効（true / false）", enum: "決まった値から選ぶ", ref: "ほかの表にある名前",
    ifname: "IF 名", ipv4: "IPv4 アドレス", ipv6: "IPv6 アドレス", ipv4_prefix: "IPv4 のアドレスとマスク長（例 192.0.2.1/24）",
    ipv6_prefix: "IPv6 のアドレスとプレフィックス長", prefix: "ネットワーク（例 192.0.2.0/24）", mac: "MAC アドレス", secret: "秘密の値（パスワード・鍵）",
  };

  // HEAD_TIPS tell what the headings of the lists of the screens are (spec
  // 14.23.2).
  const HEAD_TIPS = {
    "ブックの行": "パラメータブックのシートの行番号",
    "旧ホスト名": "旧機器のホスト名（旧コンフィグから取り込んだ名前）",
    "旧メーカー": "旧コンフィグを読んだメーカーパック。表示のための列です",
    "新ホスト名": "新しい機器のホスト名。空 = まだ決めていない、- = 持っていかない",
    "新メーカー": "新しい機器のメーカー（メーカーパック）",
    "新機種": "新しい機器の機種。選ぶと、新旧対照表（ポート）の案が機種のポートから入ります",
    "備考": "人が書くメモ。持っていかない機器は、その理由",
    "旧 IF 名": "旧機器の IF の名前",
    "旧 IF の設定": "旧コンフィグでの、その IF の設定（説明・アドレス・VLAN・スイッチポート・その IF を使っている設定）。ツールが取り込むたびに書き直します",
    "新 IF 名": "新しい機器の IF の名前。空・（未決） = まだ決めていない、- = 新しい機器に持っていかない",
    "案の根拠": "ツールが新 IF 名の案を入れた理由。人が直すと空になります",
    "足すポート": "VLAN の IF の行に書く、旧にない新しい物理ポート（その VLAN のアクセスポートとして足します）",
    "チェック": "チェックの ID（V- 値・X- 機器の間・G- 生成・M- 移行・S- 資料・L- 検証機のログ・R- 投入後の確認）。使い方の「チェックと承認」に一覧があります",
    "重大度": "エラー（直すか承認が要る）・警告（確かめて承認）・情報（承認は要らない）",
    "状態": "未承認・承認済み・要修正（承認できない）など",
    "機器": "その行の機器のホスト名",
    "表": "設計データの表（パラメータブックのシート）",
    "行": "表の中の行（行を見分ける値）",
    "列": "表の列",
    "内容": "指摘の内容。行を押すと、直し方と根拠が出ます",
    "パック": "その機器のメーカーパック",
    "未承認のエラー": "直すか承認するまで残るエラーの数",
    "未承認の警告": "確かめて承認するまで残る警告の数",
    "承認済み": "承認した指摘の数",
    "情報": "知らせるだけの指摘の数（承認は要りません）",
    "コンフィグ": "生成したコンフィグのファイル",
    "判定": "読めなかった行に付けた判定（追加コンフィグで書く・要らない・保留・未判定）",
    "まとまりの行": "読めなかった行の、値を <n> などに伏せた文面。同じ文面の行を 1 つのまとまりにしています",
    "親の行": "その行が入っている上の階層の行（interface など）",
    "台数": "その形の行がある機器の数",
    "行数": "行の数",
    "ID": "まとまりを見分ける ID",
  };

  // The tip of a heading, shown at once (spec 14.23.2): the title of the
  // browser waits a second and is easily missed.
  let tipEl = null, tipOn = null;
  function tipShow(e) {
    const t = e.target.closest && e.target.closest("[data-tip]");
    if (t === tipOn) return;
    tipOn = t;
    if (!t || !t.dataset.tip) { if (tipEl) tipEl.hidden = true; return; }
    if (!tipEl) { tipEl = h("div", { id: "tip", hidden: true }); document.body.appendChild(tipEl); }
    tipEl.textContent = t.dataset.tip;
    tipEl.hidden = false;
    const r = zBox(t);
    const w = tipEl.offsetWidth, hh = tipEl.offsetHeight;
    tipEl.style.left = Math.max(4, Math.min(r.left, zLen(window.innerWidth) - w - 8)) + "px";
    tipEl.style.top = (r.bottom + 6 + hh > zLen(window.innerHeight) ? r.top - hh - 6 : r.bottom + 6) + "px";
  }
  document.addEventListener("mouseover", tipShow);
  // The ⓘ shows its explanation with the focus too (Tab), until the focus
  // leaves it or Esc is pressed (spec 14.30.3).
  const tipHide = () => { tipOn = null; if (tipEl) tipEl.hidden = true; };
  document.addEventListener("focusin", (e) => { if (e.target instanceof Element && e.target.classList.contains("tip")) tipShow(e); });
  document.addEventListener("focusout", (e) => { if (e.target === tipOn) tipHide(); });
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && tipEl && !tipEl.hidden) tipHide(); }, true);
  document.addEventListener("mousedown", () => { tipOn = null; if (tipEl) tipEl.hidden = true; }, true);
  document.addEventListener("scroll", () => { tipOn = null; if (tipEl) tipEl.hidden = true; }, true);
  document.addEventListener("scroll", (e) => { if (e.target && e.target.id !== "g-wrap" && $("fx-balloon")) fxStick(); }, true);
  window.addEventListener("resize", () => { if ($("fx-balloon")) fxStick(); });

  function gColTip(c) {
    const parts = [c.title];
    if (c.added) parts.push("足した自由列です。保存すると、シートの右端に見出しを足します");
    else if (c.free) parts.push("定義にない列（自由列）");
    else if (c.type) parts.push("書くもの: " + (TYPE_WORDS[c.type] || c.type) + (c.list ? "（カンマで区切って複数）" : ""));
    if (c.choices && c.choices.length && c.choices.length <= 12) parts.push("選べる値: " + c.choices.join("・"));
    if (c.isKey) parts.push("行を見分ける列です");
    if (c.required) parts.push("必ず書く列です");
    if (c.was) parts.push(`保存すると、見出しを「${c.was}」から変えます`);
    if (c.mark === "write") parts.push("書く列です");
    if (c.mark === "shown") parts.push("表示のための列です（書き換えても、ツールの動きは変わりません）");
    if (c.mark === "tool") parts.push("ツールが書く列です");
    if (c.note) parts.push(c.note);
    if (c.secret) parts.push("秘密の値（伏せて出します）");
    if (c.col < 0 && !c.added) parts.push("シートにない列です。値を入れて保存すると、シートの右端に見出しを足します");
    return parts.join("\n");
  }

  // gSavePref keeps the hidden columns and the widths of this sheet with the
  // settings of the user (not in the case).
  function gSavePref() {
    const pref = { hidden: [...G.pref.hidden], widths: Object.assign({}, G.pref.widths) };
    st.edit.prefs[G.id] = pref;
    api().EditPref(G.id, pref).catch(() => {});
  }

  function gRowEl(vr) {
    const r = gRowAt(vr);
    const blank = gBlank(r);
    const dirty = !blank && gDirty(r);
    const moved = !blank && r.row !== 0 && !r.del && !r.gone && G.moved.has(r.uid);
    const mark = blank ? "" : r.row === 0 ? "新" : r.del ? "×" : r.gone ? "？" : moved ? "↕" : dirty ? "●" : "";
    const tip = blank ? "" : r.row === 0 ? "新しい行（まだ保存していません。保存すると、この位置に入ります。表の下の行は、シートの末尾に入ります）"
      : r.del ? (r.clash ? "消す行（Excel 側で変わっています。保存のときに選べます）" : "消す行（保存するまで、パラメータブックには残っています）")
        : r.gone ? "Excel 側で消えたか、行を見分ける列が変わった行です（保存のときに選べます）"
          : moved ? "動かした行（保存すると、シートのこの位置へ動きます。行番号は、今のブックの行番号です）" : dirty ? "直した行（まだ保存していません）" : "";
    const th = h("th", { class: "g-rh", title: tip || null, "data-r": String(vr) }, mark ? h("span", { class: cls("g-mark", r.row === 0 && "new") }, mark) : null, r.row ? String(r.row) : "");
    const tr = h("tr", { class: cls(blank && "g-blank", r.row === 0 && !blank && "g-new", r.del && "g-del", (r.gone || (r.del && r.clash)) && "g-conf") || null }, th);
    for (let c = 0; c < G.vc.length; c++) {
      const ci = G.vc[c], col = G.cols[ci];
      const v = r.cells[ci];
      const bad = !r.del && r.bad[ci];
      const conf = !r.del && v !== r.base[ci] && ci in r.theirs;
      const ro = r.formula.has(ci);
      const td = document.createElement("td");
      const tgt = G.target && r.row === G.target.row && ci === G.target.ci;
      const fm = G.fx && G.fx.size ? G.fx.get(r.uid + "|" + ci) : null;
      const k = cls(c < G.lefts.length - 1 && "g-stick", !blank && v !== r.base[ci] && "chg", bad && "err", conf && "conf", ro && "ro", tgt && "g-target", fm && "fx-" + fm.state);
      if (k) td.className = k;
      if (c < G.lefts.length - 1) td.style.left = G.lefts[c] + "px";
      const title = bad || (fm ? (fm.state === "fixed" ? "直りました: " : "指摘: ") + fm.f.message : "") || (conf ? "Excel 側で変わっています（今の値: " + (col.secret ? "***" : r.theirs[ci] || "空") + "）。保存のときに、どちらを残すかを選べます" : ro ? "式の入ったセルです（この表では直せません）" : "");
      if (title) td.title = title;
      td.dataset.r = vr;
      td.dataset.c = c;
      td.textContent = gShow(col, v);
      tr.appendChild(td);
    }
    return tr;
  }

  function gRenderBody() {
    const body = $("g-body");
    if (!body) return;
    body.textContent = "";
    const frag = document.createDocumentFragment();
    for (let vr = 0; vr < G.view.length; vr++) frag.appendChild(gRowEl(vr));
    body.appendChild(frag);
    G.tds = [...body.rows].map((tr) => [...tr.cells].slice(1));
    G.painted = [];
    gPaintSel();
    gStatus();
  }

  // gRedraw draws some rows again (by their place in the view).
  function gRedraw(list) {
    const body = $("g-body");
    if (!body) return;
    for (const vr of new Set(list)) {
      if (vr < 0 || vr >= G.view.length || !body.rows[vr]) continue;
      const tr = gRowEl(vr);
      body.replaceChild(tr, body.rows[vr]);
      G.tds[vr] = [...tr.cells].slice(1);
    }
    G.painted = [];
    gPaintSel();
    gStatus();
  }

  function gSay(text) {
    G.say = text;
    gStatus();
  }

  function gStatus() {
    const el = $("g-status");
    if (!el || !G) return;
    const c = gCounts();
    const parts = [`全 ${c.rows} 行`];
    if (c.cells) parts.push(`変えた ${c.cells} セル`);
    if (c.added) parts.push(`足した ${c.added} 行`);
    if (c.deleted) parts.push(`消す ${c.deleted} 行`);
    if (c.moved) parts.push(`動かした ${c.moved} 行`);
    if (c.cols) parts.push(`変えた自由列 ${c.cols} 列`);
    el.textContent = "";
    add(el, [parts.join("・")]);
    if (c.bad) add(el, ["・", button(`書き方が合わない値 ${c.bad} 個（次の赤いセルへ）`, gNextBad, { class: "link g-bad", id: "g-next-bad", title: "赤い枠のセルへ順に移ります。理由は表の下に出ます" })]);
    if (c.clash) add(el, ["・", h("span", { class: "g-warn" }, `Excel 側の変更とぶつかり ${c.clash} 件（保存のときに選べます）`)]);
    if (c.unseen) add(el, ["・", h("span", { class: "g-warn" }, `そのうち ${c.unseen} 個は、隠した列にあります `), button("列の表示", gColsDialog, { class: "link" })]);
    if (G.total > G.shown) add(el, ["・", `${G.total} 行のうち ${G.shown} 行を出しています `, button("さらに表示", () => { gCommitEdit(); G.shown += G_ROWS; gView(); gRenderBody(); }, { class: "link" })]);
    else if (G.hidden) add(el, ["・", `絞り込みで ${G.total} 行を出しています`]);
    if (gFiltered()) add(el, [" ", button("絞り込みを外す", gClearFilters, { class: "link", id: "g-nofilter" })]);
    if (gSorted()) add(el, ["・", `「${G.cols[G.sort.ci].title}」の${G.sort.dir > 0 ? "昇順" : "降順"}で並べています（見え方だけ。ブックの行の順は変わりません） `, button("並べ替えを外す", () => gSortBy(-1, 1), { class: "link", id: "g-nosort" })]);
    const off = G.live.length - G.vc.length;
    if (off) add(el, ["・", `${off} 列を隠しています `, button("列の表示", gColsDialog, { class: "link" })]);
    // The numbers only; how the draft is kept is in the tip.
    el.dataset.tip = c.all ? (G.savedAt ? `下書きを自動で保存しました（${G.savedAt.toTimeString().slice(0, 8)}）` : "下書きは自動で保存されます") : "保存していない変更はありません";
    el.dataset.draft = c.all ? "yes" : "no";
    if (G.trouble) add(el, ["・", h("span", { class: "g-bad" }, G.trouble)]);
    if (G.say) add(el, ["・", h("b", null, G.say)]);
    // 保存 has its colour only while there is something to save (spec 14.48).
    const sv = $("g-save"), ls = st.edit.list;
    if (sv) sv.classList.toggle("primary", !!(c.all || (ls && (ls.lost.length || ls.sheets.some((s) => s.draft && s.id !== G.id)))));
    const u = $("g-undo"), rd = $("g-redo");
    if (u) u.disabled = !G.undo.length;
    if (rd) rd.disabled = !G.redo.length;
    const del = $("g-del");
    if (del) del.textContent = gSelRows().length && gSelRows().every((r) => r.del) ? "消すのを取り消す" : "行を消す";
    fxNote();
  }

  // gNextBad puts the cursor on the next cell whose value does not fit its
  // type, after the cursor in the order of the rows, and round again.
  function gNextBad() {
    if (!G) return;
    gCommitEdit();
    const from = G.view[G.sel.fr] != null ? G.full.indexOf(G.view[G.sel.fr]) : -1;
    const n = G.full.length;
    for (let k = 0; k <= n; k++) {
      const p = (Math.max(from, 0) + k) % n, ri = G.full[p], r = G.rows[ri];
      if (!r || r.del) continue;
      for (let c = 0; c < G.vc.length; c++) {
        if (!r.bad[G.vc[c]]) continue;
        if (k === 0 && (from < 0 ? false : c <= G.sel.fc)) continue; // the cell of the cursor and those before it: later
        const vr = gReveal(ri);
        if (vr < 0) continue;
        if ($("g-body") && $("g-body").rows.length !== G.view.length) gRenderBody();
        gSelect(vr, c);
        gFocusBack();
        return;
      }
    }
    gSay("書き方が合わない値は、表に出ている列にはありません");
  }

  // gCellInfo writes, under the table, the whole text of the cell of the
  // cursor and why its value does not fit, if it does not (spec 14.30.5).
  function gCellInfo() {
    const el = $("g-cell");
    if (!el || !G) return;
    el.textContent = "";
    const r = gRowAt(G.sel.fr), ci = G.vc[G.sel.fc], col = G.cols[ci];
    if (!r || !col) return;
    const v = r.cells[ci] || "";
    add(el, [h("b", null, col.title + ": "), col.secret && !G.show ? (v ? "●●●●" : "") : v]);
    if (!r.del && r.bad[ci]) add(el, ["　", h("span", { class: "g-bad", id: "g-cell-bad" }, r.bad[ci])]);
  }

  // ---- selection ----

  function gRange() {
    const s = G.sel;
    return { r0: Math.min(s.ar, s.fr), r1: Math.max(s.ar, s.fr), c0: Math.min(s.ac, s.fc), c1: Math.max(s.ac, s.fc) };
  }

  function gClamp() {
    const R = Math.max(0, G.view.length - 1), C = Math.max(0, G.vc.length - 1);
    const s = G.sel;
    s.ar = Math.min(Math.max(0, s.ar), R);
    s.fr = Math.min(Math.max(0, s.fr), R);
    s.ac = Math.min(Math.max(0, s.ac), C);
    s.fc = Math.min(Math.max(0, s.fc), C);
  }

  // A cell's box in the pixels of the frame of the table (what left and top
  // of a thing laid over the table take).
  function gBox(el) {
    const w = G.wrap, wr = zBox(w), r = zBox(el);
    const x = r.left - wr.left - w.clientLeft + w.scrollLeft;
    const y = r.top - wr.top - w.clientTop + w.scrollTop;
    return { left: x, top: y, right: x + r.width, bottom: y + r.height, width: r.width, height: r.height };
  }

  function gPaintSel(fillTo) {
    if (!G.wrap) return;
    for (const el of G.painted) el.classList.remove("in", "cur", "hl", "fillp");
    G.painted = [];
    const dd = $("g-dd"), fill = $("g-fill");
    if (!G.view.length || !G.tds.length || !G.vc.length) {
      if (dd) dd.hidden = true;
      if (fill) fill.hidden = true;
      return;
    }
    gClamp();
    const g = gRange();
    const mark = (el, k) => {
      if (!el) return;
      el.classList.add(k);
      G.painted.push(el);
    };
    for (let r = g.r0; r <= g.r1; r++) for (let c = g.c0; c <= g.c1; c++) mark(G.tds[r] && G.tds[r][c], "in");
    if (fillTo) {
      for (let r = fillTo.r0; r <= fillTo.r1; r++) for (let c = fillTo.c0; c <= fillTo.c1; c++) {
        const td = G.tds[r] && G.tds[r][c];
        if (td && !td.classList.contains("in")) mark(td, "fillp");
      }
    }
    const cur = G.tds[G.sel.fr] && G.tds[G.sel.fr][G.sel.fc];
    mark(cur, "cur");
    const head = G.wrap.querySelectorAll("thead th[data-c]");
    for (let c = g.c0; c <= g.c1; c++) mark(head[c], "hl");
    const body = $("g-body");
    for (let r = g.r0; r <= g.r1; r++) mark(body.rows[r] && body.rows[r].cells[0], "hl");
    const info = $("g-selinfo");
    if (info) {
      const nr = g.r1 - g.r0 + 1, nc = g.c1 - g.c0 + 1;
      info.textContent = nr * nc > 1 ? `選択: ${nr} 行 × ${nc} 列` : "";
    }
    // The fill handle sits inside the bottom right corner of the selection
    // (hanging over the edge, the one of the last row lay under the scroll bar).
    const corner = G.tds[g.r1] && G.tds[g.r1][g.c1];
    if (fill && corner && !G.edit) {
      const b = gBox(corner);
      fill.style.left = b.right - 9 + "px";
      fill.style.top = b.bottom - 9 + "px";
      fill.hidden = false;
    } else if (fill) fill.hidden = true;
    // The ▼ of a column with choices sits at the right end of the current cell.
    const col = gColAt(G.sel.fc);
    if (dd && cur && !G.edit && col.choices.length) {
      const b = gBox(cur);
      dd.style.left = b.right - 20 + "px";
      dd.style.top = b.top + 1 + "px";
      dd.style.height = Math.max(b.height - 2, 16) + "px";
      dd.hidden = false;
    } else if (dd) dd.hidden = true;
    const del = $("g-del");
    if (del) del.textContent = gSelRows().length && gSelRows().every((r) => r.del) ? "消すのを取り消す" : "行を消す";
    gCellInfo();
    fxPlace();
  }

  function gEnsureVisible(r, c) {
    const td = G.tds[r] && G.tds[r][c];
    if (!td) return;
    const w = G.wrap, b = gBox(td);
    const top = b.top - w.scrollTop, bottom = b.bottom - w.scrollTop, x0 = b.left - w.scrollLeft, x1 = b.right - w.scrollLeft;
    const head = zBox(w.querySelector("thead")).height;
    const left = c < G.lefts.length - 1 ? G_RH : G.lefts[G.lefts.length - 1];
    if (top < head) w.scrollTop -= head - top;
    else if (bottom > w.clientHeight - 4) w.scrollTop += bottom - w.clientHeight + 4;
    if (x0 < left) w.scrollLeft -= left - x0;
    else if (x1 > w.clientWidth - 4) w.scrollLeft += x1 - w.clientWidth + 4;
  }

  function gSelect(ar, ac, fr, fc) {
    G.sel = { ar, ac, fr: fr == null ? ar : fr, fc: fc == null ? ac : fc };
    G.tabC = null;
    gClamp();
    gPaintSel();
    const g = gRange();
    // A whole row or column picked stays where it is.
    if (!(g.c0 === 0 && g.c1 === G.vc.length - 1 && G.vc.length > 1) && !(g.r0 === 0 && g.r1 === G.view.length - 1 && G.view.length > 1)) gEnsureVisible(G.sel.fr, G.sel.fc);
  }

  function gMove(dr, dc, extend) {
    const s = G.sel;
    if (extend) {
      s.fr += dr;
      s.fc += dc;
      gClamp();
      gPaintSel();
      gEnsureVisible(s.fr, s.fc);
    } else gSelect(s.fr + dr, s.fc + dc);
  }

  // Tab … Tab, then Enter: as in Excel, Enter goes down and back to the
  // column the Tabs started from.
  function gTab(back) {
    const c = G.tabC == null ? G.sel.fc : G.tabC;
    gMove(0, back ? -1 : 1);
    G.tabC = c;
  }

  function gEnterDown(up) {
    const c = G.tabC;
    if (c != null && !up) gSelect(G.sel.fr + 1, c);
    else gMove(up ? -1 : 1, 0);
  }

  function gSelRows() {
    if (!G.view.length) return [];
    const g = gRange(), out = [];
    for (let r = g.r0; r <= g.r1; r++) if (gRowAt(r)) out.push(gRowAt(r));
    return out;
  }

  // ---- edits (every change goes through gMutate: undo, redraw, draft) ----

  // gMutate runs fn, which changes the table with the calls of ops only, and
  // keeps what it did for undo. It tells whether anything changed.
  function gMutate(fn) {
    if (G.busy) return false;
    const tx = [];
    const ops = {
      // set puts a value into a cell (ci: its place among all the columns).
      // A cell with a formula and a row that is to be deleted are left alone.
      set(r, ci, v) {
        if (!r || ci < 0 || ci >= G.cols.length) return false;
        if (r.del || r.formula.has(ci)) {
          ops.skipped++;
          return false;
        }
        if (r.cells[ci] === v) return false;
        // A new row under a table that shows one device belongs to it.
        if (r.row === 0 && gBlank(r) && G.dev && G.v.device >= 0 && ci !== G.v.device && v !== "") ops.set(r, G.v.device, G.dev);
        tx.push({ t: "c", r, ci, a: r.cells[ci], b: v });
        r.cells[ci] = v;
        return true;
      },
      del(r, on) {
        if (r.del === on) return;
        tx.push({ t: "d", r, a: r.del, b: on });
        r.del = on;
      },
      insert(at, r) {
        tx.push({ t: "i", r, at });
        G.rows.splice(at, 0, r);
      },
      remove(r) {
        const at = G.rows.indexOf(r);
        if (at < 0) return;
        tx.push({ t: "x", r, at });
        G.rows.splice(at, 1);
      },
      // col changes what a free column is: its heading, whether it is there.
      col(col, next) {
        const a = {};
        for (const k in next) a[k] = col[k];
        tx.push({ t: "col", col, a, b: next });
        Object.assign(col, next);
      },
      // parts notes a change made to the draft of other sheets (a
      // replacement in every sheet): undo puts their parts back.
      parts(before, after) {
        tx.push({ t: "all", before, after });
      },
      skipped: 0,
    };
    fn(ops);
    if (ops.skipped) G.say = `${ops.skipped} 個のセルは変えていません（式の入ったセルと、消す行のセル）`;
    else G.say = "";
    if (!tx.length) {
      gStatus();
      return false;
    }
    G.undo.push(tx);
    while (G.undo.length > G_UNDO) G.undo.shift();
    G.redo = [];
    gAfter(tx);
    return true;
  }

  // gAfter draws what a change touched, checks the new values and keeps the
  // draft.
  function gAfter(tx) {
    const structural = tx.some((o) => o.t === "i" || o.t === "x");
    const before = G.rows.length;
    if (tx.some((o) => o.t === "col")) {
      gKeepSel(gLayout);
      gPad();
      gView();
      render();
    } else {
      gPad();
      if (structural || G.rows.length !== before) {
        gView();
        gRenderBody();
      } else {
        const at = new Map(G.view.map((ri, vr) => [G.rows[ri].uid, vr]));
        gRedraw(tx.map((o) => (o.r && at.has(o.r.uid) ? at.get(o.r.uid) : -1)));
      }
    }
    gCheck(tx.filter((o) => o.t === "c"));
    gScheduleSave();
    fxChanged(tx);
  }

  function gUndo(redo) {
    if (G.busy || G.edit) return;
    const from = redo ? G.redo : G.undo, to = redo ? G.undo : G.redo;
    if (!from.length) return;
    const tx = from.pop();
    const list = redo ? tx : tx.slice().reverse();
    for (const o of list) {
      if (o.t === "c") o.r.cells[o.ci] = redo ? o.b : o.a;
      else if (o.t === "d") o.r.del = redo ? o.b : o.a;
      else if (o.t === "col") Object.assign(o.col, redo ? o.b : o.a);
      else if (o.t === "all") gPutParts(redo ? o.after : o.before);
      else if ((o.t === "i") === redo) G.rows.splice(Math.min(o.at, G.rows.length), 0, o.r);
      else G.rows.splice(G.rows.indexOf(o.r), 1);
    }
    to.push(tx);
    G.say = "";
    gAfter(tx);
  }

  // gPutParts puts parts of the draft of other sheets in place (the undo of
  // a replacement in every sheet).
  async function gPutParts(parts) {
    const g = G;
    try {
      for (const p of parts) await api().EditDraft(p);
      st.edit.list = await api().EditSheets();
      if (st.home) st.home.draft = st.edit.list.draft;
      if (g === G) gSheetLabels();
    } catch (e) {
      g.trouble = "ほかのシートの下書きを戻せません: " + errText(e);
      if (g === G) gStatus();
    }
  }

  // gCheck asks what is wrong with the values that were just put in (the
  // check of the type that reading the book does), by column.
  function gCheck(list) {
    const g = G;
    const byCol = new Map();
    for (const o of list) {
      const c = g.cols[o.ci];
      if (!c.type || c.free) continue;
      if (!byCol.has(o.ci)) byCol.set(o.ci, []);
      byCol.get(o.ci).push(o.r);
    }
    for (const [ci, rows] of byCol) {
      const values = rows.map((r) => r.cells[ci]);
      api().EditCheck(g.id, g.cols[ci].key, values).then((said) => {
        if (g !== G) return;
        const touched = [];
        const at = new Map(G.view.map((ri, vr) => [G.rows[ri].uid, vr]));
        rows.forEach((r, i) => {
          if (r.cells[ci] !== values[i]) return; // changed again since
          const had = r.bad[ci] || "";
          if (said[i]) r.bad[ci] = said[i];
          else delete r.bad[ci];
          if (had !== (said[i] || "") && at.has(r.uid)) touched.push(at.get(r.uid));
        });
        if (touched.length) gRedraw(touched);
      }).catch((e) => {
        g.trouble = "値を確かめられません: " + errText(e);
        if (g === G) gStatus();
      });
    }
  }

  // gNorm is what typing or pasting puts into a cell: the text as it is; a
  // line break stays only where the column takes several lines or values.
  function gNorm(col, text) {
    text = String(text == null ? "" : text).replace(/\r\n?/g, "\n");
    if (col.secret || col.type === "text" || col.list || col.free) return text;
    return text.replace(/\n/g, " ");
  }

  // gSetCells sets [viewRow, viewColumn, text] cells.
  function gSetCells(list) {
    return gMutate((ops) => {
      for (const [vr, c, text] of list) ops.set(gRowAt(vr), G.vc[c], gNorm(gColAt(c), text));
    });
  }

  // ---- the cell editor ----

  function gBeginEdit(initial) {
    if (G.edit || !G.view.length || G.busy) return;
    const vr = G.sel.fr, c = G.sel.fc, ci = G.vc[c];
    const col = G.cols[ci], r = gRowAt(vr), td = G.tds[vr] && G.tds[vr][c];
    if (!col || !r || !td) return;
    if (r.del) {
      gSay("消す行です。直すには、先に「消すのを取り消す」を押してください");
      return;
    }
    if (r.formula.has(ci)) {
      gSay("式の入ったセルは、この表では直せません（値で上書きすると式が消えるため。Excel で直してください）");
      return;
    }
    gCloseList();
    gEnsureVisible(vr, c);
    const ta = h("textarea", { class: cls("g-editor", col.secret && !G.show && "g-masked"), spellcheck: "false", rows: "1", wrap: "off" });
    // While the secrets are masked the editor starts empty: the value
    // cannot be copied out of it. Typing writes over it; leaving the editor
    // empty changes nothing (spec 14.30.1).
    const masked = !!col.secret && !G.show && r.cells[ci] !== "";
    ta.value = initial != null ? initial : masked ? "" : r.cells[ci];
    const b = gBox(td);
    const lines = ta.value.split("\n").length;
    ta.style.left = b.left + "px";
    ta.style.top = b.top + "px";
    ta.style.minWidth = Math.max(b.width, 140) + "px";
    ta.style.height = Math.max(b.height, lines > 1 ? Math.min(lines, 8) * 20 + 8 : 0) + "px";
    G.wrap.appendChild(ta);
    G.edit = { ta, uid: r.uid, c, mode: initial != null ? "enter" : "edit", masked: masked && initial == null };
    const fb = $("fx-balloon");
    if (fb) fb.remove();
    $("g-dd").hidden = true;
    $("g-fill").hidden = true;
    ta.focus();
    if (initial == null) ta.setSelectionRange(ta.value.length, ta.value.length);
    ta.addEventListener("keydown", gEditKey);
    // Focus leaving the editor commits it, as in Excel. The window losing
    // the focus is not that: the editor stays, and typing goes on later.
    ta.addEventListener("blur", (ev) => {
      if (!(G && G.edit && G.edit.ta === ta)) return;
      if (!ev.relatedTarget && !document.hasFocus()) return;
      gCommitEdit(null, false, ev.relatedTarget);
    });
  }

  function gCommitEdit(move, all, focusTo) {
    const e = G && G.edit;
    if (!e) return;
    G.edit = null;
    const text = e.ta.value;
    e.ta.remove();
    const vr = G.view.findIndex((ri) => G.rows[ri].uid === e.uid);
    if (e.masked && text === "") {
      // Opened over a masked secret and left empty: the secret stays.
    } else if (all) {
      // Ctrl+Enter: every selected cell takes the value; the empty rows
      // under the table stay empty.
      const g = gRange(), list = [], many = g.r1 > g.r0;
      for (let r = g.r0; r <= g.r1; r++) {
        const row = gRowAt(r);
        if (!row || (many && row.uid !== e.uid && gBlank(row))) continue;
        for (let c = g.c0; c <= g.c1; c++) list.push([r, c, text]);
      }
      gSetCells(list);
    } else if (vr >= 0) gSetCells([[vr, e.c, text]]);
    if (move) gMove(move[0], move[1]);
    else gPaintSel();
    const typing = focusTo && /^(INPUT|TEXTAREA|SELECT)$/.test(focusTo.tagName || "");
    if (!typing && G.wrap) G.wrap.focus({ preventScroll: true });
  }

  function gCancelEdit() {
    const e = G.edit;
    if (!e) return;
    G.edit = null;
    e.ta.remove();
    gPaintSel();
    G.wrap.focus({ preventScroll: true });
  }

  function gEditKey(ev) {
    ev.stopPropagation();
    // Keys while the IME is converting are the IME's, not the table's.
    if (ev.isComposing || ev.keyCode === 229) return;
    const e = G.edit;
    // As in Excel: started by typing, an arrow key enters the value and
    // moves (F2 switches to moving within the text, and back).
    if (ev.key === "F2") {
      ev.preventDefault();
      e.mode = e.mode === "enter" ? "edit" : "enter";
      return;
    }
    if (e.mode === "enter" && G_ARROWS[ev.key] && !ev.shiftKey && !ev.ctrlKey && !ev.altKey) {
      ev.preventDefault();
      gCommitEdit(G_ARROWS[ev.key]);
      return;
    }
    if (ev.key === "Enter" && ev.altKey) {
      // A line break inside the cell, as in Excel.
      ev.preventDefault();
      const ta = e.ta, at = ta.selectionStart;
      ta.value = ta.value.slice(0, at) + "\n" + ta.value.slice(ta.selectionEnd);
      ta.setSelectionRange(at + 1, at + 1);
      ta.style.height = Math.min(ta.value.split("\n").length, 8) * 20 + 8 + "px";
      return;
    }
    if (ev.key === "Enter" && (ev.ctrlKey || ev.metaKey)) {
      ev.preventDefault();
      gCommitEdit(null, true);
      return;
    }
    if (ev.key === "Enter") {
      ev.preventDefault();
      gCommitEdit(null);
      gEnterDown(ev.shiftKey);
      return;
    }
    if (ev.key === "Tab") {
      ev.preventDefault();
      const c = G.tabC == null ? G.sel.fc : G.tabC;
      gCommitEdit(ev.shiftKey ? [0, -1] : [0, 1]);
      G.tabC = c;
      return;
    }
    if (ev.key === "Escape") {
      ev.preventDefault();
      gCancelEdit();
      return;
    }
    if ((ev.ctrlKey || ev.metaKey) && ev.key.toLowerCase() === "s") {
      ev.preventDefault();
      gSaveGo();
    }
  }

  // ---- the list of a column with choices ----

  function gOpenList() {
    const col = gColAt(G.sel.fc), cur = G.tds[G.sel.fr] && G.tds[G.sel.fr][G.sel.fc], el = $("g-list");
    if (!col || !col.choices.length || !cur || !el || G.edit) return;
    const r = gRowAt(G.sel.fr);
    const now = r ? r.cells[G.vc[G.sel.fc]] : "";
    el.textContent = "";
    // The choices of the value in the column that narrows them (the models
    // of the new vendor, spec 14.18.2); all when it is empty or has none.
    let choices = col.choices;
    const byCi = col.choiceBy ? G.cols.findIndex((x) => x.key === col.choiceBy) : -1;
    const by = byCi >= 0 && r ? (r.cells[byCi] || "").trim() : "";
    if (by && col.choiceFor) {
      const some = choices.filter((v) => col.choiceFor[v] === by);
      if (some.length) choices = some;
    }
    // The new interface names of the row's new device (spec 14.19.6), each
    // told whether another old interface of the device has it already.
    const used = {};
    if (col.choiceSets) {
      if (by && col.choiceSets[by]) choices = col.choiceSets[by];
      const oi = G.cols.findIndex((x) => x.key === "old_if");
      for (let i = 0; i < G.rows.length; i++) {
        const o = G.rows[i];
        if (!o || o === r || !o.cells || (o.cells[byCi] || "").trim() !== by) continue;
        const v = (o.cells[G.vc[G.sel.fc]] || "").trim();
        if (v && v !== "-") used[v] = (used[v] ? used[v] + "・" : "") + (oi >= 0 ? o.cells[oi] : "");
      }
    }
    const opts = [""].concat(choices);
    opts.forEach((v, i) => {
      const note = v && (used[v] ? "割り当て済み（旧 " + used[v] + "）" : col.choiceNotes && col.choiceNotes[v]);
      const o = h("div", { class: cls("g-opt", v === now && "on"), "data-i": String(i) }, v === "" ? "（空にする）" : v,
        note ? h("span", { class: "dim small" }, "　" + note) : null);
      el.appendChild(o);
    });
    const b = gBox(cur);
    el.style.left = b.left + "px";
    el.style.top = b.bottom + "px";
    el.style.minWidth = Math.max(b.width, 120) + "px";
    el.hidden = false;
    G.list = { opts, at: Math.max(0, opts.indexOf(now)) };
    gListHL();
    el.focus({ preventScroll: true });
  }

  function gListHL() {
    const el = $("g-list");
    [...el.children].forEach((o, i) => o.classList.toggle("hl", i === G.list.at));
    const o = el.children[G.list.at];
    if (o) o.scrollIntoView({ block: "nearest" });
  }

  function gCloseList() {
    if (!G || !G.list) return;
    G.list = null;
    const el = $("g-list");
    if (el) el.hidden = true;
  }

  // gPickList puts the choice into every selected cell (the empty rows under
  // the table stay empty when several rows are picked).
  function gPickList(i) {
    const v = G.list.opts[i];
    gCloseList();
    const g = gRange(), list = [], many = g.r1 > g.r0;
    for (let r = g.r0; r <= g.r1; r++) {
      if (many && gBlank(gRowAt(r))) continue;
      for (let c = g.c0; c <= g.c1; c++) list.push([r, c, v]);
    }
    // A model picked in a row without a vendor fills the vendor too (spec
    // 14.18.2).
    const more = [];
    for (const [r, c] of list) {
      const col = gColAt(c);
      const byCi = col && col.choiceBy ? G.cols.findIndex((x) => x.key === col.choiceBy) : -1;
      const row = gRowAt(r);
      const to = v && col && col.choiceFor ? col.choiceFor[v] : "";
      if (byCi >= 0 && to && row && !(row.cells[byCi] || "").trim()) more.push([row, byCi, to]);
    }
    gMutate((ops) => {
      for (const [vr, c, text] of list) ops.set(gRowAt(vr), G.vc[c], gNorm(gColAt(c), text));
      for (const [row, ci, text] of more) ops.set(row, ci, text);
    });
    G.wrap.focus({ preventScroll: true });
  }

  function gListKey(e) {
    if (!G.list) return;
    e.stopPropagation();
    const n = G.list.opts.length;
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      G.list.at = (G.list.at + (e.key === "ArrowDown" ? 1 : n - 1)) % n;
      gListHL();
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      gPickList(G.list.at);
    } else if (e.key === "Escape" || e.key === "Tab") {
      e.preventDefault();
      gCloseList();
      G.wrap.focus({ preventScroll: true });
    } else if (((e.key.length === 1 && !e.altKey && !e.ctrlKey && !e.metaKey) || e.key === "Process") && !G.busy) {
      // Typing: the list closes and the cell is edited from that letter (the
      // editor takes the focus during this keydown, so the key lands in it).
      gCloseList();
      gBeginEdit("");
    }
  }

  // ---- the clipboard (tab-separated, as Excel copies and pastes) ----

  // A value that starts like a formula would run as one when pasted into
  // Excel: it goes out with an apostrophe before it, and pasting back takes
  // exactly one away.
  const gCellOut = (v) => (v && "=+-@\t\r'".includes(v[0]) ? "'" + v : v);
  const gCellIn = (v) => (v && v.length > 1 && v[0] === "'" && "=+-@\t\r'".includes(v[1]) ? v.slice(1) : v);

  function gTSV(g) {
    const lines = [];
    for (let r = g.r0; r <= g.r1; r++) {
      const row = gRowAt(r), vals = [];
      for (let c = g.c0; c <= g.c1; c++) {
        const col = gColAt(c);
        // A secret value goes out only while the secrets are shown.
        const v = gCellOut(col.secret && !G.show ? "" : row.cells[G.vc[c]]);
        vals.push(/[\t\r\n"]/.test(v) ? '"' + v.replace(/"/g, '""') + '"' : v);
      }
      lines.push(vals.join("\t"));
    }
    return lines.join("\r\n");
  }

  // gQuoteEnd: the index of the quote that closes a cell starting at i, or
  // -1 when it is not a quoted cell.
  function gQuoteEnd(text, i) {
    for (let j = i + 1; j < text.length; j++) {
      if (text[j] !== '"') continue;
      if (text[j + 1] === '"') {
        j++;
        continue;
      }
      return j + 1 >= text.length || "\t\r\n".includes(text[j + 1]) ? j : -1;
    }
    return -1;
  }

  function gParseTSV(text) {
    const rows = [];
    let row = [], cur = "", q = false;
    for (let i = 0; i < text.length; i++) {
      const ch = text[i];
      if (q) {
        if (ch === '"') {
          if (text[i + 1] === '"') {
            cur += '"';
            i++;
          } else q = false;
        } else cur += ch;
        continue;
      }
      if (ch === '"' && cur === "" && gQuoteEnd(text, i) >= 0) {
        q = true;
        continue;
      }
      if (ch === "\t") {
        row.push(cur);
        cur = "";
        continue;
      }
      if (ch === "\r" || ch === "\n") {
        if (ch === "\r" && text[i + 1] === "\n") i++;
        row.push(cur);
        rows.push(row);
        row = [];
        cur = "";
        continue;
      }
      cur += ch;
    }
    if (cur !== "" || row.length) {
      row.push(cur);
      rows.push(row);
    }
    return rows;
  }

  const gClipText = (text) => (text.endsWith("\r\n") ? text.slice(0, -2) : text.endsWith("\n") ? text.slice(0, -1) : text);

  async function gCopy(cut) {
    if (!G.view.length) return;
    const g = gRange();
    const text = gTSV(g);
    try {
      await api().ClipboardSet(text);
    } catch (e) {
      gSay("コピーできませんでした: " + errText(e));
      return;
    }
    // raw: the cells as they are (the secrets too, whatever is shown), so
    // that a paste of this table's own copy writes the real values.
    const raw = [];
    for (let r = g.r0; r <= g.r1; r++) {
      const row = gRowAt(r), vals = [];
      for (let c = g.c0; c <= g.c1; c++) vals.push(row.cells[G.vc[c]]);
      raw.push(vals);
    }
    G.clip = { text, raw };
    const n = (g.r1 - g.r0 + 1) * (g.c1 - g.c0 + 1);
    const masked = !G.show && G.vc.slice(g.c0, g.c1 + 1).some((i) => G.cols[i].secret);
    if (cut) {
      const list = [];
      for (let r = g.r0; r <= g.r1; r++) for (let c = g.c0; c <= g.c1; c++) list.push([r, c, ""]);
      gSetCells(list);
    }
    gSay(`${n} セルを${cut ? "切り取りました" : "コピーしました"}${masked ? "（秘密の値は、見せている間だけ Excel へコピーされます）" : ""}`);
  }

  async function gPaste() {
    let text = "";
    try {
      text = await api().ClipboardGet();
    } catch (e) {
      gSay(`貼り付けできませんでした（${errText(e)}）。もう一度コピーしてから貼ってください`);
      return;
    }
    const own = G.clip && gClipText(G.clip.text) === gClipText(text || "");
    if (!text && !own) {
      gSay("クリップボードが空です");
      return;
    }
    gPasteText(text || "");
  }

  function gPasteText(text) {
    text = gClipText(text);
    const own = G.clip && gClipText(G.clip.text) === text ? G.clip : null;
    const data = own ? own.raw : gParseTSV(text).map((r) => r.map(gCellIn));
    const g = G.view.length ? gRange() : { r0: 0, r1: 0, c0: 0, c1: 0 };
    if (!data.length) {
      // One empty cell copied in Excel is a line end alone: it empties the selection.
      if (!own && text.trim() === "") gClear();
      return;
    }
    const C = G.vc.length;
    const hh = data.length, w = Math.max(...data.map((r) => r.length));
    const over = g.c0 + w - C;
    const sr = g.r1 - g.r0 + 1, sc = g.c1 - g.c0 + 1;
    let endR = g.r0 + hh - 1, endC = Math.min(g.c0 + w - 1, C - 1);
    let kept = 0;
    gMutate((ops) => {
      const list = [];
      const many = sr > 1;
      const skip = (r) => many && gBlank(gRowAt(r));
      if (hh === 1 && w === 1 && (sr > 1 || sc > 1)) {
        // One value into a selection: every selected cell gets it.
        for (let r = g.r0; r <= g.r1; r++) {
          if (skip(r)) continue;
          for (let c = g.c0; c <= g.c1; c++) list.push([r, c, data[0][0]]);
        }
        endR = g.r1;
        endC = g.c1;
      } else if ((sr > hh || sc > w) && sr % hh === 0 && sc % w === 0) {
        // A block into a selection it fits a whole number of times: tiled.
        for (let r = 0; r < sr; r++) {
          if (skip(g.r0 + r)) continue;
          for (let c = 0; c < sc; c++) list.push([g.r0 + r, g.c0 + c, data[r % hh][c % w] == null ? "" : data[r % hh][c % w]]);
        }
        endR = g.r1;
        endC = g.c1;
      } else {
        // Rows past the end become new rows, as in Excel.
        for (let i = 0; i < hh; i++) {
          const r = g.r0 + i;
          if (r >= G.view.length) {
            const nr = gNewRow();
            ops.insert(G.rows.length, nr);
            G.view.push(G.rows.length - 1);
          }
          for (let j = 0; j < w; j++) if (g.c0 + j < C) list.push([r, g.c0 + j, data[i][j] == null ? "" : data[i][j]]);
        }
      }
      for (const [r, c, v] of list) {
        const row = gRowAt(r), ci = G.vc[c], col = G.cols[ci];
        // A secret column reads empty while the secrets are masked: an
        // empty value pasted over a secret leaves it.
        if (col.secret && !G.show && !own && v === "" && row && row.cells[ci]) {
          kept++;
          continue;
        }
        ops.set(row, ci, gNorm(col, v));
      }
    });
    const said = [];
    if (over > 0) said.push(`${over} 列は右端を超えるため貼り付けませんでした`);
    if (kept) said.push(`秘密の値 ${kept} 個は伏せているため残しました（消すには Delete か「秘密の値を見せる」）`);
    if (said.length) G.say = [G.say].concat(said).filter(Boolean).join("。");
    G.sel = { ar: g.r0, ac: g.c0, fr: Math.min(endR, G.view.length - 1), fc: endC };
    gPaintSel();
    gEnsureVisible(G.sel.fr, G.sel.fc);
    gStatus();
  }

  function gClear() {
    if (!G.view.length) return;
    const g = gRange(), list = [];
    for (let r = g.r0; r <= g.r1; r++) for (let c = g.c0; c <= g.c1; c++) list.push([r, c, ""]);
    gSetCells(list);
  }

  // gXfer is a value copied from one column into another: a secret is never
  // written into a column that shows it in clear.
  const gXfer = (src, dst, v) => (src && src.secret && dst && !dst.secret ? "" : v);

  // Ctrl+D / Ctrl+R: the top row (left column) of the selection copied over
  // the rest of it; with one row (column) selected, the one above (left).
  function gFillDown(right) {
    if (!G.view.length) return;
    const g = gRange(), list = [];
    const many = g.r1 > g.r0;
    const skip = (r) => many && gBlank(gRowAt(r));
    if (!right) {
      const src = g.r0 === g.r1 ? g.r0 - 1 : g.r0;
      if (src < 0) return;
      for (let r = g.r0 === g.r1 ? g.r0 : g.r0 + 1; r <= g.r1; r++) {
        if (skip(r)) continue;
        for (let c = g.c0; c <= g.c1; c++) list.push([r, c, gRowAt(src).cells[G.vc[c]]]);
      }
    } else {
      const src = g.c0 === g.c1 ? g.c0 - 1 : g.c0;
      if (src < 0) return;
      for (let c = g.c0 === g.c1 ? g.c0 : g.c0 + 1; c <= g.c1; c++) {
        for (let r = g.r0; r <= g.r1; r++) {
          if (!skip(r)) list.push([r, c, gXfer(gColAt(src), gColAt(c), gRowAt(r).cells[G.vc[src]])]);
        }
      }
    }
    gSetCells(list);
  }

  // ---- the fill handle (■): a series, or a copy ----

  // gTail splits a value at the number a series counts on: the last number
  // of the text, or the last part of an address that has a length after it
  // (192.0.2.1/24 goes on with 192.0.2.2/24, not with /25).
  // Only a column that takes IPv6 counts in hexadecimal: a MAC address or a
  // time in a column of text is not an address (spec 14.30.2).
  const G_V6 = new Set(["ip6", "cidr6", "net6", "ip", "net"]);
  function gTail(v, col) {
    v = v || "";
    let m = /^((?:\d{1,3}\.){3})(\d{1,3})(\/\d{1,2})?$/.exec(v);
    if (m) return { head: m[1], num: m[2], tail: m[3] || "", max: 255, hex: false };
    m = col && G_V6.has(col.type) ? /^(.*:)([0-9a-fA-F]{1,4})(\/\d{1,3})?$/.exec(v) : null;
    if (m && (v.match(/:/g) || []).length >= 2) return { head: m[1], num: m[2], tail: m[3] || "", max: 0xffff, hex: true };
    m = /^(.*?)(\d{1,15})$/.exec(v);
    return m ? { head: m[1], num: m[2], tail: "", max: Number.MAX_SAFE_INTEGER, hex: false } : null;
  }

  // gSeries gives the n values that follow vals: text that ends in a number
  // counts on (rt-a01 → rt-a02, 192.0.2.10 → 192.0.2.11), a number alone is
  // copied as in Excel (Ctrl swaps the two), several values with one step
  // between them go on with that step; anything else is copied.
  function gSeries(vals, n, col, ctrl) {
    const copy = () => Array.from({ length: n }, (_, i) => vals[i % vals.length]);
    if (col.secret || col.choices.length || col.type === "bool") return copy();
    const ps = vals.map((v) => gTail(v, col));
    if (ps.some((p) => !p) || ps.some((p) => p.head !== ps[0].head || p.tail !== ps[0].tail || p.hex !== ps[0].hex)) return copy();
    const radix = ps[0].hex ? 16 : 10;
    const nums = ps.map((p) => parseInt(p.num, radix));
    let step = 1;
    if (vals.length === 1) {
      const pure = ps[0].head === "" && ps[0].tail === "";
      if (pure !== !!ctrl) return copy();
    } else {
      step = nums[1] - nums[0];
      if (nums.some((x, i) => i && x - nums[i - 1] !== step) || ctrl) return copy();
    }
    const last = ps[ps.length - 1].num;
    const width = last.length > 1 && last.startsWith("0") ? last.length : 0;
    const upper = /[A-F]/.test(last);
    const out = [];
    for (let i = 1; i <= n; i++) {
      const x = nums[nums.length - 1] + step * i;
      if (x < 0 || x > ps[0].max) return copy();
      let s = x.toString(radix).padStart(width, "0");
      if (upper) s = s.toUpperCase();
      out.push(ps[0].head + s + ps[0].tail);
    }
    return out;
  }

  function gFillTarget(g, r, c) {
    if (r > g.r1) return { dir: "down", t: { r0: g.r1 + 1, r1: r, c0: g.c0, c1: g.c1 } };
    if (r < g.r0) return { dir: "up", t: { r0: r, r1: g.r0 - 1, c0: g.c0, c1: g.c1 } };
    if (c > g.c1) return { dir: "right", t: { r0: g.r0, r1: g.r1, c0: g.c1 + 1, c1: c } };
    if (c < g.c0) return { dir: "left", t: { r0: g.r0, r1: g.r1, c0: c, c1: g.c0 - 1 } };
    return null;
  }

  // gFill fills the cells of ft.t from the selection g.
  function gFill(g, ft, ctrl) {
    const more = ft.t.r1 - (G.view.length - 1);
    const list = [];
    if (ft.dir === "down" || ft.dir === "up") {
      const n = ft.t.r1 - ft.t.r0 + 1;
      for (let c = g.c0; c <= g.c1; c++) {
        const src = [];
        for (let r = g.r0; r <= g.r1; r++) src.push(gRowAt(r).cells[G.vc[c]]);
        if (ft.dir === "up") src.reverse();
        gSeries(src, n, gColAt(c), ctrl).forEach((v, i) => list.push([ft.dir === "down" ? ft.t.r0 + i : ft.t.r1 - i, c, v]));
      }
    } else {
      // Across columns each value lands in a column of another kind:
      // counting on makes no sense there, so it is a copy.
      const n = ft.t.c1 - ft.t.c0 + 1;
      for (let r = g.r0; r <= g.r1; r++) {
        const src = [];
        for (let c = g.c0; c <= g.c1; c++) src.push([gColAt(c), gRowAt(r).cells[G.vc[c]]]);
        if (ft.dir === "left") src.reverse();
        for (let i = 0; i < n; i++) {
          const c = ft.dir === "right" ? ft.t.c0 + i : ft.t.c1 - i;
          const [sc, v] = src[i % src.length];
          list.push([r, c, gXfer(sc, gColAt(c), v)]);
        }
      }
    }
    // One step to undo, the rows a fill past the end added included.
    gMutate((ops) => {
      for (let i = 0; i < more; i++) {
        ops.insert(G.rows.length, gNewRow());
        G.view.push(G.rows.length - 1);
      }
      for (const [r, c, text] of list) {
        const row = gRowAt(r);
        if (row) ops.set(row, G.vc[c], gNorm(gColAt(c), text));
      }
    });
    G.sel = { ar: Math.min(g.r0, ft.t.r0), ac: Math.min(g.c0, ft.t.c0), fr: Math.max(g.r1, ft.t.r1), fc: Math.max(g.c1, ft.t.c1) };
    gPaintSel();
  }

  // A double click on the fill handle: down to the last row of the table.
  function gFillToEnd() {
    const g = gRange();
    let last = -1;
    G.view.forEach((ri, r) => { if (!gBlank(G.rows[ri])) last = r; });
    if (last <= g.r1) return;
    gFill(g, { dir: "down", t: { r0: g.r1 + 1, r1: last, c0: g.c0, c1: g.c1 } }, false);
  }

  function gFillHint(text) {
    const el = $("g-selinfo");
    if (el && text) el.textContent = text;
  }

  // ---- rows ----

  // gDeleteRows marks the selected rows of the book as to be deleted (they
  // stay in sight, struck through, until the save) and takes the new rows
  // away. With only rows that are marked selected, it takes the mark off.
  function gDeleteRows() {
    const rows = gSelRows().filter((r) => !gBlank(r));
    if (!rows.length) return;
    const g = gRange();
    const undo = rows.every((r) => r.del);
    gMutate((ops) => {
      for (const r of rows) {
        if (r.row === 0) ops.remove(r);
        else ops.del(r, !undo);
      }
    });
    gSelect(Math.min(g.r0, G.view.length - 1), g.c0, Math.min(g.r1, G.view.length - 1), g.c1);
    const n = rows.filter((r) => r.row !== 0).length;
    if (n) gSay(undo ? `${n} 行を消すのを取り消しました` : `${n} 行を消す行にしました（保存するまで、パラメータブックには残っています。取り消すには、もう一度押すか Ctrl+Z）`);
  }

  // A row put in between shows where it was asked for only while the rows
  // stand in the order of the sheet.
  function gNotSorted() {
    if (!gSorted()) return true;
    gSay("並べ替えている間は、行を入れたり動かしたりできません（「並べ替えを外す」を押してから）");
    return false;
  }

  // gSelectRows selects the rows given (the whole width when wide).
  function gSelectRows(rows, c0, c1, wide) {
    const idx = rows.map((r) => G.view.findIndex((i) => G.rows[i] === r)).filter((i) => i >= 0);
    if (!idx.length) return;
    gSelect(Math.min(...idx), wide ? 0 : c0, Math.max(...idx), wide ? G.vc.length - 1 : c1);
  }

  // gInsertAt puts empty rows in above (or below) the selected rows, as many
  // as are selected. The save puts them into the sheet at that place.
  function gInsertAt(below) {
    if (G.busy || !G.view.length || !gNotSorted()) return;
    gCommitEdit();
    const g = gRange();
    const at = below ? G.rows.indexOf(gRowAt(g.r1)) + 1 : G.rows.indexOf(gRowAt(g.r0));
    const fresh = Array.from({ length: g.r1 - g.r0 + 1 }, gNewRow);
    gMutate((ops) => fresh.forEach((r, i) => ops.insert(at + i, r)));
    gSelectRows(fresh, g.c0, g.c1, true);
    gSay(`${fresh.length} 行を入れました（打った行だけが、保存のときにこの位置に入ります）`);
  }

  // gDuplicateRows puts copies of the selected rows in right under them, as
  // new rows.
  function gDuplicateRows() {
    const rows = gSelRows().filter((r) => !gBlank(r));
    if (!rows.length || !gNotSorted()) return;
    const at = G.rows.indexOf(rows[rows.length - 1]) + 1;
    const copies = rows.map((r) => {
      const n = gNewRow();
      // The value a formula shows is not copied: the copy would hold it as text.
      n.cells = r.cells.map((v, i) => (r.formula.has(i) || G.cols[i].dropped ? "" : v));
      return n;
    });
    gMutate((ops) => copies.forEach((n, i) => ops.insert(at + i, n)));
    gSelectRows(copies, 0, 0, true);
    gCheck(copies.flatMap((r) => r.cells.map((v, ci) => ({ r, ci })).filter((o) => o.r.cells[o.ci] !== "")));
    gSay(`${copies.length} 行を複製しました（すぐ下の新しい行。行を見分ける列を直してください）`);
  }

  // gMoveRows moves the selected rows one row up or down (past the row that
  // is seen above or below them). The save moves the rows of the book.
  function gMoveRows(dir) {
    if (G.busy || !G.view.length || !gNotSorted()) return;
    gCommitEdit();
    const g = gRange(), sel = [];
    for (let r = g.r0; r <= g.r1; r++) sel.push(gRowAt(r));
    if (sel.some((r) => gBlank(r) || r.gone)) {
      gSay("空の行と、Excel 側で消えた行は動かせません");
      return;
    }
    const nb = dir < 0 ? gRowAt(g.r0 - 1) : gRowAt(g.r1 + 1);
    if (!nb || gBlank(nb)) return;
    gMutate((ops) => {
      for (const r of sel) ops.remove(r);
      const at = G.rows.indexOf(nb) + (dir > 0 ? 1 : 0);
      sel.forEach((r, i) => ops.insert(at + i, r));
    });
    gSelectRows(sel, g.c0, g.c1, false);
  }

  // gToEnd moves the cursor to the first empty row under the table.
  function gToEnd() {
    let vr = -1;
    for (let r = G.view.length - 1; r >= 0 && gBlank(gRowAt(r)); r--) vr = r;
    if (vr >= 0) gSelect(vr, 0);
    G.wrap.focus({ preventScroll: true });
  }

  // ---- sort and filters ----

  function gSortBy(ci, dir) {
    gCommitEdit();
    G.sort = { ci, dir };
    gResort();
    gRedrawAll();
  }

  function gClearFilters() {
    gCommitEdit();
    G.filter = "";
    G.dev = "";
    G.colFilter = {};
    G.shown = G_ROWS;
    gRedrawAll();
  }

  // gFilterByCell leaves the rows that have the value of the current cell in
  // its column.
  function gFilterByCell() {
    const r = gRowAt(G.sel.fr), ci = G.vc[G.sel.fc];
    if (!r || ci == null) return;
    G.colFilter[ci] = new Set([gLabel(G.cols[ci], r.cells[ci])]);
    G.shown = G_ROWS;
    gRedrawAll();
  }

  // ---- menus (the right click, the ▾ of a heading) ----

  function gCloseMenus() {
    document.querySelectorAll(".g-menu, .g-hpop").forEach((x) => x.remove());
  }

  // gPlace puts a menu at a place of the window (x, y as the mouse tells
  // them), inside the window; a menu taller than the window scrolls.
  function gPlace(el, x, y) {
    document.body.appendChild(el);
    const W = zLen(window.innerWidth), H = zLen(window.innerHeight);
    el.style.maxHeight = Math.max(80, H - 12) + "px";
    el.style.overflowY = "auto";
    el.style.left = Math.max(4, Math.min(zLen(x), W - el.offsetWidth - 8)) + "px";
    el.style.top = Math.max(4, Math.min(zLen(y), H - el.offsetHeight - 8)) + "px";
  }

  // gMenuKeys moves the focus over the things of a menu with ↑ ↓ Home End
  // (spec 14.30.3). In a text box Home and End stay the keys of the text.
  function gMenuKeys(el, e, sel) {
    const items = [...el.querySelectorAll(sel)].filter((x) => !x.disabled && x.getClientRects().length);
    if (!items.length) return false;
    const typing = e.target instanceof HTMLInputElement && e.target.type === "text";
    const i = items.indexOf(document.activeElement);
    let to = -1;
    if (e.key === "ArrowDown") to = i < 0 ? 0 : (i + 1) % items.length;
    else if (e.key === "ArrowUp") to = i < 0 ? items.length - 1 : (i - 1 + items.length) % items.length;
    else if (e.key === "Home" && !typing) to = 0;
    else if (e.key === "End" && !typing) to = items.length - 1;
    if (to < 0) return false;
    e.preventDefault();
    items[to].focus();
    return true;
  }

  const gFocusBack = () => { if (G && G.wrap && G.wrap.isConnected && !G.edit && !gDialogOpen()) G.wrap.focus({ preventScroll: true }); };

  // gMenu shows a menu at a place of the window. items: [label, fn], or null
  // for a line between them.
  function gMenu(items, x, y) {
    gCloseMenus();
    const el = h("div", { class: "g-menu", tabindex: "-1" }, items.map((it) => (it
      ? button(it[0], () => { gCloseMenus(); it[1](); gFocusBack(); }, { class: "g-mi" })
      : h("div", { class: "g-msep" }))));
    el.addEventListener("keydown", (e) => {
      e.stopPropagation();
      if (gMenuKeys(el, e, ".g-mi")) return;
      if (e.key === "Tab") { e.preventDefault(); return; }
      if (e.key !== "Escape") return;
      e.preventDefault();
      gCloseMenus();
      gFocusBack();
    });
    el.addEventListener("contextmenu", (e) => e.preventDefault());
    gPlace(el, x, y);
    el.focus({ preventScroll: true });
  }

  function gContextMenu(e) {
    e.preventDefault();
    e.stopPropagation();
    if (!G || G.busy) return;
    if (G.edit) gCommitEdit();
    gCloseList();
    const at = e.target.closest(".g-corner") ? null : gCellAt(e.clientX, e.clientY);
    if (at && at.r == null && at.c != null) {
      gHeaderMenu(G.vc[at.c], e.clientX, e.clientY);
      return;
    }
    const g = gRange();
    if (at && at.r != null && at.c != null && !(at.r >= g.r0 && at.r <= g.r1 && at.c >= g.c0 && at.c <= g.c1)) gSelect(at.r, at.c);
    else if (at && at.r != null && at.c == null && !(at.r >= g.r0 && at.r <= g.r1)) gSelect(at.r, 0, at.r, G.vc.length - 1);
    gCellMenu(e.clientX, e.clientY);
  }

  function gCellMenu(x, y) {
    const undo = gSelRows().length && gSelRows().every((r) => r.del);
    const items = [
      ["切り取り（Ctrl+X）", () => gCopy(true)],
      ["コピー（Ctrl+C）", () => gCopy(false)],
      ["貼り付け（Ctrl+V）", () => gPaste()],
      null,
      ["上に行を入れる（Ctrl+Shift++）", () => gInsertAt(false)],
      ["下に行を入れる", () => gInsertAt(true)],
      ["行を複製", gDuplicateRows],
      ["行を上へ動かす（Alt+↑）", () => gMoveRows(-1)],
      ["行を下へ動かす（Alt+↓）", () => gMoveRows(1)],
      [undo ? "行を消すのを取り消す" : "行を消す（Ctrl+－）", gDeleteRows],
      null,
      ["セルを空にする（Delete）", gClear],
      ["上の値を下へ（Ctrl+D）", () => gFillDown(false)],
      ["左の値を右へ（Ctrl+R）", () => gFillDown(true)],
      null,
      ["このセルの値で絞り込む", gFilterByCell],
    ];
    if (gFiltered()) items.push(["絞り込みを外す", gClearFilters]);
    gMenu(items, x, y);
  }

  // gHeaderMenu is the menu of a column: sort, filter by value, hide; for a
  // free column also its heading and taking it out.
  function gHeaderMenu(ci, x, y) {
    gCloseMenus();
    gCommitEdit();
    const col = G.cols[ci];
    if (!col) return;
    const counts = new Map();
    for (const r of G.rows) {
      if (gBlank(r) || r.row === 0) continue;
      const l = gLabel(col, r.cells[ci]);
      counts.set(l, (counts.get(l) || 0) + 1);
    }
    const all = [...counts.keys()].sort(gSorter.compare);
    const cur = G.colFilter[ci];
    const item = (label, fn, id) => button(label, () => { gCloseMenus(); fn(); gFocusBack(); }, { class: "g-mi", "data-a": id });
    // Every value is on or off (as the filter of the column has it, all on
    // without one); the list draws the first of those the search leaves.
    // The filter is made from every value, drawn or not, so that a value
    // beyond the ones drawn is not hidden without a word (spec 14.30.2).
    const on = new Map(all.map((v) => [v, !cur || cur.has(v)]));
    const list = h("div", { class: "g-hlist" });
    const more = h("div", { class: "dim small" });
    const match = () => {
      const q = search.value.toLowerCase();
      return q ? all.filter((v) => v.toLowerCase().includes(q)) : all;
    };
    const allBox = h("input", { type: "checkbox", checked: !cur, onchange: (e) => { for (const v of match()) on.set(v, e.target.checked); draw(); } });
    const draw = () => {
      const hit = match(), vals = hit.slice(0, G_VALUES);
      list.textContent = "";
      add(list, vals.map((v) => {
        const b = h("input", { type: "checkbox", checked: on.get(v), onchange: (e) => { on.set(v, e.target.checked); } });
        b.dataset.v = v;
        return h("label", { class: "g-hv" }, b, " " + (v === "" ? "（空）" : v) + " ", h("span", { class: "dim" }, String(counts.get(v))));
      }));
      more.textContent = hit.length > vals.length ? `値が ${hit.length} 種類あります。はじめの ${vals.length} 種類を出しています（出ていない値も、今の選び方のまま絞り込みに入ります。「値を探す」で探せます）` : "";
      more.hidden = hit.length <= vals.length;
    };
    // With something looked for, the filter is what is found and on; with
    // nothing, every value that is on.
    const apply = () => {
      const q = search.value.trim();
      const want = (q ? match() : all).filter((v) => on.get(v));
      if (!q && want.length === all.length) delete G.colFilter[ci];
      else G.colFilter[ci] = new Set(want);
      G.shown = G_ROWS;
      gCloseMenus();
      gRedrawAll();
      gFocusBack();
    };
    const search = h("input", { type: "text", class: "g-hq", placeholder: "値を探す", oninput: () => draw() });
    draw();
    const pop = h("div", { class: "g-hpop" },
      item("昇順で並べ替え", () => gSortBy(ci, 1), "asc"),
      item("降順で並べ替え", () => gSortBy(ci, -1), "desc"),
      gSorted() ? item("並べ替えを外す", () => gSortBy(-1, 1), "nosort") : null,
      h("div", { class: "g-msep" }),
      h("div", { class: "g-hlabel" }, "値で絞り込み"),
      search,
      h("label", { class: "g-hv" }, allBox, " （すべて選択）"),
      list,
      more,
      h("div", { class: "row" },
        button("絞り込む", apply, { class: "primary", "data-a": "ok" }),
        button("この列の絞り込みを外す", () => { delete G.colFilter[ci]; G.shown = G_ROWS; gRedrawAll(); }, { "data-a": "clear" })),
      h("div", { class: "g-msep" }),
      col.isKey ? null : item("この列を隠す", () => gHideCols([ci]), "hide"),
      col.free ? item("列の名前を変える…", () => gRenameCol(ci), "rename") : null,
      col.free ? item("この列を消す…", () => gDropCol(ci), "drop") : null);
    pop.addEventListener("keydown", (e) => {
      e.stopPropagation();
      if (e.isComposing || e.keyCode === 229) return;
      if (gMenuKeys(pop, e, "button, input")) return;
      // Enter in the search or on a value narrows, as the button does.
      if (e.key === "Enter" && e.target instanceof HTMLInputElement) {
        e.preventDefault();
        apply();
        return;
      }
      if (e.key !== "Escape") return;
      e.preventDefault();
      gCloseMenus();
      gFocusBack();
    });
    pop.addEventListener("contextmenu", (e) => e.preventDefault());
    gPlace(pop, x, y);
    search.focus();
  }

  // ---- columns: shown or hidden, their widths, the free ones ----

  function gHideCols(list) {
    for (const ci of list) {
      const col = G.cols[ci];
      if (col.isKey) continue;
      G.pref.hidden.add(col.key);
      // Hiding the column the rows are sorted by would leave a sort nobody sees.
      if (G.sort.ci === ci) {
        G.sort = { ci: -1, dir: 1 };
        G.rank = null;
      }
      delete G.colFilter[ci];
    }
    gSavePref();
    gRedrawAll();
  }

  // gEmptyCols lists the columns no row has a value in.
  function gEmptyCols() {
    const rows = G.rows.filter((r) => !gBlank(r));
    return G.live.filter((i) => !G.cols[i].isKey && rows.every((r) => r.cells[i] === ""));
  }

  function gColsDialog() {
    gCommitEdit();
    gCloseMenus();
    const boxes = G.live.map((ci) => {
      const col = G.cols[ci];
      const b = h("input", { type: "checkbox", checked: col.isKey || !G.pref.hidden.has(col.key), disabled: col.isKey });
      b.dataset.ci = ci;
      return h("label", { class: "g-hv", title: gColTip(col) }, b, " " + col.title + (col.free ? "（自由列）" : ""));
    });
    const apply = () => {
      for (const l of boxes) {
        const b = l.firstChild, col = G.cols[+b.dataset.ci];
        if (b.disabled) continue;
        if (b.checked) G.pref.hidden.delete(col.key);
        else G.pref.hidden.add(col.key);
      }
      if (gSorted() && G.pref.hidden.has(G.cols[G.sort.ci].key)) {
        G.sort = { ci: -1, dir: 1 };
        G.rank = null;
      }
      gSavePref();
      gRedrawAll();
    };
    for (const l of boxes) l.firstChild.addEventListener("change", apply);
    const body = h("div", { id: "g-colsdlg" },
      lead("表に出す列を選びます。隠した列の値はそのまま残り、貼り付けや置換は隠した列に触りません。行を見分ける列は隠せません。選んだ内容と列幅は、この PC の設定に表ごとに覚えます（案件のファイルには書きません）。", "dim"),
      h("div", { class: "row" },
        button("空の列を隠す", () => {
          const empty = new Set(gEmptyCols());
          for (const l of boxes) if (empty.has(+l.firstChild.dataset.ci)) l.firstChild.checked = false;
          apply();
        }, { id: "gv-empty", title: "どの行にも値のない列を、まとめて隠します" }),
        button("すべて出す", () => { for (const l of boxes) l.firstChild.checked = true; apply(); }, { id: "gv-all" }),
        button("列幅を元に戻す", () => { G.pref.widths = {}; gSavePref(); gRedrawAll(); }, { id: "gv-widths" })),
      h("div", { class: "g-colgrid" }, boxes));
    dialog("列の表示", body, [{ id: "ok", label: "閉じる", cls: "primary" }]).then(gFocusBack);
  }

  // gAutoFit makes a column as wide as its widest value among the rows drawn.
  function gAutoFit(c) {
    const col = gColAt(c);
    if (!col) return;
    const span = h("span", { style: "position:absolute;visibility:hidden;white-space:nowrap;font-size:13px" });
    document.body.appendChild(span);
    let w = 0;
    for (const text of [col.title + "　　"].concat(G.view.map((ri) => gShow(col, G.rows[ri].cells[G.vc[c]])))) {
      span.textContent = text;
      w = Math.max(w, span.offsetWidth);
    }
    span.remove();
    gSetWidth(c, Math.max(50, Math.min(600, w + 20)));
  }

  function gSetWidth(c, w) {
    G.pref.widths[gColAt(c).key] = Math.round(w);
    gSavePref();
    // The columns that stand still lie at places that follow from the widths.
    if (c < G.lefts.length - 1) {
      gLayout();
      render();
      return;
    }
    const el = G.wrap.querySelectorAll("#g-table col")[c + 1];
    if (el) el.style.width = Math.round(w) + "px";
    gPaintSel();
  }

  const gHeadings = (but) => G.cols.filter((c) => !c.dropped && c !== but).map((c) => c.title).concat(G.cols.filter((c) => c.was && !c.dropped && c !== but).map((c) => c.was));
  const gFilled = (ci) => G.rows.filter((r) => !gBlank(r) && !r.del && r.cells[ci] !== "").length;

  // gAddCol adds a free column: a heading the definition does not have. The
  // save writes the heading at the right end of the sheet.
  async function gAddCol() {
    if (G.busy) return;
    gCommitEdit();
    const title = await askText("列を足す", "足す列の見出しを書いてください（定義にない列 = 自由列。メモや管理用の値を置けます。生成には使われません）。保存すると、シートの右端にできます。", "", "足す");
    if (title == null) return gFocusBack();
    let key = "";
    try {
      key = await api().EditColumn(G.id, title, gHeadings(null));
    } catch (e) {
      gSay("列を足せません: " + errText(e));
      return gFocusBack();
    }
    const col = { key, title: title.trim(), col: -1, type: "", list: false, required: false, isKey: false, secret: false, free: true, choices: [], note: "", added: true, was: "", dropped: true };
    G.cols.push(col);
    for (const r of G.rows) {
      r.cells.push("");
      r.base.push("");
    }
    gMutate((ops) => ops.col(col, { dropped: false }));
    const c = G.vc.indexOf(G.cols.indexOf(col));
    if (c >= 0) {
      gSelect(G.sel.fr, c);
      gEnsureVisible(G.sel.fr, c);
    }
    gSay(`列「${col.title}」を足しました（保存すると、シートの右端にできます）`);
  }

  async function gRenameCol(ci) {
    const col = G.cols[ci];
    if (!col || !col.free || G.busy) return;
    const n = gFilled(ci);
    const title = await askText("列の名前を変える", `列「${col.title}」の新しい見出しを書いてください。${n ? `この列には値が ${n} 個入っています（値はそのまま残ります）。` : ""}保存すると、シートの見出しが変わります。`, col.title, "変える");
    if (title == null || title.trim() === col.title) return gFocusBack();
    let key = "";
    try {
      key = await api().EditColumn(G.id, title, gHeadings(col));
    } catch (e) {
      gSay("列の名前を変えられません: " + errText(e));
      return gFocusBack();
    }
    // A column of the book keeps its name until the save (the cells of the
    // draft go by it); one that was added here has no other name yet.
    const was = col.added ? "" : col.was || col.title;
    const next = { title: title.trim(), was: was === title.trim() ? "" : was };
    if (col.added) next.key = key;
    gMutate((ops) => ops.col(col, next));
    gSay(`列の見出しを「${next.title}」にしました`);
  }

  async function gDropCol(ci) {
    const col = G.cols[ci];
    if (!col || !col.free || G.busy) return;
    const n = gFilled(ci);
    if (n && !(await ask("列を消す", `列「${col.title}」には値が ${n} 個入っています。列を消すと、保存のときに値も消えます（保存するまでは Ctrl+Z で戻せます）。消しますか。`, "消す"))) return gFocusBack();
    gMutate((ops) => ops.col(col, { dropped: true }));
    gSay(`列「${col.title}」を消しました（保存すると、シートから消えます。Ctrl+Z で戻せます）`);
  }

  // ---- search and replace ----

  function gFindOpen(replace) {
    if (!G || G.busy) return;
    gCommitEdit();
    gCloseList();
    const F = st.edit.find;
    const g = gRange();
    F.range = null;
    if (G.view.length && (g.r1 > g.r0 || g.c1 > g.c0)) {
      const uids = new Set(), cis = new Set();
      for (let r = g.r0; r <= g.r1; r++) uids.add(gRowAt(r).uid);
      for (let c = g.c0; c <= g.c1; c++) cis.add(G.vc[c]);
      F.range = { uids, cis };
    }
    F.onlySel = !!F.range;
    F.open = true;
    F.replace = replace;
    F.said = "";
    gFindDraw(true);
    gFit();
  }

  function gFindClose() {
    st.edit.find.open = false;
    gFindDraw(false);
    gFit();
    gFocusBack();
  }

  function gFindSay(text) {
    st.edit.find.said = text;
    const el = $("gf-info");
    if (el) el.textContent = text;
  }

  function gFindDraw(focus) {
    const bar = $("g-findbar"), F = st.edit.find;
    if (!bar) return;
    bar.textContent = "";
    bar.hidden = !F.open;
    if (!F.open) return;
    const q = h("input", { type: "text", id: "gf-q", value: F.q, placeholder: "検索する文字", oninput: (e) => { F.q = e.target.value; } });
    const rep = F.replace ? h("input", { type: "text", id: "gf-r", value: F.r, placeholder: "置換後の文字", oninput: (e) => { F.r = e.target.value; } }) : null;
    const box = (id, label, key, off) => h("label", { class: "g-fopt" }, h("input", { type: "checkbox", id, checked: F[key] && !off, disabled: off, onchange: (e) => { F[key] = e.target.checked; } }), " " + label);
    const scope = Object.assign(select([["sheet", "今のシート"], ["all", "全シート"]], F.scope, (v) => { F.scope = v; gFindDraw(true); }), { id: "gf-scope", title: "全シート: 最後を過ぎると、次のシートへ移ります" });
    add(bar, [
      q, rep, scope,
      F.range ? box("gf-sel", "選択範囲のみ", "onlySel", F.scope === "all") : null,
      box("gf-case", "大文字と小文字を区別", "cs"),
      box("gf-whole", "セル全体が一致", "whole"),
      button("前へ", () => gFindStep(-1), { id: "gf-prev" }),
      button("次へ", () => gFindStep(1), { id: "gf-next" }),
      F.replace ? [button("置換", gReplaceOne, { id: "gf-rep" }), button("すべて置換", gReplaceAll, { id: "gf-all" })] : button("置換の欄を出す", () => gFindOpenKeep(true), { id: "gf-more", class: "link" }),
      h("span", { class: "dim small", id: "gf-info" }, F.said),
      button("×", gFindClose, { id: "gf-close", class: "link", title: "閉じる（Esc）" }),
    ]);
    bar.onkeydown = (e) => {
      e.stopPropagation();
      // Enter and Esc while the IME is converting are the IME's.
      if (e.isComposing || e.keyCode === 229) return;
      const lk = e.key.toLowerCase();
      if (e.key === "Escape") {
        e.preventDefault();
        gFindClose();
      } else if (e.key === "Enter" && e.target.tagName === "INPUT" && e.target.type === "text") {
        e.preventDefault();
        gFindStep(e.shiftKey ? -1 : 1);
      } else if ((e.ctrlKey || e.metaKey) && (lk === "f" || lk === "h")) {
        e.preventDefault();
        gFindOpenKeep(lk === "h");
      } else if ((e.ctrlKey || e.metaKey) && ["r", "d", "s", "p"].includes(lk)) e.preventDefault();
    };
    if (focus) {
      q.focus();
      q.select();
    }
  }

  // gFindOpenKeep switches the bar between search and replace without
  // touching the range it was opened for.
  function gFindOpenKeep(replace) {
    st.edit.find.replace = replace;
    gFindDraw(true);
    gFit();
  }

  function gFindOpts() {
    const F = st.edit.find, hidden = {};
    for (const k in st.edit.prefs) hidden[k] = st.edit.prefs[k].hidden || [];
    return { case: F.cs, whole: F.whole, secrets: !!G.show, hidden };
  }

  function gHit(text) {
    const F = st.edit.find;
    const a = F.cs ? text : text.toLowerCase(), b = F.cs ? F.q : F.q.toLowerCase();
    return F.whole ? a === b : a.includes(b);
  }

  // gMatches lists the cells of this sheet that hold the text: [place of the
  // row in G.full, place of the column among the ones shown]. The rows a
  // filter hides and the columns that are hidden are not searched; a secret
  // column is searched only while the secrets are shown.
  function gMatches() {
    const F = st.edit.find;
    if (!F.q) return [];
    const only = F.scope === "sheet" && F.onlySel && F.range ? F.range : null;
    const out = [];
    G.full.forEach((ri, pos) => {
      const r = G.rows[ri];
      if (only && !only.uids.has(r.uid)) return;
      for (let c = 0; c < G.vc.length; c++) {
        const ci = G.vc[c], col = G.cols[ci];
        if (only && !only.cis.has(ci)) continue;
        if (col.secret && !G.show) continue;
        if (gHit(r.cells[ci])) out.push([pos, c]);
      }
    });
    return out;
  }

  // gFindGo puts the cursor on a match, drawing more rows if it lies beyond
  // the ones that are drawn.
  function gFindGo(m, i) {
    const F = st.edit.find;
    const ri = G.full[m[i][0]];
    let vr = G.view.indexOf(ri);
    if (vr < 0) {
      vr = gReveal(ri);
      gRenderBody();
    }
    G.sel = { ar: vr, ac: m[i][1], fr: vr, fc: m[i][1] };
    gPaintSel();
    gEnsureVisible(vr, m[i][1]);
    gFindSay(`${m.length} 件中 ${i + 1} 件目` + (F.scope === "all" && F.all ? `（全シート ${F.all} 件）` : ""));
  }

  async function gFindStep(dir) {
    const F = st.edit.find;
    if (!G || G.busy) return;
    if (!F.q) {
      gFindSay("検索する文字を書いてください");
      return;
    }
    gCommitEdit();
    const m = gMatches();
    const here = G.full.indexOf(G.view[G.sel.fr]);
    const at = here * 1000 + G.sel.fc;
    let i = dir > 0 ? m.findIndex(([p, c]) => p * 1000 + c > at) : m.map(([p, c]) => p * 1000 + c < at).lastIndexOf(true);
    if (i < 0 && F.scope === "all" && (await gFindOther(dir))) return;
    if (!m.length) {
      gFindSay(F.scope === "all" ? "どのシートにも見つかりません" : "見つかりません");
      return;
    }
    if (i < 0) i = dir > 0 ? 0 : m.length - 1;
    gFindGo(m, i);
  }

  // gFindOther goes on with the search in the next sheet that holds the
  // text. It tells whether it did.
  async function gFindOther(dir) {
    const F = st.edit.find;
    await gSaveDraft(G);
    let counts = [];
    try {
      counts = await api().EditFind(F.q, gFindOpts());
    } catch (e) {
      gFindSay(errText(e));
      return true;
    }
    F.all = counts.reduce((n, c) => n + c.count, 0);
    const ids = st.edit.list.sheets.map((s) => s.id), has = new Set(counts.map((c) => c.sheet));
    const from = ids.indexOf(G.id), n = ids.length;
    for (let k = 1; k < n; k++) {
      const id = ids[(((from + dir * k) % n) + n) % n];
      if (!has.has(id)) continue;
      F.focus = true;
      await gSwitch(id, () => {
        const m = gMatches();
        if (!m.length) return;
        const i = dir > 0 ? 0 : m.length - 1;
        const vr = gReveal(G.full[m[i][0]]);
        G.sel = { ar: vr, ac: m[i][1], fr: vr, fc: m[i][1] };
        G.jumped = true;
        F.said = `シート「${G.v.name}」の ${m.length} 件中 ${i + 1} 件目（全シート ${F.all} 件）`;
      });
      return true;
    }
    return false;
  }

  // gReplaced is the value of a cell after the replacement, or null when the
  // column has choices and the outcome is none of them: the cell is left.
  function gReplaced(col, v) {
    const F = st.edit.find;
    let out;
    if (F.whole) out = gNorm(col, F.r);
    else {
      const re = new RegExp(F.q.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), F.cs ? "g" : "gi");
      out = gNorm(col, v.replace(re, () => F.r));
    }
    if (col.choices.length && out !== "" && !col.choices.includes(out)) return null;
    return out;
  }

  function gReplaceOne() {
    const F = st.edit.find;
    if (!G || G.busy || !F.q) return;
    gCommitEdit();
    const here = G.full.indexOf(G.view[G.sel.fr]);
    const hit = gMatches().find(([p, c]) => p === here && c === G.sel.fc);
    let left = "";
    if (hit) {
      const ci = G.vc[hit[1]], col = G.cols[ci], row = G.rows[G.full[hit[0]]];
      const nv = gReplaced(col, row.cells[ci]);
      if (nv === null) left = "置換後の値が選択肢にないため飛ばしました。";
      else gMutate((ops) => ops.set(row, ci, nv));
    }
    gFindStep(1).then(() => { if (left) gFindSay(left + st.edit.find.said); });
  }

  async function gReplaceAll() {
    const F = st.edit.find;
    if (!G || G.busy) return;
    if (!F.q) {
      gFindSay("検索する文字を書いてください");
      return;
    }
    gCommitEdit();
    const m = gMatches();
    let other = null, rest = [];
    if (F.scope === "all") {
      await gSaveDraft(G);
      try {
        rest = (await api().EditFind(F.q, gFindOpts())).filter((c) => c.sheet !== G.id);
      } catch (e) {
        gFindSay(errText(e));
        return;
      }
      const n = rest.reduce((k, c) => k + c.count, 0);
      if (!m.length && !n) {
        gFindSay("どのシートにも見つかりません");
        return;
      }
      const where = rest.length ? `、ほかのシート ${rest.length} 枚の ${n} 件（${rest.map((c) => `${c.name} ${c.count}`).join("、")}）` : "";
      if (!(await ask("全シートで置換する", `「${F.q}」を「${F.r}」に置換します。このシートの ${m.length} 件${where}。\n置換は下書きに入ります（パラメータブックは「保存」まで変わりません）。ほかのシートの分は、シートを切り替えるまで Ctrl+Z で戻せます。置換しますか。`, "置換する"))) return;
      if (n) {
        try {
          other = await api().EditReplace(F.q, F.r, gFindOpts(), G.id);
        } catch (e) {
          gFindSay(errText(e));
          return;
        }
      }
    } else if (!m.length) {
      gFindSay("見つかりません");
      return;
    }
    let done = 0, left = 0;
    gMutate((ops) => {
      for (const [pos, c] of m) {
        const ci = G.vc[c], col = G.cols[ci], row = G.rows[G.full[pos]];
        const nv = gReplaced(col, row.cells[ci]);
        if (nv === null || row.del || row.formula.has(ci)) left++;
        else if (ops.set(row, ci, nv)) done++;
      }
      if (other && other.after.length) ops.parts(other.before, other.after);
    });
    const said = [`${done} 件を置換しました`];
    if (other) {
      const n = other.counts.reduce((k, c) => k + c.count, 0);
      left += other.counts.reduce((k, c) => k + c.skipped, 0);
      said[0] = `このシートの ${done} 件と、ほかのシート ${other.after.length} 枚の ${n} 件を置換しました`;
      try {
        st.edit.list = await api().EditSheets();
        if (st.home) st.home.draft = st.edit.list.draft;
        gSheetLabels();
      } catch (e) {
        G.trouble = errText(e);
      }
    }
    if (left) said.push(`${left} 件は飛ばしました（消す行・式のセル・置換後の値が選択肢にないセル）`);
    gFindSay(said.join("。"));
    gStatus();
  }

  // ---- keys and the mouse ----

  // gJumpTarget is where Ctrl+arrow lands, as in Excel.
  function gJumpTarget(r, c, dr, dc) {
    const R = G.view.length - 1, C = G.vc.length - 1;
    const inside = (y, x) => y >= 0 && y <= R && x >= 0 && x <= C;
    const filled = (y, x) => !!gRowAt(y).cells[G.vc[x]];
    if (!inside(r + dr, c + dc)) return [r, c];
    if (filled(r, c) && filled(r + dr, c + dc)) {
      while (inside(r + dr, c + dc) && filled(r + dr, c + dc)) {
        r += dr;
        c += dc;
      }
      return [r, c];
    }
    r += dr;
    c += dc;
    while (inside(r + dr, c + dc) && !filled(r, c)) {
      r += dr;
      c += dc;
    }
    return [r, c];
  }

  function gKey(e) {
    if (!G || G.edit || gDialogOpen() || e.target.closest(".g-editor")) return;
    const k = e.key, ctrl = e.ctrlKey || e.metaKey, lk = k.toLowerCase();
    const R = G.view.length - 1, C = G.vc.length - 1;
    const done = () => {
      e.preventDefault();
      e.stopPropagation();
    };
    if (ctrl) {
      if (lk === "c") { done(); gCopy(false); return; }
      if (lk === "x") { done(); gCopy(true); return; }
      if (lk === "v") { done(); gPaste(); return; }
      if (lk === "z" && e.shiftKey) { done(); gUndo(true); return; }
      if (lk === "z") { done(); gUndo(false); return; }
      if (lk === "y") { done(); gUndo(true); return; }
      if (lk === "d") { done(); gFillDown(false); return; }
      if (lk === "r") { done(); gFillDown(true); return; }
      if (lk === "a") { done(); gSelect(0, 0, R, C); return; }
      if (lk === "s") { done(); gSaveGo(); return; }
      if (lk === "f") { done(); gFindOpen(false); return; }
      if (lk === "h") { done(); gFindOpen(true); return; }
      if (k === "+" || (e.shiftKey && (k === "=" || k === ";"))) { done(); gInsertAt(false); return; }
      if (k === "-") { done(); gDeleteRows(); return; }
      if (k === "Home") { done(); if (e.shiftKey) gMove(-G.sel.fr, -G.sel.fc, true); else gSelect(0, 0); return; }
      if (k === "End") {
        done();
        let last = 0;
        G.view.forEach((ri, r) => { if (!gBlank(G.rows[ri])) last = r; });
        if (e.shiftKey) gMove(last - G.sel.fr, C - G.sel.fc, true);
        else gSelect(last, C);
        return;
      }
      if (G_ARROWS[k]) {
        done();
        const [tr, tc] = gJumpTarget(G.sel.fr, G.sel.fc, G_ARROWS[k][0], G_ARROWS[k][1]);
        gMove(tr - G.sel.fr, tc - G.sel.fc, e.shiftKey);
        return;
      }
      if (k === " ") { done(); gSelect(0, G.sel.ac, R, G.sel.fc); return; }
      return;
    }
    if (k === "ContextMenu" || (k === "F10" && e.shiftKey)) {
      done();
      const cur = G.tds[G.sel.fr] && G.tds[G.sel.fr][G.sel.fc];
      const b = cur ? cur.getBoundingClientRect() : G.wrap.getBoundingClientRect();
      gCellMenu(b.left + 12, b.bottom);
      return;
    }
    if (k === " " && e.shiftKey) { done(); gSelect(G.sel.ar, 0, G.sel.fr, C); return; }
    if (e.altKey && (k === "ArrowUp" || k === "ArrowDown")) { done(); gMoveRows(k === "ArrowUp" ? -1 : 1); return; }
    if (G_ARROWS[k]) { done(); gMove(G_ARROWS[k][0], G_ARROWS[k][1], e.shiftKey); return; }
    if (k === "Tab") { done(); gTab(e.shiftKey); return; }
    if (k === "Enter") { done(); gEnterDown(e.shiftKey); return; }
    if (k === "PageDown") { done(); gMove(20, 0, e.shiftKey); return; }
    if (k === "PageUp") { done(); gMove(-20, 0, e.shiftKey); return; }
    if (k === "Home") { done(); gMove(0, -G.sel.fc, e.shiftKey); return; }
    if (k === "End") { done(); gMove(0, C - G.sel.fc, e.shiftKey); return; }
    if (k === "F2") { done(); gBeginEdit(null); return; }
    if ((k === " " || k === "F4") && gColAt(G.sel.fc).choices.length) { done(); gOpenList(); return; }
    if (k === "Delete") { done(); gClear(); return; }
    if (k === "Backspace") { done(); gBeginEdit(""); return; }
    if (k === "Escape") { done(); gSelect(G.sel.fr, G.sel.fc); return; }
    // Typing starts editing: the editor takes the focus during this
    // keydown, so the key itself (or the composition of the IME) lands in it.
    if ((k.length === 1 && !e.altKey) || k === "Process") {
      e.stopPropagation();
      gBeginEdit("");
    }
  }

  function gCellAt(x, y) {
    const el = document.elementFromPoint(x, y);
    if (!el) return null;
    const td = el.closest("#g-body td[data-r]");
    if (td) return { r: +td.dataset.r, c: +td.dataset.c };
    const rh = el.closest("#g-body th.g-rh");
    if (rh) return { r: +rh.dataset.r, c: null };
    const ch = el.closest("#g-table thead th[data-c]");
    if (ch) return { r: null, c: +ch.dataset.c };
    return null;
  }

  function gMouseDown(e) {
    if (e.button !== 0 || e.target.closest(".g-editor")) return;
    const opt = e.target.closest(".g-opt");
    if (opt) {
      e.preventDefault();
      gPickList(+opt.dataset.i);
      return;
    }
    if (e.target.closest("#g-list")) {
      e.preventDefault();
      return;
    }
    if (e.target.id === "g-dd") {
      e.preventDefault();
      const open = !!G.list;
      gCloseList();
      if (!open) gOpenList();
      else G.wrap.focus({ preventScroll: true });
      return;
    }
    gCloseList();
    if (G.edit) gCommitEdit();
    const hm = e.target.closest(".g-hm");
    if (hm) {
      e.preventDefault();
      const b = hm.getBoundingClientRect();
      gHeaderMenu(G.vc[+hm.dataset.hm], b.left, b.bottom + 2);
      return;
    }
    const rz = e.target.closest(".g-rz");
    if (rz) {
      const c = +rz.dataset.rz;
      gDrag = { mode: "rz", c, x: e.clientX, w: zBox(G.wrap.querySelectorAll("#g-table col")[c + 1]).width || gColWidth(gColAt(c)), nw: 0 };
      e.preventDefault();
      e.stopPropagation();
      return;
    }
    if (e.target.id === "g-fill") {
      gDrag = { mode: "fill", g: gRange(), ft: null };
      e.preventDefault();
      return;
    }
    const at = e.target.closest(".g-corner") ? { all: true } : gCellAt(e.clientX, e.clientY);
    const R = G.view.length - 1, C = G.vc.length - 1;
    if (!at) return;
    if (at.all) gSelect(0, 0, R, C);
    else if (at.r != null && at.c != null) {
      if (e.shiftKey) {
        G.sel.fr = at.r;
        G.sel.fc = at.c;
        gPaintSel();
      } else gSelect(at.r, at.c);
      gDrag = { mode: "cell" };
    } else if (at.r != null) {
      if (e.shiftKey) {
        G.sel.fr = at.r;
        G.sel.ac = 0;
        G.sel.fc = C;
        gPaintSel();
      } else gSelect(at.r, 0, at.r, C);
      gDrag = { mode: "row" };
    } else {
      if (e.shiftKey) {
        G.sel.fc = at.c;
        G.sel.ar = 0;
        G.sel.fr = R;
        gPaintSel();
      } else gSelect(0, at.c, R, at.c);
      gDrag = { mode: "col" };
    }
    G.wrap.focus({ preventScroll: true });
    e.preventDefault();
  }

  function gMouseMove(e) {
    if (!gDrag || !G || !G.wrap || !G.wrap.isConnected) return;
    if (gDrag.mode === "rz") {
      const w = Math.max(40, Math.min(600, Math.round(gDrag.w + zLen(e.clientX - gDrag.x))));
      const col = G.wrap.querySelectorAll("#g-table col")[gDrag.c + 1];
      if (col) col.style.width = w + "px";
      gDrag.nw = w;
      return;
    }
    const w = G.wrap.getBoundingClientRect();
    // Dragging past the edge scrolls, as in Excel.
    if (e.clientY > w.bottom - 16) G.wrap.scrollTop += 16;
    else if (e.clientY < w.top + 30) G.wrap.scrollTop -= 16;
    if (e.clientX > w.right - 16) G.wrap.scrollLeft += 24;
    else if (e.clientX < w.left + 60) G.wrap.scrollLeft -= 24;
    const at = gCellAt(Math.min(Math.max(e.clientX, w.left + 60), w.right - 4), Math.min(Math.max(e.clientY, w.top + 32), w.bottom - 4)) || {};
    if (gDrag.mode === "fill") {
      // Below the last row the fill goes on into new rows, as in Excel.
      const last = G.tds.length && G.tds[G.tds.length - 1][0];
      if (last && gDrag.g.r1 === G.view.length - 1 && !gSorted()) {
        const lr = last.getBoundingClientRect();
        if (e.clientY > lr.bottom) {
          const extra = Math.min(500, Math.ceil((e.clientY - lr.bottom) / Math.max(lr.height, 1)));
          gDrag.ft = { dir: "down", t: { r0: gDrag.g.r1 + 1, r1: gDrag.g.r1 + extra, c0: gDrag.g.c0, c1: gDrag.g.c1 } };
          gPaintSel(gDrag.ft.t);
          gFillHint(`下に ${extra} 行を足して埋めます`);
          return;
        }
      }
      if (at.r == null || at.c == null) return;
      gDrag.ft = gFillTarget(gDrag.g, at.r, at.c);
      gPaintSel(gDrag.ft ? gDrag.ft.t : null);
      if (gDrag.ft) gFillHint(`${gDrag.ft.t.r1 - gDrag.ft.t.r0 + 1} 行 × ${gDrag.ft.t.c1 - gDrag.ft.t.c0 + 1} 列を埋めます（数字で終わる値は連番。Ctrl を押しながら離すと逆）`);
      return;
    }
    if (gDrag.mode === "cell" && at.r != null && at.c != null) {
      G.sel.fr = at.r;
      G.sel.fc = at.c;
    } else if (gDrag.mode === "row" && at.r != null) G.sel.fr = at.r;
    else if (gDrag.mode === "col" && at.c != null) G.sel.fc = at.c;
    else return;
    gPaintSel();
  }

  function gMouseUp(e) {
    const d = gDrag;
    gDrag = null;
    if (!d || !G || !G.wrap || !G.wrap.isConnected) return;
    if (d.mode === "rz") {
      if (d.nw) gSetWidth(d.c, d.nw);
    } else if (d.mode === "fill") {
      if (d.ft) gFill(d.g, d.ft, e.ctrlKey || e.metaKey);
      else gPaintSel();
    }
  }

  // gDocKey: while the table is on the screen, the keys that would open the
  // search of the browser or load the page anew are the table's.
  function gDocKey(e) {
    if (st.page !== "edit" || !G || !G.wrap || !G.wrap.isConnected || !(e.target instanceof Element)) return;
    if (e.key === "F5") {
      e.preventDefault();
      return;
    }
    const lk = e.key.toLowerCase();
    if (!(e.ctrlKey || e.metaKey) || !["r", "f", "h", "p"].includes(lk)) return;
    // The table and the bar of the search take them by themselves; the
    // editor of a cell does not.
    if (e.target.closest("#g-wrap, #g-findbar") && !e.target.closest(".g-editor")) return;
    e.preventDefault();
    e.stopPropagation();
    if ((lk === "f" || lk === "h") && !gDialogOpen()) gFindOpen(lk === "h");
  }

  // gFit caps the table at the bottom edge of the window from where its top is.
  // G_HELP is the ⓘ of the table: how it is written in (spec 14.30.5).
  const G_HELP = () => tip("Excel と同じ操作で書けます。直した内容は「保存」を押すまでパラメータブックに入りません。\nセルを選んで打つ・Ctrl+C / Ctrl+V で Excel と相互にコピーと貼り付け・Ctrl+D で上の値を下へ・右下の ■ をドラッグして連番・Ctrl+F / Ctrl+H で検索と置換・右クリックでメニュー・見出しの ▾ で並べ替えと絞り込み・Ctrl+Z で元に戻す・Alt+Enter でセルの中の改行。行番号は、パラメータブックの行番号です。直した内容は下書きとして残り、「保存」を押すまでパラメータブックは変わりません。\n「保存してチェック」は、保存に続けて「チェックだけ」（コンフィグは生成せずに、値の誤りなどを調べる）を行います。指摘を直しに来たときに使います。入れた行・動かした行は、保存するとシートのその位置に入ります。▼ の一覧は、複数のセルを選んでいれば、まとめて入ります。");

  function gFit() {
    const w = G && G.wrap;
    if (!w || !w.isConnected) return;
    // The line under the table (the whole text of the cell) stays in sight.
    const under = $("g-under") ? $("g-under").offsetHeight + 6 : 0;
    // Less what the toasts take under the page (toastRoom).
    const room = parseFloat($("main").style.marginBottom) || 0;
    const hgt = Math.max(180, Math.floor(zLen(window.innerHeight) - zBox(w).top - 20 - under - room));
    if (w.style.maxHeight !== hgt + "px") {
      w.style.maxHeight = hgt + "px";
      gPaintSel();
    }
  }

  // ---- the page ----

  // draftNote tells, on the screens that work on the saved book, that the
  // table holds changes that are not in it yet.
  function draftNote() {
    const n = st.home ? st.home.draft : 0;
    if (!n) return null;
    return h("div", { class: "box warn", id: "draft-note" },
      `保存していない変更が ${n} 件あります（表の編集の下書き）。「生成とチェック」などは、保存済みのパラメータブックで動きます。 `,
      button("下書きを保存する", saveDraftHere, { class: "link", id: "draft-save" }),
      " ",
      button("表で編集", () => openEdit(null), { class: "link" }));
  }

  // saveDraftHere saves the draft of the table editor from the screen that
  // tells of it, and reads the screen again.
  async function saveDraftHere() {
    const res = await saveBook("表の変更を保存しています");
    if (!res) return;
    await run("読み直しています", async () => {
      if (st.home) st.home = await api().Home();
      if (st.page === "mapping") {
        st.map.view = await api().Mapping();
        st.map.dform = null;
        st.mig.msg = res.message || "";
        st.mig.detail = res.detail || null;
      } else toast(res.message, "", res.detail);
    });
    loadNext();
  }

  // gSheetLabels writes the names of the sheets to choose from anew (the
  // number of changes of their drafts is in them).
  function gSheetLabels() {
    const sel = $("g-sheet");
    if (!sel || !st.edit.list) return;
    const by = new Map(st.edit.list.sheets.map((s) => [s.id, s]));
    for (const o of sel.options) if (by.has(o.value)) o.textContent = gSheetLabel(by.get(o.value));
  }

  const gSheetLabel = (s) => (s.missing ? `${s.name}${s.draft ? `（下書き ${s.draft} 件）` : ""}` : `${s.name}（${s.rows} 行${s.draft ? `・下書き ${s.draft} 件` : ""}）`);

  // makeNewBook makes the empty book of a new build and opens its sheet of
  // the devices (spec 14.25.3).
  async function makeNewBook() {
    let said = null;
    await run("空のパラメータブックを作っています", async () => {
      said = await api().NewBook();
      st.home = await api().Home();
    });
    if (!said) return;
    st.edit.msg = said.join("\n");
    openEdit({ sheet: "devices" });
  }

  // ---- the findings on the cells of the table (spec 14.52) ----
  // st.edit.fx holds the findings of the result the table was opened from:
  // their cells are marked red; a cell whose finding went away after a
  // check of its device with the draft is marked green. A finding is told
  // apart by its sheet, the values of its key, its device and its column
  // (cid): the row may move with the draft.
  const fxCid = (f) => [f.device, f.sheet, (f.keys || []).join("\u0001"), f.colKey || "", f.sheet ? "" : f.at].join("\u0000");
  const fxOpen = (f) => f && (f.state === "open" || f.state === "fix") && f.severity !== "info";

  function fxStart(finding) {
    const v = st.res && st.res.view;
    const list = v && !v.draft ? v.findings.filter(fxOpen) : finding && fxOpen(finding) ? [finding] : [];
    if (finding && fxOpen(finding) && !list.some((f) => f.key === finding.key)) list.push(finding);
    st.edit.fx = { list, fixed: new Map(), open: finding ? fxCid(finding) : "", pending: new Set(), timer: 0, busy: false, err: "", done: 0 };
  }

  // fxRowKeys gives the values of the key of a row of the table, the device
  // apart, as a text to look a finding up by.
  function fxRowKeys(r) {
    const vals = [];
    G.cols.forEach((c, ci) => { if (c.isKey && ci !== G.v.device && !c.dropped) vals.push(r.cells[ci]); });
    return vals.sort().join("\u0001");
  }

  // fxBuild finds the cells of the findings on the sheet of the table:
  // G.fx maps "uid|ci" to { f, state }.
  function fxBuild() {
    if (!G) return;
    G.fx = new Map();
    const fx = st.edit.fx;
    if (!fx) return;
    const byKey = new Map();
    for (const r of G.rows) {
      if (r.row === 0 || r.del) continue;
      const dev = G.v.device >= 0 ? r.cells[G.v.device] : "";
      byKey.set(dev + "\u0000" + fxRowKeys(r), r);
    }
    const byRow = new Map(G.rows.filter((r) => r.row > 0).map((r) => [r.row, r]));
    const place = (f) => {
      let r = null, ci = -1;
      const onSheet = f.sheet === G.id || (f.at && f.at.slice(0, f.at.lastIndexOf("!")) === G.v.name);
      if (!onSheet) return null;
      if (f.sheet === G.id && f.keys && f.keys.length) r = byKey.get((G.v.device >= 0 ? f.device : "") + "\u0000" + f.keys.slice().sort().join("\u0001")) || null;
      const m = f.at ? /!([A-Z]+)(\d+)$/.exec(f.at) : null;
      if (!r && m) r = byRow.get(+m[2]) || null;
      if (!r) return null;
      if (f.colKey) ci = G.cols.findIndex((c) => c.key === f.colKey && !c.dropped);
      if (ci < 0 && m) {
        const col = [...m[1]].reduce((n, ch) => n * 26 + ch.charCodeAt(0) - 64, 0) - 1;
        ci = G.cols.findIndex((c) => c.col === col && !c.dropped);
      }
      if (ci < 0) ci = G.cols.findIndex((c, i) => c.isKey && i !== G.v.device && !c.dropped);
      return ci < 0 ? null : { r, ci };
    };
    const put = (f, state) => {
      const p = place(f);
      if (!p) return;
      const k = p.r.uid + "|" + p.ci;
      const had = G.fx.get(k);
      if (had && had.state === "bad") {
        if (state === "bad") had.more.push(f);
        return;
      }
      G.fx.set(k, { f, state, more: [], cid: fxCid(f) });
    };
    for (const f of fx.fixed.values()) put(f, "fixed");
    for (const f of fx.list) put(f, "bad");
  }

  // fxAt gives the mark of a cell of the view (null = none).
  function fxAt(vr, c) {
    if (!G || !G.fx || !G.fx.size) return null;
    const r = gRowAt(vr);
    return r ? G.fx.get(r.uid + "|" + G.vc[c]) || null : null;
  }

  // fxCounts: the cells of this sheet still to put right, and those put
  // right.
  function fxCounts() {
    let bad = 0, fixed = 0;
    if (G && G.fx) for (const m of G.fx.values()) m.state === "bad" ? bad++ : fixed++;
    return { bad, fixed };
  }

  // fxChanged notes the devices of the rows a change touched, and checks
  // them again a moment after the last change.
  function fxChanged(tx) {
    const fx = st.edit.fx;
    if (!fx || !G) return;
    for (const o of tx) {
      if (!o.r) continue;
      let dev = G.v.device >= 0 ? o.r.cells[G.v.device] : "";
      if (!dev || dev === "*" || dev.startsWith("@")) dev = st.edit.forDevice || "";
      if (dev) fx.pending.add(dev);
    }
    if (!fx.pending.size) return;
    clearTimeout(fx.timer);
    fx.timer = setTimeout(fxRecheck, 600);
  }

  async function fxRecheck() {
    const fx = st.edit.fx;
    if (!fx || !G) return;
    if (fx.busy || G.edit) {
      clearTimeout(fx.timer);
      fx.timer = setTimeout(fxRecheck, 600);
      return;
    }
    const devs = [...fx.pending];
    fx.pending.clear();
    if (!devs.length) return;
    fx.busy = true;
    fx.err = "";
    fxNote();
    const g = G;
    try {
      await gSaveDraft(g);
      for (const dev of devs) {
        const v = await api().Recheck(dev);
        const now = v.findings.filter(fxOpen);
        const seen = new Set(now.map(fxCid));
        for (const f of fx.list) if (f.device === dev && !seen.has(fxCid(f))) fx.fixed.set(fxCid(f), f);
        for (const c of seen) fx.fixed.delete(c);
        fx.list = fx.list.filter((f) => f.device !== dev).concat(now);
      }
      fx.done++;
    } catch (e) {
      fx.err = "チェックし直せませんでした: " + errText(e);
    }
    fx.busy = false;
    if (G !== g) return;
    fxBuild();
    gRenderBody();
    fxNote();
    if (fx.pending.size) fxRecheck();
  }

  // fxNote tells, over the table, how many cells are left to put right.
  function fxNote() {
    const el = $("fx-note");
    const fx = st.edit.fx;
    if (!el || !fx || !G) return;
    const c = fxCounts();
    el.textContent = "";
    add(el, [
      h("span", { class: "fx-key bad" }), ` 直すセル ${c.bad} 個`, "　", h("span", { class: "fx-key fixed" }), ` 直ったセル ${c.fixed} 個`,
      fx.busy ? h("span", { class: "dim" }, "　チェックしています…") : null,
      fx.err ? h("span", { class: "g-bad" }, "　" + fx.err) : null,
      !fx.busy && !fx.err && fx.done && !c.bad ? h("span", { class: "fx-ok" }, "　このシートの指摘は、すべて直りました。保存して「チェック」で確かめます") : null,
    ]);
  }

  // fxHelp tells what the column takes (its type, choices, range, note).
  function fxHelp(col) {
    const parts = [];
    if (col.type) parts.push("書くもの: " + (TYPE_WORDS[col.type] || col.type) + (col.list ? "（カンマで区切って複数）" : ""));
    if (col.choices && col.choices.length) parts.push("書ける値: " + (col.choices.length <= 20 ? col.choices.join("・") : col.choices.slice(0, 20).join("・") + ` ほか ${col.choices.length - 20} 個（▼で選べます）`));
    if (col.note) parts.push(col.note);
    return parts;
  }

  // fxPlace shows the balloon of the cell of the cursor, if it is marked, or
  // of the finding the table was opened for.
  function fxPlace() {
    const old = $("fx-balloon");
    if (old) old.remove();
    const fx = st.edit.fx;
    if (st.page !== "edit" || !fx || !G || !G.wrap || G.edit || !G.fx || !G.fx.size) return;
    let vr = G.sel.fr, c = G.sel.fc, m = fxAt(vr, c);
    if (!m && fx.open) {
      // The cell of the finding the table was opened for, while the cursor
      // is on it or on no other mark.
      for (const [k, x] of G.fx) {
        if (x.cid !== fx.open) continue;
        const [uid, ci] = k.split("|").map(Number);
        const v2 = G.view.findIndex((ri) => G.rows[ri].uid === uid), c2 = G.vc.indexOf(ci);
        if (v2 === vr && c2 === c) m = x;
        break;
      }
    }
    if (!m || m.hidden) return;
    const td = G.tds[vr] && G.tds[vr][c];
    if (!td) return;
    const r = gRowAt(vr), ci = G.vc[c], col = G.cols[ci];
    const f = m.f;
    const cur = r.cells[ci] || "";
    const shownCur = col.secret && !G.show ? (cur ? "●●●●" : "（空）") : cur === "" ? "（空）" : cur;
    const sec = (title, ...body) => h("div", { class: "fx-sec" }, h("div", { class: "fx-h" }, title), ...body);
    const fixed = m.state === "fixed";
    const hasVal = !fixed && f.hasValue && f.value !== cur;
    const box = h("div", { class: cls("fx-balloon", fixed ? "fixed" : "bad"), id: "fx-balloon" },
      button("閉じる", () => { m.hidden = true; if (fx.open === m.cid) fx.open = ""; fxPlace(); G.wrap.focus({ preventScroll: true }); }, { class: "link close" }),
      h("div", { class: "fx-title" }, fixed ? h("span", { class: "fx-ok" }, "✓ 直りました　") : h("span", { class: "tag sev-" + f.severity }, f.word), " ", h("b", null, `${f.rule} ${f.title}`)),
      fixed ? h("p", { class: "small" }, "チェックし直したら、この指摘は出なくなりました。保存して「チェック」を押すと、結果に反映されます。") : null,
      sec("何がだめか", h("div", null, f.message), m.more.length ? h("div", { class: "dim small" }, `このセルには、ほかに ${m.more.length} 件の指摘があります: ` + m.more.map((x) => x.message).join(" / ")) : null),
      fixed ? null : sec("どう直すか",
        f.fix ? h("div", null, f.fix) : null,
        ...fxHelp(col).map((t) => h("div", { class: "dim small" }, t)),
        hasVal ? h("div", { class: "row" }, button(f.value === "" ? "このセルを空にする" : `「${f.value}」にする`, () => fxUse(r, ci, f.value), { class: "primary", id: "fx-use" })) : null),
      f.oldLines && f.oldLines.length ? sec(`元のコンフィグ（${f.oldFile}）`, h("pre", { class: "fx-old" }, f.oldLines.map((l) => h("div", { class: l.above ? "dim" : null }, (l.no ? String(l.no).padStart(5) + "  " : "       ") + l.text)))) : null,
      sec("今の値", h("div", { class: "code" }, shownCur)));
    // Over the page, not inside the frame of the table: a table of a few
    // rows would hide the most of it. It follows the cell as the table is
    // scrolled (gScrolled).
    document.body.appendChild(box);
    fxStick();
  }

  // fxStick puts the balloon beside its cell: under it, or over it when
  // there is no room under it; hidden while the cell is scrolled away.
  function fxStick() {
    const box = $("fx-balloon");
    if (!box || !G || !G.wrap) return;
    const td = G.tds[G.sel.fr] && G.tds[G.sel.fr][G.sel.fc];
    if (!td) return;
    const b = zBox(td), w = zBox(G.wrap);
    const out = b.bottom < w.top || b.top > w.bottom || b.right < w.left || b.left > w.right;
    box.style.visibility = out ? "hidden" : "";
    const vw = zLen(window.innerWidth), vh = zLen(window.innerHeight);
    const bw = box.offsetWidth, bh = box.offsetHeight;
    box.style.left = Math.max(4, Math.min(b.left, vw - bw - 12)) + "px";
    const below = b.bottom + 6 + bh <= vh - 4 || b.top - bh - 6 < 4;
    box.style.top = Math.max(4, below ? b.bottom + 6 : b.top - bh - 6) + "px";
  }

  // fxUse puts the value a finding proposes into its cell.
  function fxUse(r, ci, value) {
    const vr = G.view.findIndex((ri) => G.rows[ri] === r), c = G.vc.indexOf(ci);
    if (vr < 0 || c < 0) return;
    gSetCells([[vr, c, value]]);
    gSay("セルに入れました。チェックし直しています");
    G.wrap.focus({ preventScroll: true });
  }

  // findingOverTable tells, over the table, the finding it was opened for:
  // what is wrong, where, and how to put it right (spec 14.46.4).
  function findingOverTable(f) {
    const ed = st.edit;
    const place = [f.table, f.row, f.column].filter(Boolean).join(" / ");
    const back = ed.back || ed.from;
    const where = f.at ? (G && G.target ? `${atWords(f)}（枠で囲んだセル）` : atWords(f))
      : f.sheet && G && G.id === f.sheet ? (G.target ? "枠で囲んだセル" : "この機器と行で絞った表") : "";
    return h("div", { class: "box warn", id: "edit-finding" },
      button("閉じる", () => { ed.finding = null; ed.fx = null; G.target = null; if (G) G.fx = null; render(); }, { class: "link close" }),
      h("div", null, h("b", null, `${f.rule} ${f.title}`), f.device ? `（${f.device}）` : ""),
      h("dl", { class: "finding-over" },
        place ? [h("dt", null, "場所"), h("dd", null, place, where ? h("span", { class: "dim" }, `　→ ${where}`) : null)] : null,
        h("dt", null, "内容"), h("dd", null, f.message),
        h("dt", null, "直し方"), h("dd", null, f.fix || "このチェックの直し方は、指摘の画面の説明を見てください。")),
      ed.fx ? h("div", { id: "fx-note", class: "fx-note" }) : null,
      ed.fx ? h("p", { class: "dim small" }, "指摘のあるセルを赤くしています。セルを選ぶと、横に直し方が出ます。直してセルを離れると、その機器をチェックし直して、直ったセルは緑になります（保存はしません）。") : null,
      back && back !== "edit" ? h("div", { class: "row" }, button("指摘へ戻る", () => gLeave().then(() => go(back)), { id: "edit-finding-back" })) : null);
  }

  function editPage() {
    const ed = st.edit;
    const out = [h("h1", null, "表の編集")];
    // What a save did is told once at the top right; it stays over the
    // table only when it offers what to do next (spec 14.30.5).
    if (ed.msg && !ed.redo && !ed.next) tell(ed);
    if (ed.msg || ed.redo || ed.next) out.push(h("div", { class: "box info one", id: "edit-msg" }, button("閉じる", () => { ed.msg = ""; ed.detail = null; ed.redo = null; ed.next = null; render(); }, { class: "link close" }), (ed.msg || "保存しました。").split("\n")[0], ed.detail && ed.detail.length ? tip(ed.detail.join("\n")) : null,
      ed.redo ? h("div", { class: "row" }, button("案を作り直す", () => { const hs = ed.redo; ed.msg = ""; ed.redo = null; openRedo(hs); }, { id: "edit-redo" })) : null,
      ed.next ? h("div", { class: "row" },
        ed.next.host
          ? button(`次の機器へ（${ed.next.host}・残り ${ed.next.left} 行）`, () => gGoDevice(ed.next.host), { id: "edit-next-dev" })
          : h("span", null, "すべての機器が済みです。"),
        button("新旧対照表へ戻る", () => go("mapping"), { id: "edit-to-mapping" })) : null));
    if (ed.finding && ed.list && G) out.push(findingOverTable(ed.finding));
    if (!ed.list) {
      out.push(h("p", { class: "dim" }, "パラメータブックのシートを、表として開いて直します。"), h("div", { class: "row" }, button("表を開く", () => openEdit(null), { class: "primary" })));
      return out;
    }
    if (!ed.list.hasBook && st.cas && st.cas.kind === "新規") {
      // A new build starts its book here (spec 14.25.3).
      out.push(h("p", null, "見出しだけのパラメータブックを作り、シート「機器」から 1 台目を書きます。見出しのセルのコメントに、列の説明と記入例があります。"),
        h("div", { class: "row" }, button("空のブックを作る", makeNewBook, { class: "primary", id: "new-book" })));
      return out;
    }
    if (!ed.list.hasBook || !G) {
      out.push(h("div", { class: "box info" }, ed.list.hasBook ? `パラメータブック ${ed.list.book} に、表で開けるシートがありません。` : `パラメータブック ${ed.list.book} はまだありません。「1. 取り込み」で旧コンフィグを取り込むと作られます。`),
        h("div", { class: "row" }, button("ホームへ", () => go("home"))));
      return out;
    }
    if (ed.list.lost.length) out.push(h("div", { class: "box warn" }, `下書きに、パラメータブックにもうないシートの変更があります（${ed.list.lost.join("、")}）。保存のときに、その分を捨てるかを聞きます。`));
    const have = ed.list.sheets.filter((s) => !s.missing), lack = ed.list.sheets.filter((s) => s.missing);
    const opt = (s) => h("option", { value: s.id }, gSheetLabel(s));
    const sheets = h("select", { id: "g-sheet", onchange: (e) => gSwitch(e.target.value) },
      // The sheets of the values first, the sheets of the mapping and the
      // common values apart (spec 14.18.5).
      h("optgroup", { label: "パラメータブックの値" }, have.filter((x) => !x.id.startsWith("@")).map(opt)),
      have.some((x) => x.id.startsWith("@")) ? h("optgroup", { label: "新旧対照表・共通値" }, have.filter((x) => x.id.startsWith("@")).map(opt)) : null,
      lack.length ? h("optgroup", { label: `まだシートがない表（${lack.length}）`, id: "g-lack" }, lack.map(opt)) : null);
    sheets.value = G.id;
    const devs = new Set();
    if (G.v.device >= 0) for (const r of G.rows) if (r.row !== 0 && r.cells[G.v.device]) devs.add(r.cells[G.v.device]);
    const devOpts = [["", G.cols[G.v.device] ? `すべて（${G.cols[G.v.device].title}）` : "すべて"]].concat([...devs].sort().map((d) => [d, d]));
    const refilter = () => {
      gCommitEdit();
      G.shown = G_ROWS;
      gRefilter();
      gView();
      G.sel = { ar: 0, ac: G.sel.fc, fr: 0, fc: G.sel.fc };
      gRenderBody();
    };
    const filter = h("input", { type: "text", id: "g-filter", value: G.filter, placeholder: "絞り込み（空白で区切ると、すべてを含む行）",
      oninput: (e) => { if (e.isComposing) return; G.filter = e.target.value; refilter(); },
      onkeydown: (e) => { if (!e.isComposing && (e.key === "Enter" || e.key === "Escape")) { e.preventDefault(); G.wrap.focus(); } } });
    filter.addEventListener("compositionend", (e) => { G.filter = e.target.value; refilter(); });
    const tool = (label, fn, props) => button(label, () => { fn(); gFocusBack(); }, props);
    // The sheets of the mapping of a migration come before the design data:
    // there is nothing to check yet (spec 14.23.3).
    const mapSheet = st.cas && st.cas.kind !== "新規" && (G.id === "@devices" || G.id === "@ifs");
    out.push(
      h("div", { class: "row" },
        h("span", null, "シート: "), sheets,
        G.v.device >= 0 ? Object.assign(select(devOpts, G.dev, (d) => { G.dev = d; refilter(); }), { id: "g-dev" }) : null,
        filter,
        button("保存", gSaveGo, { class: "primary", id: "g-save", title: "Ctrl+S。下書きをパラメータブックに書きます" }),
        mapSheet ? null : button("保存してチェック", gSaveCheck, { id: "g-save-check", title: "保存して、残った指摘の一覧を出します" }),
        button("表の編集を終える", gClose, { id: "g-close" })),
      // The tools used most stay in sight; the rest are in three menus
      // (spec 14.12.5).
      h("div", { class: "row g-tools" },
        tool("元に戻す", () => gUndo(false), { id: "g-undo", title: "Ctrl+Z" }),
        tool("やり直す", () => gUndo(true), { id: "g-redo", title: "Ctrl+Y" }),
        button("検索と置換", () => gFindOpen(true), { id: "g-find", title: "Ctrl+F（検索）・Ctrl+H（置換）" }),
        menu("行", "g-menu-rows", [
          tool("上に行を入れる", () => gInsertAt(false), { id: "g-ins-above", title: "Ctrl+Shift++。選んだ行数の空の行を入れます" }),
          tool("下に行を入れる", () => gInsertAt(true), { id: "g-ins-below", title: "選んだ行の数だけ、空の行を下に入れます" }),
          tool("行を複製", gDuplicateRows, { id: "g-dup", title: "選んだ行の写しを、すぐ下の新しい行に作ります" }),
          tool("行を上へ動かす", () => gMoveRows(-1), { id: "g-up", title: "Alt+↑。選んだ行を 1 行上へ動かします" }),
          tool("行を下へ動かす", () => gMoveRows(1), { id: "g-down", title: "Alt+↓。選んだ行を 1 行下へ動かします" }),
          tool("行を消す", gDeleteRows, { id: "g-del", title: "Ctrl+－。パラメータブックの行は、保存するまで消えません" }),
          tool("新しい行へ", gToEnd, { id: "g-end", title: "表の下の空の行へ移ります（打つか貼ると行になります）" })]),
        menu("列", "g-menu-cols", [
          button("列の表示", gColsDialog, { id: "g-cols", title: "表に出す列を選びます（空の列をまとめて隠せます）" }),
          button("列を足す", gAddCol, { id: "g-addcol", title: "定義にない列（自由列）を足します" })]),
        menu("下書き", "g-menu-draft", [
          button("下書きでチェック", gDraftCheck, { id: "g-draft-check", title: "ブックを書かずに、下書きの内容でチェックします" }),
          button("下書きを捨てる", gDiscard, { id: "g-discard" })]),
        // The things of the book in Excel have a menu of their own: the menu
        // of the draft holds only the draft (spec 14.48.4).
        menu("ブック", "g-menu-book", [
          button("ブックを Excel で開く", () => show(st.cas.book), { id: "g-excel", title: "パラメータブックを Excel で開きます。書いたら保存して閉じ、「読み直す」を押します" }),
          button("読み直す", gReload, { id: "g-reload", title: "Excel で直した後に、パラメータブックを読み直します（下書きは残ります）" })]),
        tool(G.show ? "秘密の値を隠す" : "秘密の値を見せる", () => { gCommitEdit(); G.show = !G.show; gRedrawAll(); }, { id: "g-show", hidden: !G.cols.some((c) => c.secret) }),
        h("span", { id: "g-help" }, G_HELP())),
      h("div", { class: "g-findbar", id: "g-findbar", hidden: true }),
      mapSheetNote(),
      G.v.missing ? h("div", { class: "box info", id: "g-missing" }, `シート「${G.v.name}」は、まだパラメータブックにありません。`, tip("下の表に行を足して「保存」を押すと、ブックにこのシートを作ってから行を書きます（何も足さなければ、シートは作りません）。")) : null,
      null);

    const head = h("tr", null, h("th", { class: "g-corner g-rh", title: "すべて選択" }));
    G.vc.forEach((ci, c) => {
      const col = G.cols[ci];
      const sorted = G.sort.ci === ci, filtered = !!G.colFilter[ci];
      head.appendChild(h("th", { "data-c": String(c), class: cls(col.isKey && "g-key", col.free && "g-free", col.col < 0 && "g-nocol", c < G.lefts.length - 1 && "g-stick", col.mark && "g-m-" + col.mark) || null,
        style: c < G.lefts.length - 1 ? `left:${G.lefts[c]}px` : null, "data-tip": gColTip(col) },
      col.title, col.required && !col.isKey ? h("span", { class: "g-req" }, " *") : null, col.secret ? h("span", { class: "g-req" }, " 🔒") : null,
      h("button", { type: "button", class: cls("g-hm", (sorted || filtered) && "on"), "data-hm": String(c), tabindex: "-1", title: "並べ替え・絞り込み・列を隠す" }, (sorted ? (G.sort.dir > 0 ? "↑" : "↓") : "") + (filtered ? "⏷" : "▾")),
      h("span", { class: "g-rz", "data-rz": String(c), title: "ドラッグで列幅を変えます（ダブルクリックで中身に合わせます）" })));
    });
    const wrap = h("div", { class: "grid-wrap", id: "g-wrap", tabindex: "0" },
      h("table", { class: "grid", id: "g-table" },
        h("colgroup", null, h("col", { style: `width:${G_RH}px` }), G.vc.map((ci) => h("col", { style: `width:${gColWidth(G.cols[ci])}px` }))),
        h("thead", null, head),
        h("tbody", { id: "g-body" })),
      h("div", { class: "g-fill", id: "g-fill", hidden: true, title: "ドラッグで埋めます（ダブルクリックで最後の行まで）" }),
      h("button", { class: "g-dd", id: "g-dd", type: "button", tabindex: "-1", hidden: true, title: "一覧から選びます（Space・F4 でも開きます）" }, "▼"),
      h("div", { class: "g-list", id: "g-list", tabindex: "-1", hidden: true }));
    // Under the table (spec 14.30.5): the whole text of the cell of the
    // cursor, and one line of the numbers.
    out.push(wrap, h("div", { class: "g-under", id: "g-under" },
      h("div", { class: "g-cellinfo small", id: "g-cell" }),
      h("div", { class: "g-status-row" },
        h("span", { class: "dim small", id: "g-status" }),
        h("span", { class: "dim small", id: "g-selinfo" }))));

    wrap.addEventListener("keydown", gKey);
    wrap.addEventListener("mousedown", gMouseDown);
    wrap.addEventListener("contextmenu", gContextMenu);
    wrap.addEventListener("dblclick", (e) => {
      if (e.target.id === "g-fill") {
        gFillToEnd();
        return;
      }
      const rz = e.target.closest(".g-rz");
      if (rz) {
        gAutoFit(+rz.dataset.rz);
        return;
      }
      if (e.target.closest(".g-hm")) return;
      const at = gCellAt(e.clientX, e.clientY);
      if (!at || at.r == null || at.c == null) return;
      gSelect(at.r, at.c);
      gBeginEdit(null);
    });
    wrap.addEventListener("scroll", () => { G.scroll = [wrap.scrollLeft, wrap.scrollTop]; fxStick(); });
    afterDraw.push(() => {
      G.wrap = wrap;
      G.edit = null;
      G.list = null;
      const list = $("g-list");
      list.addEventListener("keydown", gListKey);
      list.addEventListener("blur", () => setTimeout(() => { if (G && G.list && document.activeElement !== list) gCloseList(); }, 0));
      const F = st.edit.find;
      gFindDraw(false);
      gRenderBody();
      gFit();
      wrap.scrollLeft = G.scroll[0];
      wrap.scrollTop = G.scroll[1];
      if (G.jumped) {
        G.jumped = false;
        gEnsureVisible(G.sel.fr, G.sel.fc);
      }
      gPaintSel();
      if (gDialogOpen()) return;
      if (F.open && F.focus && $("gf-q")) $("gf-q").focus();
      else wrap.focus({ preventScroll: true });
      F.focus = false;
    });
    return out;
  }

  // ---- 差分の投入 (spec 9.8, 14.7.1) ----

  function loadDelta() {
    run("差分の投入の準備をしています", async () => {
      const v = await api().Delta();
      const d = st.dlt;
      d.view = v;
      d.devices = d.devices.filter((x) => v.devices.includes(x));
      if (!v.sides.some((x) => x.side === d.side && x.files > 0)) {
        const first = v.sides.find((x) => x.files > 0);
        d.side = first ? first.side : "old";
      }
      st.page = "delta";
    });
  }

  function deltaPage() {
    const d = st.dlt;
    const v = d.view;
    const out = [
      h("h1", null, "差分の投入"),
      h("p", { class: "dim" }, "生成したコンフィグと機器の今のコンフィグを比べて、変えるコマンドだけの投入を作ります。 ",
        tip("今のコンフィグは、旧コンフィグ・新コンフィグ・投入後のログから選びます。設定変更の案件で「変更分だけ入れる」ときに使います（全文を入れるときは「生成とチェック」のコンフィグを使います）。\n消すのは、ブックで消した・変えた設定のうち、ツールが表に取り込める行だけです。取り込めない行（読めなかった行）や、パックが書けない値の行は消さずに「残る行」に出します。値を変えた行は、新しい行で上書きされる前提で古い行を消しません（「置き換わる行」）。今のコンフィグのメーカーが違う機器と、IF 名が変わる機器は作りません。設定モードへの出入りは付けますが、保存のコマンドは付けません。")),
    ];
    if (!v) {
      out.push(h("div", { class: "row" }, button("始める", loadDelta, { class: "primary", title: "案件のコンフィグと機器を数えて、選べるようにします" })));
      return out;
    }
    const sides = v.sides.map((x) => [x.side, `今 = ${x.title}（${x.files} ファイル）`]);
    const chosen = new Set(d.devices);
    const go = () => run("差分の投入を作っています", async () => {
      d.run = await api().DeltaRun(d.side, [...chosen]);
      d.sel = "";
    }, true, "台");
    out.push(
      h("div", { class: "row" },
        h("span", null, "今のコンフィグ"),
        Object.assign(select(sides, d.side, (x) => { d.side = x; }), { id: "delta-side" }),
        button("投入を作る", go, { class: d.run && d.run.devices.some((x) => x.name === d.sel && x.text) ? null : "primary", id: "delta-run", disabled: !v.sides.some((x) => x.files > 0) }),
        button("読み直す", loadDelta)),
      v.devices.length ? h("details", { class: "fill-pick", open: d.pickOpen || null, ontoggle: (e) => { d.pickOpen = e.target.open; } },
        h("summary", null, chosen.size ? `機器: ${chosen.size} 台を選んでいます` : `機器: 全機器（${v.devices.length} 台。一覧から選べます）`),
        h("div", { class: "row" },
          v.devices.map((x) => h("label", null, h("input", { type: "checkbox", checked: chosen.has(x), onchange: (e) => {
            if (e.target.checked) chosen.add(x); else chosen.delete(x);
            d.devices = v.devices.filter((y) => chosen.has(y));
            render();
          } }), " " + x)),
          button("選択を外す", () => { d.devices = []; render(); }, { class: "link", disabled: !chosen.size }))) : null);
    const r = d.run;
    if (!r) {
      if (!v.sides.some((x) => x.files > 0)) out.push(h("div", { class: "box info one" }, "今のコンフィグにするファイルが、まだありません。旧コンフィグ・新コンフィグ・ログのどれかを案件に置いてから、「読み直す」を押してください。"));
      return out;
    }
    const one0 = r.devices.find((x) => x.name === d.sel);
    out.push(
      h("h2", null, `結果: 作った ${r.made} 台・変更なし ${r.unchanged} 台・作らなかった ${r.notMade} 台`),
      boxes("warn", r.notes),
      h("div", { class: "row" },
        r.dir ? button("出力フォルダを開く", () => show(r.dir)) : null,
        r.reportXlsx ? button("レポートを Excel で開く", () => show(r.reportXlsx)) : null,
        r.report ? button("レポートをブラウザで開く", () => show(r.report)) : null),
      one0 ? null : h("p", { class: "dim small" }, "機器の行を押すと、その機器の投入と、足す行・消す行が下に出ます（そこからコピーできます）。"),
      tableView(r.table, { id: "delta/run", onPick: (i) => { d.sel = r.devices[i].name; st.jump = "delta-one"; render(); }, selected: r.devices.findIndex((x) => x.name === d.sel) }));
    const one = r.devices.find((x) => x.name === d.sel);
    if (one) {
      const list = (title, items, mark) => (items.length ? [h("h4", null, `${title}（${items.length}）`), h("pre", { class: "fill-out" }, items.map((x) => mark + " " + x).join("\n"))] : null);
      out.push(h("h3", { id: "delta-one" }, `${one.name}: ${one.word}`),
        one.why ? h("div", { class: "box warn" }, one.why) : null,
        one.now ? h("p", { class: "dim small" }, `今のコンフィグ: ${one.now}` + (one.file ? `　投入: ${one.file}` : "")) : null,
        one.text ? h("div", { class: "row" },
          button("この機器の投入をすべてコピー", () => api().ClipboardSet(one.text.split(/\r?\n/).join("\r\n"))
            .then(() => toast(`${one.name} の投入をコピーしました`)).catch((e) => toast(errText(e), "err")), { class: "primary", id: "delta-copy" })) : null,
        one.text ? h("pre", { class: "fill-out" }, one.text) : null,
        list("足す行", one.added, "+"), list("消す行", one.removed, "-"), list("置き換わる行（新しい行で上書きされるので消さない）", one.replaced, "~"), list("残る行（消していない）", one.kept, "="));
    }
    return out;
  }

  // ---- 出力 (spec 14.12.6) ----

  function loadOutputs() {
    run("出力の一覧を読んでいます", async () => {
      st.outs = { list: await api().Outputs(), picked: {} };
      st.page = "outputs";
    });
  }

  function outputsPage() {
    const o = st.outs;
    const out = [
      h("h1", null, "出力"),
      lead("生成やレポートの、実行 1 回ごとのフォルダです。押すとフォルダを開きます。出力は、同じ入力からいつでも作り直せます。要らないものは選んで消せます（消したものは戻せません）。", "dim"),
    ];
    if (!o) return out;
    const size = (n) => (n >= 1048576 ? `${(n / 1048576).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} KB`);
    const picked = o.list.filter((x) => o.picked[x.dir]);
    const drop = async () => {
      const kept = picked.filter((x) => x.keep);
      const text = `選んだ ${picked.length} 個の出力フォルダを消します（${size(picked.reduce((a, x) => a + x.size, 0))}）。消したものは戻せません。` +
        (kept.length ? `\nいちばん新しい生成か納品一式のフォルダが ${kept.length} 個入っています。` : "") + "消しますか。";
      if (!(await ask("出力を消す", text, "消す", true))) return;
      run("出力を消しています", async () => {
        o.list = await api().DropOutputs(picked.map((x) => x.dir));
        o.picked = {};
        toast(`${picked.length} 個の出力を消しました`);
      });
    };
    const total = o.list.reduce((a, x) => a + x.size, 0);
    out.push(
      h("div", { class: "row" },
        h("span", null, `出力フォルダ ${o.list.length} 個（合わせて ${size(total)}）`),
        button("古いものを選ぶ", () => { o.picked = {}; for (const x of o.list) if (!x.keep) o.picked[x.dir] = true; render(); }, { title: "いちばん新しい生成と納品一式のほかを選びます", disabled: !o.list.some((x) => !x.keep) }),
        button("選択を外す", () => { o.picked = {}; render(); }, { class: "link", disabled: !picked.length }),
        button(picked.length ? `選んだ ${picked.length} 個を消す` : "選んだものを消す", drop, { disabled: !picked.length, id: "outputs-drop" }),
        button("読み直す", loadOutputs),
        button("出力フォルダを開く", () => show("out"))),
      o.list.length ? h("div", { class: "table-wrap outputs" }, h("table", { class: "listed" },
        h("thead", null, h("tr", null, h("th", null, ""), h("th", null, "日時"), h("th", null, "内容"), h("th", { class: "num" }, "ファイル数"), h("th", { class: "num" }, "大きさ"), h("th", null, ""))),
        h("tbody", null, o.list.map((x) => h("tr", { class: o.picked[x.dir] ? "sel" : null },
          h("td", { class: "pickbox" }, h("input", { type: "checkbox", checked: !!o.picked[x.dir], "data-dir": x.dir, onclick: (e) => {
            rangePick(e, "outputs", o.list.map((y) => y.dir), x.dir, e.target.checked, (d, on) => { if (on) o.picked[d] = true; else delete o.picked[d]; });
            render();
          } })),
          h("td", null, x.when),
          h("td", { class: "kinds" }, x.kinds.join("・"), x.keep ? h("span", { class: "dim small" }, "（いちばん新しい）") : null),
          h("td", { class: "num" }, String(x.files)),
          h("td", { class: "num" }, size(x.size)),
          h("td", null, button("フォルダを開く", () => show(x.dir), { class: "link" }))))))) : h("p", { class: "dim" }, "出力はまだありません。取り込み・「生成とチェック」・納品一式などを行うと、1 回ごとにここへ並びます。"));
    return out;
  }

  // ---- 検索 (spec 14.8.8; PalaTerm's ログの grep) ----

  function loadSearch() {
    run("検索の準備をしています", async () => {
      st.srch.view = await api().Search({ query: "", regex: false, case: false, scopes: [], out: "", misses: false });
      st.page = "search";
    });
  }

  function searchPage() {
    const sr = st.srch;
    const v = sr.view;
    if (!v) return [h("h1", null, "検索")];
    if (!sr.scopes) {
      sr.scopes = {};
      for (const sc of v.scopes) sr.scopes[sc.id] = true;
    }
    const search = () => {
      if (!sr.q.trim()) { fail("探す文字を書いてください", "srch-q"); return; }
      run("ファイルを検索しています", async () => {
        const scopes = v.scopes.filter((sc) => sr.scopes[sc.id]).map((sc) => sc.id);
        if (!scopes.length) throw new Error("探す場所を 1 つ以上選んでください");
        sr.view = await api().Search({ query: sr.q, regex: sr.regex, case: sr.cs, scopes, out: sr.out, misses: sr.misses });
        sr.file = null;
      });
    };
    if (sr.file) return fileViewer(sr);
    const q = h("input", { type: "text", id: "srch-q", value: sr.q, placeholder: "探す文字（例: 192.0.2.1、ip route）", oninput: (e) => { sr.q = e.target.value; },
      onkeydown: (e) => { if (e.key === "Enter" && !e.isComposing) search(); } });
    afterDraw.push(() => { if (!sr.view.files.length && document.activeElement === document.body) q.focus(); });
    const out = [
      h("h1", null, "検索"),
      h("p", { class: "dim" }, "案件のファイルをまとめて検索します。当たった行を押すと、そのファイルをその行で開きます。 ", tip("旧コンフィグ・新コンフィグ・ログ（input の各フォルダの直下）、追加コンフィグ、ひな形、作ったコンフィグ（out の選んだフォルダの configs と fill）を探します。Excel のファイルは探しません。")),
      h("p", { class: "dim small" }, "ファイルの文字をそのまま出します（秘密の値も伏せません）。"),
      h("div", { class: "row" }, q, button("検索", search, { class: "primary", id: "srch-run" })),
      h("div", { class: "row" },
        h("label", null, h("input", { type: "checkbox", checked: sr.regex, onchange: (e) => { sr.regex = e.target.checked; } }), " 正規表現"),
        h("label", null, h("input", { type: "checkbox", checked: sr.cs, onchange: (e) => { sr.cs = e.target.checked; } }), " 大文字と小文字を区別"),
        h("label", null, h("input", { type: "checkbox", checked: sr.misses, onchange: (e) => { sr.misses = e.target.checked; } }), " 当たらなかったファイルも出す")),
      h("div", { class: "row" }, h("span", null, "探す場所"),
        v.scopes.map((sc) => h("label", null, h("input", { type: "checkbox", checked: !!sr.scopes[sc.id], onchange: (e) => { sr.scopes[sc.id] = e.target.checked; } }), " " + sc.label)),
        v.outs.length ? [h("span", { class: "dim" }, "作ったコンフィグのフォルダ"), select([["", "一番新しいもの"]].concat(v.outs.map((o) => [o, o])), sr.out, (x) => { sr.out = x; })] : null),
    ];
    if (v.read || v.files.length || v.errors.length) {
      const lines = [];
      for (const f of v.files) for (const hit of f.hits) lines.push(`${f.rel}:${hit.line}: ${hit.text}`);
      const text = lines.join("\n") + (v.missed.length ? "\n\n当たらなかったファイル:\n" + v.missed.join("\n") : "");
      out.push(h("div", { class: "row" },
        h("span", null, `${v.read} ファイルを読み、${v.files.length} ファイルの ${v.hits} 行が当たりました` + (v.out ? `（作ったコンフィグは ${v.out}）` : "")),
        button("結果をコピー", () => api().ClipboardSet(text).then(() => toast("検索の結果をコピーしました")).catch((e) => toast(errText(e), "err")), { disabled: !lines.length }),
        button("結果をテキストに保存", () => api().SearchSave(text).then((p) => { if (p) toast(p + " を保存しました"); }).catch((e) => toast(errText(e), "err")), { disabled: !lines.length })));
      if (v.read && !v.files.length && !v.errors.length) out.push(h("div", { class: "box info one", id: "srch-none" }, "当たる行はありませんでした。探す文字と「探す場所」を見直してください（大文字と小文字は、チェックを付けなければ区別しません）。"));
      if (v.capped) out.push(h("div", { class: "box warn" }, "当たった行が多いため、先頭の 5000 行だけを出しています。探す文字を絞ってください。"));
      out.push(boxes("error", v.errors));
      for (const f of v.files) {
        out.push(h("div", { class: "srch-file" },
          h("div", { class: "srch-head" }, h("b", null, f.rel), h("span", { class: "dim small" }, ` ${f.scope}・${f.hits.length} 行`)),
          f.hits.map((hit) => h("div", { class: "srch-hit", onclick: () => openFile(f.rel, hit.line) },
            h("span", { class: "no" }, String(hit.line)), h("span", { class: "tx" }, marked(hit.text, hit.spans))))));
      }
      if (v.missed.length) out.push(h("h2", null, `当たらなかったファイル（${v.missed.length}）`), h("div", { class: "box" }, v.missed.join("\n")));
    }
    return out;
  }

  // openFile shows a file of the case at a line (read only).
  function openFile(rel, line) {
    run("ファイルを開いています", async () => {
      const f = await api().ReadFile(rel);
      const sr = st.srch;
      sr.file = { rel: f.rel, lines: f.lines, cut: f.cut, at: line };
      sr.fq = sr.regex ? "" : sr.q;
      sr.fqDone = sr.fq;
      srchFind(sr);
      sr.fcur = sr.fhits.indexOf(line - 1);
    });
  }

  const VIEW_LINES = 20000; // lines of a file drawn around where it is read

  // srchFind marks the lines of the open file that hold what is looked for.
  function srchFind(sr) {
    sr.fhits = [];
    const w = sr.fq.toLowerCase();
    if (!w) return;
    sr.file.lines.forEach((l, i) => { if (l.toLowerCase().includes(w)) sr.fhits.push(i); });
  }

  function srchJump(dir) {
    const sr = st.srch;
    if (!sr.file || !sr.fhits.length) return;
    sr.fcur = sr.fcur < 0 ? (dir > 0 ? 0 : sr.fhits.length - 1) : (sr.fcur + dir + sr.fhits.length) % sr.fhits.length;
    sr.file.at = sr.fhits[sr.fcur] + 1;
    render();
  }

  function fileViewer(sr) {
    const f = sr.file;
    const w = sr.fq.toLowerCase();
    const from = Math.max(0, f.at - 1 - VIEW_LINES / 2);
    const to = Math.min(f.lines.length, from + VIEW_LINES);
    const spans = (l) => {
      if (!w) return [];
      const out = [];
      const low = l.toLowerCase();
      for (let i = low.indexOf(w); i >= 0; i = low.indexOf(w, i + w.length)) out.push([i, i + w.length]);
      return out;
    };
    const rows = [];
    for (let i = from; i < to; i++) {
      rows.push(h("div", { class: cls("fv-line", i === f.at - 1 && "at"), id: i === f.at - 1 ? "fv-at" : null },
        h("span", { class: "no" }, String(i + 1)), h("span", { class: "tx" }, marked(f.lines[i], spans(f.lines[i])))));
    }
    afterDraw.push(() => { const at = $("fv-at"); if (at) at.scrollIntoView({ block: "center" }); });
    // Enter looks for a new word from the top, and goes on to the next
    // place while the word is the same; the field keeps the focus (render
    // puts it back; spec 14.30.2).
    const find = h("input", { type: "text", id: "fv-q", value: sr.fq, placeholder: "このファイルの中を検索", oninput: (e) => { sr.fq = e.target.value; },
      onkeydown: (e) => {
        if (e.key !== "Enter" || e.isComposing) return;
        e.preventDefault();
        if (sr.fq !== sr.fqDone) {
          sr.fqDone = sr.fq;
          srchFind(sr);
          sr.fcur = -1;
        }
        if (sr.fhits.length) srchJump(e.shiftKey ? -1 : 1);
        else render();
      } });
    return [
      h("h1", null, "検索"),
      h("div", { class: "row" }, button("← 検索の結果に戻る", () => { sr.file = null; render(); }), h("b", { class: "path" }, f.rel), h("span", { class: "dim small" }, `${f.lines.length} 行`)),
      f.cut ? h("div", { class: "box warn" }, "長いファイルのため、先頭の 200000 行だけを読んでいます。") : null,
      h("div", { class: "row" }, find,
        button("前へ", () => srchJump(-1), { title: "Shift+F3" }), button("次へ", () => srchJump(1), { title: "F3" }),
        h("span", { class: "dim small" }, sr.fhits.length ? `${sr.fcur >= 0 ? sr.fcur + 1 : 0} / ${sr.fhits.length} か所` : (sr.fq ? "当たりはありません" : ""))),
      from > 0 || to < f.lines.length ? h("p", { class: "dim small" }, `${from + 1} 行目から ${to} 行目を出しています。`) : null,
      h("div", { class: "diff fv" }, rows),
    ];
  }

  // ---- バージョン情報 (spec 14.8.1; PalaTerm's バージョン情報) ----

  function aboutPage() {
    const u = st.upd;
    const i = u.found;
    const check = async () => {
      const was = u;
      st.upd = { found: null, busy: "check", error: "", path: "" };
      render();
      try {
        st.upd.found = await api().CheckLatest();
      } catch (e) {
        st.upd.error = errText(e);
      }
      // The exe downloaded before this check is still the latest: its steps
      // stay on the page.
      if (st.upd.found && was.found && was.path && st.upd.found.latest === was.found.latest) st.upd.path = was.path;
      st.upd.busy = "";
      render();
    };
    const download = async () => {
      const mb = (i.exeSize / 1048576).toFixed(1);
      const ok = await ask("最新版をダウンロードする",
        `ConfigChief v${i.latest} の ConfigChief.exe（${mb} MB）を GitHub の公開リリースからダウンロードして、${i.saveDir} に保存します。\n\n`
        + (i.hasDigest ? "保存したファイルは、リリースに登録された SHA-256 と照合します。" : "このリリースには SHA-256 の登録がないため、保存したファイルは大きさだけ照合します。")
        + "今の ConfigChief は置き換えず、起動もしません。ダウンロードしますか。", "ダウンロードする");
      if (!ok) return;
      u.busy = "dl";
      u.error = "";
      u.path = "";
      render();
      try {
        u.path = await api().DownloadLatest();
        u.swap = await api().CanSwap();
        toast("ダウンロードしました");
      } catch (e) {
        u.error = errText(e);
      }
      u.busy = "";
      render();
    };
    const showErr = (e) => toast(errText(e), "err");
    // swap puts the downloaded exe in the place of this one and starts it
    // (spec 14.11.1).
    const swap = async () => {
      const ok = await ask("入れ替えて起動し直す",
        `ConfigChief を閉じて、v${i.latest} で起動し直します。今の exe は、同じフォルダの old フォルダに ConfigChief-v${i.current}.exe の名前で移します（戻すときは、old から出して名前を戻します）。`
        + (st.cas ? "開いている案件は、新しい版で開き直します。表の編集の下書きは案件に残っています。" : "") + "入れ替えますか。", "入れ替える");
      if (!ok) return;
      u.busy = "swap";
      u.error = "";
      render();
      try {
        await api().SwapAndRestart();
        toast("新しい版を起動しました。この窓は閉じます");
      } catch (e) {
        u.error = errText(e);
        u.busy = "";
        try { setState((await api().Start()).state); } catch (x) { /* the state stays */ }
        render();
      }
    };
    const out = [
      h("h1", null, "バージョン情報"),
      h("p", { class: "dim" }, "GitHub の公開リリースと、この ConfigChief の版を比べます。", h("b", null, "ボタンを押したときだけ通信します"), "（送るのは GitHub への問い合わせだけで、案件の中身は送りません）。 ",
        tip("通信するのは「最新版を確認する」と「最新版をダウンロード」の 2 つだけです。プロキシは環境変数 HTTPS_PROXY か、Windows の設定に手動で入れたものを使います。自動設定のスクリプト（PAC）と認証の要るプロキシには対応していません。")),
      h("div", { class: "card about" },
        h("div", { class: "kv" },
          h("span", { class: "dim" }, "この ConfigChief"), h("b", null, "v" + (i ? i.current : st.version)),
          i ? [h("span", { class: "dim" }, "最新版"), h("span", null, h("b", null, "v" + i.latest), i.published ? h("span", { class: "dim small" }, `（${i.published} 公開）`) : null)] : null),
        i && !i.newer ? h("div", { class: "box info" }, "お使いの版は最新です。") : null,
        i && i.newer ? h("div", { class: "box upd-new" },
          h("div", { class: "upd-title" }, `新しい版があります（v${i.current} → v${i.latest}）`),
          !u.path ? (i.hasExe
            ? [h("p", { class: "dim small" }, `最新版の ConfigChief.exe を ${i.saveDir} に保存します（今の ConfigChief はそのまま動きます）。`),
              button(u.busy === "dl" ? "ダウンロードしています" : `⬇ 最新版をダウンロード（${(i.exeSize / 1048576).toFixed(1)} MB）`, download, { class: "primary", id: "upd-dl", disabled: !!u.busy })]
            : lead("最新版に ConfigChief.exe が添付されていません。リリースのページから入手してください。", "dim small"))
            : [h("p", null, "✓ ダウンロードしました: " + u.path),
              u.swap ? h("div", { class: "row" },
                button("入れ替えて起動し直す", swap, { class: "primary", id: "upd-swap", disabled: !!u.busy }),
                tip(`今の exe は、同じフォルダの old フォルダに ConfigChief-v${i.current}.exe の名前で移します（戻すときは、old から出して名前を戻します）。開いている案件は、新しい版で開き直します`)) : null,
              h("div", { class: "section-label" }, u.swap ? "手で入れ替えるときの手順" : "あとの手順"),
              h("ol", null,
                h("li", null, "ConfigChief の窓を閉じます。"),
                h("li", null, i.inAppDir ? "今の ConfigChief.exe を消してから、ダウンロードしたファイルの名前を ConfigChief.exe に変えます（同じフォルダにあります）。"
                  : "ダウンロードしたファイルの名前を ConfigChief.exe に変えて、今の ConfigChief.exe に上書きします。"),
                h("li", null, "ConfigChief.exe を起動します。案件フォルダと設定はそのまま使えます。")),
              h("div", { class: "row" },
                button("ダウンロードしたフォルダを開く", () => api().ShowDownloaded().catch(showErr), { class: u.swap ? null : "primary" }),
                i.inAppDir ? null : button("今の ConfigChief のフォルダを開く", () => api().ShowAppFolder().catch(showErr)))]) : null,
        u.error ? h("div", { class: "box error" }, u.error) : null,
        h("div", { class: "row" },
          button(u.busy === "check" ? "確認しています" : i ? "もう一度確認する" : "最新版を確認する", check, { class: i ? null : "primary", id: "upd-check", disabled: !!u.busy }),
          i || u.error ? button("変更点をブラウザで見る", () => api().OpenWeb(i ? "notes:" + i.latest : "release").catch(showErr), { title: "最新版のリリースのページを、既定のブラウザで開きます" }) : null),
        i && i.notes.length ? [
          h("div", { class: "section-label" }, `この版から最新版までの変更点（${i.notes.length} 版分・新しい順）`),
          h("div", { class: "upd-notes" }, i.notes.map((n) => h("div", { class: "upd-note" },
            h("div", { class: "upd-note-h" }, h("b", null, "v" + n.version), h("span", { class: "dim small" }, n.published || "")),
            noteBody(n.body))))] : null),
      h("div", { class: "card about-card" },
        h("div", { class: "brand-big" }, "ConfigChief"),
        h("div", { class: "dim" }, "Network device configurations ⇄ a vendor-neutral Excel workbook"),
        h("p", null, "作者: ", h("span", { id: "ab-author", onclick: (e) => { if (e.detail === 3) authorHello(); } }, "KJO"), h("br"), "MIT License © 2026 KJO"),
        h("div", { class: "row" },
          button("GitHub", () => api().OpenWeb("github").catch(showErr), { class: "link" }),
          button("使い方", () => api().OpenWeb("manual").catch(showErr), { class: "link" }),
          button("申請用の説明", () => api().OpenWeb("approval").catch(showErr), { class: "link", title: "使う許可の申請に使う、1 枚の説明を開きます" }))),
    ];
    return out;
  }

  // authorHello pops a hello up over the page, as PalaTerm does on three
  // clicks on the author's name (spec 14.19.2); a click anywhere or Esc puts
  // it away.
  function authorHello() {
    if (document.querySelector(".author-pop")) return;
    const ov = h("div", { class: "author-pop" }, h("div", { class: "author-hello" }, "It's-a me, Kojio! 🎉"));
    document.body.appendChild(ov);
    const done = () => { ov.remove(); document.removeEventListener("keydown", onKey, true); };
    const onKey = (e) => { if (e.key === "Escape") { e.preventDefault(); e.stopImmediatePropagation(); done(); } };
    document.addEventListener("keydown", onKey, true);
    ov.onclick = done;
  }

  // noteBody draws the Markdown of release notes plainly: **bold** and
  // `code` kept, "- " lines as items, "#" lines as headings.
  function noteBody(md) {
    return h("div", { class: "upd-note-b" }, String(md || "").split(/\r?\n/).map((l) => {
      const parts = [];
      const re = /\*\*(.+?)\*\*|`([^`]+)`/g;
      let at = 0;
      let m;
      const text = l.replace(/^\s*[-*] /, "").replace(/^#+ /, "");
      while ((m = re.exec(text))) {
        if (m.index > at) parts.push(text.slice(at, m.index));
        parts.push(m[1] != null ? h("b", null, m[1]) : h("code", null, m[2]));
        at = re.lastIndex;
      }
      if (at < text.length) parts.push(text.slice(at));
      if (/^\s*[-*] /.test(l)) return h("div", { class: "upd-li" }, parts);
      if (/^#+ /.test(l)) return h("div", { class: "upd-sub" }, parts);
      return l.trim() ? h("div", null, parts) : h("div", { class: "upd-gap" });
    }));
  }

  // ---- the start ----

  async function boot() {
    $("busy-stop").addEventListener("click", () => {
      if (bookWait) { // waiting for Excel: stop waiting, nothing is written
        bookWait.stop = true;
        $("busy-stop").disabled = true;
        return;
      }
      $("busy-stop").disabled = true;
      $("busy-text").textContent = "止めています…";
      api().Cancel();
    });
    // The table of the book: dragging a selection, and its size.
    document.addEventListener("mousemove", gMouseMove);
    document.addEventListener("mouseup", gMouseUp);
    document.addEventListener("mousedown", (e) => { if (!(e.target instanceof Element) || !e.target.closest(".g-menu, .g-hpop")) gCloseMenus(); }, true);
    document.addEventListener("mousedown", (e) => {
      for (const d of document.querySelectorAll("details.menu[open]")) if (!(e.target instanceof Node) || !d.contains(e.target)) d.open = false;
    }, true);
    document.addEventListener("keydown", (e) => {
      if (e.key !== "Escape" || e.isComposing) return;
      const open = [...document.querySelectorAll("details.menu[open]")];
      if (!open.length) return;
      e.preventDefault();
      e.stopPropagation();
      for (const d of open) d.open = false;
      const had = open.find((d) => d.contains(document.activeElement));
      if (had) had.querySelector("summary").focus();
    }, true);
    document.addEventListener("keydown", gDocKey, true);
    document.addEventListener("keydown", ccFindKey, true);
    window.addEventListener("resize", () => { gCloseMenus(); gFit(); });
    document.addEventListener("keydown", zoomKey, true);
    document.addEventListener("wheel", zoomWheel, { passive: false });
    document.addEventListener("keydown", (e) => {
      if (modalNow()) return;
      if (st.page === "compare" && cmpTool() === "files" && st.diff.view && st.diff.layout === "side" && (e.key === "F7" || e.key === "F8")) {
        e.preventDefault();
        diffJump(e.key === "F7" ? 1 : -1);
      }
      if (st.page === "search" && st.srch.file && e.key === "F3") {
        e.preventDefault();
        srchJump(e.shiftKey ? -1 : 1);
      }
    });
    try {
      window.runtime.EventsOn("progress", onProgress);
      window.runtime.EventsOn("internal-error", (m) => toast(m, "err"));
      // Files dropped on the places that take them (spec 14.10.1).
      if (window.runtime.OnFileDrop) window.runtime.OnFileDrop(onFileDrop, true);
      const s = await api().Start();
      setState(s.state);
      st.error = s.notice || "";
      if (st.cas) {
        st.home = await api().Home();
        st.page = "home";
      }
    } catch (e) {
      st.error = errText(e);
    }
    render();
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", boot);
  else boot();
})();
