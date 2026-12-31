import { clamp, flip, form, live, move, pop, shake, slide, spring, still } from "./motion.js";
import * as terminal from "./terminal.js";

const go = window.go.desktop.Bridge;

const ICONS = {
  search: "M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14M16 16l4.5 4.5", back: "M15 5l-7 7 7 7", check: "M5 12.5l4.8 4.8L19.5 7", cross: "M6.5 6.5l11 11M17.5 6.5l-11 11",
  play: "M8 5.2v13.6L18.8 12z", wifi: "M3 9.5a13 13 0 0 1 18 0M6.3 13a8.2 8.2 0 0 1 11.4 0M9.6 16.5a3.6 3.6 0 0 1 4.8 0M12 20h.01",
  nowifi: "M3 9.5a13 13 0 0 1 4-2.6M11 5.8a13 13 0 0 1 10 3.7M6.3 13a8.2 8.2 0 0 1 4-2.2M15 11.2a8.2 8.2 0 0 1 2.7 1.8M9.6 16.5a3.6 3.6 0 0 1 4.8 0M12 20h.01M4 3.5l16 17",
  dice: "M7 3.5h10A3.5 3.5 0 0 1 20.5 7v10a3.5 3.5 0 0 1-3.5 3.5H7A3.5 3.5 0 0 1 3.5 17V7A3.5 3.5 0 0 1 7 3.5M8.3 8.3h.01M15.7 8.3h.01M12 12h.01M8.3 15.7h.01M15.7 15.7h.01",
  moon: "M20 14.2A8.3 8.3 0 1 1 9.8 4 6.6 6.6 0 0 0 20 14.2",
  sun: "M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8M12 2.8v2M12 19.2v2M2.8 12h2M19.2 12h2M5.5 5.5l1.4 1.4M17.1 17.1l1.4 1.4M18.5 5.5l-1.4 1.4M6.9 17.1l-1.4 1.4",
  other: "M6 12h.01M12 12h.01M18 12h.01",
  plus: "M12 5.5v13M5.5 12h13", down: "M12 4v11M7 10.5l5 5 5-5M5 20h14",
  "Backend": "M4 5h16v6H4zM4 13h16v6H4zM7.5 8h.01M7.5 16h.01",
  "Containers & Kubernetes": "M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9",
  "Databases": "M4.5 6c0-1.7 3.4-3 7.5-3s7.5 1.3 7.5 3-3.4 3-7.5 3-7.5-1.3-7.5-3M4.5 6v12c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3V6M4.5 12c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3",
  "Files & Storage": "M3.5 7a2 2 0 0 1 2-2h4l2.2 2.5h6.8a2 2 0 0 1 2 2V17a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z",
  "Linux Processes": "M7 7h10v10H7zM10 3.5V7M14 3.5V7M10 17v3.5M14 17v3.5M3.5 10H7M3.5 14H7M17 10h3.5M17 14h3.5",
  "Logs & Monitoring": "M3 12.5h4l2.5-7 4.5 13 2.5-6H21",
  "Networking": "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M3 12h18M12 3c2.6 2.6 3.8 5.6 3.8 9s-1.2 6.4-3.8 9c-2.6-2.6-3.8-5.6-3.8-9S9.4 5.6 12 3",
  "Security": "M12 3l7.5 3v5.5c0 4.6-3 7.9-7.5 9.5-4.5-1.6-7.5-4.9-7.5-9.5V6z",
  "Shell & Data": "M4 5h16v14H4zM7.5 9.5L10 12l-2.5 2.5M12.5 15h4",
  mark: "M7 4h10a1 1 0 0 1 1 1v15l-6-4.2L6 20V5a1 1 0 0 1 1-1", bulb: "M9.2 17.5h5.6M10.3 21h3.4M12 3a6.3 6.3 0 0 0-3.8 11.3c.6.5 1 1.2 1 2v1.2h5.6v-1.2c0-.8.4-1.5 1-2A6.3 6.3 0 0 0 12 3",
};

const TABS = { history: "History", saved: "Bookmarks" };

const app = document.getElementById("app");
const home = document.getElementById("home");
const layers = document.getElementById("layers");
const $ = (s, root = app) => root.querySelector(s);
const $$ = (s, root = app) => [...root.querySelectorAll(s)];
const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
const icon = (name) => `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="${ICONS[name] || ICONS.other}"/></svg>`;
const badge = (i, inside, full = false) => `<span class="shape${full ? " full" : ""}">${form(i)}<span>${inside}</span></span>`;
const button = (name, text, cls = "", more = "") => `<button class="btn ${cls}" data-act="${name}" ${more}>${text}</button>`;

let data = { profile: "", online: false, copied: 0, passed: 0, groups: [], labs: [], attempts: [], notes: [] };
let active = { key: "", id: "", title: "", started: 0 };
let docker = "";
let people = [];
let shade = "light";
let offer = { version: "", link: "", command: "", auto: false };
let stage = "";
let looked = 0;
const jobs = new Map();
const net = { link: "trying", met: false, problem: "", turn: 0 };
const clean = () => ({ query: "", found: null, hints: new Set(), answers: new Set(), past: new Map(), drafts: {}, editing: 0, fresh: "", won: null, image: null, failed: false, asking: false });
let ui = { tab: "history", ...clean() };
const adding = { on: false, name: "", wrong: "" };

const numbered = () => data.labs.filter((l) => !l.local);
const local = () => data.labs.filter((l) => l.local);
const lab = (key) => data.labs.find((l) => l.key === key) || { key, title: "Lab no longer available", topic: "", level: "", task: "", hint: "", review: "", fix: "", groups: [], local: /\D/.test(key), missing: true };
const nth = (l) => Math.max(0, data.groups.indexOf(l.groups[0]));
const face = (l) => badge(nth(l), l.passed ? icon("check") : l.local ? icon("dice") : esc(l.key), l.passed);
const upNext = () => numbered().find((l) => !l.passed);
const doing = (kind, key) => {
  const job = jobs.get(data.profile);
  return Boolean(job && job.kind === kind && (!key || job.key === key));
};
const fetching = () => (doing("install") ? jobs.get(data.profile) : null);
const waited = () => `<time data-wait>${lasted(Date.now() - fetching().began)}</time>`;
const level = () => {
  if (numbered().length) return "ready";
  return net.link === "trying" ? "loading" : "failed";
};
const ready = () => level() === "ready";

function sentence(error) {
  const text = String(error?.message ?? error).trim();
  return text.charAt(0).toUpperCase() + text.slice(1) + (/[.!?]$/.test(text) ? "" : ".");
}

function lasted(ms) {
  const s = Math.max(0, Math.floor(ms / 1000));
  const rest = `${String(Math.floor(s / 60) % 60).padStart(s < 3600 ? 1 : 2, "0")}:${String(s % 60).padStart(2, "0")}`;
  return s < 3600 ? rest : `${Math.floor(s / 3600)}:${rest}`;
}

function when(ms) {
  const at = new Date(ms);
  const midnight = new Date().setHours(0, 0, 0, 0);
  if (ms >= midnight) return at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  if (ms >= midnight - 864e5) return "Yesterday";
  return at.toLocaleDateString([], { day: "numeric", month: "short" });
}

const time = () => lasted(Date.now() - active.started);

let toasting = 0;
function toast(text) {
  const node = document.getElementById("toast");
  node.textContent = text;
  node.classList.add("on");
  clearTimeout(toasting);
  toasting = setTimeout(() => node.classList.remove("on"), 7000);
}

let queue = Promise.resolve();
let seen = "";
function load() {
  queue = queue.then(async () => {
    const [view, now] = await Promise.allSettled([go.View(), go.Active()]);
    if (view.status === "fulfilled") data = view.value;
    else toast(sentence(view.reason));
    const problem = now.status === "fulfilled" ? now.value.problem : now.reason;
    docker = problem ? sentence(problem) : "";
    const before = active;
    active = now.status === "fulfilled" ? now.value : { key: "", id: "", title: "", started: 0 };
    if (before.id && before.id !== active.id) {
      terminal.leave();
      if (!docker && before.profile === data.profile && !jobs.has(data.profile)) toast("That lab was closed in another window or reached its two-hour limit.");
    }
    active.profile = data.profile;
    const next = JSON.stringify([data, active, docker]);
    const changed = next !== seen;
    seen = next;
    return changed;
  });
  return queue;
}

