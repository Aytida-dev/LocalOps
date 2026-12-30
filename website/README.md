# LocalOps website

A standalone Next.js App Router project. The lab previews run in browser memory and simulate the commands listed by `help`. They never open a real shell, use Docker, or change desktop progress.

From this directory, install with `npm ci`, run locally with `npm run dev`, and run the tests with `npm test`. Run `npm run build` for a static site in `out/`. Serve that directory at the web root.

The canonical URL, social image URLs, robots file and sitemap use the site origin in `app/site.js`. Vercel publishes the `release` branch at `https://localops-labs.vercel.app` and fills in that address. Anywhere else, set `SITE_URL` to the HTTPS origin before building, or those links point to `localhost`. Search engines can crawl the site only once its hosting allows public access.

The local fonts, desktop icon, color tokens, shape paths, and motion functions are adapted from the LocalOps desktop assets. The Linux and Apple logos come from Simple Icons (CC0). The font license is in `public/vendor/`. The three previews are based on the backup, workers and gateway scenarios in the parent project. The installation guide follows the parent README.
