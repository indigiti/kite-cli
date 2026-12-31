// Present the server-validated request, never editable ticket state.
export function summarizeRequest(p){
 const r=p?.request, action=r?.action;
 if(action==='gtt_place'){const nums=[r.quantity,r.stop_trigger,r.stop_price,r.target_trigger,r.target_price,r.reference_ltp];if(!r.tradingsymbol||!['BUY','SELL'].includes(r.transaction_type)||r.product!=='NRML'||!Number.isSafeInteger(Number(r.quantity))||nums.some(v=>!(Number(v)>0)))throw Error('Invalid linked exit review');return {title:'Linked SL / Target · '+r.transaction_type+' '+r.tradingsymbol,side:r.transaction_type,button:'Arm linked GTT',fields:[['Exchange / product',r.exchange+' · NRML'],['Quantity',String(r.quantity)],['Stop trigger / limit',r.stop_trigger+' / '+r.stop_price],['Target trigger / limit',r.target_trigger+' / '+r.target_price],['Reference LTP',String(r.reference_ltp)],['Important','Broker trigger, not guaranteed fill. Cancel if position changes.']]};}
 if(action==='gtt_delete'){if(!r.trigger_id||!r.tradingsymbol)throw Error('Invalid trigger cancellation');return {title:'Delete linked trigger · '+r.tradingsymbol,side:'SELL',button:'Delete GTT',fields:[['Exchange',String(r.exchange)],['Trigger ID',String(r.trigger_id)],['Important','Removes future trigger; does not cancel exchange orders or close positions.']]};}
 if(!['place','exit','modify','cancel'].includes(action))throw Error('Unrecognised confirmation request');
 const o=['modify','cancel'].includes(action)?r.order:r;
 if(!o||!['BUY','SELL'].includes(o.transaction_type)||!o.tradingsymbol||!o.exchange||!o.product||!o.order_type)throw Error('Incomplete confirmation details');
 const qty=Number(action==='modify'?r.new_quantity:o.quantity), price=Number(action==='modify'?r.new_price:o.price);
 if(!Number.isSafeInteger(qty)||qty<=0)throw Error('Invalid confirmation quantity');
 const isMarket=o.order_type==='MARKET';
 if(action!=='cancel'&&!isMarket&&(!Number.isFinite(price)||price<=0))throw Error('Invalid confirmation price');
 const fmt=n=>Number(n).toLocaleString('en-IN',{minimumFractionDigits:2,maximumFractionDigits:2});
 const fields=[['Exchange / product',`${o.exchange} · ${o.product}`],['Order type',o.order_type],['Quantity',String(qty)],['Price',isMarket?'Market':Number.isFinite(price)?'₹'+fmt(price):'—']];
 if(isMarket&&action!=='cancel')fields.push(['Market protection','Automatic (broker)']);
 if(action==='modify'||action==='cancel'){fields.push(['Order ID',String(o.order_id)],['Already filled',String(o.filled_quantity??'—')]);}
 if(action==='modify')fields.push(['Previous qty / price',`${o.quantity} / ₹${fmt(o.price)}`]);
 if(o.order_type==='SL')fields.push(['Trigger','₹'+fmt(action==='modify'?r.new_trigger:o.trigger_price)]);
 if(action==='exit')fields.push(['Position before exit',String(r.position_before)]);
 if(action==='place'&&o.transaction_type==='BUY'&&!isMarket)fields.push(['Premium before charges','₹'+fmt(qty*price)]);
 const label=action==='place'?o.transaction_type:action==='exit'?`EXIT · ${o.transaction_type}`:action.toUpperCase()+' · '+o.transaction_type;
 return {title:label+' · '+o.tradingsymbol,button:action==='place'?'Confirm '+o.transaction_type:action==='exit'?'Confirm exit':action==='modify'?'Confirm modification':'Confirm cancellation',side:o.transaction_type,fields};
}
export function confirmationKey(e,active,busy,valid){return active&&!busy&&!e.repeat&&!e.isComposing&&!e.ctrlKey&&!e.altKey&&!e.metaKey&&!e.shiftKey&&e.key==='Enter'&&valid;}