const bone = (i, width) => `<span class="bone" style="--i:${i};width:${width}"></span>`;
const failed = () => `<div class="none"><p>${esc(net.problem || "Questions didn’t load. Check your internet connection, then try again.")}</p>${button("retry", "Try again", "main")}</div>`;
const soon = () => (level() === "loading" ? bones() : failed());
const booting = () => `<div class="booting" aria-hidden="true">${[34, 58, 22].map((width, i) => bone(i, `${width * 5}px`)).join("")}</div>`;

function bones(kind = "cards") {
  if (kind === "rows") return `<ul class="list" aria-hidden="true">${[58, 44, 66, 50, 38, 60].map((width, i) => `<li><div class="row"><span class="shape">${form(i)}<span></span></span><span><b>${bone(i, `${width}%`)}</b><small>${bone(i + 1, `${width - 16}%`)}</small></span><span>${bone(i + 2, "58px")}</span></div></li>`).join("")}</ul>`;
  return `<div class="cards" aria-hidden="true">${[62, 48, 56, 70].map((width, i) => `<div class="big-row"><span class="line"><span class="shape">${form(i)}<span></span></span>${bone(i + 1, "150px")}</span><b>${bone(i, `${width}%`)}</b><p>${bone(i + 1, "96%")}<br>${bone(i + 2, "88%")}<br>${bone(i + 3, "52%")}</p><span class="line">${bone(i + 2, "110px")}</span></div>`).join("")}</div>`;
}

const chips = (l, first = "") => `<span class="chips">${first && `<span>${first}</span>`}${l.local ? "" : `<span>${esc(l.level)}</span>`}<span>${esc(l.topic)}</span></span>`;

function spread() {
  const list = numbered();
  const count = Math.min(30, list.length);
  return Array.from({ length: count }, (_, i) => list.slice(Math.floor(i * list.length / count), Math.floor((i + 1) * list.length / count)));
}

function flower() {
  const petal = (tall, cls = "") => `<rect${cls} x="-6.6" y="${(-56 - tall).toFixed(1)}" width="13.2" height="${tall.toFixed(1)}" rx="6.6"/>`;
  const wrap = (label, inside) => `<svg viewBox="-104 -104 208 208" role="img" aria-label="${label}">${inside}</svg>`;
  const at = (i, count) => `style="--i:${i}" transform="rotate(${(i * 360 / count).toFixed(2)})"`;
  const blank = (cls) => Array.from({ length: 30 }, (_, i) => `<g class="petal${cls}" ${at(i, 30)}>${petal(42)}</g>`).join("");
  if (level() === "loading") return wrap("Loading your progress", blank(" soon"));
  if (!ready()) return wrap(`${data.passed} labs passed`, `${blank("")}<text y="10">${data.passed}</text><text y="30">passed</text>`);
  const done = (l) => l.passed && l.key !== ui.fresh;
  const total = numbered().length;
  const count = numbered().filter(done).length;
  const petals = spread().map((own, i, all) => {
    const passed = own.filter(done).length;
    const lit = passed ? petal(own.length > 1 ? 13.2 + 28.8 * (passed - 1) / (own.length - 1) : 42, ' class="lit"') : "";
    const title = own.length > 1 ? `Labs ${own[0].key} to ${own[own.length - 1].key}, ${passed} of ${own.length} passed` : `${own[0].title}${passed ? ", passed" : ""}`;
    return `<g class="petal" data-petal="${esc((own.find((l) => !l.passed) || own[0]).key)}" ${at(i, all.length)}><title>${esc(title)}</title>${petal(42)}${lit}</g>`;
  });
  return wrap(`${count} of ${total} labs passed`, `${petals.join("")}<text y="10"${count > 999 ? ' class="long"' : ""}>${count}</text><text y="30">of ${total} passed</text>`);
}

function attempt(a, i, open = false, same = false) {
  const l = lab(a.key);
  const line = `<span class="sign${a.passed ? "" : " no"}" role="img" aria-label="${a.passed ? "Passed" : "Failed"}">${icon(a.passed ? "check" : "cross")}</span><span>${same ? (a.passed ? "Passed" : "Not solved") : esc(l.title)}</span><time>${lasted(a.elapsed)}, ${when(a.at)}</time>`;
  return open && !l.missing ? `<li class="go"><button class="hit" data-row="past-${i}" data-open="lab:${esc(a.key)}">${line}</button></li>` : `<li>${line}</li>`;
}

const tiny = (list, same = false) => `<ul class="tiny">${list.map((a, i) => attempt(a, i, false, same)).join("")}</ul>`;

function next(w) {
  const running = doing("start") ? lab(jobs.get(data.profile).key) : active.key && lab(active.key);
  if (doing("start")) return w("next live", `<div class="line"><h2>${esc(running.title)}</h2><span class="clock">Starting</span></div><pre>${booting()}</pre>`, `lab:${running.key}`);
  if (running) return w("next live", `<div class="line"><h2>${esc(running.title)}</h2><span class="clock"><i></i><time data-time>${time()}</time></span></div><pre><span data-tail>${esc(terminal.tail() || running.task)}</span></pre>`, `lab:${running.key}`);
  if (fetching()) return w("next live", `<div class="line"><h2>Downloading</h2><span class="clock">${form(1, "spin")}${waited()}</span></div><p>Getting the image for “${esc(lab(fetching().key).title)}”. The lab starts when it’s ready, and you can keep browsing.</p><pre><span data-log>${esc(fetching().line)}</span></pre>`, `lab:${fetching().key}`);
  if (level() === "failed") return w("next", `<h3>Up next</h3><div><h2>Questions didn’t load</h2><p class="why">${esc(net.problem || "They download once, then work offline too. Check your internet connection.")} Local labs still work.</p></div><div>${button("retry", "Try again", "main")}</div>`, "", "");
  if (!ready()) return w("next", `<div class="line"><h3>Up next</h3><span class="chips"><span>${bone(1, "38px")}</span><span>${bone(2, "92px")}</span></span></div><div><h2>${bone(0, "74%")}</h2><p>${bone(1, "94%")}<br>${bone(2, "61%")}</p></div><div><span class="bone full" style="--i:3"></span></div>`, "", 'aria-busy="true"');
  const l = upNext();
  if (!l) return w("next", `<h3>Up next</h3><div><h2>All ${numbered().length} passed</h2><p>A random lab gives you a new case with its own names and data.</p></div><div>${button("random", `${icon("dice")}Random lab`, "main")}</div>`, "", "");
  return w("next", `<div class="line"><h3>Up next</h3>${chips(l)}</div><div><h2>${esc(l.title)}</h2><p>${esc(docker || l.task)}</p></div><div>${active.link ? getDocker() : button("begin", `${icon("play")}Start lab`, "main", `data-arg="${esc(l.key)}"${docker ? " disabled" : ""}`)}</div>`, `lab:${l.key}`);
}

function widget(key) {
  const w = (cls, inside, open = "", more = 'role="button" tabindex="0"') => `<section class="w w-${cls}" data-w="${esc(key)}" ${open ? `data-open="${esc(open)}"` : ""} ${more}>${inside}</section>`;
  if (key === "next") return next(w);
  if (key === "flower") return w("flower", flower(), "", "");
  if (key === "activity") return w("activity", `${seg()}${recent()}`, "activity");
  if (key === "local") return block("local", "Local labs", "dice", local());
  const name = key.slice(4);
  return block(key, name, name, numbered().filter((l) => l.groups.includes(name)));
}

