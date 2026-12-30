import { repo, url, description } from "./site";
import { Header, Labs, Guide, Fold, Brand } from "./controls";
import { Icon } from "./icons";
import { FORMS } from "./motion";

function Illustration() {
  return <div className="art" aria-hidden="true">
    <svg className="sparkles" viewBox="0 0 540 400">
      <defs><path id="star" d="M0 -23Q2 -2 19 0Q2 2 0 23Q-2 2 -19 0Q-2 -2 0 -23"/></defs>
      <use href="#star" x="54" y="55" fill="var(--p)"/>
      <use href="#star" transform="translate(94 35) scale(.5)" fill="var(--p)"/>
      <use href="#star" transform="translate(498 337) scale(1.18)" fill="var(--onp)"/>
      <use href="#star" transform="translate(461 368) scale(.55)" fill="var(--onp)"/>
    </svg>
    <div className="console">
      <div className="consoleHead"><i/><i/><i/><span>localops ~ /tmp</span></div>
      <div className="lines">
        <div><b>$</b> ./bin/backup</div>
        <div className="error">Permission denied</div>
        <div><b>$</b> chmod 700 bin/backup</div>
        <div><b>$</b> ./bin/backup</div>
        <div><b>$</b> check</div>
        <div className="success"><Icon name="check"/> Lab passed<span className="cursor"/></div>
      </div>
    </div>
    <svg className="sun" viewBox="-104 -104 208 208">
      {Array.from({length:12},(_,i)=><g key={i} className="petal" style={{"--i":i}} transform={`rotate(${30*i})`}>
        <rect x="-15" y="-100" width="30" height="60" rx="15" fill="#ffce44"/>
      </g>)}
      <circle r="56" fill="#ffce44"/>
      <g fill="#172c3b"><ellipse cx="-20" cy="-11" rx="5.5" ry="11"/><ellipse cx="20" cy="-11" rx="5.5" ry="11"/></g>
      <path d="M-20 14Q0 39 20 14" fill="none" stroke="#172c3b" strokeWidth="6" strokeLinecap="round"/>
    </svg>
    <svg className="sticker" viewBox="-51 -51 102 102">
      <path d={FORMS[1]} fill="#ffab8e"/>
      <path d="M-19 -13L-5 0L-19 13M3 13H21" stroke="#522c26" strokeWidth="7" strokeLinecap="round" strokeLinejoin="round" fill="none"/>
    </svg>
  </div>;
}

const faq = [
  ["What happens when I start a lab?", "LocalOps creates a broken system in a Docker container and opens a shell in /tmp. Read the task, investigate with Linux commands, then submit your fix. If a check fails, you can keep working in the same shell."],
  ["Can I practice offline?", "Yes. Open LocalOps online once to cache the catalog, then start a local lab and a numbered lab to get both Docker images. After that, you can use the saved questions or generate a fresh random lab offline."],
  ["Where does LocalOps keep my progress?", "Your notes, attempts and bookmarks stay on your computer. The desktop and terminal apps share your profile. On Linux, the default database is ~/.local/state/localops/personal.sqlite3."],
  ["How long can I keep a lab open?", "Each profile can have one running lab for up to two hours. In the desktop app, leaving the terminal keeps the lab running. The clock continues until you pass, close the lab or reach the limit."],
];
const schema = {
  "@context":"https://schema.org", "@type":"SoftwareApplication", name:"LocalOps", url, description,
  operatingSystem:["Linux","macOS 13 or newer","Windows 10 or newer"],
  applicationCategory:"EducationalApplication", softwareRequirements:"Docker with Linux containers",
  image:url+"preview.png", installUrl:url+"#install",
};

export default function Home() {
  return <div id="app" className="intro">
    <script type="application/ld+json" dangerouslySetInnerHTML={{__html:JSON.stringify(schema).replace(/</g,"\\u003c")}}/>
    <Header/>
    <main>
      <section className="banner" id="overview">
        <div className="pitch">
          <h1>Practice Linux<br/><em>troubleshooting.</em></h1>
          <p>Fix broken systems in a real Linux shell. LocalOps runs hands-on labs in Docker, right on your computer.</p>
          <div className="actions">
            <a className="btn main" href="#install"><Icon name="download"/>Get LocalOps</a>
            <a className="btn secondary" href="#labs"><Icon name="play"/>Try a lab</a>
          </div>
        </div>
        <Illustration/>
      </section>
      <Labs/>
      <Guide/>
      <section id="faq" className="faq">
        <h2>Common questions</h2>
        <div>{faq.map(([q,a])=><Fold key={q} label={q}>{a}</Fold>)}</div>
      </section>
    </main>
    <footer><Brand/><a href="#labs">Lab preview</a><a href="#install">Installation</a><a href={repo}>GitHub</a><a href="https://sadservers.com">Inspired by SadServers</a></footer>
  </div>;
}
