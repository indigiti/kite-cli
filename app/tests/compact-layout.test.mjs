import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
const html=readFileSync(new URL('../ui/index.html',import.meta.url),'utf8');
const js=readFileSync(new URL('../ui/app.mjs',import.meta.url),'utf8');
test('ticket controls retain broker values and appear in prescribed order',()=>{const t=html.match(/<div class="compactTicket">.*?<div class="bar prices">/s)[0];assert.ok(t.indexOf('id="presets"')<t.indexOf('id="lots"'));assert.ok(t.indexOf('id="lots"')<t.indexOf('class="ticketRight"'));for(const v of ['MIS','NRML','LIMIT','MARKET','SL'])assert.match(t,new RegExp('type="radio" name="ticket(?:Product|Type)" value="'+v+'"'));assert.match(t,/id="lots" type="number" min="1" step="1"/);});
test('radio mapping and integer lot guard retained in ticket',()=>{assert.match(js,/\$\(id\)\.value=r\.value;ticket\(\)/);assert.match(js,/Number\.isSafeInteger\(lotCount\)&&lotCount>0/);assert.match(js,/\$\('lots'\)\.addEventListener\('keydown',e=>\{if\(e\.key==='Enter'\)e\.preventDefault\(\)/);});
