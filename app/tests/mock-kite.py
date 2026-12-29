#!/usr/bin/env python3
# Isolated test CLI: never contacts a broker or submits a real order.
import json,sys,os,time,datetime
from pathlib import Path
args=[x for x in sys.argv[1:] if x!='--json']; root=Path(os.environ['KP_TEST_ROOT']); db=root/'mock-orders.json'; log=root/'mock-writes.jsonl'
expiry=(datetime.date.today()+datetime.timedelta(days=30)).isoformat()
inst=[]
for idx,strike in enumerate([25200,25250,25300,25350,25400]):
 for j,leg in enumerate(['CE','PE']):
  inst.append(dict(exchange='NFO',name='NIFTY',instrument_type=leg,expiry=expiry,strike=strike,lot_size=75,tick_size=.05,tradingsymbol=f'TEST{strike}{leg}',instrument_token=100+idx*2+j))
by={'NFO:'+x['tradingsymbol']:x for x in inst}; by['NSE:NIFTY 50']={'instrument_token':999}
key='NFO:TEST25300CE'
position=dict(exchange='NFO',tradingsymbol='TEST25300CE',product='NRML' if os.environ.get('KP_TEST_NRML')=='1' else 'MIS',quantity=75,pnl=750,realised=0,unrealised=750,last_price=100,average_price=90,multiplier=1,instrument_token=104)
if not db.exists():db.write_text(json.dumps([dict(order_id='TEST1',exchange='NFO',tradingsymbol='TEST25300CE',product='MIS',transaction_type='SELL',status='OPEN',variety='regular',order_type='LIMIT',quantity=75,filled_quantity=0,pending_quantity=75,price=110,trigger_price=0)]))
def emit(v): print(json.dumps(v),flush=True)
def get(flag,default=None):return args[args.index(flag)+1] if flag in args else default
def quote(k,price=100):return dict(instrument_token=by[k]['instrument_token'],last_price=25280 if k.startswith('NSE:') else price,depth=dict(buy=[dict(price=price-.05,quantity=750,orders=3)],sell=[dict(price=price+.05,quantity=1500,orders=4)]))
if args==['--version']:print('mock-kite 0.1')
elif args[:2]==['user','profile']:emit(dict(user_id='MOCK_ACCOUNT'))
elif args[:2]==['user','margins']:emit({'equity':{'available':{'live_balance':436866.60}}})
elif args[:2]==['market','instruments']:Path(get('--out')).write_text(json.dumps({'instruments':inst}));emit({'ok':True})
elif args[:2] in (['market','quote'],['market','ltp']):emit({k:quote(k) for k in args[2:] if k in by})
elif args[:2]==['portfolio','positions']:
 if (root/'mock-flat').exists():position.update(quantity=0,pnl=750)
 emit({'net':[position],'day':[position]})
elif args[:2]==['orders','list']:emit(json.loads(db.read_text()))
elif args[:2]==['gtt','list']:
 g=root/'mock-gtt.json';emit([json.loads(g.read_text())] if g.exists() else [])
elif args[:2]==['gtt','get']:
 g=root/'mock-gtt.json';emit(json.loads(g.read_text()))
elif args[:2] in (['gtt','place'],['gtt','delete']):
 g=root/'mock-gtt.json'
 if '--confirm' not in args:emit({'dry_run':True,'body':{'form':{'condition':get('--condition-json'),'orders':get('--orders-json'),'trigger_id':get('--trigger-id')}}})
 else:
  with log.open('a') as f:f.write(json.dumps(args)+'\n')
  if args[1]=='place':g.write_text(json.dumps(dict(id=123,status='active',condition=json.loads(get('--condition-json')),orders=json.loads(get('--orders-json')))))
  else:
   v=json.loads(g.read_text());v['status']='deleted';g.write_text(json.dumps(v))
  emit({'trigger_id':123})
elif args[:2]==['orders','trades']:emit([dict(trade_id='F1',order_id='TEST1',tradingsymbol='TEST25300CE',exchange='NFO',transaction_type='BUY',quantity=75,average_price=100,fill_timestamp='10:00:00')])
elif args[:2]==['margins','charges']:emit([dict(charges=dict(total=24.50,brokerage=20))])
elif args[:2]==['margins','basket']:emit(dict(initial=dict(total=1000),final=dict(total=900),orders=[]))
elif args[:2]==['orders','get']:emit([x for x in json.loads(db.read_text()) if x['order_id']==args[2]])
elif args[:2]==['stream','ticks']:
 keys=[k for k in args[2:] if k in by]; n=0
 while True:
  for k in keys:emit(quote(k,101+(n%5)*.05))
  n+=1;time.sleep(.25)
elif args[:2] in (['orders','place'],['orders','modify'],['orders','cancel']):
 a=args[1]
 if '--confirm' not in args:emit({'dry_run':True,'method':a,'body':{'form':{k:get(k) for k in ['--exchange','--tradingsymbol','--transaction-type','--quantity','--price','--order-id']}}})
 else:
  with log.open('a') as f:f.write(json.dumps(args)+'\n')
  orders=json.loads(db.read_text()); oid=get('--order-id','TEST'+str(len(orders)+1))
  if a=='place':orders.append(dict(order_id=oid,exchange=get('--exchange'),tradingsymbol=get('--tradingsymbol'),product=get('--product'),transaction_type=get('--transaction-type'),status='OPEN',variety='regular',order_type=get('--order-type'),quantity=int(get('--quantity')),filled_quantity=0,pending_quantity=int(get('--quantity')),price=float(get('--price',0)),trigger_price=0))
  else:
   o=next(x for x in orders if x['order_id']==oid)
   if a=='cancel':o.update(status='CANCELLED',pending_quantity=0)
   else:o.update(quantity=int(get('--quantity')),price=float(get('--price')),pending_quantity=int(get('--quantity')))
  if a=='place' and get('--order-type')=='MARKET' and os.environ.get('KP_TEST_FILL_MARKET')=='1':
   orders[-1].update(status='COMPLETE',filled_quantity=int(get('--quantity')),pending_quantity=0);(root/'mock-flat').touch()
  db.write_text(json.dumps(orders));emit({'order_id':oid})
else:print('Unsupported mock command '+str(args),file=sys.stderr);sys.exit(2)
