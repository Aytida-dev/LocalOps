const host = process.env.VERCEL_PROJECT_PRODUCTION_URL;
export const url = new URL(process.env.SITE_URL || (host ? "https://" + host : "http://localhost:3000")).origin + "/";
export const title = "LocalOps – Practice Linux Troubleshooting in Docker Labs";
export const description = "Fix broken Linux systems in a real shell on your computer. Try interactive lab previews and install LocalOps for Linux, macOS or Windows.";
export const repo = "https://github.com/Aytida-dev/LocalOps";
export const latest = repo + "/releases/latest";
