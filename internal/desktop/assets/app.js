const go = window.go.desktop.Bridge;
const $ = (id) => document.getElementById(id);
const tabs = ["Labs", "Bookmarks", "History", "Notes"];
const at = { tab: 0, query: "", category: "", key: "" };
let view = null;
let active = { key: "", id: "", title: "" };
let docker = "";
let busy = "";
let linking = false;
let asked = false;
let said = null;
let show = { hint: false, solution: false, closing: false, image: "", editing: 0, draft: "", past: false };

function el(tag, props = {}, ...children) {
  const node = document.createElement(tag);
  for (const [name, value] of Object.entries(props)) {
    if (name.startsWith("on")) node.addEventListener(name.slice(2), value);
    else if (name === "text") node.textContent = value;
    else if (value === true) node.setAttribute(name, "");
    else if (value !== false && value != null) node.setAttribute(name, value);
  }
  node.append(...children.filter(Boolean));
  return node;
}

function sentence(error) {
  const text = String(error?.message ?? error);
  return text.charAt(0).toUpperCase() + text.slice(1) + (/[.!?]$/.test(text) ? "" : ".");
}

function day(ms) {
  return new Date(ms).toLocaleString([], { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" });
}

function lasted(ms) {
  const s = Math.round(ms / 1000);
  if (s < 60) return `${s} s`;
  if (s < 3600) return `${Math.floor(s / 60)} min ${s % 60} s`;
  return `${Math.floor(s / 3600)} h ${Math.floor((s % 3600) / 60)} min`;
}

let turn = 0;
async function refresh() {
  const mine = ++turn;
  const next = await go.View(at.tab, at.query, at.category, at.key);
  if (mine !== turn) return;
  view = next;
  if (!at.key && view.rows.length) {
    at.key = active.key || view.rows[0].key;
    return refresh();
  }
  draw();
}

async function look() {
  try {
    const now = await go.Active();
    docker = "";
    if (now.id !== active.id) {
      const before = active;
      active = now;
      if (before.id && !busy && at.key === before.key && !said) say("This lab was closed in another window or reached its two-hour limit.");
    }
  } catch (error) {
    docker = sentence(error);
    active = { key: "", id: "", title: "" };
  }
}

function say(text, bad = false) { said = { text, bad }; }

function reset() {
  said = null;
  show = { hint: false, solution: false, closing: false, image: "", editing: 0, draft: "", past: false };
}

async function choose(key) {
  if (key !== at.key) reset();
  at.key = key;
  await refresh();
}

async function act(name, work) {
  if (busy) return;
  busy = name;
  said = null;
  show.closing = false;
  draw();
  try {
    await work();
  } catch (error) {
    say(sentence(error), true);
  }
  await look();
  busy = "";
  await refresh();
}

function start() {
  const key = at.key;
  return act("start", async () => {
    const started = await go.Start(key);
    show.image = started.image;
  });
}

function install() {
  return act("install", async () => {
    await go.Install();
    show.image = "";
  }).then(() => { if (!said) start(); });
}

function submit() {
  const { key, id } = active;
  return act("submit", async () => {
    const result = await go.Submit(key, id);
    if (result.leftover) say(`Passed and saved, but the lab could not be closed. ${sentence(result.leftover)}`, true);
    else if (result.passed) said = { passed: result.elapsed };
    else say("Not solved yet. The lab is still running, so keep going and submit again.", true);
  });
}

function discard() {
  const { key, id } = active;
  return act("close", async () => {
    await go.Discard(key, id);
    say("Lab closed. Its files are deleted.");
  });
}

function change(work) {
  return work().catch((error) => say(sentence(error), true)).then(refresh);
}

function drawTabs() {
  $("tabs").replaceChildren(...tabs.map((name, i) => el("button", {
    text: name, "aria-current": i === at.tab ? "page" : null,
    onclick: () => { at.tab = i; $("rows").scrollTop = 0; refresh(); },
  })));
}

function drawStatus() {
  $("online").setAttribute("aria-checked", String(view.online));
  $("online-text").textContent = linking ? "Connecting" : view.online ? "Online" : "Offline";
  $("online").title = view.online
    ? "Questions come from the database. Click to work offline."
    : view.copied ? `Using questions saved ${day(view.copied)}. Click to connect.` : "No saved questions yet. Click to connect.";
  $("problem").textContent = docker ? "Docker isn't available, so labs can't start" : "";
  $("problem").title = docker;
}

function drawFilters() {
  const options = view.categories.map((c, i) => {
    const option = el("option", { value: c.name, text: `${c.name || "All categories"}, ${c.passed} of ${c.total} passed` });
    option.selected = c.name === at.category;
    return option;
  });
  $("category").replaceChildren(...options);
}

function drawRow(row) {
  const running = row.key === active.key;
  const state = running ? "running" : row.passed ? "passed" : "";
  const name = el("span", { class: "name" }, at.tab === 3 ? row.text : row.title);
  if (at.tab === 2) name.append(el("small", { text: day(row.at) }));
  if (at.tab === 3) name.append(el("small", { text: row.title }));
  let side = running ? "Running" : row.level;
  if (at.tab === 2) side = row.solved ? "Passed" : "Failed";
  if (at.tab === 3) side = "";
  return el("li", {}, el("button", {
    "data-key": row.key, "aria-current": row.key === at.key ? "true" : null, onclick: () => choose(row.key),
  }, el("span", { class: `hole ${state}`, role: "img", "aria-label": state || "not passed yet" }), name, el("span", { class: "side", text: side })));
}

const empty = [
  "No labs match. Clear the search or choose another category.",
  "No bookmarks here yet. Open a lab and choose Bookmark.",
  "No submissions here yet. Start a lab, fix it and submit.",
  "No notes here yet. Open a lab and write one.",
];

function drawRows() {
  const list = $("rows");
  const focused = list.contains(document.activeElement) ? [...list.children].indexOf(document.activeElement.closest("li")) : -1;
  const top = list.scrollTop;
  list.replaceChildren(...view.rows.map(drawRow));
  if (!view.rows.length) list.append(el("li", { class: "none", text: empty[at.tab] }));
  list.scrollTop = top;
  if (focused >= 0) list.children[focused]?.querySelector("button")?.focus({ preventScroll: true });
}

function drawActions(lab, working) {
  const box = el("div", { class: "actions" });
  const add = (text, onclick, kind = "") => box.append(el("button", { text, onclick, class: kind, disabled: busy !== "" }));
  if (show.closing && working) {
    box.append(el("span", { text: "Close this lab and delete your work in it?" }));
    add("Close and delete", discard, "danger");
    add("Keep working", () => { show.closing = false; draw(); });
    return box;
  }
  if (working) {
    add(busy === "submit" ? "Checking your fix" : "Submit", submit, "main");
  } else if (show.image) {
    add(busy === "install" ? "Getting the image" : "Get the image", install, "main");
  } else if (!lab.missing) {
    add(busy === "start" ? "Starting the lab" : lab.passed ? "Start again" : "Start lab", start, "main");
  }
  if (lab.hint) add(show.hint ? "Hide hint" : "Show hint", () => { show.hint = !show.hint; draw(); });
  if (lab.solutions?.length) add(show.solution ? "Hide solution" : "Show solution", () => { show.solution = !show.solution; draw(); });
  if (!lab.missing || lab.saved) add(lab.saved ? "Remove bookmark" : "Bookmark", () => change(() => go.Bookmark(lab.key, !lab.saved)));
  if (working) {
    add(show.past ? "Hide notes" : "Notes", () => { show.past = !show.past; draw(); });
    add("Close lab", () => { show.closing = true; draw(); }, "danger");
  }
  return box;
}

function drawNotes(lab) {
  const part = el("section", { class: "part" }, el("h3", { text: "Notes" }));
  const list = el("ul");
  for (const note of lab.notes) {
    if (note.id === show.editing) continue;
    list.append(el("li", {}, el("p", { text: note.body }), el("time", { text: day(note.at) }),
      el("button", { class: "link", text: "Edit", onclick: () => { show.editing = note.id; show.draft = note.body; draw(); $("note").focus(); } }),
      el("button", { class: "link", text: "Delete", onclick: () => change(() => go.RemoveNote(note.id)) })));
  }
  if (list.children.length) part.append(list);
  const save = () => change(async () => {
    await go.SaveNote(lab.key, show.editing, show.draft);
    show.editing = 0;
    show.draft = "";
  });
  const input = el("textarea", { id: "note", "aria-label": "Note", placeholder: "What did you learn from this one?", oninput: (e) => { show.draft = e.target.value; } });
  input.value = show.draft;
  const actions = el("div", { class: "actions" }, el("button", { text: "Save note", onclick: save }));
  if (show.editing) actions.append(el("button", { text: "Cancel", onclick: () => { show.editing = 0; show.draft = ""; draw(); } }));
  part.append(input, actions);
  return part;
}

function drawAttempts(lab) {
  if (!lab.attempts.length) return null;
  return el("section", { class: "part" }, el("h3", { text: "Your submissions" }), el("ul", {}, ...lab.attempts.map((a) => el("li", {},
    el("span", { class: a.solved ? "pass" : "fail", text: a.solved ? "Passed" : "Failed" }),
    el("span", { text: lasted(a.elapsed) }), el("time", { text: day(a.at) })))));
}

function drawSaid() {
  if (!said) return null;
  if (said.passed === undefined) return el("p", { class: said.bad ? "say bad" : "say", role: "status", text: said.text });
  if (said.node) return said.node;
  said.node = el("p", { class: "stamp", role: "status" }, "Passed", el("small", { text: `Solved in ${lasted(said.passed)}` }));
  return said.node;
}

function drawLab() {
  const lab = view.lab;
  const about = $("about");
  if (!lab) {
    about.replaceChildren(el("p", { text: "Choose a lab from the list." }));
    return bench(false);
  }
  const working = lab.key === active.key;
  const note = document.activeElement?.id === "note" ? [document.activeElement.selectionStart, document.activeElement.selectionEnd] : null;
  const top = about.dataset.key === lab.key ? about.scrollTop : 0;
  about.dataset.key = lab.key;
  $("lab").classList.toggle("working", working);
  const parts = [
    el("h2", { text: lab.title }),
    el("p", { class: "facts", text: lab.missing ? "This lab is no longer available" : [lab.level === "Local" ? "Local lab" : lab.level, lab.topic].filter(Boolean).join(", ") }),
    lab.task && el("p", { class: "task", text: lab.task }),
    drawActions(lab, working),
  ];
  if (show.image) {
    parts.push(el("p", { class: "say", text: "This lab runs in a Docker image that isn't on this computer yet. Getting it needs internet and can take a few minutes. It happens once." }));
    if (busy === "install") parts.push(el("p", { class: "log", id: "log" }));
  }
  parts.push(drawSaid());
  if (active.key && !working) {
    parts.push(el("p", { class: "say" }, "You have another lab running: ", el("button", { class: "link", text: active.title, onclick: () => choose(active.key) })));
  }
  if (show.hint) parts.push(el("section", { class: "aside" }, el("h3", { text: "Hint" }), el("p", { text: lab.hint })));
  if (show.solution) parts.push(el("section", { class: "aside" }, el("h3", { text: "Solution" }), el("pre", { text: lab.solutions.join("\n") })));
  if (!working || show.past) parts.push(drawNotes(lab), drawAttempts(lab));
  about.replaceChildren(...parts.filter(Boolean));
  about.scrollTop = top;
  if (note) {
    $("note")?.focus({ preventScroll: true });
    $("note")?.setSelectionRange(...note);
  }
  bench(working);
}

function draw() {
  drawTabs();
  drawStatus();
  drawFilters();
  drawRows();
  drawLab();
}

let term = null;
let fit = null;
let shell = { lab: "", id: 0 };
let typed = "";
let sending = false;

async function send() {
  if (sending) return;
  sending = true;
  while (typed && shell.id) {
    const text = typed;
    typed = "";
    await go.WriteShell(shell.id, text).catch(() => {});
  }
  sending = false;
}

function makeTerminal() {
  term = new Terminal({
    fontFamily: '"Atkinson Mono", monospace', fontSize: 15.5, lineHeight: 1.2, cursorBlink: true, scrollback: 5000,
    theme: {
      background: "#24154d", foreground: "#f1edff", cursor: "#9be3a4", cursorAccent: "#24154d", selectionBackground: "#6a51b5",
      black: "#3c2b70", red: "#ff8f7d", green: "#9be3a4", yellow: "#ffd58a", blue: "#a9b8ff", magenta: "#e5a8ff", cyan: "#93e2ee", white: "#e4dcff",
      brightBlack: "#9c8cc9", brightRed: "#ffb0a3", brightGreen: "#bdf3c3", brightYellow: "#ffe5b5", brightBlue: "#c9d3ff", brightMagenta: "#f1ccff", brightCyan: "#bff1f8", brightWhite: "#ffffff",
    },
  });
  fit = new FitAddon.FitAddon();
  term.loadAddon(fit);
  term.open($("screen"));
  term.onData((text) => {
    typed += text;
    send();
  });
  term.onResize(({ cols, rows }) => { if (shell.id) go.ResizeShell(shell.id, cols, rows).catch(() => {}); });
  term.attachCustomKeyEventHandler((e) => {
    if (!e.ctrlKey || !e.shiftKey || !["KeyC", "KeyV"].includes(e.code)) return true;
    e.preventDefault();
    if (e.type === "keydown" && e.code === "KeyC" && term.hasSelection()) window.runtime.ClipboardSetText(term.getSelection());
    if (e.type === "keydown" && e.code === "KeyV") window.runtime.ClipboardGetText().then((text) => term.paste(text));
    return false;
  });
  new ResizeObserver(() => { if (!$("bench").hidden) fit.fit(); }).observe($("screen"));
}

async function bench(visible) {
  $("bench").hidden = !visible;
  if (shell.lab && shell.lab !== active.id) {
    go.CloseShell(shell.id);
    shell = { lab: "", id: 0 };
  }
  if (!visible || shell.lab === active.id) return;
  connect();
}

async function connect() {
  const mine = { lab: active.id, id: 0 };
  shell = mine;
  typed = "";
  $("reopen").hidden = true;
  await document.fonts.load('15.5px "Atkinson Mono"');
  if (!term) makeTerminal();
  term.reset();
  fit.fit();
  try {
    mine.id = await go.OpenShell(mine.lab, term.cols, term.rows);
  } catch (error) {
    if (shell !== mine) return;
    term.write(sentence(error) + "\r\n");
    $("reopen").hidden = false;
    return;
  }
  if (shell !== mine) return go.CloseShell(mine.id);
  go.ResizeShell(mine.id, term.cols, term.rows).catch(() => {});
  term.focus();
  while (shell === mine) {
    const output = await go.ReadShell(mine.id);
    if (shell !== mine) return;
    if (output.data) {
      const bytes = Uint8Array.from(atob(output.data), (c) => c.charCodeAt(0));
      await new Promise((done) => term.write(bytes, done));
    }
    if (output.ended) break;
  }
  go.CloseShell(mine.id);
  if (shell !== mine) return;
  mine.id = 0;
  term.write("\r\nThis terminal has ended. Your lab is still running.\r\n");
  $("reopen").hidden = false;
}

async function link(wanted) {
  asked = wanted;
  linking = true;
  drawStatus();
  try {
    await go.Connect();
  } catch (error) {
    if (asked) say(sentence(error), true);
  }
  linking = false;
  await refresh();
}

$("online").onclick = async () => {
  if (view.online || linking) {
    linking = false;
    await go.Disconnect();
    return refresh();
  }
  link(true);
};
$("search").oninput = (e) => { at.query = e.target.value; refresh(); };
$("category").onchange = (e) => { at.category = e.target.value; refresh(); };
$("random").onclick = () => change(async () => {
  const key = await go.Random(at.category);
  reset();
  Object.assign(at, { tab: 0, query: "", key });
  $("search").value = "";
}).then(() => document.querySelector("#rows [aria-current]")?.scrollIntoView({ block: "nearest" }));
$("reopen").onclick = connect;
$("rows").onkeydown = (e) => {
  const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
  if (!step) return;
  e.preventDefault();
  const buttons = [...$("rows").querySelectorAll("button")];
  const next = buttons[buttons.indexOf(document.activeElement) + step];
  next?.focus();
  next?.click();
};
document.addEventListener("keydown", (e) => {
  if (e.key !== "/" || e.target.closest("input, textarea, #screen")) return;
  e.preventDefault();
  $("search").focus();
});
window.runtime.EventsOn("install", (line) => { if ($("log")) $("log").textContent = line; });

async function watch() {
  let quiet = 0;
  for (;;) {
    await new Promise((done) => setTimeout(done, 1000));
    if (busy) continue;
    const before = active.id + docker;
    const changed = await go.Sync().catch((error) => { say(sentence(error), true); return true; });
    if (changed || ++quiet >= 5) {
      quiet = 0;
      await look();
    }
    if (!busy && (changed || active.id + docker !== before)) await refresh();
  }
}

async function main() {
  try {
    await look();
    await refresh();
  } catch (error) {
    document.querySelector("main").replaceChildren(el("p", { class: "none", role: "alert", text: `LocalOps could not start. ${sentence(error)}` }));
    return;
  }
  link(false);
  watch();
}
main();
