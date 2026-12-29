import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
const html=readFileSync(new URL('../ui/index.html',import.meta.url),'utf8');
const js=readFileSync(new URL('../ui/app.mjs',import.meta.url),'utf8');
test('ticket retains BUY/SELL and removes standalone charge controls and handlers',()=>{assert.match(html,/id="buy"/);assert.match(html,/id="sell"/);assert.doesNotMatch(html,/id="charge(?:Buy|Sell)"/);assert.doesNotMatch(js,/chargeBuy|chargeSell|calcTicket/);assert.match(js,/function drawBasket\(/);assert.match(js,/function ticketOrder\(/)});
