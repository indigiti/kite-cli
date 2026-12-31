import {test} from 'node:test';import assert from 'node:assert/strict';import {readFileSync} from 'node:fs';import {normalize} from '../ui/appearance.mjs';
const read=n=>readFileSync(new URL('../ui/'+n,import.meta.url),'utf8');
test('compact mode does not hide depth including legacy false preferences',()=>{assert.equal(normalize().compactDepth,true);assert.doesNotMatch(read('style.css'),/data-compact-depth=false/);});
test('depth access works in mini by returning to compact',()=>{assert.match(read('appearance.mjs'),/depthAccess'\)\.disabled=false/);assert.match(read('appearance.mjs'),/prefs\.workspace==='mini'\)\{prefs\.workspace='compact'/);});
test('snapshot fallback runs and selection requests depth',()=>{const s=read('app.mjs');assert.doesNotMatch(s,/if\(false\)dt=/);assert.match(s,/schedulePaint\(\);loadDepth\(\);\}/);assert.match(s,/kind:'depth',exchange:x\.exchange,tradingsymbol:x\.tradingsymbol/);});
test('live depth age uses received tick time not redraw time',()=>{assert.match(read('app.mjs'),/dr=Number\(tickTimes\.get\(dk\)\)/);});