function block(key, name, art, own) {
  const i = key === "local" ? 8 : data.groups.indexOf(name);
  const box = (rest) => `<section class="w w-cat t${i % 3}" data-w="${esc(key)}" data-open="${esc(key)}" role="button" tabindex="0"><div class="lead">${badge(i, icon(art))}<h3>${esc(name)}</h3></div>${rest}</section>`;
  if (!ready() && key !== "local") {
    if (level() === "failed") return box("<p>Not loaded yet</p>");
    return box(`<p>${bone(i % 5 + 1, "72%")}</p><div class="meter"><i class="bone" style="--i:${i % 5 + 2}"></i><span>${bone(i % 5 + 3, "36px")}</span></div>`);
  }
  if (!own.length) return box("<p>No labs yet</p>");
  const todo = own.find((l) => !l.passed);
  return box(`<p>${todo ? `Next: ${esc(todo.title)}` : "All passed"}</p>${meter(own)}`);
}

const seg = () => `<div class="seg" role="tablist" data-on="${ui.tab}"><i></i>${["history", "saved"].map((k) => `<button role="tab" data-act="tab" data-arg="${k}" aria-selected="${k === ui.tab}">${TABS[k]}</button>`).join("")}</div>`;
const kept = () => data.labs.filter((l) => l.saved);

function recent() {
  if (ui.tab === "history") return data.attempts.length ? tiny(data.attempts.slice(0, 5)) : "<p>Submit a lab to see the result here.</p>";
  if (!kept().length) return "<p>Open a lab and tap Bookmark to keep it here.</p>";
  return `<ul class="tiny">${kept().slice(0, 5).map((l) => `<li><span class="sign keep">${icon("mark")}</span><span>${esc(l.title)}</span><time>${l.passed ? "Passed" : esc(l.level)}</time></li>`).join("")}</ul>`;
}

function link() {
  const copy = data.copied ? `Using questions saved ${when(data.copied)}.` : "No questions saved yet.";
  if (net.link === "online") return ["wifi", "Online", "Questions are up to date. Click to work offline."];
  if (net.link === "offline") return ["nowifi", "Offline", `${ready() ? copy : "No questions saved yet."} Click to ${net.met ? "reconnect" : "connect"}.`];
  return ["wifi", net.met ? "Reconnecting" : "Connecting", ready() ? `${copy} Click to stop and stay offline.` : "Downloading questions for the first time. Click to stop."];
}

const linked = () => `${icon(link()[0])}<span class="word" role="status">${link()[1]}</span>`;
const getDocker = () => button("docker", `${icon("down")}Get Docker`, "main");

function pill() {
  if (!fetching()) return "";
  const { key } = fetching();
  const title = esc(lab(key).title);
  return `<button class="small load" data-w="load" data-open="lab:${esc(key)}" aria-label="Downloading the image for “${title}”. Open the lab" data-tip="For “${title}”">${form(1, "spin")}<span>Downloading</span>${waited()}</button>`;
}

const shades = () => (shade === "dark" ? "Light theme" : "Dark theme");

function meter(list) {
  const count = list.filter((l) => l.passed).length;
  const bars = list.length > 12
    ? `<i class="whole" style="--part:${(count / list.length * 100).toFixed(1)}%"></i>`
    : list.map((l, i) => `<i${i < count ? ' class="on"' : ""}></i>`).join("");
  return `<div class="meter" role="img" aria-label="${count} of ${list.length} passed">${bars}<span>${count} of ${list.length}</span></div>`;
}

let shown = "";
function drawHome() {
  shown = level();
  const scroll = $(".scroll", home);
  const top = scroll.scrollTop;
  const order = ["next", "flower", "activity", ...data.groups.map((name) => `cat:${name}`), "local"];
  scroll.innerHTML = `<div class="top"><button class="find" data-w="search" data-open="search">${icon("search")}<span>Search labs and notes</span></button>${pill()}<button class="small dice" data-w="random" data-act="random" aria-label="Random lab" data-tip="Random lab">${icon("dice")}</button><button class="small net" data-act="net" data-link="${net.link}" aria-label="${esc(link().slice(1).join(". "))}" data-tip="${esc(link()[2])}">${linked()}</button><button class="small theme" data-act="theme" aria-label="${shades()}" data-tip="${shades()}">${icon(shade === "dark" ? "sun" : "moon")}</button><button class="small me" data-w="me" data-open="people" aria-label="Profile: ${esc(data.profile)}" data-tip="${esc(data.profile)}">${badge(rank(data.profile) + 1, esc(data.profile.charAt(0).toUpperCase()))}<span class="word">${esc(data.profile)}</span></button></div><div class="greet"><h1 class="hello">Hii, ${esc(data.profile)}</h1>${news()}</div><div class="grid">${order.map(widget).join("")}</div>`;
  scroll.scrollTop = top;
  sheets.forEach(pose);
}

const news = () => (offer.version ? button("update", stage ? `${form(1, "spin")}${stage}` : `${icon("down")}Update to ${esc(offer.version)}`, "main", stage ? "disabled" : "") : "");

function tell(next) {
  stage = next;
  const node = $(".greet .btn", home);
  if (node) node.outerHTML = news();
}

const rank = (name) => Math.max(0, people.findIndex((p) => p.name === name));

function menu() {
  const list = people.length ? people : [{ name: data.profile, passed: 0, running: "" }];
  const total = numbered().length;
  const line = (p) => {
    const mine = p.name === data.profile;
    const running = mine ? active.key && lab(active.key).title : p.running;
    const count = mine ? numbered().filter((l) => l.passed).length : p.passed;
    if (running) return `Running: ${esc(running)}`;
    return total ? `${count} of ${total} passed` : `${mine ? data.passed : count} passed`;
  };
  const rows = list.map((p, i) => `<li><button class="who" data-act="switch" data-arg="${esc(p.name)}"${p.name === data.profile ? ' aria-current="true"' : ""}>${badge(i + 1, esc(p.name.charAt(0).toUpperCase()))}<span><b>${esc(p.name)}</b><small>${line(p)}</small></span>${p.name === data.profile ? icon("check") : "<span></span>"}</button></li>`).join("");
  const more = adding.on
    ? `<input id="name" aria-label="Profile name" placeholder="Name" maxlength="64" autocomplete="off" spellcheck="false" value="${esc(adding.name)}">${button("create", "Add", "main")}${adding.wrong && `<p role="alert">${esc(adding.wrong)}</p>`}`
    : button("add", `${icon("plus")}Add profile`);
  return `<h2>Profiles</h2><ul>${rows}</ul><div class="add">${more}</div>`;
}

function feed(s, step, list, one) {
  s.feed = { step, list, one };
  s.room = Math.max(s.room || 0, step);
  return list.slice(0, s.room).map(one).join("");
}

function reach(s) {
  const box = s.feed && $(".scroll", s.inner);
  const node = box && $("[data-feed]", box);
  if (!node || !box.clientHeight) return;
  const { step, list, one } = s.feed;
  while (s.room < list.length && box.scrollHeight - box.scrollTop - box.clientHeight < 900) {
    const from = s.room;
    s.room += step;
    node.insertAdjacentHTML("beforeend", list.slice(from, s.room).map((x, i) => one(x, from + i)).join(""));
  }
}

function rows(s, list, none) {
  if (!list.length) return `<p class="none">${none}</p>`;
  return `<ul class="list" data-feed>${feed(s, 50, list, ({ l, note }) => `<li><button class="row" data-row="${esc(l.key)}" data-open="lab:${esc(l.key)}">${face(l)}<span><b>${esc(l.title)}</b><small>${esc(note ? `Your note: ${note}` : l.topic)}</small></span><span>${active.key === l.key ? "Running" : esc(l.level)}</span></button></li>`)}</ul>`;
}

