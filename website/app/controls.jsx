"use client";
import { useState, useEffect, useRef, useId } from "react";
import { flushSync } from "react-dom";
import { Icon } from "./icons";
import { repo, latest } from "./site";
import { labs, execute } from "./labs.mjs";
import { system } from "./system.mjs";
import { FORMS, move, pop, spring, shake, still } from "./motion";

export function Brand() {
  return <a href="#app" className="brand"><img src="/localops.svg" alt="" width="48" height="48"/>LocalOps</a>;
}

function useDesktopEffects() {
  useEffect(()=>{
    if (!still.matches) {
      document.querySelectorAll("header .small, .banner, .lab").forEach((el,i)=>{
        el.style.opacity = 0;
        setTimeout(()=>pop(el,40), i*24);
      });
    }
    function press(e) {
      const node = e.target.closest(".btn, .small, .lab, .seg button, .round, .suggest");
      if (!node || e.button || node.disabled) return;
      const m = node.press ||= spring(1, x=>node.style.scale = x === 1 ? "" : x, {k:480,c:17});
      move(m,node.matches(".lab") ? .975 : .93);
      const release=()=>{
        move(m,1);
        window.removeEventListener("pointerup",release);
        window.removeEventListener("pointercancel",release);
      };
      window.addEventListener("pointerup",release);
      window.addEventListener("pointercancel",release);
    }
    document.addEventListener("pointerdown",press);
    return ()=>document.removeEventListener("pointerdown",press);
  },[]);
}

const links = [["overview","Overview"],["labs","Lab preview"],["install","Install"],["faq","FAQ"]];
export function Header() {
  const [dark,setDark] = useState(false);
  const [expanded,setExpanded] = useState(false);
  const [section,setSection] = useState("overview");
  useDesktopEffects();
  function dress(value) {
    document.getElementById("app").classList.toggle("dark",value);
    setDark(value);
  }
  useEffect(()=>{
    const media = matchMedia("(prefers-color-scheme: dark)");
    const sync = ()=>{
      let theme;
      try {theme=localStorage.getItem("localops.theme");} catch {}
      dress(theme ? theme === "dark" : media.matches);
    };
    sync();
    const scroll=()=>{
      const bottom=window.scrollY+innerHeight>=document.documentElement.scrollHeight-2;
      setSection(bottom ? "faq" : links.filter(([id])=>document.getElementById(id).getBoundingClientRect().top<innerHeight*.32).at(-1)?.[0] || "overview");
    };
    scroll();
    const hide = e=>{if(e.key==="Escape" || (e.type==="click" && !e.target.closest("header"))) setExpanded(false);};
    media.addEventListener("change",sync);
    window.addEventListener("scroll",scroll);
    window.addEventListener("keydown",hide);
    window.addEventListener("click",hide);
    return ()=>{
      media.removeEventListener("change",sync);
      window.removeEventListener("scroll",scroll);
      window.removeEventListener("keydown",hide);
      window.removeEventListener("click",hide);
    };
  },[]);
  function paint(e) {
    const set=()=>flushSync(()=>dress(!dark));
    try {localStorage.setItem("localops.theme",dark ? "light":"dark");} catch {}
    if (!document.startViewTransition || still.matches) return set();
    const own=e.currentTarget.getBoundingClientRect();
    const x=own.left+own.width/2, y=own.top+own.height/2;
    const far=Math.hypot(Math.max(x,innerWidth-x),Math.max(y,innerHeight-y));
    document.startViewTransition(set).ready.then(()=>document.documentElement.animate(
      {clipPath:["circle(0px at "+x+"px "+y+"px)","circle("+far+"px at "+x+"px "+y+"px)"]},
      {duration:620,easing:"cubic-bezier(.35, 0, .15, 1)",pseudoElement:"::view-transition-new(app)"}
    )).catch(()=>{});
  }
  return <header>
    <Brand/>
    <nav id="nav" aria-label="Main" className={expanded?"expanded":""}>
      {links.map(([id,label])=><a key={id} href={id==="overview"?"#app":"#"+id} onClick={()=>setExpanded(false)} aria-current={section===id?"location":undefined}>{label}</a>)}
    </nav>
    <div className="tools">
      <button className="small theme" aria-label={dark?"Light theme":"Dark theme"} onClick={paint}><Icon name={dark?"sun":"moon"}/></button>
      <a className="small github" href={repo} aria-label="LocalOps on GitHub"><Icon name="github"/><span>GitHub</span></a>
      <button className="small menu" aria-controls="nav" aria-expanded={expanded} aria-label="Menu" onClick={()=>setExpanded(!expanded)}><Icon name={expanded?"cross":"menu"}/></button>
    </div>
  </header>;
}

