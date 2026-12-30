const colors = {
  foreground: "#e8f0f6", cursor: "#e7c869", cursorAccent: "#0a1d2d", selectionBackground: "#295171",
  black: "#2b3f51", red: "#fb8276", green: "#70e093", yellow: "#edcf6f", blue: "#76bafe", magenta: "#e69edf", cyan: "#82dfea", white: "#d4dce2",
  brightBlack: "#8395a4", brightRed: "#ffa89d", brightGreen: "#9cf2b3", brightYellow: "#fce396", brightBlue: "#a6d2ff", brightMagenta: "#f3c2ee", brightCyan: "#b3eef4", brightWhite: "#f8fafd",
};
const go = window.go.desktop.Bridge;
const screen = document.createElement("div");
screen.className = "screen";

let term = null;
let fit = null;
let shell = { lab: "", id: 0, ended: false };
let typed = "";
let sending = false;
let shade = "light";
let changed = () => {};

export const onChange = (f) => { changed = f; };
export const ended = () => shell.ended;
export const holds = (node) => screen.contains(node);
let wanted = false;
export function focus() {
  wanted = !term || !shell.id;
  if (term) term.focus();
}

const theme = () => ({ ...colors, background: shade === "dark" ? "#040b12" : "#0a1d2d" });

export function paint(next) {
  shade = next;
  if (term) term.options.theme = theme();
}

export function tail() {
  if (!term || !shell.lab) return "";
  const page = term.buffer.active;
  const lines = [];
  for (let y = Math.max(0, page.baseY + page.cursorY - 11); y <= page.baseY + page.cursorY; y++) lines.push(page.getLine(y)?.translateToString(true) ?? "");
  return lines.join("\n");
}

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

const resize = () => { if (screen.offsetHeight && fit) fit.fit(); };

function make() {
  term = new Terminal({ fontFamily: '"Code", monospace', fontSize: 15.5, lineHeight: 1.25, cursorBlink: true, scrollback: 5000, theme: theme() });
  fit = new FitAddon.FitAddon();
  term.loadAddon(fit);
  term.open(screen);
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
  new ResizeObserver(resize).observe(screen);
}

export function leave() {
  if (shell.id) go.CloseShell(shell.id);
  shell = { lab: "", id: 0, ended: false };
  screen.remove();
}

function stop(mine, text) {
  mine.id = 0;
  mine.ended = true;
  term.write(`\r\n${text}\r\n`, changed);
}

export async function connect(lab) {
  if (shell.id) go.CloseShell(shell.id);
  const mine = { lab, id: 0, ended: false };
  shell = mine;
  typed = "";
  await document.fonts.load('15.5px "Code"');
  if (shell !== mine) return;
  if (!term) make();
  term.reset();
  resize();
  try {
    mine.id = await go.OpenShell(lab, term.cols, term.rows);
  } catch (error) {
    if (shell === mine) stop(mine, `The terminal could not open. ${error?.message ?? error}`);
    return;
  }
  if (shell !== mine) return go.CloseShell(mine.id);
  go.ResizeShell(mine.id, term.cols, term.rows).catch(() => {});
  if (wanted && !document.activeElement?.matches("input, textarea")) term.focus();
  wanted = false;
  while (shell === mine) {
    const output = await go.ReadShell(mine.id);
    if (shell !== mine) return;
    if (output.data) {
      const bytes = Uint8Array.from(atob(output.data), (c) => c.charCodeAt(0));
      await new Promise((done) => term.write(bytes, done));
      changed();
    }
    if (output.ended) break;
  }
  if (shell !== mine) return;
  go.CloseShell(mine.id);
  stop(mine, "This terminal has ended. Your lab is still running.");
}

export function seat(box, lab) {
  if (screen.parentElement !== box) {
    const typing = holds(document.activeElement);
    box.replaceChildren(screen);
    if (typing) focus();
  }
  if (shell.lab !== lab) connect(lab).then(() => {});
}