function cards(s, list, none) {
  if (!list.length) return `<p class="none">${none}</p>`;
  const how = (l) => {
    if (active.key === l.key) return "Running now";
    const past = data.attempts.find((a) => a.key === l.key);
    if (!past) return l.passed ? "Passed" : "Not tried yet";
    return `${past.passed ? "Passed" : "Failed"} in ${lasted(past.elapsed)}`;
  };
  return `<div class="cards${list.length % 2 ? " odd" : ""}${list.length > 20 ? " long" : ""}" data-feed>${feed(s, 20, list, (l) => `<button class="big-row${l.passed ? "" : " fresh"}" data-row="${esc(l.key)}" data-open="lab:${esc(l.key)}"><span class="line">${face(l)}${chips(l)}</span><b>${esc(l.title)}</b><p>${esc(l.task)}</p><span class="line"><span>${how(l)}</span></span></button>`)}</div>`;
}

const LEVELS = ["Easy", "Medium", "Hard"];
const shelf = (s) => (s.route === "local" ? local() : numbered().filter((l) => l.groups.includes(s.route.slice(4))));

function picks(s) {
  const list = shelf(s);
  if (list.length < 7) return "";
  const levels = LEVELS.filter((name) => list.some((l) => l.level === name));
  const names = ["Not passed", ...(levels.length > 1 ? levels : [])];
  return `<div class="picks" role="group" aria-label="Show only">${names.map((name) => `<button class="pick" data-act="only" data-arg="${name}" aria-pressed="${s.only.has(name)}">${icon("check")}${name}</button>`).join("")}</div>`;
}

function picked(s) {
  const levels = LEVELS.filter((name) => s.only.has(name));
  const list = shelf(s).filter((l) => !(l.passed && s.only.has("Not passed")) && (!levels.length || levels.includes(l.level)));
  if (!list.length && s.only.size) return `<div class="none"><p>No labs match these filters.</p>${button("only", "Show all", "main", 'data-arg=""')}</div>`;
  return cards(s, list, s.route === "local" ? "Use the dice on the home page to make one." : "No labs here yet.");
}

function found(s) {
  if (!ready() && !ui.query) return level() === "loading" ? bones("rows") : failed();
  const all = new Map(data.labs.map((l) => [l.key, l]));
  const list = ui.found ? ui.found.filter((f) => all.has(f.key)).map((f) => ({ l: all.get(f.key), note: f.note })) : data.labs.map((l) => ({ l, note: "" }));
  return rows(s, list, "No labs match. Try another word.");
}

function dock() {
  if (doing("start")) return `<p class="boot" role="status">${form(1, "spin")}${jobs.get(data.profile).stopped ? "Stopping" : "Starting lab"}</p>${button("cancel", "Cancel", "", jobs.get(data.profile).stopped ? "disabled" : "")}`;
  if (doing("close")) return `<p class="boot" role="status">${form(1, "spin")}Closing lab</p>`;
  if (ui.asking) return `<p>Delete your work in this lab?</p>${button("quit", "Close and delete", "bad")}${button("keep", "Keep working")}`;
  const said = ui.failed ? '<p class="bad" role="status">Not solved yet</p>' : "";
  const busy = doing("submit");
  return `${said}<span class="clock"><i></i><time data-time>${time()}</time></span>${button("submit", busy ? `${form(1, "spin")}Checking` : "Submit", "main", busy ? "disabled" : "")}${button("ask", "Close lab", "", busy ? "disabled" : "")}`;
}

function drawDock() {
  const node = $(".dock", layers);
  if (!node) return null;
  const from = node.offsetWidth;
  node.style.width = "";
  node.innerHTML = dock();
  const to = node.offsetWidth;
  node.wide ||= spring(to, (x) => { node.style.width = `${x}px`; }, { k: 300, c: 21, eps: .2 });
  node.wide.x = from;
  node.wide.rest = () => { node.style.width = ""; };
  node.wide.set(from);
  move(node.wide, to);
  return node;
}

const working = (key) => active.key === key || doing("start", key);

function acts(l) {
  if (l.missing || working(l.key) || ui.won?.key === l.key) return "";
  if (ui.image?.key === l.key) {
    const busy = doing("install");
    return `<p class="fine acts">This lab runs in a Docker image that isn’t on this computer yet. Getting it needs internet and can take a few minutes. It happens once.</p><div class="acts">${busy ? `<span class="wait" role="status">${form(1, "spin")}Downloading the image ${waited()}</span>${button("cancel", "Cancel", "", jobs.get(data.profile).stopped ? "disabled" : "")}<p class="log" data-log>${esc(fetching().line)}</p>` : button("install", "Get the image", "main", `data-arg="${esc(l.key)}"`)}</div>`;
  }
  if (active.link) return `<div class="acts">${getDocker()}<span>${esc(docker)}</span></div>`;
  const blocked = docker ? esc(docker) : fetching() ? `The image for “${esc(lab(fetching().key).title)}” is downloading` : active.key ? `“${esc(lab(active.key).title)}” is still running` : jobs.has(data.profile) ? "Another lab is starting" : "";
  return `<div class="acts">${button("start", icon("play") + (l.passed ? "Start again" : "Start lab"), "main", `data-arg="${esc(l.key)}"${blocked ? " disabled" : ""}`)}${blocked && `<span>${blocked}</span>`}</div>`;
}

function fold(kind, l, art, text, inside) {
  const open = (kind === "hint" ? ui.hints : ui.answers).has(l.key);
  return `<section class="card hint${kind === "hint" ? "" : " answer"}${open ? " open" : ""}" data-flip="${kind}"><button data-act="fold" data-kind="${kind}" data-arg="${esc(l.key)}" aria-expanded="${open}">${icon(art)}<span>${open ? "Hide" : "Show"} ${text}</span></button><div class="fold"><div>${inside}</div></div></section>`;
}

function side(l) {
  const hint = l.hint ? fold("hint", l, "bulb", "hint", `<p>${esc(l.hint)}</p>`) : "";
  if (l.passed && !working(l.key)) return hint;
  return hint + (l.fix ? fold("solution", l, "Shell & Data", "solution", cause(l) + code(l.fix)) : "");
}

const code = (text) => `<pre>${text.split("\n").map((line) => `<span>${esc(line) || " "}</span>`).join("")}</pre>`;
const cause = (l) => (l.review ? `<p>${esc(l.review)}</p>` : "");
const went = (past) => `Solved in ${lasted(past.elapsed)} ${past.failed ? `after ${past.failed} failed check${past.failed > 1 ? "s" : ""}` : "on the first try"}`;

function story(l) {
  const past = ui.past.get(l.key);
  const part = (title, text) => (text ? `<div><h5>${title}</h5>${code(text)}</div>` : "");
  const line = past?.elapsed && ui.won?.key !== l.key ? `<p>${went(past)}.</p>` : "";
  return `${l.review ? `<h5>Explanation</h5>${cause(l)}` : ""}${line}<div class="both">${part("What you ran", past?.commands)}${part("Reference fix", l.fix)}</div>`;
}

const review = (l) => (l.passed && (l.review || l.fix) ? fold("review", l, "Shell & Data", "review", story(l)) : "");

async function recall(key) {
  const past = await go.Review(key).catch(() => null);
  if (past) ui.past.set(key, past);
}

function leave() {
  if (ui.won) ui.answers.delete(ui.won.key);
  ui.won = null;
}

function notes(l) {
  const own = data.notes.filter((n) => n.key === l.key && n.id !== ui.editing);
  const list = own.map((n) => `<div class="own"><p>${esc(n.body)}</p><button data-act="edit" data-arg="${n.id}">Edit</button><button data-act="forget" data-arg="${n.id}">Delete</button></div>`).join("");
  return `<section class="card notes" data-flip="notes"><h4>Notes</h4>${list}<textarea id="note" data-lab="${esc(l.key)}" aria-label="Note" placeholder="What did you learn from this one?">${esc(ui.drafts[l.key] || "")}</textarea><div class="pair">${button("note", "Save note", "", `data-arg="${esc(l.key)}"`)}${ui.editing ? button("unedit", "Cancel", "", `data-arg="${esc(l.key)}"`) : ""}</div></section>`;
}

