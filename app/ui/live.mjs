// Broker position P&L, adjusted by the newest quote. The realised/unrealised
// split is an estimate based on net average price, not the legacy realised field.
const finite=v=>v!=null&&v!==''&&Number.isFinite(Number(v));
export function estimatePnl(positions,quotes){let total=0,live=0,missing=0,realised=0,unrealised=0,split=true,mtm=0,mtmKnown=true;for(const p of positions){let base=Number(p.pnl),qty=Number(p.quantity),last=Number(p.last_price),q=quotes.get(`${p.exchange}:${p.tradingsymbol}`),mult=Number(p.multiplier??1);if(!finite(p.pnl)||!finite(p.quantity)||!Number.isFinite(mult)||mult<=0)throw Error('Invalid broker P&L');let delta=0,price=finite(p.last_price)?last:null;if(qty){if(Number.isFinite(q?.last_price)&&q.last_price>=0){price=q.last_price;live++;if(finite(p.last_price))delta=qty*(price-last)*mult;else if(!(finite(p.buy_value)&&finite(p.sell_value)))missing++;}else missing++;}let v=base+delta;if(qty&&Number.isFinite(q?.last_price)&&q.last_price>=0&&finite(p.buy_value)&&finite(p.sell_value))v=Number(p.sell_value)-Number(p.buy_value)+qty*price*mult;total+=v;if(finite(p.m2m)&&(!qty||finite(p.last_price)))mtm+=Number(p.m2m)+delta;else mtmKnown=false;if(!qty){realised+=v;}else if(price!==null&&finite(p.average_price)&&Number(p.average_price)>0){const u=qty*(price-Number(p.average_price))*mult;unrealised+=u;realised+=v-u;}else if(finite(p.realised)&&finite(p.unrealised)&&Math.abs(Number(p.realised)+Number(p.unrealised)-base)<=.05){realised+=Number(p.realised);unrealised+=Number(p.unrealised)+delta;}else split=false;}return {total,live,missing,realised:split?realised:null,unrealised:split?unrealised:null,mtm:mtmKnown?mtm:null};}
// Authoritative broker snapshot, deliberately separate from streamed estimates.
export function brokerPnlSnapshot(positions){
 if(!Array.isArray(positions))throw Error('Positions unavailable');
 let total=0,mtm=0,mtmKnown=true,realised=0,unrealised=0,splitKnown=true;
 for(const p of positions){if(!finite(p.pnl)||!finite(p.quantity))throw Error('Invalid broker P&L');const pnl=Number(p.pnl);total+=pnl;if(finite(p.m2m))mtm+=Number(p.m2m);else mtmKnown=false;
 if(Number(p.quantity)===0){realised+=pnl;continue;}
 if(finite(p.realised)&&finite(p.unrealised)&&Math.abs(Number(p.realised)+Number(p.unrealised)-pnl)<.005){realised+=Number(p.realised);unrealised+=Number(p.unrealised);}else splitKnown=false;
 }return {total,mtm:mtmKnown?mtm:null,realised:splitKnown?realised:null,unrealised:splitKnown?unrealised:null};
}
