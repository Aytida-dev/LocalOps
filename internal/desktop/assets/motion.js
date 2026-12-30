export const clamp = (x) => Math.max(0, Math.min(1, x));

function blob(n, a) {
  let d = "";
  for (let i = 0; i < 120; i++) {
    const t = (i / 120) * Math.PI * 2;
    const r = 50 * (1 - a + a * Math.cos(n * t));
    d += `${i ? "L" : "M"}${(r * Math.cos(t)).toFixed(1)} ${(r * Math.sin(t)).toFixed(1)}`;
  }
  return d + "Z";
}
const FORMS = [[4, .13], [8, .07], [6, .09], [5, .1], [12, .045], [3, .09], [7, .08], [10, .05], [9, .06]].map(([n, a]) => blob(n, a));
export const form = (i, cls = "") => `<svg class="${cls}" viewBox="-51 -51 102 102" aria-hidden="true"><path d="${FORMS[i % FORMS.length]}"/></svg>`;

export const still = matchMedia("(prefers-reduced-motion: reduce)");
export const live = new Set();
let ticking = false;
let last = 0;
export const spring = (x, set, { k = 240, c = 26, eps = .001 } = {}) => ({ x, v: 0, to: x, k, c, eps, set, rest: null });

function tick(t) {
  const dt = Math.min(.034, Math.max(.001, (t - last) / 1000)) / 8;
  last = t;
  for (const m of live) {
    for (let i = 0; i < 8; i++) {
      m.v += (-m.k * (m.x - m.to) - m.c * m.v) * dt;
      m.x += m.v * dt;
    }
    if (Math.abs(m.x - m.to) < m.eps && Math.abs(m.v) < m.eps * 30) {
      m.x = m.to;
      m.v = 0;
      live.delete(m);
      m.set(m.x);
      if (m.rest) m.rest();
    } else m.set(m.x);
  }
  if (live.size) requestAnimationFrame(tick);
  else ticking = false;
}

export function move(m, to) {
  m.to = to;
  if (still.matches) {
    m.x = to;
    m.v = 0;
    m.set(to);
    if (m.rest) m.rest();
    return;
  }
  live.add(m);
  if (ticking) return;
  ticking = true;
  last = performance.now();
  requestAnimationFrame(tick);
}

export function body(node) {
  if (node.body) return node.body;
  const b = { o: 1 };
  const set = () => {
    const flat = !b.x.x && !b.y.x && b.s.x === 1;
    node.style.transform = flat ? "" : `translate(${b.x.x}px, ${b.y.x}px) scale(${b.s.x})`;
  };
  b.x = spring(0, set, { eps: .1 });
  b.y = spring(0, set, { eps: .1 });
  b.s = spring(1, set, { k: 320, c: 20 });
  b.f = spring(1, (x) => { node.style.opacity = x >= 1 ? "" : clamp(x); });
  node.body = b;
  return b;
}

export function slide(node, dx, dy) {
  const b = body(node);
  b.x.x += dx;
  b.y.x += dy;
  b.x.set();
  move(b.x, 0);
  move(b.y, 0);
}

export function pop(node, dy = 54) {
  const b = body(node);
  b.y.x = dy;
  b.s.x = .9;
  b.f.x = 0;
  b.y.set();
  b.f.set(0);
  move(b.y, 0);
  move(b.s, 1);
  move(b.f, 1);
}

export function shake(node) {
  const b = body(node);
  Object.assign(b.x, { k: 900, c: 15, v: 800 });
  b.x.rest = () => Object.assign(b.x, { k: 240, c: 26, rest: null });
  move(b.x, 0);
}

export function flip(root, change, by = "flip") {
  const parts = () => [...root.querySelectorAll(`[data-${by}]`)];
  const seen = (box) => by === "flip" || (box.bottom > 0 && box.top < innerHeight);
  const old = new Map(parts().map((n) => [n.dataset[by], n.getBoundingClientRect()]));
  change();
  for (const n of parts()) {
    const a = old.get(n.dataset[by]);
    const b = n.getBoundingClientRect();
    if (!seen(b)) continue;
    if (a && seen(a)) slide(n, a.left - b.left, a.top - b.top);
    else pop(n);
  }
}
