export function system(nav) {
  const name = nav.userAgentData?.platform || nav.platform || nav.userAgent || "";
  if (/mac|iphone|ipad|ipod/i.test(name)) return "macOS";
  return /win/i.test(name) ? "Windows" : "Linux";
}