function page(l) {
  const hero = `<section class="card hero" data-flip="hero">${chips(l, l.local ? "Local lab" : `Lab ${esc(l.key)}`)}<h3>${esc(l.title)}</h3><p class="task">${esc(l.task)}</p>${acts(l)}</section>`;
  if (working(l.key)) return { side: hero + side(l) + notes(l) };
  const won = ui.won?.key === l.key ? `<section class="card won" data-flip="won"><span class="big">${form(1)}${icon("check")}</span><div><h3>Passed</h3><p role="status">${went(ui.won)}</p><div class="acts">${upNext() ? button("next", "Next lab", "main") : ""}${button("home", "Home")}</div></div></section>` : "";
  const past = data.attempts.filter((a) => a.key === l.key);
  return { whole: `<div class="page"><div class="col">${won}${won ? review(l) + hero : hero + review(l)}${notes(l)}</div><div class="col"><div class="duo"><button class="tile quick" data-act="save" data-arg="${esc(l.key)}" aria-pressed="${Boolean(l.saved)}">${icon("mark")}<span>${l.saved ? "Bookmarked" : "Bookmark"}</span></button><div class="tile">${face(l)}<span>${l.passed ? "Passed" : "Not passed yet"}</span></div></div>${side(l)}${past.length ? `<section class="card tries" data-flip="tries"><h4>Your submissions</h4>${tiny(past, true)}</section>` : ""}</div></div>` };
}

function screen(s, key) {
  const box = $(".term", s.inner);
  if (active.key !== key) {
    if (!$(".booting", box)) box.innerHTML = booting();
    return;
  }
  terminal.seat(box, active.id);
  const old = $(".btn", box);
  if (terminal.ended() && !old) box.insertAdjacentHTML("beforeend", button("reopen", "Open a new terminal"));
  if (!terminal.ended() && old) old.remove();
}

function fill(s) {
  const [kind, arg] = [s.route.split(":")[0], s.route.slice(s.route.indexOf(":") + 1)];
  if (kind === "people") {
    s.inner.innerHTML = menu();
    return;
  }
  const under = sheets.find((x) => x.node === s.root);
  const parent = under ? under.route : "home";
  const where = { home: "Home", search: "Search", local: "Local labs", activity: TABS[ui.tab] }[parent] || (parent.startsWith("cat:") ? parent.slice(4) : "Lab");
  const bar = (title, more = "") => `<header class="bar"><button class="round" data-act="back" aria-label="Back to ${esc(where)}" title="Back to ${esc(where)}">${icon("back")}</button>${title}${more}${s.route === `lab:${fetching()?.key}` ? "" : pill()}</header>`;
  const work = kind === "lab" && working(arg);
  const shape = `${s.route} ${work}`;
  let head = "";
  let main = "";
  s.feed = null;
  if (kind === "lab") {
    const l = lab(arg);
    const p = page(l);
    if (work && s.shape === shape) {
      const box = $(".side", s.inner);
      const top = box.scrollTop;
      box.innerHTML = p.side;
      box.scrollTop = top;
      drawDock();
      screen(s, arg);
      return;
    }
    head = bar(`<b>${esc(where)}</b>`);
    main = p.whole || `<div class="page work"><div class="col side">${p.side}</div><div class="col"><div class="term" data-flip="term"></div><div class="dock" data-flip="dock">${dock()}</div></div></div>`;
  } else if (kind === "cat") {
    head = bar(`<h2>${esc(arg)}</h2>`, ready() ? meter(shelf(s)) : "") + (ready() ? picks(s) : "");
    main = ready() ? picked(s) : soon();
  } else if (kind === "local") {
    head = bar("<h2>Local labs</h2>", meter(local())) + picks(s);
    main = picked(s);
  } else if (kind === "search") {
    head = bar(`<input id="q" type="search" placeholder="Search labs and your notes" aria-label="Search labs and your notes" spellcheck="false" value="${esc(ui.query)}">`);
    main = found(s);
  } else {
    head = bar(seg());
    if (ui.tab === "saved") main = cards(s, kept(), "Open a lab and tap Bookmark to keep it here.");
    else main = data.attempts.length ? `<div class="card list"><ul class="tiny" data-feed>${feed(s, 50, data.attempts, (a, i) => attempt(a, i, true))}</ul></div>` : '<p class="none">Start a lab, fix it and submit. Your results show up here.</p>';
  }
  const scroll = s.drawn === s.route ? $(".scroll", s.inner).scrollTop : 0;
  s.drawn = s.route;
  s.shape = shape;
  s.inner.innerHTML = `${head}<div class="scroll">${main}</div><footer class="foot"><button class="dash" data-act="home" aria-label="Home"></button></footer>`;
  s.inner.classList.toggle("working", work);
  $(".scroll", s.inner).scrollTop = scroll;
  if (work) screen(s, arg);
  reach(s);
}

const sheets = [];
let stack = [];
const topSheet = () => stack[stack.length - 1];

function guard() {
  home.inert = stack.length > 0;
  for (const s of sheets) s.node.inert = s !== topSheet();
}

function place(node, root) {
  let x = 0;
  let y = 0;
  for (let n = node; n && n !== root; n = n.offsetParent) {
    x += n.offsetLeft - (n === node ? 0 : n.scrollLeft);
    y += n.offsetTop - (n === node ? 0 : n.scrollTop);
  }
  return { x, y, w: node.offsetWidth, h: node.offsetHeight };
}

function measure(s) {
  const from = $(s.source, s.root);
  if (s.ghost) s.ghost.remove();
  s.ghost = null;
  if (!from) {
    s.from = { x: layers.clientWidth / 2 - 120, y: layers.clientHeight / 2 - 60, w: 240, h: 120 };
    return;
  }
  s.from = place(from, s.root);
  s.ghost = from.cloneNode(true);
  s.ghost.removeAttribute("data-w");
  s.ghost.removeAttribute("data-row");
  s.ghost.setAttribute("aria-hidden", "true");
  s.ghost.classList.add("ghost");
  s.ghost.style.cssText = `width:${s.from.w}px;height:${s.from.h}px`;
  s.node.append(s.ghost);
}

function aim(s) {
  const all = { x: 0, y: 0, w: layers.clientWidth, h: layers.clientHeight };
  if (!s.panel) {
    s.goal = all;
    return;
  }
  s.goal = { x: s.from.x + s.from.w - 372, y: s.from.y, w: 372, h: s.inner.offsetHeight };
  s.inner.style.left = `${s.goal.x}px`;
  s.inner.style.top = `${s.goal.y}px`;
}

function pose(s) {
  const p = s.motion.x;
  const k = Math.max(0, 1 - p);
  const f = s.from;
  const g = s.goal;
  const l = g.x + (f.x - g.x) * k;
  const t = g.y + (f.y - g.y) * k;
  const high = s.panel ? s.high.x : g.h;
  const r = layers.clientWidth - (g.x + g.w + (f.x + f.w - g.x - g.w) * k);
  const b = layers.clientHeight - (g.y + high + (f.y + f.h - g.y - high) * k);
  const up = clamp(s.lift.x);
  s.node.style.transform = up || s.side.x ? `translate(${s.side.x}px, ${up * 10}px) scale(${1 - up * .94})` : "";
  s.node.style.clipPath = `inset(${t}px ${Math.max(0, r)}px ${Math.max(0, b)}px ${l}px round 30px)`;
  s.inner.style.transform = k ? `translate(${l - g.x}px, ${t - g.y}px) scale(${1 - .14 * k})` : "";
  s.inner.style.opacity = clamp((p - .15) / .4);
  if (s.ghost) {
    s.ghost.style.transform = `translate(${l}px, ${t}px)`;
    s.ghost.style.opacity = clamp(1 - p / .4);
  }
  const from = $(s.source, s.root);
  if (from) from.style.visibility = p > .002 ? "hidden" : "";
  recede(s);
  if (s !== topSheet()) return;
  for (const under of stack.slice(0, -1)) {
    under.lift.x = s.lift.x;
    under.node.style.visibility = up > .001 ? "hidden" : "";
    recede(under);
  }
}