export function Fold({label,children,icon}) {
  const [open,toggle]=useState(false);
  const id=useId();
  return <div className={"hint"+(open?" open":"")}>
    <button aria-expanded={open} aria-controls={id} onClick={()=>toggle(!open)}>
      {icon && <Icon name={icon}/>}{label}<Icon name={open?"minus":"plus"}/>
    </button>
    <div className="fold" id={id} aria-hidden={!open}><p>{children}</p></div>
  </div>;
}

function Shape({index}) {
  return <svg viewBox="-51 -51 102 102" aria-hidden="true"><path d={FORMS[index]}/></svg>;
}

export function Labs() {
  const [active,setActive]=useState(null);
  const [passed,setPassed]=useState([]);
  const last=useRef(-1);
  function open(i) {
    last.current=i;
    setActive(i);
  }
  function random() {
    const choices=labs.map((_,i)=>i).filter(i=>i!==last.current);
    open(choices[Math.floor(Math.random()*choices.length)]);
  }
  return <section id="labs">
    <div className="caption">
      <h2>Lab preview</h2>
      <button className="small dice" onClick={random}><Icon name="dice"/>Random lab</button>
    </div>
    <div className="deck">
      {labs.map((lab,i)=><button className="lab" key={lab.title} onClick={()=>open(i)} aria-haspopup="dialog">
        <span className="labTop"><span className="shape"><Shape index={lab.form}/><Icon name={lab.icon}/></span>{lab.topic}
        <span className="round">{passed.includes(i)?<><Icon name="check"/><span className="sr">Passed</span></>:<Icon name="play"/>}</span></span>
        <strong>{lab.title}</strong><span className="summary">{lab.intro}</span>
      </button>)}
    </div>
    {active!==null && <Preview key={active} lab={labs[active]} close={()=>setActive(null)}
      pass={()=>setPassed(p=>p.includes(active)?p:[...p,active])} next={()=>open((active+1)%labs.length)}/>}
  </section>;
}

function Preview({lab,close,next,pass}) {
  const dialog=useRef(null), log=useRef(null), input=useRef(null), model=useRef({});
  const [entries,setEntries]=useState([]);
  const [result,setResult]=useState("");
  const [step,setStep]=useState(0);
  const [won,setWon]=useState(false);
  const ready=lab.solved(model.current);
  useEffect(()=>{
    const modal=dialog.current;
    modal.showModal();
    pop(modal);
    return ()=>modal.close();
  },[]);
  useEffect(()=>{if(log.current) log.current.scrollTop=log.current.scrollHeight;},[entries]);
  function reset() {
    model.current={};
    setEntries([]);setStep(0);setResult("");setWon(false);
    if(input.current) input.current.value="";
  }
  function run(raw) {
    const cmd=raw.trim();
    if(!cmd) return;
    input.current.value="";
    setResult("");
    if(cmd==="clear") return setEntries([]);
    const output=execute(lab,model.current,cmd);
    setEntries(history=>[...history.slice(-99),{cmd,output}]);
    if(cmd===lab.steps[step]) setStep(step+1);
    else if(step===0 && output==="") setStep(1);
  }
  function submit() {
    if(!ready) {
      setResult(lab.error);
      shake(log.current);
      return;
    }
    setWon(true);pass();
  }
  return <dialog ref={dialog} aria-labelledby="previewTitle" onCancel={close} onClick={e=>{if(e.target===dialog.current) close();}}>
    <div className="preview">
      <div className="dialogBar"><button className="round" aria-label="Close preview" onClick={close}><Icon name="cross"/></button>
        <b>Lab preview</b><button className="btn" onClick={reset}><Icon name="reset"/>Reset</button>
      </div>
      {won ? <div className="won">
        <span className="big"><Shape index={1}/><Icon name="check"/></span>
        <h2 id="previewTitle">Passed</h2><p>{lab.title}</p>
        <div className="actions"><button className="btn secondary" onClick={next}>Next lab</button>
          <a href="#install" className="btn" onClick={close}>Get LocalOps</a></div>
      </div> : <div className="work">
        <div className="brief">
          <div><h2 id="previewTitle">{lab.title}</h2><p>{lab.task}</p></div>
          <Fold label="Hint" icon="bulb">{lab.hint}</Fold>
          <Fold label="Solution" icon="Shell & Data"><code>{lab.steps.join("\n")}</code></Fold>
        </div>
        <div className="practice">
          <div className="terminal">
            <div className="output" role="log" ref={log} tabIndex="0">
              <p>Simulated shell · /tmp</p>
              <p>Type help or tap a suggested command.</p>
              {entries.map(({cmd,output},i)=><div key={i}><b>$</b> {cmd}{output && <pre>{output}</pre>}</div>)}
            </div>
            <form onSubmit={e=>{e.preventDefault();run(input.current.value);}}>
              <label htmlFor="cmd">$</label>
              <input ref={input} id="cmd" aria-label="Terminal command" placeholder="Enter a command" autoComplete="off" autoCapitalize="off" spellCheck="false" maxLength="200"/>
              <button>Run</button>
            </form>
          </div>
          <div className="prompt"><span>Try</span>
            <button className="suggest" onClick={()=>run(lab.steps[step] || "check")}>{lab.steps[step] || "check"}</button>
          </div>
          <div className="submit"><p role="status">{result}</p><button className="btn main" onClick={submit}>Submit</button></div>
        </div>
      </div>}
    </div>
  </dialog>;
}

