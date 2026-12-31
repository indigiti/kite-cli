import {test} from 'node:test';import assert from 'node:assert/strict';import {estimatePnl} from '../ui/live.mjs';import {aggregate,pending} from '../ui/engine.mjs';import {normalizeDepth} from '../ui/depth.mjs';
const p={exchange:'NFO',tradingsymbol:'X',product:'MIS',quantity:75,last_price:100,pnl:750,realised:0,unrealised:750};
test('long tick P&L',()=>assert.equal(estimatePnl([p],new Map([['NFO:X',{last_price:102}]])).total,900));
test('short tick P&L',()=>assert.equal(estimatePnl([{...p,quantity:-75}],new Map([['NFO:X',{last_price:102}]])).total,600));
test('closed position no tick required',()=>assert.equal(estimatePnl([{...p,quantity:0}],new Map()).missing,0));
test('missing quote snapshot not fabricated',()=>{let r=estimatePnl([p],new Map());assert.equal(r.total,750);assert.equal(r.missing,1)});
test('inconsistent split hidden',()=>assert.equal(estimatePnl([{...p,unrealised:0}],new Map()).realised,null));
test('consistent split updated',()=>assert.equal(estimatePnl([p],new Map([['NFO:X',{last_price:102}]])).unrealised,900));
test('pending quantity fallback',()=>assert.equal(pending({quantity:150,filled_quantity:75,status:'OPEN'}),75));
test('cancelled order not pending',()=>assert.equal(pending({quantity:150,filled_quantity:75,status:'CANCELLED'}),0));
test('coverage distinct product',()=>{let a=aggregate([{...p,product:'NRML',transaction_type:'SELL',status:'OPEN',pending_quantity:75}], [p]);assert.equal(a.find(x=>x.product==='MIS').uncovered,75)});
test('depth quote',()=>{let d=normalizeDepth({'NFO:X':{last_price:100,depth:{buy:[{price:99.95,quantity:75,orders:2}],sell:[{price:100.05,quantity:150,orders:1}]}}},'NFO:X');assert.equal(d.buyQty,75);assert.equal(d.sellQty,150)});

test("estimated split from net average price when legacy fields misleading",()=>{let r=estimatePnl([{...p,average_price:90,realised:0,unrealised:0}],new Map([["NFO:X",{last_price:102}]]));assert.equal(r.realised,0);assert.equal(r.unrealised,900)});
test("cashflow formula with multiplier",()=>{let r=estimatePnl([{...p,quantity:2,multiplier:10,buy_value:2000,sell_value:0,average_price:100,pnl:0}],new Map([["NFO:X",{last_price:105}]]));assert.equal(r.total,100);assert.equal(r.unrealised,100)});