function recede(s) {
  const base = s.root;
  const p = clamp(Math.max(0, ...sheets.filter((x) => x.root === s.root).map((x) => x.motion.x * (1 - clamp(x.lift.x)) * (x.panel ? .3 : 1))));
  base.style.scale = p ? 1 - .07 * p : "";
  base.style.opacity = p ? 1 - .5 * p : "";
}

function drop(s) {
  const from = $(s.source, s.root);
  if (from) from.style.visibility = "";
  [s.motion, s.lift, s.side, s.high].forEach((m) => live.delete(m));
  s.node.remove();
  sheets.splice(sheets.indexOf(s), 1);
  recede(s);
  guard();
}

function open(route, source) {
  const under = topSheet();
  const node = document.createElement("section");
  const inner = document.createElement("div");
  const panel = route === "people";
  node.className = panel ? "sheet panel" : "sheet";
  inner.className = "inner";
  node.append(inner);
  layers.append(node);
  const s = { route, source, node, inner, panel, root: under ? under.node : home, ghost: null, from: null, only: new Set() };
  s.motion = spring(0, () => pose(s), { k: 190, c: 25 });
  s.lift = spring(0, () => pose(s), { k: 210, c: 25 });
  s.side = spring(0, () => pose(s), { k: 210, c: 25, eps: .1 });
  s.high = spring(0, () => pose(s), { k: 300, c: 26, eps: .2 });
  sheets.push(s);
  fill(s);
  measure(s);
  aim(s);
  s.high.x = s.high.to = s.goal.h;
  stack.push(s);
  pose(s);
  move(s.motion, 1);
  guard();
  if (route === "search") search();
  const first = route === "search" ? $("#q", node) : $(panel ? ".who[aria-current]" : ".round", node);
  first.focus({ preventScroll: true });
  if (active.key && route === `lab:${active.key}`) terminal.focus();
  return s;
}

function close(velocity = 0) {
  const s = stack.pop();
  if (!s) return;
  if (/^lab:/.test(s.route)) leave();
  const p = s.motion.x;
  const under = topSheet();
  if (under) {
    fill(under);
  } else drawHome();
  s.node.style.pointerEvents = "none";
  guard();
  measure(s);
  aim(s);
  s.motion.x = p;
  s.motion.v = velocity;
  s.motion.rest = () => {
    drop(s);
    const from = $(s.source, s.root);
    if (from && from.focus) from.focus({ preventScroll: true });
    if (stack.length) return;
    celebrate();
    if (hello) say($(".me", home));
    hello = false;
  };
  move(s.motion, 0);
  move(s.lift, 0);
  move(s.side, 0);
}

function goHome(velocity = 0) {
  if (!stack.length) return;
  const s = topSheet();
  const source = stack[0].source;
  stack.slice(0, -1).forEach(drop);
  stack = [s];
  s.root = home;
  s.source = source;
  close(velocity);
}

function celebrate() {
  if (!ui.fresh) return;
  const i = spread().findIndex((own) => own.some((l) => l.key === ui.fresh));
  ui.fresh = "";
  if (i < 0) return;
  const box = $(".w-flower", home);
  const tall = () => Number($(".lit", $$(".petal", box)[i])?.getAttribute("height") || 0);
  const before = tall();
  box.innerHTML = flower();
  const petal = $$(".petal", box)[i];
  petal.style.setProperty("--from", before / tall());
  petal.classList.add("new");
  setTimeout(() => petal.classList.remove("new"), 1200);
}

function name(node) {
  if (node.id) return `#${node.id}`;
  const { w, row, act, arg, kind } = node.dataset;
  if (w) return `[data-w="${CSS.escape(w)}"]`;
  if (row) return `[data-row="${CSS.escape(row)}"]`;
  return act ? `[data-act="${act}"]${arg ? `[data-arg="${CSS.escape(arg)}"]` : ""}${kind ? `[data-kind="${kind}"]` : ""}` : "";
}

function hold(root, change) {
  const node = document.activeElement;
  const mine = node && root.contains(node) && !terminal.holds(node) ? name(node) : "";
  const range = mine && node.matches("input, textarea") ? [node.selectionStart, node.selectionEnd] : null;
  change();
  const again = mine && document.activeElement !== node ? $(mine, root) : null;
  if (!again) return;
  again.focus({ preventScroll: true });
  if (range) again.setSelectionRange(...range);
}

function draw() {
  if (level() !== shown) return land();
  const s = topSheet();
  if (s && s.panel) refill();
  else if (s) flip(s.inner, () => hold(s.inner, () => fill(s)));
  hold(home, drawHome);
}

let landing = 0;
function land() {
  const mine = ++landing;
  hold(home, drawHome);
  for (const s of stack) {
    if (s.route === "search") {
      $(".scroll", s.inner).innerHTML = found(s);
      reach(s);
    } else if (/^(cat|activity)/.test(s.route)) fill(s);
  }
  for (const s of sheets) {
    measure(s);
    pose(s);
  }
  app.classList.add("landed");
  setTimeout(() => { if (mine === landing) app.classList.remove("landed"); }, 700);
}

function refill() {
  const s = topSheet();
  hold(s.inner, () => fill(s));
  aim(s);
  move(s.high, s.goal.h);
}

function say(node) {
  const mine = (node.words || 0) + 1;
  node.words = mine;
  if (node.offsetWidth) node.classList.add("said");
  setTimeout(() => { if (node.words === mine) node.classList.remove("said"); }, 2000);
}

function setLink(to, quiet = false) {
  net.link = to;
  if (level() !== shown) land();
  const node = $(".net", home);
  node.setAttribute("data-link", to);
  node.setAttribute("data-tip", link()[2]);
  node.setAttribute("aria-label", link().slice(1).join(". "));
  node.innerHTML = linked();
  if (!quiet) say(node);
}

async function connect(asked = false) {
  const mine = ++net.turn;
  setLink("trying", !net.met && !asked);
  let problem = "";
  try {
    await go.Connect();
  } catch (error) {
    problem = sentence(error);
  }
  if (mine !== net.turn) return;
  net.problem = problem;
  await load();
  if (mine !== net.turn) return;
  const first = !net.met && data.online;
  net.met ||= data.online;
  setLink(data.online ? "online" : "offline", first && !asked);
  draw();
  if (problem && asked && ready()) toast(problem);
}

async function look() {
  if (!data.online || Date.now() - looked < 24 * 3600 * 1000) return;
  looked = Date.now();
  const found = await go.Update().catch(() => offer);
  if (stage || !found.version || found.version === offer.version) return;
  offer = found;
  const row = $(".greet", home);
  $(".btn", row)?.remove();
  row.insertAdjacentHTML("beforeend", news());
  pop($(".btn", row));
}