const platforms=[
  {
    name:"Linux",
    before:<>
      <p>Install <a href="https://docs.docker.com/engine/install/">Docker Engine</a>.</p>
      <p>Run <code>sudo usermod -aG docker $USER</code>, then log out and log in again. Now you can use Docker without sudo. This gives your user full control of the computer through Docker.</p>
    </>,
    parts:[
      {
        title:"Ubuntu and Debian",
        text:"For Ubuntu 22.04, Debian 12 or newer on a 64-bit Intel or AMD computer. After this, your normal system updates include LocalOps.",
        commands:"sudo install -d /etc/apt/keyrings\nsudo wget -O /etc/apt/keyrings/localops.asc "+latest+"/download/localops.asc\necho \"deb [arch=amd64 signed-by=/etc/apt/keyrings/localops.asc] "+latest+"/download ./\" | sudo tee /etc/apt/sources.list.d/localops.list\nsudo apt update\nsudo apt install localops",
      },
      {
        title:"Arch Linux",
        text:"Download the .pkg.tar.zst file from the latest release, then run this in the same folder.",
        commands:"sudo pacman -U ./localops-*-x86_64.pkg.tar.zst",
        download:true,
      },
    ],
    tip:"Open LocalOps from your app menu, or run localops in a terminal.",
  },
  {
    name:"macOS",
    before:<p>Install <a href="https://docs.docker.com/desktop/setup/install/mac-install/">Docker Desktop</a> and start it.</p>,
    parts:[{
      title:"Install on macOS",
      text:"For macOS 13 or newer, on Intel and Apple chips. Download the file ending in mac.zip, unpack it and move LocalOps to Applications.",
      download:true,
    }],
    tip:"If your Mac blocks the app, open System Settings, Privacy & Security and choose Open Anyway. The labs have been tested on Linux only.",
  },
  {
    name:"Windows",
    before:<>
      <p>Install <a href="https://docs.docker.com/desktop/setup/install/windows-install/">Docker Desktop</a> and start it.</p>
      <p>If a lab won’t start, right-click the Docker icon near the clock and choose <b>Switch to Linux containers</b>.</p>
    </>,
    parts:[{
      title:"Install on Windows",
      text:"For Windows 10 or 11. Download the file ending in windows_amd64.zip, unpack it and open localops-app.exe. On an ARM computer, choose windows_arm64.zip.",
      download:true,
    }],
    tip:"If Windows warns you, choose More info, then Run anyway. The labs have been tested on Linux only.",
  },
];

function Commands({text}) {
  const [status,setStatus]=useState("Copy");
  const code=useRef(null);
  async function copy() {
    try {await navigator.clipboard.writeText(text);setStatus("Copied");}
    catch {window.getSelection()?.selectAllChildren(code.current);setStatus("Selected");}
    setTimeout(()=>setStatus("Copy"),2000);
  }
  return <div className="commands"><pre ref={code}><code>{text}</code></pre>
    <button onClick={copy} aria-live="polite"><Icon name={status==="Copy"?"copy":"check"}/>{status}</button></div>;
}

export function Guide() {
  const [platform,choose]=useState(0);
  useEffect(()=>choose(platforms.findIndex(({name})=>name===system(navigator))),[]);
  return <section id="install">
    <div className="caption">
      <h2>Install LocalOps</h2>
      <div className="seg" role="group" aria-label="Operating system">
        <i style={{translate:platform*100+"% 0"}}/>
        {platforms.map(({name},i)=><button key={name} aria-pressed={i===platform} onClick={()=>choose(i)}><Icon name={name}/>{name}</button>)}
      </div>
    </div>
    <div className="guide">
      <div className="setup">
        <h3>Before you start</h3>
        {platforms[platform].before}
        <h3>Your first lab</h3>
        <p>Choose a lab, select <b>Start lab</b> and accept the image download. Run <code>check</code> to test your fix, then select <b>Submit</b> to record the result.</p>
      </div>
      <div className="build">
        {platforms.map(({name,parts,tip},i)=><div key={name} hidden={platform!==i}>
          {parts.map(({title,text,commands,download})=><div className="part" key={title}>
            <h3>{title}</h3>
            <p>{text}</p>
            {download && <a className="btn main" href={latest}><Icon name="download"/>Latest release</a>}
            {commands && <Commands text={commands}/>}
          </div>)}
          <p>{tip}</p>
        </div>)}
        <p>To build it yourself, follow the <a href={repo+"/blob/main/documentation/DEVELOPMENT.md"}>developer guide</a>.</p>
      </div>
    </div>
  </section>;
}
