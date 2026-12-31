import { Analytics } from "@vercel/analytics/next";
import "./desktop.css";
import "./site.css";
import { url, title, description } from "./site";

export const metadata = {
  metadataBase: new URL(url), title, description,
  alternates: {canonical: url},
  icons: {icon: "/localops.svg"},
  openGraph: {title, description, url, siteName:"LocalOps", type:"website",
    images:[{url:"/preview.png", width:1200, height:630, alt:"LocalOps Linux troubleshooting labs"}]},
  twitter: {card:"summary_large_image", title, description, images:["/preview.png"]},
};

export default function Layout({children}) {
  return <html lang="en"><body>{children}<Analytics/></body></html>;
}
