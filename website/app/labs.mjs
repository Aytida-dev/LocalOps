// A small in-memory model of the three bundled scenarios. Input never reaches a shell.
export const labs = [
  {
    title: "The stalled backup", topic: "Permissions", icon: "Files & Storage", form: 3,
    intro: "The scheduler can’t run the backup script. Repair its permissions and run it.",
    task: "Give only the owner read, write and execute permissions on bin/backup. Run it to create archive/report.txt.",
    hint: "Inspect the file with ls -l. The owner needs 4 + 2 + 1. Both other permission groups need 0.",
    steps: ["ls -l bin/backup", "chmod 700 bin/backup", "./bin/backup"],
    error: "Set the mode to 700 and run the script.",
    solved: s => s.mode === "700" && s.copied,
    run(c,s) {
      if (c === "ls") return "archive  bin  report.txt";
      if (/^ls -l( bin(\/backup)?)?$/.test(c)) {
        const bits = [...(s.mode || "600")].map(n => ["---","--x","-w-","-wx","r--","r-x","rw-","rwx"][+n]);
        return "-"+bits.join("")+" 1 lab lab 42 bin/backup";
      }
      if (/^chmod (0?[0-7]{3}|u\+x|\+x) bin\/backup$/.test(c)) {
        const mode = c.split(" ")[1];
        const now = [...(s.mode || "600")].map(Number);
        if (mode === "+x") s.mode = now.map(n => n | 1).join("");
        else if (mode === "u+x") s.mode = [now[0] | 1, now[1], now[2]].join("");
        else s.mode = mode.slice(-3);
        return "";
      }
      if (c === "bin/backup") {
        if (!(Number(s.mode?.[0]) & 1)) return "bin/backup: Permission denied";
        s.copied = true;
        return "";
      }
      if (c === "cat report.txt" || (c === "cat archive/report.txt" && s.copied)) return "orders=173";
      if (c === "ls archive") return s.copied ? "report.txt" : "";
    },
  },
  {
    title: "Double dispatch", topic: "Linux Processes", icon: "Linux Processes", form: 4,
    intro: "Orders are going out twice. Find and stop the duplicate worker.",
    task: "Stop the replay worker. Keep the original primary worker running.",
    hint: "Compare the arguments in ps -ef. Use kill with the PID of the worker marked replay.",
    steps: ["ps -ef", "kill 43", "ps -ef"],
    error: "Stop only the replay worker. Reset the lab if you stopped the primary worker.",
    solved: s => s.stopped && !s.primaryDown,
    run(c,s) {
      if (/^ps( -ef| aux| -aux)?$/.test(c)) return [
        "USER  PID  COMMAND", !s.primaryDown && "lab    42  sh dispatch.sh primary",
        !s.stopped && "lab    43  sh dispatch.sh replay",
      ].filter(Boolean).join("\n");
      if (/^kill( -(9|15|TERM))? \d+$/.test(c)) {
        const pid = c.split(" ").at(-1);
        if (pid === "43" && !s.stopped) s.stopped = true;
        else if (pid === "42" && !s.primaryDown) s.primaryDown = true;
        else return "kill: No such process";
        return "";
      }
    },
  },
  {
    title: "The silent gateway", topic: "Configuration", icon: "Backend", form: 2,
    intro: "The gateway returns a 502 error. Trace the connection and fix the upstream port.",
    task: "Compare the backend listener and gateway settings. Update the gateway to use the correct port.",
    hint: "Read both config files. Use sed -i to replace 8080 with the backend’s listen port in conf/gateway.conf.",
    steps: ["cat conf/backend.conf", "cat conf/gateway.conf", "sed -i 's/8080/8088/' conf/gateway.conf"],
    error: "The gateway must use the listener on port 8088.",
    solved: s => s.port === "8088",
    run(c,s) {
      const config = "route=/orders\nupstream=127.0.0.1:"+(s.port || "8080")+"\ntimeout=15";
      if (c === "ls") return "conf  logs";
      if (c === "ls conf") return "backend.conf  gateway.conf";
      if (c === "cat logs/events") return "09:01 orders listening on 127.0.0.1:8088\n09:02 gateway connect 127.0.0.1:8080 refused\n09:02 GET /orders 502";
      if (c === "cat conf/backend.conf") return "listen=8088";
      if (c === "cat conf/gateway.conf") return config;
      if (c === "cat conf/*.conf") return "listen=8088\n"+config;
      const edit = c.match(/^sed -i ['"]?s\/(\d+)\/(\d+)\/g?['"]? conf\/gateway\.conf$/);
      if (edit) {
        if (edit[1] === (s.port || "8080")) s.port = edit[2];
        return "";
      }
    },
  },
];

export function execute(lab, state, input) {
  const command = input.trim().replace(/^\$\s*/, "").replace(/\s+/g," ").replace(/(^| )(\.\/|\/tmp\/)/g,"$1");
  if (command === "check") return lab.solved(state) ? "Passed. Submit your fix." : lab.error;
  if (command === "pwd") return "/tmp";
  if (command === "hint") return lab.hint;
  if (command === "task") return lab.task;
  if (command === "help") return ["Preview commands:", ...lab.steps, "task, hint, check, clear, pwd"].join("\n");
  return lab.run(command, state) ?? "This preview supports a few commands. Type help to see them.";
}
