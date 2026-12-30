import {test} from "node:test";
import assert from "node:assert/strict";
import {execute, labs} from "../app/labs.mjs";

for(const lab of labs) {
  test(lab.title+" starts broken and passes the guided solution",()=>{
    const state={};
    assert.ok(!lab.solved(state));
    assert.equal(execute(lab,state,"check"),lab.error);
    for(const cmd of lab.steps) assert.doesNotMatch(execute(lab,state,cmd),/supports a few/);
    assert.ok(lab.solved(state));
    assert.match(execute(lab,state,"check"),/Passed/);
    assert.ok(!lab.solved({}));
  });
}
test("incorrect fixes and unsupported commands do not pass",()=>{
  const [backup,workers,gateway]=labs;
  const state={};
  execute(backup,state,"chmod 755 bin/backup");
  execute(backup,state,"./bin/backup");
  assert.ok(!backup.solved(state));
  execute(workers,state,"kill 42");
  execute(workers,state,"kill 43");
  assert.ok(!workers.solved(state));
  execute(gateway,state,"sed -i 's/8080/8081/' conf/gateway.conf");
  assert.ok(!gateway.solved(state));
  assert.match(execute(backup,state,"chmod 700 bin/backup && ./bin/backup"),/preview/);
  assert.ok(!backup.solved(state));
});
test("the backup lab needs mode 700, like the real check",()=>{
  for(const [mode,want] of [["+x","-rwx--x--x"],["755","-rwxr-xr-x"],["u+x","-rwx------"],["0700","-rwx------"]]) {
    const state={};
    execute(labs[0],state,"chmod "+mode+" bin/backup");
    execute(labs[0],state,"./bin/backup");
    assert.equal(execute(labs[0],state,"ls -l bin/backup").split(" ")[0],want);
    assert.equal(labs[0].solved(state),want==="-rwx------",mode);
  }
});
