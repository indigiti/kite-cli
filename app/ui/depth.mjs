export function normalizeDepth(raw,key){
 const q=raw?.[key]??raw?.data?.[key]??(raw?.instrument===key?raw.quote??raw:null);
 if(!q||!Array.isArray(q.depth?.buy)||!Array.isArray(q.depth?.sell))throw Error('No market depth returned for '+key);
 const levels=a=>a.filter(x=>Number.isFinite(x.price)&&x.price>0&&Number.isSafeInteger(x.quantity)&&x.quantity>0).slice(0,5).map(x=>({price:x.price,quantity:x.quantity,orders:Number.isSafeInteger(x.orders)&&x.orders>=0?x.orders:null}));
 const buy=levels(q.depth.buy).sort((a,b)=>b.price-a.price),sell=levels(q.depth.sell).sort((a,b)=>a.price-b.price);
 return {buy,sell,buyQty:buy.reduce((n,x)=>n+x.quantity,0),sellQty:sell.reduce((n,x)=>n+x.quantity,0),spread:buy.length&&sell.length?sell[0].price-buy[0].price:null,ltp:Number.isFinite(q.last_price)?q.last_price:null,timestamp:q.timestamp??null};
}
