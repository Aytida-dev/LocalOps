import {test} from "node:test";
import assert from "node:assert/strict";
import {system} from "../app/system.mjs";

test("the install steps open on the visitor's own system",()=>{
  for(const [nav,want] of [
    [{platform:"Win32"},"Windows"],
    [{platform:"Win32",userAgentData:{platform:"Windows"}},"Windows"],
    [{platform:"MacIntel"},"macOS"],
    [{platform:"MacIntel",userAgentData:{platform:"macOS"}},"macOS"],
    [{platform:"iPhone"},"macOS"],
    [{platform:"Linux x86_64"},"Linux"],
    [{platform:"Linux armv81",userAgentData:{platform:"Android"}},"Linux"],
    [{platform:"",userAgent:"Mozilla/5.0 (Windows NT 10.0; Win64; x64)"},"Windows"],
    [{platform:"",userAgent:"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"},"macOS"],
    [{},"Linux"],
  ]) assert.equal(system(nav),want,JSON.stringify(nav));
});