function paint(node) {
  const set = () => {
    shade = shade === "dark" ? "light" : "dark";
    dress();
    node.innerHTML = icon(shade === "dark" ? "sun" : "moon");
    for (const k of ["aria-label", "data-tip"]) node.setAttribute(k, shades());
  };
  go.SetTheme(shade === "dark" ? "light" : "dark").catch((error) => toast(sentence(error)));
  if (!document.startViewTransition || still.matches) return set();
  const own = node.getBoundingClientRect();
  const x = own.left + own.width / 2;
  const y = own.top + own.height / 2;
  const far = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
  return document.startViewTransition(set).ready.then(() => document.documentElement.animate(
    { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${far}px at ${x}px ${y}px)`] },
    { duration: 620, easing: "cubic-bezier(.35, 0, .15, 1)", pseudoElement: "::view-transition-new(app)" },
  )).catch(() => {});
}

function dress() {
  app.classList.toggle("dark", shade === "dark");
  terminal.paint(shade);
}

async function meet() {
  people = await go.People().catch(() => people);
  if (topSheet()?.panel) refill();
}

function enter() {
  app.classList.add("intro");
  setTimeout(() => app.classList.remove("intro"), 1900);
}

let hello = false;
async function become(change) {
  terminal.leave();
  await change();
  ui = { tab: ui.tab, ...clean() };
  await load();
  enter();
  hello = true;
  close();
  meet();
}

async function run(kind, key, work) {
  const who = data.profile;
  if (jobs.has(who)) return null;
  const job = { kind, key, stopped: false, began: Date.now(), line: "" };
  jobs.set(who, job);
  const doing = work(who, job).then((result) => ({ result }), (error) => ({ error }));
  draw();
  const end = await doing;
  if (data.profile === who) await load();
  jobs.delete(who);
  return data.profile === who ? { ...end, job } : null;
}

async function start(key) {
  if (active.key || jobs.has(data.profile)) return;
  leave();
  Object.assign(ui, { image: null, failed: false, asking: false });
  const end = await run("start", key, async (who, job) => {
    const started = await go.Start(who, key);
    if (job.stopped && started.id) await go.Discard(who, key, started.id);
    return started;
  });
  if (!end) return;
  if (end.result?.image && !end.job.stopped) ui.image = { key };
  if (end.error && !end.job.stopped) toast(docker || sentence(end.error));
  draw();
  if (active.key === key && topSheet()?.route === `lab:${key}` && !document.activeElement?.matches("textarea, input")) terminal.focus();
}

async function install(key) {
  const end = await run("install", key, (who) => go.Install(who));
  if (!end) return;
  if (!end.error) {
    await start(key);
    if (active.key === key && topSheet()?.route !== `lab:${key}`) toast(`“${lab(key).title}” is ready.`);
    return;
  }
  if (!end.job.stopped) toast(`The image could not be downloaded. ${sentence(end.error)}`);
  draw();
}

async function submit() {
  const { key, id } = active;
  const was = lab(key);
  ui.failed = false;
  const end = await run("submit", key, (who) => go.Submit(who, key, id));
  if (!end) return;
  const here = topSheet()?.route === `lab:${key}`;
  if (end.error) toast(sentence(end.error));
  else if (end.result.passed) {
    await recall(key);
    ui.won = { key, failed: 0, ...ui.past.get(key), elapsed: end.result.elapsed };
    ui.answers.add(key);
    if (!was.passed && !was.local) ui.fresh = key;
    if (end.result.leftover) toast(`Passed and saved, but the lab could not be closed. ${sentence(end.result.leftover)}`);
    else if (!here) toast(`Passed: ${was.title}`);
  } else {
    ui.failed = true;
    if (!here) toast(`Not solved yet: ${was.title}`);
  }
  draw();
  const node = $(".dock", layers);
  if (ui.failed && node) shake(node);
  if (!stack.length) celebrate();
}

async function change(work) {
  try {
    await work();
  } catch (error) {
    toast(sentence(error));
  }
  await load();
  draw();
}

let asked = 0;
async function search() {
  const mine = ++asked;
  const next = await go.Search(ui.query).catch(() => null);
  const s = topSheet();
  if (mine !== asked || s?.route !== "search") return;
  ui.found = next;
  s.room = 0;
  const box = $(".scroll", s.inner);
  box.innerHTML = found(s);
  box.scrollTop = 0;
  reach(s);
}

const act = {
  tab: (tab, node) => {
    if (tab === ui.tab) return;
    ui.tab = tab;
    const from = tab === "saved" ? 70 : -70;
    const bar = node.closest(".seg");
    bar.setAttribute("data-on", tab);
    $$("button", bar).forEach((b) => b.setAttribute("aria-selected", b === node));
    const s = topSheet();
    if (s) {
      fill(s);
      $(".seg", s.inner).replaceWith(bar);
      slide($(".scroll", s.inner).firstElementChild, from, 0);
      return;
    }
    const w = node.closest(".w");
    w.innerHTML = recent();
    w.prepend(bar);
    slide(w.lastElementChild, from, 0);
  },
  switch: (to) => {
    if (to === data.profile) return close();
    return become(() => go.Switch(to)).catch((error) => toast(sentence(error)));
  },
  add: () => {
    Object.assign(adding, { on: true, name: "", wrong: "" });
    refill();
    $("#name").focus();
  },
  create: async () => {
    adding.name = $("#name").value.trim();
    adding.wrong = "";
    if (!/^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$/.test(adding.name)) adding.wrong = "Use letters, digits, dots, hyphens or underscores.";
    else if (people.some((p) => p.name.toLowerCase() === adding.name.toLowerCase())) adding.wrong = "That name is taken.";
    if (!adding.wrong) {
      try {
        return await become(() => go.Add(adding.name));
      } catch (error) {
        adding.wrong = sentence(error);
      }
    }
    refill();
    $("#name").focus();
  },
  only: (name) => {
    const s = topSheet();
    if (!name) s.only.clear();
    else if (!s.only.delete(name)) s.only.add(name);
    $$(".pick", s.inner).forEach((b) => b.setAttribute("aria-pressed", s.only.has(b.dataset.arg)));
    s.room = 0;
    const box = $(".scroll", s.inner);
    flip(box, () => {
      box.innerHTML = picked(s);
      box.scrollTop = 0;
      reach(s);
    }, "row");
    if (!name) $(".pick", s.inner)?.focus({ preventScroll: true });
  },
  back: () => close(),
  home: () => goHome(),
  begin: (key) => {
    open(`lab:${key}`, '[data-w="next"]');
    start(key);
  },
  start,
  install,
  submit,
  cancel: () => {
    const job = jobs.get(data.profile);
    if (!job || job.stopped) return;
    job.stopped = true;
    go.Cancel(data.profile);
    draw();
  },
  ask: () => { ui.asking = true; drawDock(); },
  keep: () => { ui.asking = false; drawDock(); },
  quit: async () => {
    const { key, id } = active;
    ui.asking = ui.failed = false;
    const end = await run("close", key, (who) => go.Discard(who, key, id));
    if (end?.error) toast(sentence(end.error));
    if (end) draw();
  },
  reopen: () => terminal.connect(active.id),
  next: () => {
    const s = topSheet();
    s.route = `lab:${upNext().key}`;
    s.source = s.root === home ? '[data-w="next"]' : s.source;
    leave();
    draw();
  },
  fold: async (key, node) => {
    const kind = node.dataset.kind;
    if (kind === "review" && !ui.answers.has(key)) {
      await recall(key);
      $(".fold > div", node.parentElement).innerHTML = story(lab(key));
    }
    const set = kind === "hint" ? ui.hints : ui.answers;
    const on = !set.delete(key);
    if (on) set.add(key);
    node.closest(".hint").classList.toggle("open", on);
    node.setAttribute("aria-expanded", on);
    $("span", node).textContent = `${on ? "Hide" : "Show"} ${kind}`;
  },
  save: async (key, node) => {
    const on = !lab(key).saved;
    node.setAttribute("aria-pressed", on);
    $("span", node).textContent = on ? "Bookmarked" : "Bookmark";
    await go.Bookmark(key, on).catch((error) => toast(sentence(error)));
    await load();
    drawHome();
  },
  note: (key) => {
    const text = (ui.drafts[key] || "").trim();
    if (!text) return $("#note").focus();
    return change(async () => {
      await go.SaveNote(key, ui.editing, text);
      ui.drafts[key] = "";
      ui.editing = 0;
      if (document.activeElement?.id === "note") document.activeElement.blur();
    });
  },
  edit: (id) => {
    const note = data.notes.find((n) => n.id === +id);
    ui.editing = note.id;
    ui.drafts[note.key] = note.body;
    draw();
    $("#note").focus();
  },
  unedit: (key) => {
    ui.editing = 0;
    ui.drafts[key] = "";
    draw();
  },
  forget: (id) => change(() => go.RemoveNote(+id)),
  retry: () => connect(true),
  docker: () => window.runtime.BrowserOpenURL(active.link),
  theme: (_, node) => paint(node),
  update: async () => {
    if (offer.auto) {
      if (jobs.size) return toast("Wait until your lab is ready, then update.");
      tell("Downloading");
      return go.Upgrade().catch((error) => {
        const cancelled = /update cancelled/.test(String(error?.message ?? error));
        offer.auto = cancelled;
        tell("");
        toast(cancelled ? "Update cancelled." : `Not updated. ${sentence(error)} Click Update again to do it by hand.`);
      });
    }
    if (!offer.command) {
      window.runtime.BrowserOpenURL(offer.link);
      return toast("The download opens in your browser. Close LocalOps before you replace it with the new version.");
    }
    const copied = await window.runtime.ClipboardSetText(offer.command).catch(() => false);
    toast(copied ? "Install command copied. Paste it in a terminal, then open LocalOps again." : `Run this in a terminal: ${offer.command}`);
  },
  net: async () => {
    if (net.link === "offline") return connect(true);
    net.turn++;
    net.problem = "";
    await go.Disconnect();
    setLink("offline");
    await load();
  },
  random: async () => {
    try {
      const key = await go.Random();
      await load();
      drawHome();
      open(`lab:${key}`, '[data-w="random"]');
    } catch (error) {
      toast(sentence(error));
    }
  },
};

let pull = null;
let muted = false;

const outside = (target) => {
  const s = topSheet();
  return Boolean(s && s.panel && app.contains(target) && !s.node.contains(target));
};

document.addEventListener("pointerdown", (e) => {
  muted = false;
  if (e.button || outside(e.target)) return;
  const press = e.target.closest(".btn, .pick, .round, .dash, .who, .seg button, .row, .big-row, .tile, .find, .small, .w");
  if (press && app.contains(press) && !press.getAttribute("aria-busy")) {
    press.press ||= spring(1, (x) => { press.style.scale = x === 1 ? "" : x; }, { k: 480, c: 17 });
    move(press.press, press.matches(".w, .who, .row, .big-row, .find") ? .975 : .93);
    addEventListener("pointerup", () => move(press.press, 1), { once: true });
    addEventListener("pointercancel", () => move(press.press, 1), { once: true });
  }
  const s = topSheet();
  if (s && s.node.contains(e.target) && e.target.closest(".foot")) pull = { s, x: e.clientX, y: e.clientY, py: e.clientY, at: performance.now(), v: 0, on: false };
});

document.addEventListener("pointermove", (e) => {
  if (!pull) return;
  const t = performance.now();
  const tall = layers.clientHeight;
  const up = pull.y - e.clientY;
  if (!pull.on && Math.hypot(up, e.clientX - pull.x) < 7) return;
  pull.on = muted = true;
  pull.v = (pull.py - e.clientY) / tall / Math.max(.004, (t - pull.at) / 1000);
  Object.assign(pull, { py: e.clientY, at: t });
  const { lift, side } = pull.s;
  live.delete(lift);
  live.delete(side);
  lift.v = side.v = 0;
  lift.x = Math.max(0, up / tall);
  side.x = (e.clientX - pull.x) * .7 * clamp(lift.x * 5);
  pose(pull.s);
});

function release() {
  if (!pull) return;
  const { s, on } = pull;
  const v = performance.now() - pull.at > 90 ? 0 : pull.v;
  pull = null;
  if (!on || s !== topSheet()) return;
  if (s.lift.x > .15 || v > .5) return goHome(-Math.min(5, Math.max(0, v)));
  move(s.lift, 0);
  move(s.side, 0);
}
document.addEventListener("pointerup", release);
document.addEventListener("pointercancel", release);

function press(target) {
  const button = target.closest("[data-act]");
  if (button) return button.disabled ? null : act[button.dataset.act](button.dataset.arg, button);
  const petal = target.closest("[data-petal]");
  if (petal) return open(`lab:${petal.dataset.petal}`, '[data-w="flower"]');
  const link = target.closest("[data-open]");
  if (!link) return null;
  const own = name(link);
  if (link.dataset.open === "people") {
    Object.assign(adding, { on: false, name: "", wrong: "" });
    meet();
  }
  if (link.dataset.open === "search") {
    Object.assign(ui, { query: "", found: null });
  }
  return open(link.dataset.open, own);
}

document.addEventListener("click", (e) => {
  if (muted) {
    muted = false;
    return;
  }
  if (e.target.id === "toast") return e.target.classList.remove("on");
  if (outside(e.target)) close();
  else press(e.target);
});

document.addEventListener("input", (e) => {
  if (e.target.id === "note") ui.drafts[e.target.dataset.lab] = e.target.value;
  if (e.target.id === "name") adding.name = e.target.value;
  if (e.target.id !== "q") return;
  ui.query = e.target.value;
  search();
});

document.addEventListener("keydown", (e) => {
  if (terminal.holds(e.target)) return;
  if (e.key === "Escape") return close();
  if (e.key === "Enter" && e.target.id === "name") return act.create();
  if ((e.key === "Enter" || e.key === " ") && e.target.getAttribute?.("role") === "button") {
    e.preventDefault();
    press(e.target);
  }
  if (e.key === "/" && !stack.length) {
    e.preventDefault();
    press($(".find", home));
  }
});

layers.addEventListener("scroll", (e) => {
  const s = topSheet();
  if (s && e.target === $(".scroll", s.inner)) reach(s);
}, { capture: true, passive: true });

addEventListener("resize", () => {
  if (stack.length) reach(topSheet());
  for (const s of sheets) {
    const from = $(s.source, s.root);
    if (from) s.from = place(from, s.root);
    aim(s);
    s.high.x = s.high.to = s.goal.h;
    pose(s);
  }
});

setInterval(() => {
  if (active.key) $$("[data-time]").forEach((n) => { n.textContent = time(); });
  if (fetching()) $$("[data-wait]").forEach((n) => { n.textContent = lasted(Date.now() - fetching().began); });
}, 1000);

let waiting = false;
terminal.onChange(() => {
  const s = topSheet();
  if (s && active.key && s.route === `lab:${active.key}` && $(".term", s.inner)) screen(s, active.key);
  if (waiting) return;
  waiting = true;
  setTimeout(() => {
    waiting = false;
    const tail = $("[data-tail]", home);
    if (tail) tail.textContent = terminal.tail() || lab(active.key).task;
  }, 250);
});

window.runtime.EventsOn("update", (n) => tell(n < 100 ? `Downloading ${n}%` : "Installing"));

window.runtime.EventsOn("install", (line) => {
  const job = [...jobs.values()].find((j) => j.kind === "install");
  if (!job) return;
  job.line = line.replace(/^#\d+ (\d+\.\d+ )?/, "");
  if (job === fetching()) $$("[data-log]").forEach((n) => { n.textContent = job.line; });
});

matchMedia("(prefers-color-scheme: dark)").addEventListener("change", async (e) => {
  if (await go.Theme()) return;
  shade = e.matches ? "dark" : "light";
  dress();
  drawHome();
});

async function watch() {
  let quiet = 0;
  for (;;) {
    await new Promise((done) => setTimeout(done, 1000));
    if (jobs.has(data.profile)) continue;
    const state = await go.Sync().catch(() => ({ changed: true, due: false }));
    if (state.due) connect();
    look();
    if (!state.changed && ++quiet < 5) continue;
    quiet = 0;
    if (await load() && !jobs.has(data.profile)) draw();
  }
}

async function main() {
  shade = await go.Theme() || (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
  dress();
  try {
    data = await go.View();
  } catch (error) {
    home.innerHTML = `<p class="broken" role="alert">LocalOps could not start. ${esc(sentence(error))}</p>`;
    return;
  }
  active.profile = data.profile;
  drawHome();
  $$(".find, .small, .w", home).forEach((n, i) => {
    n.style.opacity = 0;
    setTimeout(() => pop(n, 40), i * 24);
  });
  enter();
  connect();
  if (await load()) draw();
  meet();
  watch();
}
main();
